package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// OpenCarryover is the rest of an invoice that moved to the next invoice to
// the same recipient and that no invoice carries yet.
type OpenCarryover struct {
	PaymentID     string `json:"paymentId"`
	InvoiceID     string `json:"invoiceId"`
	InvoiceNumber string `json:"invoiceNumber"`
	PayerID       string `json:"payerId,omitempty"`
	AmountCents   int    `json:"amountCents"`
	Date          string `json:"date"`
}

// carriedByInvoice is true for a carry-over booking p that a draft or issued
// invoice carries; a cancelled invoice gives it back.
const carriedByInvoice = `EXISTS (
	SELECT 1 FROM invoice_lines l JOIN invoices j ON j.tenant_id=l.tenant_id AND j.id=l.invoice_id
	WHERE l.tenant_id=p.tenant_id AND l.carryover_payment_id=p.id AND j.status <> 'cancelled')`

// carryoverSum sums the carry-over lines of invoice i; their amount was used
// by the invoice they come from and is not revenue of this one.
const carryoverSum = `(SELECT COALESCE(SUM(cl.amount_cents),0)::int FROM invoice_lines cl
	WHERE cl.tenant_id=i.tenant_id AND cl.invoice_id=i.id AND cl.carryover)`

// openCarryovers lists a client's carry-overs no invoice carries, oldest first.
func (e actionEnv) openCarryovers(clientID string) ([]OpenCarryover, error) {
	return e.carryoversFor(clientID, false, nil)
}

// carryoversFor lists the open carry-overs the next invoice to this recipient
// takes: those of the same payer, or the private ones when payerID is nil.
func (e actionEnv) carryoversFor(clientID string, samePayerOnly bool, payerID *string) ([]OpenCarryover, error) {
	rows, err := e.Q.Query(e.Ctx, `
		SELECT p.id::text, p.invoice_id::text, COALESCE(inv.number,''), COALESCE(inv.payer_id::text,''),
		       p.amount_cents, to_char(p.paid_on,'YYYY-MM-DD')
		FROM invoice_payments p JOIN invoices inv ON inv.tenant_id=p.tenant_id AND inv.id=p.invoice_id
		WHERE p.tenant_id=$1 AND inv.client_id=$2 AND p.kind='carryover' AND NOT `+carriedByInvoice+`
		  AND (NOT $3::bool OR inv.payer_id IS NOT DISTINCT FROM $4::uuid)
		ORDER BY p.paid_on, p.created_at`, e.Claims.TenantID, clientID, samePayerOnly, payerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []OpenCarryover{}
	for rows.Next() {
		var c OpenCarryover
		if err := rows.Scan(&c.PaymentID, &c.InvoiceID, &c.InvoiceNumber, &c.PayerID, &c.AmountCents, &c.Date); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Server) listCarryovers(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid client id")
		return
	}
	var known bool
	if err := s.q(r).QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM clients WHERE tenant_id=$1 AND id=$2)`,
		claimsFrom(r.Context()).TenantID, id).Scan(&known); err != nil {
		fail(w, http.StatusInternalServerError, "could not load carry-overs")
		return
	}
	if !known {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	items, err := s.env(r).openCarryovers(id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load carry-overs")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// hasCarryover tells whether the invoice's rest was moved to a later invoice.
func (e actionEnv) hasCarryover(invoiceID string) (bool, error) {
	var found bool
	err := e.Q.QueryRow(e.Ctx, `SELECT EXISTS(SELECT 1 FROM invoice_payments
		WHERE tenant_id=$1 AND invoice_id=$2 AND kind='carryover')`, e.Claims.TenantID, invoiceID).Scan(&found)
	return found, err
}

// releaseCarryover prepares deleting a booking of a locked invoice. A carry-over
// that an issued invoice carries stays; a draft loses its carry-over line, and a
// cancelled invoice keeps the line without the link. While a carry-over exists,
// no other booking of the invoice goes, since it would reopen a rest that the
// carry-over already moved.
func (e actionEnv) releaseCarryover(invoiceID, paymentID string) *actionError {
	tenant := e.Claims.TenantID
	var kind string
	if err := e.Q.QueryRow(e.Ctx, `SELECT kind FROM invoice_payments WHERE tenant_id=$1 AND invoice_id=$2 AND id=$3`,
		tenant, invoiceID, paymentID).Scan(&kind); err != nil {
		return refuse(http.StatusNotFound, "payment not found")
	}
	if kind != carryoverKind {
		booked, err := e.hasCarryover(invoiceID)
		if err != nil {
			return refuse(http.StatusInternalServerError, "could not check the carry-over")
		}
		if booked {
			return refuse(http.StatusConflict, "take the carry-over back first")
		}
		return nil
	}
	var carried bool
	if err := e.Q.QueryRow(e.Ctx, `
		SELECT EXISTS (SELECT 1 FROM invoice_lines l JOIN invoices j ON j.tenant_id=l.tenant_id AND j.id=l.invoice_id
		               WHERE l.tenant_id=$1 AND l.carryover_payment_id=$2 AND j.status IN ('issued','paid'))`,
		tenant, paymentID).Scan(&carried); err != nil {
		return refuse(http.StatusInternalServerError, "could not check the carry-over")
	}
	if carried {
		return refuse(http.StatusConflict, "the carry-over is on an issued invoice")
	}
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE invoices j SET subtotal_cents = j.subtotal_cents - l.amount_cents, total_cents = j.total_cents - l.amount_cents
		FROM invoice_lines l
		WHERE l.tenant_id=$1 AND l.carryover_payment_id=$2 AND j.tenant_id=l.tenant_id AND j.id=l.invoice_id AND j.status='draft'`,
		tenant, paymentID); err != nil {
		return refuse(http.StatusInternalServerError, "could not remove the carry-over line")
	}
	if _, err := e.Q.Exec(e.Ctx, `
		DELETE FROM invoice_lines l USING invoices j
		WHERE l.tenant_id=$1 AND l.carryover_payment_id=$2 AND j.tenant_id=l.tenant_id AND j.id=l.invoice_id AND j.status='draft'`,
		tenant, paymentID); err != nil {
		return refuse(http.StatusInternalServerError, "could not remove the carry-over line")
	}
	if _, err := e.Q.Exec(e.Ctx, `UPDATE invoice_lines SET carryover_payment_id=NULL WHERE tenant_id=$1 AND carryover_payment_id=$2`,
		tenant, paymentID); err != nil {
		return refuse(http.StatusInternalServerError, "could not release the carry-over line")
	}
	return nil
}
