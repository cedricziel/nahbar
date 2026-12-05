package api

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/pdf"
)

const invoiceSelect = `
	SELECT i.id::text, COALESCE(i.number,''), i.client_id::text, c.first_name || ' ' || c.last_name,
	       COALESCE(i.payer_id::text,''), COALESCE(p.name,''),
	       to_char(i.period_start,'YYYY-MM-DD'), to_char(i.period_end,'YYYY-MM-DD'),
	       i.status, i.subtotal_cents, i.total_cents, i.issued_at, i.due_date, i.paid_at, i.notes, pay.paid, pay.cut,
	       i.split_from_invoice_id::text, sp.id, sp.number
	FROM invoices i
	JOIN clients c ON c.id=i.client_id
	LEFT JOIN payers p ON p.id=i.payer_id
	LEFT JOIN LATERAL (SELECT s.id::text AS id, s.number FROM invoices s
	                   WHERE s.tenant_id=i.tenant_id AND s.split_from_invoice_id=i.id
	                     AND s.split_from_invoice_id IS NOT NULL LIMIT 1) sp ON true` + invoicePaymentSums

type generateInvoiceRequest struct {
	ClientID    string  `json:"clientId"`
	PayerID     *string `json:"payerId"`
	PeriodStart string  `json:"periodStart"`
	PeriodEnd   string  `json:"periodEnd"`
}

type issueInvoiceRequest struct {
	OverrideBudget bool   `json:"overrideBudget"`
	OverrideReason string `json:"overrideReason"`
	// ConfirmUnsigned accepts visits the client did not sign.
	ConfirmUnsigned bool `json:"confirmUnsigned"`
	// ConfirmAssignment issues a payer invoice for a period the
	// Abtretungserklärung does not cover.
	ConfirmAssignment bool `json:"confirmAssignment"`
	// SplitBudget issues the covered part of an overrun to the payer and the
	// rest as a private invoice.
	SplitBudget bool `json:"splitBudget"`
}

type cancelInvoiceRequest struct {
	Reason string `json:"reason"`
}

type payInvoiceRequest struct {
	PaidAt *time.Time `json:"paidAt"`
}

// hiddenFromClient reports whether a login limited to its own invoices may not
// see the invoice: it belongs to another client, or it is still a draft.
func hiddenFromClient(c *Caller, inv Invoice) bool {
	return ownOnly(c, "rechnungen.lesen") && (c.ClientID != inv.ClientID || inv.Status == "draft")
}

func (s *Server) listInvoices(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	where := []string{"i.tenant_id=$1"}
	args := []any{c.TenantID}
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "all" {
		args = append(args, v)
		where = append(where, "i.status=$"+itoa(len(args)))
	}
	if v := strings.TrimSpace(r.URL.Query().Get("month")); v != "" {
		if start, err := time.Parse("2006-01", v); err == nil {
			args = append(args, start, start.AddDate(0, 1, 0))
			where = append(where, fmt.Sprintf("i.period_start < $%d AND i.period_end >= $%d", len(args), len(args)-1))
		}
	}
	if v := strings.TrimSpace(r.URL.Query().Get("clientId")); v != "" {
		args = append(args, v)
		where = append(where, "i.client_id=$"+itoa(len(args)))
	}
	if team, location := r.URL.Query().Get("team"), r.URL.Query().Get("location"); team != "" || location != "" {
		args = append(args, team, location)
		where = append(where, invoiceEmployeeCond(len(args)-1))
	}
	if ownOnly(c, "rechnungen.lesen") {
		if c.ClientID == "" {
			writeJSON(w, http.StatusOK, map[string]any{"items": []Invoice{}, "total": 0})
			return
		}
		args = append(args, c.ClientID)
		where = append(where, "i.client_id=$"+itoa(len(args)), "i.status <> 'draft'")
	}

	rows, err := s.q(r).Query(r.Context(), invoiceSelect+" WHERE "+strings.Join(where, " AND ")+
		" ORDER BY i.period_start DESC, i.created_at DESC", args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load invoices")
		return
	}
	defer rows.Close()
	items := make([]Invoice, 0, 32)
	for rows.Next() {
		item, err := scanInvoice(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read invoice")
			return
		}
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) getInvoice(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid invoice id")
		return
	}
	item, err := scanInvoice(s.q(r).QueryRow(r.Context(), invoiceSelect+" WHERE i.tenant_id=$1 AND i.id=$2", c.TenantID, id))
	if err != nil {
		fail(w, http.StatusNotFound, "invoice not found")
		return
	}
	if hiddenFromClient(c, item) {
		fail(w, http.StatusNotFound, "invoice not found")
		return
	}
	lines, _ := s.env(r).invoiceLines(id)
	item.Lines = lines
	item.Payments, _ = s.env(r).invoicePayments(id)
	_ = s.q(r).QueryRow(r.Context(), `SELECT count(*) FROM visits WHERE tenant_id=$1 AND invoice_id=$2 AND signature_data=''`,
		c.TenantID, id).Scan(&item.UnsignedVisitCount)
	writeJSON(w, http.StatusOK, item)
}

