package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

// InvoicePayment is a payment received for an invoice or a cut (Kürzung) the
// payer made; both reduce the open amount.
type InvoicePayment struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Date        string    `json:"date"`
	AmountCents int       `json:"amountCents"`
	Method      string    `json:"method,omitempty"`
	Reference   string    `json:"reference,omitempty"`
	Reason      string    `json:"reason,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

type bookPaymentRequest struct {
	Kind        string `json:"kind"`
	Date        string `json:"date"`
	AmountCents int    `json:"amountCents"`
	Method      string `json:"method"`
	Reference   string `json:"reference"`
	Reason      string `json:"reason"`
}

const defaultPaymentMethod = "sonstige"

var paymentMethods = map[string]bool{"ueberweisung": true, "lastschrift": true, "bar": true, defaultPaymentMethod: true}

// bookingActions names the audit event of a booking kind.
var bookingActions = map[string]string{"payment": "pay", "cut": "cut", carryoverKind: "carryover"}

// carryoverKind closes the open amount of an invoice by moving it onto the
// next invoice to the same recipient.
const carryoverKind = "carryover"

// invoicePaymentSums is joined into invoiceSelect as pay.paid, pay.cut and
// pay.carried.
const invoicePaymentSums = `
	CROSS JOIN LATERAL (
		SELECT COALESCE(SUM(x.amount_cents) FILTER (WHERE x.kind='payment'),0)::int AS paid,
		       COALESCE(SUM(x.amount_cents) FILTER (WHERE x.kind='cut'),0)::int AS cut,
		       COALESCE(SUM(x.amount_cents) FILTER (WHERE x.kind='carryover'),0)::int AS carried
		FROM invoice_payments x WHERE x.tenant_id=i.tenant_id AND x.invoice_id=i.id) pay`

// settle derives the open amount and payment state. Only issued invoices with
// a positive total are owed; a paid invoice owes nothing even without
// bookings.
func (inv *Invoice) settle() {
	switch {
	case inv.Status == "paid" && inv.CarriedCents > 0:
		inv.PaymentState = "carried"
	case inv.Status == "paid":
		inv.PaymentState = "paid"
	case inv.Status == "issued" && inv.TotalCents > 0:
		inv.OpenCents = inv.TotalCents - inv.PaidCents - inv.CutCents - inv.CarriedCents
		inv.PaymentState = "open"
		if inv.PaidCents+inv.CutCents > 0 {
			inv.PaymentState = "partial"
		}
	}
}

func (s *Server) bookPayment(w http.ResponseWriter, r *http.Request) {
	var req bookPaymentRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, refusal := s.env(r).bookPayment(chi.URLParam(r, "id"), req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) deletePayment(w http.ResponseWriter, r *http.Request) {
	item, refusal := s.env(r).deletePayment(chi.URLParam(r, "id"), chi.URLParam(r, "paymentId"))
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// lockOpenAmount locks the invoice and returns its status, total and open amount.
func (e actionEnv) lockOpenAmount(id string) (status string, total, open int, refusal *actionError) {
	err := e.Q.QueryRow(e.Ctx, `
		SELECT status, total_cents, total_cents - (SELECT COALESCE(SUM(x.amount_cents),0)::int FROM invoice_payments x
		                                           WHERE x.tenant_id=i.tenant_id AND x.invoice_id=i.id)
		FROM invoices i WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, e.Claims.TenantID, id).Scan(&status, &total, &open)
	if err != nil {
		return "", 0, 0, refuse(http.StatusNotFound, "invoice not found")
	}
	return status, total, open, nil
}

// bookPayment validates and records a payment or a cut.
func (e actionEnv) bookPayment(id string, req bookPaymentRequest) (Invoice, *actionError) {
	if !mustUUID(id) {
		return Invoice{}, refuse(http.StatusBadRequest, "invalid invoice id")
	}
	req.Reference, req.Reason = strings.TrimSpace(req.Reference), strings.TrimSpace(req.Reason)
	if req.Kind == "payment" && req.Method == "" {
		req.Method = defaultPaymentMethod
	}
	day, err := parseDate(strings.TrimSpace(req.Date))
	switch {
	case req.Kind != "payment" && req.Kind != "cut" && req.Kind != carryoverKind:
		return Invoice{}, refuse(http.StatusBadRequest, "kind must be payment, cut or carryover")
	case err != nil:
		return Invoice{}, refuse(http.StatusBadRequest, "date must be YYYY-MM-DD")
	case req.AmountCents <= 0 && req.Kind != carryoverKind:
		return Invoice{}, refuse(http.StatusBadRequest, "amountCents must be positive")
	case req.AmountCents < 0:
		return Invoice{}, refuse(http.StatusBadRequest, "amountCents must be positive")
	case len([]rune(req.Reference)) > 200 || len([]rune(req.Reason)) > 500:
		return Invoice{}, refuse(http.StatusBadRequest, "reference or reason is too long")
	case req.Kind == "cut" && req.Reason == "":
		return Invoice{}, refuse(http.StatusBadRequest, "a reason is required")
	case req.Kind == "payment" && !paymentMethods[req.Method]:
		return Invoice{}, refuse(http.StatusBadRequest, "invalid payment method")
	}
	if req.Kind != "payment" {
		req.Method = ""
	}
	status, total, open, refusal := e.lockOpenAmount(id)
	if refusal != nil {
		return Invoice{}, refusal
	}
	if status != "issued" || total <= 0 {
		return Invoice{}, refuse(http.StatusConflict, "only open invoices take payments")
	}
	if req.Kind == carryoverKind {
		if req.AmountCents == 0 {
			req.AmountCents = open
		}
		if req.AmountCents != open {
			return Invoice{}, refuse(http.StatusUnprocessableEntity, "a carry-over takes the whole open amount")
		}
	}
	if req.AmountCents > open {
		return Invoice{}, refuse(http.StatusUnprocessableEntity, "amount exceeds the open amount")
	}
	return e.insertBooking(id, req, day, open)
}

