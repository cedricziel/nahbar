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

	"matthias/api/internal/zone"
)

const invoiceSelect = `
	SELECT i.id::text, COALESCE(i.number,''), i.client_id::text, c.first_name || ' ' || c.last_name,
	       COALESCE(i.payer_id::text,''), COALESCE(p.name,''),
	       to_char(i.period_start,'YYYY-MM-DD'), to_char(i.period_end,'YYYY-MM-DD'),
	       i.status, i.subtotal_cents, i.total_cents, i.issued_at, i.due_date, i.paid_at, i.notes, pay.paid, pay.cut, pay.carried,
	       i.split_from_invoice_id::text, sp.id, sp.number, i.original_due_date,
	       i.dunning_block_reason, i.dunning_block_until, ` + activeDunningBlock + `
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
	// OutagesOnly bills the client's outages and nothing else, to the client
	// and never to a payer: the way an assignment client pays for them.
	OutagesOnly bool `json:"outagesOnly"`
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
	filters := newListFilters(r)
	status := filters.oneOf("status", "all", "draft", "issued", "paid", "cancelled")
	start, hasMonth := filters.month("month")
	clientID := filters.uuid("clientId")
	if filters.refused(w) {
		return
	}
	if status != "" && status != "all" {
		args = append(args, status)
		where = append(where, "i.status=$"+itoa(len(args)))
	}
	if hasMonth {
		args = append(args, start, start.AddDate(0, 1, 0))
		where = append(where, fmt.Sprintf("i.period_start < $%d AND i.period_end >= $%d", len(args), len(args)-1))
	}
	if clientID != "" {
		args = append(args, clientID)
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
		if ownOnly(c, "rechnungen.lesen") {
			item.DunningBlock = nil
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
	if ownOnly(c, "rechnungen.lesen") {
		item.DunningBlock = nil
	}
	item.Lines, _ = s.env(r).invoiceLines(id)
	item.Payments, _ = s.env(r).invoicePayments(id)
	item.Documents, _ = s.env(r).invoiceDocuments(id)
	item.ContractBasis, _ = s.env(r).invoiceContractBasis(item)
	_ = s.q(r).QueryRow(r.Context(), `SELECT count(*) FROM visits WHERE tenant_id=$1 AND invoice_id=$2 AND status='completed' AND signature_data=''`,
		c.TenantID, id).Scan(&item.UnsignedVisitCount)
	writeJSON(w, http.StatusOK, item)
}

// visitSeconds is the actual duration of visit v.
const visitSeconds = `EXTRACT(EPOCH FROM (v.actual_end - v.actual_start))`

// outageVisit is the condition on visits v that the client cancelled on the
// day of the visit (openspec change "einsatzkorrekturen"). It requires the
// caller, which cancellations from before it was stored lack.
const outageVisit = `v.status='cancelled' AND v.short_notice AND v.cancelled_by='client'`

// plannedSeconds is the planned duration of visit v.
const plannedSeconds = `EXTRACT(EPOCH FROM (v.planned_end - v.planned_start))`

// startedQuarterHours is a duration in seconds as whole minutes rounded up to
// started quarter hours. Any positive duration bills at least one quarter hour.
func startedQuarterHours(seconds string) string {
	return `(CASE WHEN ` + seconds + ` > 0 THEN CEIL(GREATEST(1, FLOOR(` + seconds + ` / 60)) / 15.0) * 15 ELSE 0 END)`
}

// billedMinutes is the duration of visit v in whole minutes, rounded up to
// started quarter hours, per visit rather than per invoice line. Actual times
// stay untouched. An outage bills the duration it was planned for, as if the
// visit had taken place.
var billedMinutes = `(CASE WHEN ` + outageVisit + ` THEN ` + startedQuarterHours(plannedSeconds) +
	` ELSE ` + startedQuarterHours(visitSeconds) + ` END)`

// doubleStaffedSuffix names the invoice line of visits two carers served
// together. It names nobody; the minutes are the sum of both carers' times.
const doubleStaffedSuffix = ", 2 Kräfte"

// billableGroup is the billable time of one service type at one price, or one
// outage with its own line. Double-staffed visits form their own groups.
type billableGroup struct {
	ServiceID string
	Name      string
	Price     int
	Minutes   int
	Count     int
	Unsigned  int
	// Flat marks a group billed per visit: Quantity visits at Price, whatever
	// their duration. An add-on group counts no visits of its own (Count 0).
	Flat     bool
	Quantity int
}

func (g billableGroup) amountCents() int {
	if g.Flat {
		return g.Quantity * g.Price
	}
	return int(math.Round(float64(g.Minutes) * float64(g.Price) / 60.0))
}

// firstOfPair is the condition on visits v that makes a visit count once: it
// is no part of a double staffing, or the first of the completed visits of
// its pair. A flat service is due once per visit, not per carer; its add-on
// is due per carer, because both carers travel to the client.
const firstOfPair = `(v.staffing_pair_key IS NULL OR NOT EXISTS (
	SELECT 1 FROM visits p WHERE p.tenant_id=v.tenant_id AND p.staffing_pair_key=v.staffing_pair_key
	  AND p.status=v.status AND p.id < v.id))`

// addonVisit is the condition on visits v that trigger the add-on of their
// service: each completed visit and each outage, per carer.
const addonVisit = `(v.status='completed' OR (` + outageVisit + `))`

// visitDay is the day of visit v in the tenant's time zone.
func visitDay() string {
	return `(v.planned_start AT TIME ZONE '` + zone.Name() + `')::date`
}

// agreedAddonPrice is the amount the client of visit v agreed on for the add-on
// service s names on the day of the visit, or NULL without an agreement.
func agreedAddonPrice() string {
	return agreedAddonPriceOn(`v.client_id`, visitDay())
}

// agreedAddonPriceOn is the amount the client agreed on for the add-on service
// s names on a day, or NULL without an agreement. Both arguments are SQL.
func agreedAddonPriceOn(client, day string) string {
	return `client_addon_price_at(` + client + `, s.addon_service_type_id, ` + day + `)`
}

// addonPrice is the price of the add-on service s names for visit v: the
// client's agreement on the day of the visit, else the catalogue price.
func addonPrice() string {
	return addonPriceOn(`v.client_id`, visitDay())
}

// addonPriceOn is the price of the add-on service s names for a client on a
// day: the client's agreement, else the catalogue price. Both arguments are SQL.
func addonPriceOn(client, day string) string {
	return `COALESCE(` + agreedAddonPriceOn(client, day) + `, service_price_at(s.addon_service_type_id, ` + day + `))`
}

// agreedAddonSuffix is added to the name of an add-on line billed at an agreement.
const agreedAddonSuffix = " (abweichende Vereinbarung)"

// billingPlan is what an invoice for a client and period would contain.
type billingPlan struct {
	ClientID   string
	PayerID    *string
	Start, End time.Time
	Groups     []billableGroup
	// Carryovers are the rests of earlier invoices this one takes over.
	Carryovers []OpenCarryover
	// visits is the condition on visits v that the plan bills.
	visits string
}

func (p billingPlan) totalCents() int {
	total := 0
	for _, g := range p.Groups {
		total += g.amountCents()
	}
	return total
}

func (p billingPlan) carryoverCents() int {
	total := 0
	for _, c := range p.Carryovers {
		total += c.AmountCents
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

// Conditions on visits v that an invoice may bill: the completed ones and the
// outages. An outage is billed to the client, never to a payer, so a payer
// invoice takes the completed visits alone.
const (
	billableCompleted = `v.invoice_id IS NULL AND v.status='completed'
	AND v.actual_end IS NOT NULL AND v.actual_start IS NOT NULL AND v.actual_end > v.actual_start`
	billableOutage = `v.invoice_id IS NULL AND (` + outageVisit + `)`
	billableVisit  = `((` + billableCompleted + `) OR (` + billableOutage + `))`
)

// outageLine is the invoice line of one outage with the minutes it bills.
func outageLine(day time.Time, minutes int) string {
	return fmt.Sprintf("Ausfall am %s (%d Minuten)", deDay(day), minutes)
}

// planInvoice validates the request and collects the billable visits.
func (e actionEnv) planInvoice(req generateInvoiceRequest) (billingPlan, *actionError) {
	c := e.Claims
	if !mustUUID(req.ClientID) {
		return billingPlan{}, refuse(http.StatusBadRequest, "clientId is required")
	}
	start, err1 := parseDate(req.PeriodStart)
	end, err2 := parseDate(req.PeriodEnd)
	if err1 != nil || err2 != nil || end.Before(start) {
		return billingPlan{}, refuse(http.StatusBadRequest, "periodStart and periodEnd must be a valid date range")
	}
	if end.Sub(start) > 366*24*time.Hour {
		return billingPlan{}, refuse(http.StatusBadRequest, "period is too long")
	}

	var (
		payerID *string
		billing string
	)
	err := e.Q.QueryRow(e.Ctx, `
		SELECT payer_id, billing_mode
		FROM clients WHERE tenant_id=$1 AND id=$2 AND archived_at IS NULL`, c.TenantID, req.ClientID).
		Scan(&payerID, &billing)
	if err != nil {
		return billingPlan{}, refuse(http.StatusNotFound, "client not found")
	}
	if req.PayerID != nil && *req.PayerID != "" {
		// The foreign key alone would accept another tenant's payer.
		var found bool
		if mustUUID(*req.PayerID) {
			err = e.Q.QueryRow(e.Ctx, `SELECT EXISTS(SELECT 1 FROM payers WHERE tenant_id=$1 AND id=$2)`,
				c.TenantID, *req.PayerID).Scan(&found)
		}
		if err != nil {
			return billingPlan{}, refuse(http.StatusInternalServerError, "could not check payer")
		}
		if !found {
			return billingPlan{}, refuse(http.StatusNotFound, "payer not found")
		}
		payerID = req.PayerID
	}
	visits := billableVisit
	switch {
	case req.OutagesOnly:
		payerID, visits = nil, billableOutage
	case billing == "private":
		payerID = nil
	case payerID == nil || *payerID == "":
		return billingPlan{}, refuse(http.StatusBadRequest, "client has assignment billing but no payer")
	default:
		visits = billableCompleted
	}

	rows, err := e.Q.Query(e.Ctx, `
		SELECT v.service_type_id::text, s.name || CASE WHEN v.staffing_pair_key IS NULL THEN '' ELSE '`+doubleStaffedSuffix+`' END,
		       v.price_cents, SUM(`+billedMinutes+`)::int AS minutes,
		       COUNT(*)::int, COUNT(*) FILTER (WHERE v.signature_data='')::int
		FROM visits v JOIN service_types s ON s.id=v.service_type_id
		WHERE v.tenant_id=$1 AND v.client_id=$2 AND v.status='completed' AND (`+visits+`)
		  AND s.billing_unit='minutes'
		  AND v.planned_start >= $3 AND v.planned_start < $4
		GROUP BY v.service_type_id, s.name, v.staffing_pair_key IS NULL, v.price_cents
		ORDER BY s.name, v.staffing_pair_key IS NULL DESC, v.price_cents`, c.TenantID, req.ClientID, start, end.AddDate(0, 0, 1))
	if err != nil {
		return billingPlan{}, refuse(http.StatusInternalServerError, "could not load billable visits")
	}
	defer rows.Close()
	plan := billingPlan{ClientID: req.ClientID, PayerID: payerID, Start: start, End: end, Groups: make([]billableGroup, 0, 8), visits: visits}
	for rows.Next() {
		var g billableGroup
		if err := rows.Scan(&g.ServiceID, &g.Name, &g.Price, &g.Minutes, &g.Count, &g.Unsigned); err != nil {
			return billingPlan{}, refuse(http.StatusInternalServerError, "could not read billable visits")
		}
		plan.Groups = append(plan.Groups, g)
	}
	rows.Close()
	flat, err := e.flatLines(plan)
	if err != nil {
		return billingPlan{}, refuse(http.StatusInternalServerError, "could not load flat services")
	}
	plan.Groups = append(plan.Groups, flat...)
	outages, err := e.outageLines(plan)
	if err != nil {
		return billingPlan{}, refuse(http.StatusInternalServerError, "could not load outages")
	}
	plan.Groups = append(plan.Groups, outages...)
	if plan.Carryovers, err = e.carryoversFor(req.ClientID, true, plan.PayerID); err != nil {
		return billingPlan{}, refuse(http.StatusInternalServerError, "could not load carry-overs")
	}
	return plan, nil
}

// flatLines gives the visits the plan bills their flat lines: first the
// visits of a service billed per visit, then the add-on services of the
// services by time, each one line per service and price. A flat service of a
// double staffing counts once, its add-on once per carer. An outage triggers
// the add-on like a completed visit. An add-on billed at the client's agreement
// is a line of its own, and one at 0,00 € is no line.
func (e actionEnv) flatLines(plan billingPlan) ([]billableGroup, error) {
	rows, err := e.Q.Query(e.Ctx, `
		SELECT g.service_id, g.name, g.price, g.quantity, g.visits, g.unsigned FROM (
			SELECT 1 AS part, v.service_type_id::text AS service_id, s.name AS name, v.price_cents AS price,
			       COUNT(*) FILTER (WHERE `+firstOfPair+`)::int AS quantity, COUNT(*)::int AS visits,
			       COUNT(*) FILTER (WHERE v.signature_data='')::int AS unsigned
			FROM visits v JOIN service_types s ON s.id=v.service_type_id
			WHERE v.tenant_id=$1 AND v.client_id=$2 AND v.status='completed' AND (`+plan.visits+`)
			  AND s.billing_unit='per_visit' AND v.planned_start >= $3 AND v.planned_start < $4
			GROUP BY v.service_type_id, s.name, v.price_cents
			UNION ALL
			SELECT 2, s.addon_service_type_id::text,
			       a.name || CASE WHEN `+agreedAddonPrice()+` IS NULL THEN '' ELSE '`+agreedAddonSuffix+`' END,
			       `+addonPrice()+`, COUNT(*)::int, 0, 0
			FROM visits v JOIN service_types s ON s.id=v.service_type_id
			JOIN service_types a ON a.id=s.addon_service_type_id
			WHERE v.tenant_id=$1 AND v.client_id=$2 AND (`+plan.visits+`)
			  AND s.billing_unit='minutes' AND v.planned_start >= $3 AND v.planned_start < $4
			GROUP BY s.addon_service_type_id, a.name, `+agreedAddonPrice()+` IS NULL, `+addonPrice()+`) g
		WHERE g.quantity > 0 AND (g.part = 1 OR g.price > 0)
		ORDER BY g.part, g.name, g.price`, e.Claims.TenantID, plan.ClientID, plan.Start, plan.End.AddDate(0, 0, 1))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []billableGroup
	for rows.Next() {
		g := billableGroup{Flat: true}
		if err := rows.Scan(&g.ServiceID, &g.Name, &g.Price, &g.Quantity, &g.Count, &g.Unsigned); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// outageLines gives each outage the plan bills its own line, at the price of
// its day.
func (e actionEnv) outageLines(plan billingPlan) ([]billableGroup, error) {
	if plan.visits == billableCompleted {
		return nil, nil
	}
	rows, err := e.Q.Query(e.Ctx, `
		SELECT v.service_type_id::text, v.price_cents, (v.planned_start AT TIME ZONE $5)::date, `+billedMinutes+`::int
		FROM visits v
		WHERE v.tenant_id=$1 AND v.client_id=$2 AND `+billableOutage+`
		  AND v.planned_start >= $3 AND v.planned_start < $4
		ORDER BY v.planned_start, v.id`, e.Claims.TenantID, plan.ClientID, plan.Start, plan.End.AddDate(0, 0, 1), zone.Name())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []billableGroup
	for rows.Next() {
		g := billableGroup{Count: 1}
		var day time.Time
		if err := rows.Scan(&g.ServiceID, &g.Price, &day, &g.Minutes); err != nil {
			return nil, err
		}
		g.Name = outageLine(day, g.Minutes)
		out = append(out, g)
	}
	return out, rows.Err()
}

// billablePreview shows what generateInvoice would bill, without creating
// anything. An empty period is a valid answer, not an error.
func (s *Server) billablePreview(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	req := generateInvoiceRequest{ClientID: q.Get("clientId"), PeriodStart: q.Get("periodStart"), PeriodEnd: q.Get("periodEnd")}
	if v := q.Get("payerId"); v != "" {
		req.PayerID = &v
	}
	req.OutagesOnly = q.Get("outagesOnly") == "true"
	plan, refusal := s.env(r).planInvoice(req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	lines := make([]map[string]any, 0, len(plan.Groups))
	for _, g := range plan.Groups {
		line := map[string]any{
			"description": g.Name, "quantityMinutes": g.Minutes, "unitPriceCents": g.Price,
			"amountCents": g.amountCents(), "visitCount": g.Count,
		}
		if g.Flat {
			line["quantity"] = g.Quantity
		}
		lines = append(lines, line)
	}
	for _, c := range plan.Carryovers {
		lines = append(lines, map[string]any{
			"description": "Übertrag aus Rechnung " + c.InvoiceNumber, "quantityMinutes": 0, "unitPriceCents": 0,
			"amountCents": c.AmountCents, "visitCount": 0,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"clientId": plan.ClientID, "payerId": plan.PayerID,
		"periodStart": req.PeriodStart, "periodEnd": req.PeriodEnd,
		"visitCount": plan.visitCount(), "unsignedVisitCount": plan.unsignedCount(),
		"totalCents": plan.totalCents() + plan.carryoverCents(), "lines": lines,
	})
}

func (s *Server) generateInvoice(w http.ResponseWriter, r *http.Request) {
	var req generateInvoiceRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, refusal := s.env(r).generateInvoice(req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

// generateInvoice creates a draft invoice of the client's billable visits in
// the period and binds the visits to it.
func (e actionEnv) generateInvoice(req generateInvoiceRequest) (Invoice, *actionError) {
	c := e.Claims
	plan, refusal := e.planInvoice(req)
	if refusal != nil {
		return Invoice{}, refusal
	}
	if len(plan.Groups) == 0 {
		return Invoice{}, refuse(http.StatusBadRequest, "no billable visits in this period")
	}

	total := plan.totalCents() + plan.carryoverCents()
	var invoiceID string
	err := e.Q.QueryRow(e.Ctx, `
		INSERT INTO invoices (tenant_id, client_id, payer_id, period_start, period_end, status, subtotal_cents, total_cents)
		VALUES ($1,$2,$3,$4,$5,'draft',$6,$7) RETURNING id::text`,
		c.TenantID, req.ClientID, plan.PayerID, plan.Start, plan.End, total, total).Scan(&invoiceID)
	if err != nil {
		return Invoice{}, refuse(http.StatusInternalServerError, "could not create invoice")
	}
	for i, g := range plan.Groups {
		var quantity *int
		if g.Flat {
			quantity = &g.Quantity
		}
		_, err = e.Q.Exec(e.Ctx, `
			INSERT INTO invoice_lines (tenant_id, invoice_id, service_type_id, description, quantity_minutes,
				unit_price_cents, amount_cents, line_no, quantity)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
			c.TenantID, invoiceID, g.ServiceID, g.Name, g.Minutes, g.Price, g.amountCents(), i+1, quantity)
		if err != nil {
			return Invoice{}, refuse(http.StatusInternalServerError, "could not create invoice line")
		}
	}
	for i, c := range plan.Carryovers {
		_, err = e.Q.Exec(e.Ctx, `
			INSERT INTO invoice_lines (tenant_id, invoice_id, description, quantity_minutes, unit_price_cents, amount_cents,
				line_no, carryover, carryover_payment_id)
			VALUES ($1,$2,$3,0,0,$4,$5,true,$6)`,
			e.Claims.TenantID, invoiceID, "Übertrag aus Rechnung "+c.InvoiceNumber, c.AmountCents, len(plan.Groups)+i+1, c.PaymentID)
		if err != nil {
			return Invoice{}, refuse(http.StatusInternalServerError, "could not create carry-over line")
		}
	}
	_, err = e.Q.Exec(e.Ctx, `
		UPDATE visits v SET invoice_id=$1, billed_minutes=`+billedMinutes+`,
			addon_cents=CASE WHEN s.addon_service_type_id IS NULL THEN NULL
			                 WHEN `+addonVisit+` THEN `+addonPrice()+` ELSE 0 END
		FROM service_types s
		WHERE s.id=v.service_type_id AND v.tenant_id=$2 AND v.client_id=$3 AND (`+plan.visits+`)
		  AND v.planned_start >= $4 AND v.planned_start < $5`,
		invoiceID, c.TenantID, req.ClientID, plan.Start, plan.End.AddDate(0, 0, 1))
	if err != nil {
		return Invoice{}, refuse(http.StatusInternalServerError, "could not link visits to invoice")
	}
	e.audit("generate", "invoice", invoiceID, nil, map[string]any{
		"clientId": req.ClientID, "periodStart": req.PeriodStart, "periodEnd": req.PeriodEnd, "totalCents": total,
	})
	item := e.invoiceWithLines(invoiceID)
	item.UnsignedVisitCount = plan.unsignedCount()
	return item, nil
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
		assigned         bool
	)
	err := e.Q.QueryRow(e.Ctx, `
		SELECT i.status, i.client_id::text, i.total_cents,
		       (SELECT count(*) FROM invoice_lines l WHERE l.invoice_id=i.id),
		       t.account_holder, t.iban, i.payer_id IS NOT NULL, cl.insurance_number,
		       (SELECT count(*) FROM visits v WHERE v.invoice_id=i.id AND v.status='completed' AND v.signature_data=''),
		       to_char(i.period_start,'YYYY-MM-DD'), to_char(i.period_end,'YYYY-MM-DD'),
		       to_char(ad.valid_from,'YYYY-MM-DD'), to_char(ad.valid_until,'YYYY-MM-DD'),
		       assignment_covers(cl.id, 'entlastung', i.period_start, i.period_end)
		FROM invoices i JOIN clients cl ON cl.id=i.client_id JOIN tenants t ON t.id=i.tenant_id`+latestReliefDeclaration("cl")+`
		WHERE i.tenant_id=$1 AND i.id=$2`, c.TenantID, id).
		Scan(&status, &clientID, &total, &lineCount, &holder, &iban, &toPayer, &insuranceNumber, &unsigned,
			&period[0], &period[1], &validity[0], &validity[1], &assigned)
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
	unreleased, err := e.invoiceMonthsNotReleased(id, clientID)
	if err != nil {
		return Invoice{}, refuse(http.StatusInternalServerError, "could not check the month release")
	}
	if len(unreleased) > 0 {
		return Invoice{}, refuseMonthNotReleased(unreleased)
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
	if toPayer && !assigned {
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
			return Invoice{}, refuseBudgetExceeded(billed, covered)
		default:
			reason := strings.TrimSpace(req.OverrideReason)
			if reason == "" {
				return Invoice{}, refuse(http.StatusBadRequest, "a reason is required to exceed the budget")
			}
			override = map[string]any{"reason": reason, "totalCents": billed, "budgetCents": covered, "shortfallCents": shortfall}
		}
	}

	year := time.Now().Year()
	if _, err := e.Q.Exec(e.Ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`,
		fmt.Sprintf("%s:invoice:%d", c.TenantID, year)); err != nil {
		return Invoice{}, refuse(http.StatusInternalServerError, "could not lock invoice numbering")
	}
	number := e.nextInvoiceNumber("RE", year)
	_, err = e.Q.Exec(e.Ctx, `
		UPDATE invoices SET status='issued', number=$1, issued_at=now(),
		       due_date=CURRENT_DATE + (SELECT payment_term_days FROM tenants WHERE id=$2)::int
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
		privateSums, err := e.freezeDocuments(splitAudit["privateInvoiceId"].(string), false, docInvoice)
		if err != nil {
			return Invoice{}, refuse(http.StatusInternalServerError, "could not store invoice documents")
		}
		splitAudit["privateInvoiceSha256"] = privateSums[docInvoice]
		after["budgetSplit"] = splitAudit
	}
	sums, err := e.freezeDocuments(id, false, docInvoice, docProof)
	if err != nil {
		return Invoice{}, refuse(http.StatusInternalServerError, "could not store invoice documents")
	}
	after["invoiceSha256"], after["proofSha256"] = sums[docInvoice], sums[docProof]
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
	local := paidAt.In(time.Local)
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
	if booked, err := s.env(r).hasCarryover(id); err != nil || booked {
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check the carry-over")
			return
		}
		fail(w, http.StatusConflict, "take the carry-over back first")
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
				amount_cents, line_no, quantity, carryover)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
			c.TenantID, stornoID, "Storno: "+l.Description, -l.QuantityMinutes, l.UnitPriceCents, -l.AmountCents, i+1, negated(l.Quantity), l.Carryover)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not create credit note line")
			return
		}
	}
	sums, err := s.env(r).freezeDocuments(stornoID, false, docInvoice)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not store credit note document")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `UPDATE invoices SET status='cancelled' WHERE tenant_id=$1 AND id=$2`, c.TenantID, id); err != nil {
		fail(w, http.StatusInternalServerError, "could not cancel invoice")
		return
	}
	// Release the visits so a corrected invoice can be generated.
	if _, err := s.q(r).Exec(r.Context(), `UPDATE visits SET invoice_id=NULL, billed_minutes=NULL, addon_cents=NULL WHERE tenant_id=$1 AND invoice_id=$2`, c.TenantID, id); err != nil {
		fail(w, http.StatusInternalServerError, "could not release visits")
		return
	}
	s.audit(r, "cancel", "invoice", id, map[string]any{"status": status},
		map[string]any{"status": "cancelled", "reason": reason, "creditNoteId": stornoID, "creditNoteNumber": stornoNumber,
			"creditNoteSha256": sums[docInvoice]})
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
	body, err := s.env(r).invoiceDocument(inv, docInvoice)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not render pdf")
		return
	}
	writePDF(w, documentName(inv, docInvoice), body)
}