// billableGroup is the billable time of one service type at one price.
type billableGroup struct {
	ServiceID string
	Name      string
	Price     int
	Minutes   int
	Count     int
	Unsigned  int
}

func (g billableGroup) amountCents() int {
	return int(math.Round(float64(g.Minutes) * float64(g.Price) / 60.0))
}

// billingPlan is what an invoice for a client and period would contain.
type billingPlan struct {
	ClientID   string
	PayerID    *string
	Start, End time.Time
	Groups     []billableGroup
}

func (p billingPlan) totalCents() int {
	total := 0
	for _, g := range p.Groups {
		total += g.amountCents()
	}
	return total
}

func (p billingPlan) visitCount() int {
	n := 0
	for _, g := range p.Groups {
		n += g.Count
	}
	return n
}

func (p billingPlan) unsignedCount() int {
	n := 0
	for _, g := range p.Groups {
		n += g.Unsigned
	}
	return n
}

// planInvoice validates the request and collects the billable visits. It
// answers the request itself and returns false when it cannot continue.
func (s *Server) planInvoice(w http.ResponseWriter, r *http.Request, req generateInvoiceRequest) (billingPlan, bool) {
	c := claimsFrom(r.Context())
	if !mustUUID(req.ClientID) {
		fail(w, http.StatusBadRequest, "clientId is required")
		return billingPlan{}, false
	}
	start, err1 := parseDate(req.PeriodStart)
	end, err2 := parseDate(req.PeriodEnd)
	if err1 != nil || err2 != nil || end.Before(start) {
		fail(w, http.StatusBadRequest, "periodStart and periodEnd must be a valid date range")
		return billingPlan{}, false
	}
	if end.Sub(start) > 366*24*time.Hour {
		fail(w, http.StatusBadRequest, "period is too long")
		return billingPlan{}, false
	}

	var (
		payerID *string
		billing string
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT payer_id, billing_mode
		FROM clients WHERE tenant_id=$1 AND id=$2 AND archived_at IS NULL`, c.TenantID, req.ClientID).
		Scan(&payerID, &billing)
	if err != nil {
		fail(w, http.StatusNotFound, "client not found")
		return billingPlan{}, false
	}
	if req.PayerID != nil && *req.PayerID != "" {
		// The foreign key alone would accept another tenant's payer.
		var found bool
		if mustUUID(*req.PayerID) {
			err = s.q(r).QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM payers WHERE tenant_id=$1 AND id=$2)`,
				c.TenantID, *req.PayerID).Scan(&found)
		}
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check payer")
			return billingPlan{}, false
		}
		if !found {
			fail(w, http.StatusNotFound, "payer not found")
			return billingPlan{}, false
		}
		payerID = req.PayerID
	}
	if billing == "assignment" && (payerID == nil || *payerID == "") {
		fail(w, http.StatusBadRequest, "client has assignment billing but no payer")
		return billingPlan{}, false
	}
	if billing == "private" {
		payerID = nil
	}

	rows, err := s.q(r).Query(r.Context(), `
		SELECT v.service_type_id::text, s.name, v.price_cents,
		       ROUND(SUM(EXTRACT(EPOCH FROM (v.actual_end - v.actual_start)) / 60.0))::int AS minutes,
		       COUNT(*)::int, COUNT(*) FILTER (WHERE v.signature_data='')::int
		FROM visits v JOIN service_types s ON s.id=v.service_type_id
		WHERE v.tenant_id=$1 AND v.client_id=$2 AND v.status='completed' AND v.invoice_id IS NULL
		  AND v.actual_end IS NOT NULL AND v.actual_start IS NOT NULL AND v.actual_end > v.actual_start
		  AND v.planned_start >= $3 AND v.planned_start < $4
		GROUP BY v.service_type_id, s.name, v.price_cents
		ORDER BY s.name, v.price_cents`, c.TenantID, req.ClientID, start, end.AddDate(0, 0, 1))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load billable visits")
		return billingPlan{}, false
	}
	defer rows.Close()
	plan := billingPlan{ClientID: req.ClientID, PayerID: payerID, Start: start, End: end, Groups: make([]billableGroup, 0, 8)}
	for rows.Next() {
		var g billableGroup
		if err := rows.Scan(&g.ServiceID, &g.Name, &g.Price, &g.Minutes, &g.Count, &g.Unsigned); err != nil {
			fail(w, http.StatusInternalServerError, "could not read billable visits")
			return billingPlan{}, false
		}
		plan.Groups = append(plan.Groups, g)
	}
	return plan, true
}