// insertBooking records a validated booking on the locked invoice and marks
// it paid once nothing is open, as of the booking's date.
func (e actionEnv) insertBooking(id string, req bookPaymentRequest, day time.Time, open int) (Invoice, *actionError) {
	var paymentID string
	if err := e.Q.QueryRow(e.Ctx, `
		INSERT INTO invoice_payments (tenant_id, invoice_id, kind, paid_on, amount_cents, method, reference, reason, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id::text`,
		e.Claims.TenantID, id, req.Kind, day, req.AmountCents, req.Method, req.Reference, req.Reason, nilIfEmpty(e.Claims.UserID)).
		Scan(&paymentID); err != nil {
		return Invoice{}, refuse(http.StatusInternalServerError, "could not record payment")
	}
	after := map[string]any{"paymentId": paymentID, "kind": req.Kind, "amountCents": req.AmountCents, "date": day.Format(dayLayout)}
	if req.AmountCents == open {
		if _, err := e.Q.Exec(e.Ctx, `UPDATE invoices SET status='paid', paid_at=$1 WHERE tenant_id=$2 AND id=$3`,
			day, e.Claims.TenantID, id); err != nil {
			return Invoice{}, refuse(http.StatusInternalServerError, "could not record payment")
		}
		after["status"] = "paid"
	}
	e.audit(bookingActions[req.Kind], "invoice", id, map[string]any{"openCents": open}, after)
	return e.invoiceWithLines(id), nil
}

// deletePayment removes a wrong booking; a paid invoice reopens, since
// something is owed again.
func (e actionEnv) deletePayment(id, paymentID string) (Invoice, *actionError) {
	if !mustUUID(id) || !mustUUID(paymentID) {
		return Invoice{}, refuse(http.StatusBadRequest, "invalid invoice id")
	}
	var status string
	if err := e.Q.QueryRow(e.Ctx, `SELECT status FROM invoices WHERE tenant_id=$1 AND id=$2 FOR UPDATE`,
		e.Claims.TenantID, id).Scan(&status); err != nil {
		return Invoice{}, refuse(http.StatusNotFound, "invoice not found")
	}
	if status != "issued" && status != "paid" {
		return Invoice{}, refuse(http.StatusConflict, "only open invoices take payments")
	}
	if refusal := e.releaseCarryover(id, paymentID); refusal != nil {
		return Invoice{}, refusal
	}
	var deleted InvoicePayment
	err := e.Q.QueryRow(e.Ctx, `
		DELETE FROM invoice_payments WHERE tenant_id=$1 AND invoice_id=$2 AND id=$3
		RETURNING kind, amount_cents, to_char(paid_on,'YYYY-MM-DD')`, e.Claims.TenantID, id, paymentID).
		Scan(&deleted.Kind, &deleted.AmountCents, &deleted.Date)
	if err != nil {
		return Invoice{}, refuse(http.StatusNotFound, "payment not found")
	}
	if status == "paid" {
		if _, err := e.Q.Exec(e.Ctx, `UPDATE invoices SET status='issued', paid_at=NULL WHERE tenant_id=$1 AND id=$2`,
			e.Claims.TenantID, id); err != nil {
			return Invoice{}, refuse(http.StatusInternalServerError, "could not delete payment")
		}
	}
	e.audit("delete_payment", "invoice", id, deleted, map[string]any{"paymentId": paymentID, "status": "issued"})
	return e.invoiceWithLines(id), nil
}

func (e actionEnv) invoicePayments(invoiceID string) ([]InvoicePayment, error) {
	rows, err := e.Q.Query(e.Ctx, `
		SELECT id::text, kind, to_char(paid_on,'YYYY-MM-DD'), amount_cents, method, reference, reason, created_at
		FROM invoice_payments WHERE tenant_id=$1 AND invoice_id=$2 ORDER BY paid_on, created_at`, e.Claims.TenantID, invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []InvoicePayment{}
	for rows.Next() {
		var p InvoicePayment
		if err := rows.Scan(&p.ID, &p.Kind, &p.Date, &p.AmountCents, &p.Method, &p.Reference, &p.Reason, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
