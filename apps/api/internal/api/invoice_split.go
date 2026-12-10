package api

import (
	"fmt"
	"net/http"
	"time"
)

// splitOverrun moves the uncovered part of a payer invoice that is being
// issued to a private invoice for the client: the payer invoice gets a line
// deducting it, and the private invoice bills it with the same period. Both
// are linked. Call it while the numbering lock is held.
func (e actionEnv) splitOverrun(id, number string, uncovered int) (map[string]any, *actionError) {
	c := e.Claims
	var (
		clientID   string
		start, end time.Time
	)
	err := e.Q.QueryRow(e.Ctx, `
		WITH line AS (
			INSERT INTO invoice_lines (tenant_id, invoice_id, description, quantity_minutes, unit_price_cents, amount_cents, line_no)
			SELECT $1, $2, 'Nicht durch das Budget gedeckt, privat berechnet', 0, 0, -$3::int,
			       COALESCE((SELECT MAX(line_no) FROM invoice_lines WHERE tenant_id=$1 AND invoice_id=$2), 0) + 1)
		UPDATE invoices SET subtotal_cents = subtotal_cents - $3, total_cents = total_cents - $3
		WHERE tenant_id=$1 AND id=$2 RETURNING client_id::text, period_start, period_end`,
		c.TenantID, id, uncovered).Scan(&clientID, &start, &end)
	if err != nil {
		return nil, refuse(http.StatusInternalServerError, "could not split invoice")
	}
	privateNumber := e.nextInvoiceNumber("RE", time.Now().Year())
	description := fmt.Sprintf("Eigenanteil zu Rechnung %s: Leistungen %s–%s über dem verfügbaren Budget",
		number, deDay(start), deDay(end))
	var privateID string
	err = e.Q.QueryRow(e.Ctx, `
		WITH inv AS (
			INSERT INTO invoices (tenant_id, number, client_id, period_start, period_end, status, subtotal_cents, total_cents,
				issued_at, due_date, notes, split_from_invoice_id)
			VALUES ($1,$2,$3,$4,$5,'issued',$6,$6,now(),CURRENT_DATE + (SELECT payment_term_days FROM tenants WHERE id=$1)::int,$7,$8) RETURNING id)
		INSERT INTO invoice_lines (tenant_id, invoice_id, description, quantity_minutes, unit_price_cents, amount_cents, line_no)
		SELECT $1, inv.id, $7, 0, 0, $6, 1 FROM inv RETURNING invoice_id::text`,
		c.TenantID, privateNumber, clientID, start, end, uncovered, description, id).Scan(&privateID)
	if err != nil {
		return nil, refuse(http.StatusInternalServerError, "could not create private invoice")
	}
	e.audit("issue", "invoice", privateID, nil, map[string]any{
		"status": "issued", "number": privateNumber, "splitFromInvoiceId": id, "totalCents": uncovered,
	})
	return map[string]any{"privateCents": uncovered, "privateInvoiceId": privateID, "privateNumber": privateNumber}, nil
}