func writePDF(w http.ResponseWriter, filename string, body []byte) {
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`.pdf"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (e actionEnv) invoiceLines(invoiceID string) ([]InvoiceLine, error) {
	rows, err := e.Q.Query(e.Ctx, `
		SELECT id::text, description, quantity_minutes, quantity, unit_price_cents, amount_cents, line_no, carryover
		FROM invoice_lines WHERE tenant_id=$1 AND invoice_id=$2 ORDER BY line_no`, e.Claims.TenantID, invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lines := make([]InvoiceLine, 0, 8)
	for rows.Next() {
		var l InvoiceLine
		if err := rows.Scan(&l.ID, &l.Description, &l.QuantityMinutes, &l.Quantity, &l.UnitPriceCents, &l.AmountCents, &l.LineNo, &l.Carryover); err != nil {
			return nil, err
		}
		lines = append(lines, l)
	}
	return lines, nil
}

func scanInvoice(row interface{ Scan(...any) error }) (Invoice, error) {
	var item Invoice
	var dueDate, originalDueDate, blockUntil *time.Time
	var blockReason string
	var blockActive bool
	err := row.Scan(&item.ID, &item.Number, &item.ClientID, &item.ClientName, &item.PayerID, &item.PayerName,
		&item.PeriodStart, &item.PeriodEnd, &item.Status, &item.SubtotalCents, &item.TotalCents,
		&item.IssuedAt, &dueDate, &item.PaidAt, &item.Notes, &item.PaidCents, &item.CutCents, &item.CarriedCents,
		&item.SplitFromInvoiceID, &item.SplitInvoiceID, &item.SplitInvoiceNumber, &originalDueDate, &blockReason, &blockUntil, &blockActive)
	if err != nil {
		return item, err
	}
	item.settle()
	if blockReason != "" {
		item.DunningBlock = &DunningBlock{Reason: blockReason, Active: blockActive}
		if blockUntil != nil {
			v := blockUntil.Format("2006-01-02")
			item.DunningBlock.Until = &v
		}
	}
	if originalDueDate != nil {
		v := originalDueDate.Format("2006-01-02")
		item.OriginalDueDate = &v
	}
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

// negated is the count of a credit note line: the invoice's count reversed, or
// none for a line by time.
func negated(quantity *int) *int {
	if quantity == nil {
		return nil
	}
	n := -*quantity
	return &n
}

// deDay formats a timestamp as a German calendar date.
func deDay(t time.Time) string { return t.Format("02.01.2006") }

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