// billablePreview shows what generateInvoice would bill, without creating
// anything. An empty period is a valid answer, not an error.
func (s *Server) billablePreview(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	req := generateInvoiceRequest{ClientID: q.Get("clientId"), PeriodStart: q.Get("periodStart"), PeriodEnd: q.Get("periodEnd")}
	if v := q.Get("payerId"); v != "" {
		req.PayerID = &v
	}
	plan, ok := s.planInvoice(w, r, req)
	if !ok {
		return
	}
	lines := make([]map[string]any, 0, len(plan.Groups))
	for _, g := range plan.Groups {
		lines = append(lines, map[string]any{
			"description": g.Name, "quantityMinutes": g.Minutes, "unitPriceCents": g.Price,
			"amountCents": g.amountCents(), "visitCount": g.Count,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"clientId": plan.ClientID, "payerId": plan.PayerID,
		"periodStart": req.PeriodStart, "periodEnd": req.PeriodEnd,
		"visitCount": plan.visitCount(), "unsignedVisitCount": plan.unsignedCount(),
		"totalCents": plan.totalCents(), "lines": lines,
	})
}

func (s *Server) generateInvoice(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req generateInvoiceRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	plan, ok := s.planInvoice(w, r, req)
	if !ok {
		return
	}
	if len(plan.Groups) == 0 {
		fail(w, http.StatusBadRequest, "no billable visits in this period")
		return
	}

	total := plan.totalCents()
	var invoiceID string
	err := s.q(r).QueryRow(r.Context(), `
		INSERT INTO invoices (tenant_id, client_id, payer_id, period_start, period_end, status, subtotal_cents, total_cents)
		VALUES ($1,$2,$3,$4,$5,'draft',$6,$7) RETURNING id::text`,
		c.TenantID, req.ClientID, plan.PayerID, plan.Start, plan.End, total, total).Scan(&invoiceID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create invoice")
		return
	}
	for i, g := range plan.Groups {
		_, err = s.q(r).Exec(r.Context(), `
			INSERT INTO invoice_lines (tenant_id, invoice_id, service_type_id, description, quantity_minutes,
				unit_price_cents, amount_cents, line_no)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			c.TenantID, invoiceID, g.ServiceID, g.Name, g.Minutes, g.Price, g.amountCents(), i+1)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not create invoice line")
			return
		}
	}
	_, err = s.q(r).Exec(r.Context(), `
		UPDATE visits SET invoice_id=$1
		WHERE tenant_id=$2 AND client_id=$3 AND status='completed' AND invoice_id IS NULL
		  AND actual_end IS NOT NULL AND actual_start IS NOT NULL AND actual_end > actual_start
		  AND planned_start >= $4 AND planned_start < $5`,
		invoiceID, c.TenantID, req.ClientID, plan.Start, plan.End.AddDate(0, 0, 1))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not link visits to invoice")
		return
	}
	s.audit(r, "generate", "invoice", invoiceID, nil, map[string]any{
		"clientId": req.ClientID, "periodStart": req.PeriodStart, "periodEnd": req.PeriodEnd, "totalCents": total,
	})
	item, _ := scanInvoice(s.q(r).QueryRow(r.Context(), invoiceSelect+" WHERE i.tenant_id=$1 AND i.id=$2", c.TenantID, invoiceID))
	item.Lines, _ = s.env(r).invoiceLines(invoiceID)
	item.UnsignedVisitCount = plan.unsignedCount()
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) issueInvoice(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid invoice id")
		return
	}
	var req issueInvoiceRequest
	if err := decodeOptional(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, refusal := s.env(r).issueInvoice(id, req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// issueInvoice turns a draft into an issued invoice with its number. It refuses
// what the invoice cannot carry (no lines, no bank details, no insurance
// number) and asks for the request's confirmations before it bills unsigned
// visits, a period the assignment does not cover or more than the budget.
func (e actionEnv) issueInvoice(id string, req issueInvoiceRequest) (Invoice, *actionError) {
	c := e.Claims
	if !mustUUID(id) {
		return Invoice{}, refuse(http.StatusBadRequest, "invalid invoice id")
	}
	var (
		status, clientID string
		total            int
		lineCount        int
		unsigned         int
		holder, iban     string
		toPayer          bool
		insuranceNumber  string
		period           [2]string
		validity         [2]*string
	)
	err := e.Q.QueryRow(e.Ctx, `
		SELECT i.status, i.client_id::text, i.total_cents,
		       (SELECT count(*) FROM invoice_lines l WHERE l.invoice_id=i.id),
		       t.account_holder, t.iban, i.payer_id IS NOT NULL, cl.insurance_number,
		       (SELECT count(*) FROM visits v WHERE v.invoice_id=i.id AND v.signature_data=''),
		       to_char(i.period_start,'YYYY-MM-DD'), to_char(i.period_end,'YYYY-MM-DD'),
		       to_char(cl.assignment_valid_from,'YYYY-MM-DD'), to_char(cl.assignment_valid_until,'YYYY-MM-DD')
		FROM invoices i JOIN clients cl ON cl.id=i.client_id JOIN tenants t ON t.id=i.tenant_id
		WHERE i.tenant_id=$1 AND i.id=$2`, c.TenantID, id).
		Scan(&status, &clientID, &total, &lineCount, &holder, &iban, &toPayer, &insuranceNumber, &unsigned,
			&period[0], &period[1], &validity[0], &validity[1])
	if err != nil {
		return Invoice{}, refuse(http.StatusNotFound, "invoice not found")
	}
	if status != "draft" {
		return Invoice{}, refuse(http.StatusConflict, "only draft invoices can be issued")
	}
	if req.SplitBudget && req.OverrideBudget {
		return Invoice{}, refuse(http.StatusBadRequest, "choose either to split or to override the budget")
	}
	if lineCount == 0 {
		return Invoice{}, refuse(http.StatusConflict, "invoice has no lines")
	}
	if !hasBankDetails(holder, iban) {
		return Invoice{}, refuseMissingBankDetails()
	}
	if toPayer && insuranceNumber == "" {
		return Invoice{}, refuseMissingInsuranceNumber()
	}
	if unsigned > 0 && !req.ConfirmUnsigned {
		return Invoice{}, refuseUnsignedVisits(unsigned)
	}
	var assignmentOverride map[string]any
	if toPayer && !assignmentCovers(validity, period) {
		if !req.ConfirmAssignment {
			return Invoice{}, refuseAssignmentNotCovered(validity)
		}
		assignmentOverride = map[string]any{"validFrom": validity[0], "validUntil": validity[1],
			"periodStart": period[0], "periodEnd": period[1]}
	}
	var override map[string]any
	split := 0
	if toPayer {
		// Serialises issuing per client, so two invoices cannot both spend the same balance.
		if _, err := e.Q.Exec(e.Ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`,
			c.TenantID+":budget:"+clientID); err != nil {
			return Invoice{}, refuse(http.StatusInternalServerError, "could not lock budget")
		}
		// An invoice without visits bills 0 and uses no budget.
		covered, billed, err := budgetCoverage(e.Ctx, e.Q, c.TenantID, clientID, id)
		if err != nil {
			return Invoice{}, refuse(http.StatusInternalServerError, "could not check budget")
		}
		shortfall := billed - covered
		switch {
		case shortfall <= 0:
		case req.SplitBudget && covered == 0:
			return Invoice{}, refuse(http.StatusConflict, "the budget covers nothing of this invoice")
		case req.SplitBudget:
			split = shortfall
		case !req.OverrideBudget:
			return Invoice{}, refuseBudgetExceeded(total, covered)
		default:
			reason := strings.TrimSpace(req.OverrideReason)
			if reason == "" {
				return Invoice{}, refuse(http.StatusBadRequest, "a reason is required to exceed the budget")
			}
			override = map[string]any{"reason": reason, "totalCents": total, "budgetCents": covered, "shortfallCents": shortfall}
		}
	}

	year := time.Now().Year()
	if _, err := e.Q.Exec(e.Ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`,
		fmt.Sprintf("%s:invoice:%d", c.TenantID, year)); err != nil {
		return Invoice{}, refuse(http.StatusInternalServerError, "could not lock invoice numbering")
	}
	number := e.nextInvoiceNumber("RE", year)
	_, err = e.Q.Exec(e.Ctx, `
		UPDATE invoices SET status='issued', number=$1, issued_at=now(), due_date=CURRENT_DATE + 14
		WHERE tenant_id=$2 AND id=$3 AND status='draft'`, number, c.TenantID, id)
	if err != nil {
		return Invoice{}, refuse(http.StatusInternalServerError, "could not issue invoice")
	}
	after := map[string]any{"status": "issued", "number": number}
	if split > 0 {
		splitAudit, refusal := e.splitOverrun(id, number, split)
		if refusal != nil {
			return Invoice{}, refusal
		}
		after["budgetSplit"] = splitAudit
	}
	if override != nil {
		after["budgetOverride"] = override
	}
	if unsigned > 0 {
		after["unsignedVisits"] = unsigned
	}
	if assignmentOverride != nil {
		after["assignmentOverride"] = assignmentOverride
	}
	e.audit("issue", "invoice", id, map[string]any{"status": "draft"}, after)
	return e.invoiceWithLines(id), nil
}

// invoiceWithLines loads an invoice with its lines after an action changed it.
func (e actionEnv) invoiceWithLines(id string) Invoice {
	item, _ := scanInvoice(e.Q.QueryRow(e.Ctx, invoiceSelect+" WHERE i.tenant_id=$1 AND i.id=$2", e.Claims.TenantID, id))
	item.Lines, _ = e.invoiceLines(id)
	item.Payments, _ = e.invoicePayments(id)
	return item
}

func (s *Server) payInvoice(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid invoice id")
		return
	}
	var req payInvoiceRequest
	if err := decodeOptional(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, refusal := s.env(r).payInvoice(id, req.PaidAt)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// payInvoice books the open amount of an issued invoice as a payment, now or
// on paidAt. Paying a paid invoice again changes nothing.
func (e actionEnv) payInvoice(id string, paidOn *time.Time) (Invoice, *actionError) {
	if !mustUUID(id) {
		return Invoice{}, refuse(http.StatusBadRequest, "invalid invoice id")
	}
	paidAt := time.Now()
	if paidOn != nil {
		paidAt = *paidOn
	}
	status, total, open, refusal := e.lockOpenAmount(id)
	if refusal != nil {
		return Invoice{}, refusal
	}
	if status == "paid" {
		return e.invoiceWithLines(id), nil
	}
	if status != "issued" {
		return Invoice{}, refuse(http.StatusConflict, "only issued invoices can be paid")
	}
	local := paidAt.In(budgetLocation)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
	if total <= 0 {
		// A credit note has nothing to book; settling it only closes it.
		if _, err := e.Q.Exec(e.Ctx, `UPDATE invoices SET status='paid', paid_at=$1 WHERE tenant_id=$2 AND id=$3`,
			day, e.Claims.TenantID, id); err != nil {
			return Invoice{}, refuse(http.StatusInternalServerError, "could not record payment")
		}
		e.audit("pay", "invoice", id, nil, map[string]any{"status": "paid", "paidAt": day})
		return e.invoiceWithLines(id), nil
	}
	return e.insertBooking(id, bookPaymentRequest{Kind: "payment", AmountCents: open, Method: defaultPaymentMethod}, day, open)
}

func (s *Server) cancelInvoice(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid invoice id")
		return
	}
	var req cancelInvoiceRequest
	if err := decodeOptional(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "Storno"
	}
	var (
		status, number         string
		clientID               string
		payerID                *string
		subtotal, total        int
		periodStart, periodEnd time.Time
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT status, COALESCE(number,''), client_id::text, payer_id, subtotal_cents, total_cents,
		       period_start, period_end
		FROM invoices WHERE tenant_id=$1 AND id=$2`, c.TenantID, id).
		Scan(&status, &number, &clientID, &payerID, &subtotal, &total, &periodStart, &periodEnd)
	if err != nil {
		fail(w, http.StatusNotFound, "invoice not found")
		return
	}
	if status != "issued" && status != "paid" {
		fail(w, http.StatusConflict, "only issued or paid invoices can be cancelled")
		return
	}

	year := time.Now().Year()
	if _, err := s.q(r).Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtext($1))`,
		fmt.Sprintf("%s:invoice:%d", c.TenantID, year)); err != nil {
		fail(w, http.StatusInternalServerError, "could not lock invoice numbering")
		return
	}
	stornoNumber := s.env(r).nextInvoiceNumber("ST", year)
	var stornoID string
	note := fmt.Sprintf("Storno zu %s: %s", number, reason)
	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO invoices (tenant_id, number, client_id, payer_id, period_start, period_end, status,
			subtotal_cents, total_cents, issued_at, due_date, notes, cancels_invoice_id)
		VALUES ($1,$2,$3,$4,$5,$6,'issued',$7,$8,now(),CURRENT_DATE + 14,$9,$10) RETURNING id::text`,
		c.TenantID, stornoNumber, clientID, payerID, periodStart, periodEnd, -subtotal, -total, note, id).Scan(&stornoID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create credit note")
		return
	}
	lines, _ := s.env(r).invoiceLines(id)
	for i, l := range lines {
		_, err = s.q(r).Exec(r.Context(), `
			INSERT INTO invoice_lines (tenant_id, invoice_id, description, quantity_minutes, unit_price_cents,
				amount_cents, line_no)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			c.TenantID, stornoID, "Storno: "+l.Description, -l.QuantityMinutes, l.UnitPriceCents, -l.AmountCents, i+1)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not create credit note line")
			return
		}
	}
	if _, err := s.q(r).Exec(r.Context(), `UPDATE invoices SET status='cancelled' WHERE tenant_id=$1 AND id=$2`, c.TenantID, id); err != nil {
		fail(w, http.StatusInternalServerError, "could not cancel invoice")
		return
	}
	// Release the visits so a corrected invoice can be generated.
	if _, err := s.q(r).Exec(r.Context(), `UPDATE visits SET invoice_id=NULL WHERE tenant_id=$1 AND invoice_id=$2`, c.TenantID, id); err != nil {
		fail(w, http.StatusInternalServerError, "could not release visits")
		return
	}
	s.audit(r, "cancel", "invoice", id, map[string]any{"status": status},
		map[string]any{"status": "cancelled", "reason": reason, "creditNoteId": stornoID, "creditNoteNumber": stornoNumber})
	item, _ := scanInvoice(s.q(r).QueryRow(r.Context(), invoiceSelect+" WHERE i.tenant_id=$1 AND i.id=$2", c.TenantID, stornoID))
	item.Lines, _ = s.env(r).invoiceLines(stornoID)
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) invoicePDF(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid invoice id")
		return
	}
	inv, err := scanInvoice(s.q(r).QueryRow(r.Context(), invoiceSelect+" WHERE i.tenant_id=$1 AND i.id=$2", c.TenantID, id))
	if err != nil {
		fail(w, http.StatusNotFound, "invoice not found")
		return
	}
	if hiddenFromClient(c, inv) {
		fail(w, http.StatusNotFound, "invoice not found")
		return
	}
	lines, err := s.env(r).invoiceLines(id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load invoice lines")
		return
	}
	inv.Lines = lines

	provider, rec, err := s.letterParties(r, c.TenantID, inv)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load invoice parties")
		return
	}

	insured, err := s.insuredPerson(r, c.TenantID, inv)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load insured person")
		return
	}

	docLines := make([]pdf.Line, 0, len(lines))
	for _, l := range lines {
		docLines = append(docLines, pdf.Line{
			Description:    l.Description,
			Hours:          float64(l.QuantityMinutes) / 60.0,
			UnitPriceCents: l.UnitPriceCents,
			AmountCents:    l.AmountCents,
		})
	}
	invDate := ""
	if inv.IssuedAt != nil {
		invDate = deDay(*inv.IssuedAt)
	}
	due := ""
	if inv.DueDate != nil {
		due = deDate(*inv.DueDate)
	}
	body, err := pdf.InvoicePDF(provider, rec, pdf.Invoice{
		Number: inv.Number, Status: inv.Status, Date: invDate, DueDate: due,
		PeriodStart: deDate(inv.PeriodStart), PeriodEnd: deDate(inv.PeriodEnd),
		Lines: docLines, TotalCents: inv.TotalCents, Note: inv.Notes, Insured: insured,
	})
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not render pdf")
		return
	}
	filename := "Rechnungsentwurf"
	if inv.Number != "" {
		filename = "Rechnung_" + inv.Number
	}
	writePDF(w, filename, body)
}

func writePDF(w http.ResponseWriter, filename string, body []byte) {
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`.pdf"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (e actionEnv) invoiceLines(invoiceID string) ([]InvoiceLine, error) {
	rows, err := e.Q.Query(e.Ctx, `
		SELECT id::text, description, quantity_minutes, unit_price_cents, amount_cents, line_no
		FROM invoice_lines WHERE tenant_id=$1 AND invoice_id=$2 ORDER BY line_no`, e.Claims.TenantID, invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lines := make([]InvoiceLine, 0, 8)
	for rows.Next() {
		var l InvoiceLine
		if err := rows.Scan(&l.ID, &l.Description, &l.QuantityMinutes, &l.UnitPriceCents, &l.AmountCents, &l.LineNo); err != nil {
			return nil, err
		}
		lines = append(lines, l)
	}
	return lines, nil
}

func scanInvoice(row interface{ Scan(...any) error }) (Invoice, error) {
	var item Invoice
	var dueDate *time.Time
	err := row.Scan(&item.ID, &item.Number, &item.ClientID, &item.ClientName, &item.PayerID, &item.PayerName,
		&item.PeriodStart, &item.PeriodEnd, &item.Status, &item.SubtotalCents, &item.TotalCents,
		&item.IssuedAt, &dueDate, &item.PaidAt, &item.Notes, &item.PaidCents, &item.CutCents,
		&item.SplitFromInvoiceID, &item.SplitInvoiceID, &item.SplitInvoiceNumber)
	if err != nil {
		return item, err
	}
	item.settle()
	if dueDate != nil {
		v := dueDate.Format("2006-01-02")
		item.DueDate = &v
	}
	return item, nil
}

// nextInvoiceNumber must be called inside the tenant transaction while the
// advisory lock is held.
func (e actionEnv) nextInvoiceNumber(prefix string, year int) string {
	var seq int
	_ = e.Q.QueryRow(e.Ctx, `
		SELECT COALESCE(MAX(NULLIF(regexp_replace(number, '^`+prefix+`-[0-9]{4}-', ''), '')::int), 0) + 1
		FROM invoices
		WHERE tenant_id=$1 AND number LIKE $2`,
		e.Claims.TenantID, fmt.Sprintf("%s-%d-%%", prefix, year)).Scan(&seq)
	if seq < 1 {
		seq = 1
	}
	return fmt.Sprintf("%s-%d-%04d", prefix, year, seq)
}

func decodeOptional(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	err := dec.Decode(v)
	if err == io.EOF {
		return nil
	}
	return err
}

// deDay formats a timestamp as a German calendar date.
func deDay(t time.Time) string { return t.Format("02.01.2006") }

// letterParties loads the tenant letterhead and the addressee of an invoice:
// the payer when there is one, otherwise the client.
func (s *Server) letterParties(r *http.Request, tenantID string, inv Invoice) (pdf.Provider, pdf.Recipient, error) {
	p, err := s.letterhead(r, tenantID)
	if err != nil {
		return p, pdf.Recipient{}, err
	}
	rec := pdf.Recipient{Name: inv.ClientName}
	if inv.PayerID != nil && *inv.PayerID != "" {
		err := s.q(r).QueryRow(r.Context(), `SELECT name, street, zip, city FROM payers WHERE tenant_id=$1 AND id=$2`,
			tenantID, *inv.PayerID).Scan(&rec.Name, &rec.Street, &rec.Zip, &rec.City)
		return p, rec, err
	}
	_ = s.q(r).QueryRow(r.Context(), `SELECT street, zip, city FROM clients WHERE tenant_id=$1 AND id=$2`,
		tenantID, inv.ClientID).Scan(&rec.Street, &rec.Zip, &rec.City)
	return p, rec, nil
}

func (s *Server) letterhead(r *http.Request, tenantID string) (pdf.Provider, error) {
	var p pdf.Provider
	err := s.q(r).QueryRow(r.Context(), `
		SELECT name, street, zip, city, phone, email, tax_id, ik_number,
		       account_holder, iban, bic, bank_name, invoice_footer
		FROM tenants WHERE id=$1`, tenantID).
		Scan(&p.Name, &p.Street, &p.Zip, &p.City, &p.Phone, &p.Email, &p.TaxID, &p.IKNumber,
			&p.AccountHolder, &p.IBAN, &p.BIC, &p.BankName, &p.InvoiceFooter)
	return p, err
}

// insuredPerson identifies the client on an invoice to a payer, which bills
// on the client's behalf; private invoices have none.
func (s *Server) insuredPerson(r *http.Request, tenantID string, inv Invoice) (*pdf.Insured, error) {
	if inv.PayerID == nil || *inv.PayerID == "" {
		return nil, nil
	}
	p, _, err := s.clientInsured(r, tenantID, inv.ClientID)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// clientInsured loads the client as insured person, with the name of the
// payer on file (empty for self-payers).
func (s *Server) clientInsured(r *http.Request, tenantID, clientID string) (pdf.Insured, string, error) {
	var (
		p     pdf.Insured
		born  time.Time
		payer string
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT c.first_name || ' ' || c.last_name, c.birth_date, c.insurance_number, c.care_level, COALESCE(p.name,'')
		FROM clients c LEFT JOIN payers p ON p.id=c.payer_id
		WHERE c.tenant_id=$1 AND c.id=$2`, tenantID, clientID).
		Scan(&p.Name, &born, &p.InsuranceNumber, &p.CareLevel, &payer)
	p.BirthDate = deDay(born)
	return p, payer, err
}

func deDate(s string) string {
	if s == "" {
		return ""
	}
	if t, err := parseDate(s); err == nil {
		return t.Format("02.01.2006")
	}
	return s
}

func centsText(cents int) string {
	return fmt.Sprintf("%d,%02d EUR", cents/100, absInt(cents%100))
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
