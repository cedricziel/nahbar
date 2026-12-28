package api

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// The billing run bills a whole month: a preview of every client with
// billable visits grouped by payer, and a run that generates and issues their
// invoices through generateInvoice and issueInvoice, one savepoint per client.

// maxBillingRunClients bounds one run, which holds its locks until it ends.
const maxBillingRunClients = 500

// privatePayer is the payer key of invoices to the clients themselves, who
// appear as selfPayerName.
const (
	privatePayer  = "private"
	selfPayerName = "Selbstzahler"
)

// Outcomes of a client in a billing run.
const (
	outcomeIssued = "issued"
	outcomeDraft  = "draft"
	outcomeFailed = "failed"
)

// billingMonth is a calendar month as the invoice period of a run.
type billingMonth struct {
	Key        string // YYYY-MM
	Start, End time.Time
}

func parseBillingMonth(s string) (billingMonth, bool) {
	start, err := time.Parse("2006-01", s)
	if err != nil {
		return billingMonth{}, false
	}
	return billingMonth{Key: s, Start: start, End: start.AddDate(0, 1, -1)}, true
}

// request asks for the client's invoice of the month; outages is the private
// invoice of an assignment client's outages.
func (m billingMonth) request(clientID string, outages bool) generateInvoiceRequest {
	return generateInvoiceRequest{ClientID: clientID, PeriodStart: m.Start.Format(dayLayout), PeriodEnd: m.End.Format(dayLayout), OutagesOnly: outages}
}

// Blocker is a reason issuing a client's invoice would be refused today.
type Blocker struct {
	Reason  string `json:"reason"`
	Message string `json:"message"`
}

func blockerOf(refusal *actionError) Blocker {
	return Blocker{Reason: refusal.Reason(), Message: refusal.Error()}
}

type BillingRunClient struct {
	ClientID   string    `json:"clientId"`
	ClientName string    `json:"clientName"`
	VisitCount int       `json:"visitCount"`
	TotalCents int       `json:"totalCents"`
	Blockers   []Blocker `json:"blockers"`
	// Outages marks the private invoice of an assignment client's outages,
	// which is billed next to the invoice to the payer.
	Outages  bool `json:"outages,omitempty"`
	payerKey string
}

type BillingRunGroup struct {
	PayerKey   string             `json:"payerKey"`
	PayerName  string             `json:"payerName"`
	PayerType  string             `json:"payerType"`
	TotalCents int                `json:"totalCents"`
	Clients    []BillingRunClient `json:"clients"`
}

// savepoint runs fn on a savepoint of the request transaction and keeps its
// changes only when fn returns true, so one client never leaves half a change.
func (e actionEnv) savepoint(fn func(sp actionEnv) (keep bool, err error)) error {
	tx, err := e.Q.Begin(e.Ctx)
	if err != nil {
		return err
	}
	sp := e
	sp.Q = tx
	keep, err := fn(sp)
	if err != nil || !keep {
		if rerr := tx.Rollback(context.WithoutCancel(e.Ctx)); err == nil {
			err = rerr
		}
		return err
	}
	return tx.Commit(e.Ctx)
}

// billingCandidate is a client with billable visits in the month.
type billingCandidate struct {
	ID, Name, InsuranceNumber string
	Validity                  [2]*string
	Outages                   bool
}

func (e actionEnv) billingCandidates(m billingMonth) ([]billingCandidate, error) {
	rows, err := e.Q.Query(e.Ctx, `
		SELECT c.id::text, c.first_name || ' ' || c.last_name, c.insurance_number,
		       to_char(c.assignment_valid_from,'YYYY-MM-DD'), to_char(c.assignment_valid_until,'YYYY-MM-DD'),
		       c.billing_mode, `+billableIn("completed")+`, `+billableIn("outage")+`
		FROM clients c
		WHERE c.tenant_id=$1 AND (`+billableIn("completed")+` OR `+billableIn("outage")+`)
		ORDER BY c.last_name, c.first_name, c.id`, e.Claims.TenantID, m.Start, m.End.AddDate(0, 0, 1))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []billingCandidate
	for rows.Next() {
		var (
			c                        billingCandidate
			mode                     string
			hasCompleted, hasOutages bool
		)
		if err := rows.Scan(&c.ID, &c.Name, &c.InsuranceNumber, &c.Validity[0], &c.Validity[1], &mode, &hasCompleted, &hasOutages); err != nil {
			return nil, err
		}
		normal, outages := invoicesOf(mode, hasCompleted, hasOutages)
		if normal {
			out = append(out, c)
		}
		if outages {
			c.Outages = true
			out = append(out, c)
		}
	}
	return out, rows.Err()
}

// billableIn is an EXISTS over the client c's billable visits of kind
// "completed" or "outage" in the month ($2 to $3).
func billableIn(kind string) string {
	cond := billableCompleted
	if kind == "outage" {
		cond = billableOutage
	}
	return `EXISTS (SELECT 1 FROM visits v WHERE v.tenant_id=c.tenant_id AND v.client_id=c.id AND (` + cond + `)
			  AND v.planned_start >= $2 AND v.planned_start < $3)`
}

// invoicesOf says which invoices a client's billable visits need: the one that
// bills the completed visits (and, for a private client, the outages with
// them), and for an assignment client a second one to the client for the
// outages. A client with nothing to bill still gets the first, which refuses.
func invoicesOf(billingMode string, hasCompleted, hasOutages bool) (normal, outages bool) {
	outages = billingMode != "private" && hasOutages
	return billingMode == "private" || hasCompleted || !outages, outages
}

// clientInvoices asks which invoices the client needs for the month.
func (e actionEnv) clientInvoices(clientID string, m billingMonth) (normal, outages bool, err error) {
	var (
		mode                     string
		hasCompleted, hasOutages bool
	)
	err = e.Q.QueryRow(e.Ctx, `
		SELECT c.billing_mode, `+billableIn("completed")+`, `+billableIn("outage")+`
		FROM clients c WHERE c.tenant_id=$1 AND c.id=$4`, e.Claims.TenantID, m.Start, m.End.AddDate(0, 0, 1), clientID).
		Scan(&mode, &hasCompleted, &hasOutages)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, false, nil
	}
	normal, outages = invoicesOf(mode, hasCompleted, hasOutages)
	return normal, outages, err
}

// previewClient plans the client's invoice and lists what issuing it would
// refuse. The budget check needs a draft, so it runs on one that is rolled back.
func (e actionEnv) previewClient(m billingMonth, cand billingCandidate, bankDetails bool) (BillingRunClient, error) {
	out := BillingRunClient{ClientID: cand.ID, ClientName: cand.Name, Blockers: []Blocker{}, Outages: cand.Outages, payerKey: privatePayer}
	plan, refusal := e.planInvoice(m.request(cand.ID, cand.Outages))
	if refusal != nil {
		out.Blockers = append(out.Blockers, blockerOf(refusal))
		return out, nil
	}
	out.VisitCount, out.TotalCents = plan.visitCount(), plan.totalCents()+plan.carryoverCents()
	toPayer := plan.PayerID != nil
	if toPayer {
		out.payerKey = *plan.PayerID
	}
	add := func(refusal *actionError) { out.Blockers = append(out.Blockers, blockerOf(refusal)) }
	unreleased, err := e.monthsNotReleased(cand.ID, []time.Time{time.Date(m.Start.Year(), m.Start.Month(), 1, 0, 0, 0, 0, time.Local)})
	if err != nil {
		return out, err
	}
	if len(unreleased) > 0 {
		add(refuseMonthNotReleased(unreleased))
	}
	if !bankDetails {
		add(refuseMissingBankDetails())
	}
	if toPayer && cand.InsuranceNumber == "" {
		add(refuseMissingInsuranceNumber())
	}
	if n := plan.unsignedCount(); n > 0 {
		add(refuseUnsignedVisits(n))
	}
	if toPayer && !assignmentCovers(cand.Validity, [2]string{m.Start.Format(dayLayout), m.End.Format(dayLayout)}) {
		add(refuseAssignmentNotCovered(cand.Validity))
	}
	if !toPayer {
		return out, nil
	}
	err = e.savepoint(func(sp actionEnv) (bool, error) {
		draft, refusal := sp.generateInvoice(m.request(cand.ID, cand.Outages))
		if refusal != nil {
			add(refusal)
			return false, nil
		}
		covered, billed, err := budgetCoverage(sp.Ctx, sp.Q, sp.Claims.TenantID, cand.ID, draft.ID)
		if billed > covered {
			add(refuseBudgetExceeded(draft.TotalCents, covered))
		}
		return false, err
	})
	return out, err
}

func (s *Server) billingRunPreview(w http.ResponseWriter, r *http.Request) {
	m, ok := parseBillingMonth(r.URL.Query().Get("month"))
	if !ok {
		fail(w, http.StatusBadRequest, "month must be YYYY-MM")
		return
	}
	e := s.env(r)
	candidates, err := e.billingCandidates(m)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load billable clients")
		return
	}
	provider, err := e.letterhead()
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load provider")
		return
	}
	payers, err := e.payers()
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load payers")
		return
	}
	bankDetails := hasBankDetails(provider.AccountHolder, provider.IBAN)
	byKey := map[string]*BillingRunGroup{}
	for _, cand := range candidates {
		client, err := e.previewClient(m, cand, bankDetails)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check billing")
			return
		}
		g := byKey[client.payerKey]
		if g == nil {
			p, ok := payers[client.payerKey]
			if !ok {
				p = payerInfo{Name: selfPayerName, Type: "self_payer"}
			}
			g = &BillingRunGroup{PayerKey: client.payerKey, PayerName: p.Name, PayerType: p.Type, Clients: []BillingRunClient{}}
			byKey[client.payerKey] = g
		}
		g.Clients = append(g.Clients, client)
		g.TotalCents += client.TotalCents
	}
	// Payers by name, the self-payers last.
	groups := make([]*BillingRunGroup, 0, len(byKey))
	for key, g := range byKey {
		if key != privatePayer {
			groups = append(groups, g)
		}
	}
	slices.SortFunc(groups, func(a, b *BillingRunGroup) int {
		return strings.Compare(strings.ToLower(a.PayerName), strings.ToLower(b.PayerName))
	})
	if g, ok := byKey[privatePayer]; ok {
		groups = append(groups, g)
	}
	_, proofs, err := e.signedProofs(localDay(m.Start))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load service proofs")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"month": m.Key, "groups": groups, "proofs": proofs})
}

type payerInfo struct{ Name, Type string }

func (e actionEnv) payers() (map[string]payerInfo, error) {
	rows, err := e.Q.Query(e.Ctx, `SELECT id::text, name, type FROM payers WHERE tenant_id=$1`, e.Claims.TenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]payerInfo{}
	for rows.Next() {
		var id string
		var p payerInfo
		if err := rows.Scan(&id, &p.Name, &p.Type); err != nil {
			return nil, err
		}
		out[id] = p
	}
	return out, rows.Err()
}

type billingRunRequest struct {
	Month     string   `json:"month"`
	ClientIDs []string `json:"clientIds"`
}

// BillingRunResult is what the run did for one client: issued the invoice,
// left it a draft, or created nothing.
type BillingRunResult struct {
	ClientID   string `json:"clientId"`
	ClientName string `json:"clientName"`
	Outages    bool   `json:"outages,omitempty"`
	Outcome    string `json:"outcome"`
	InvoiceID  string `json:"invoiceId,omitempty"`
	Number     string `json:"number,omitempty"`
	TotalCents int    `json:"totalCents"`
	Reason     string `json:"reason,omitempty"`
	Message    string `json:"message,omitempty"`
}

// billClient generates the client's invoice for the month and issues it if
// that needs no confirmation. A refused issue leaves the draft.
func (e actionEnv) billClient(m billingMonth, res BillingRunResult) (BillingRunResult, error) {
	var draft Invoice
	err := e.savepoint(func(sp actionEnv) (bool, error) {
		var refusal *actionError
		if draft, refusal = sp.generateInvoice(m.request(res.ClientID, res.Outages)); refusal != nil {
			res.Outcome, res.Reason, res.Message = outcomeFailed, refusal.Reason(), refusal.Error()
			return false, nil
		}
		return true, nil
	})
	if err != nil || res.Outcome == outcomeFailed {
		return res, err
	}
	res.Outcome, res.InvoiceID, res.TotalCents = outcomeDraft, draft.ID, draft.TotalCents
	err = e.savepoint(func(sp actionEnv) (bool, error) {
		issued, refusal := sp.issueInvoice(draft.ID, issueInvoiceRequest{})
		if refusal != nil {
			res.Reason, res.Message = refusal.Reason(), refusal.Error()
			return false, nil
		}
		res.Outcome, res.Number = outcomeIssued, issued.Number
		return true, nil
	})
	return res, err
}

// runBilling bills the selected clients. It answers 200 whatever the
// clients' outcomes, so the invoices that succeeded are committed.
func (s *Server) runBilling(w http.ResponseWriter, r *http.Request) {
	e := s.env(r)
	if !can(e.Claims, "rechnungen.erstellen") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	var req billingRunRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	m, ok := parseBillingMonth(req.Month)
	if !ok {
		fail(w, http.StatusBadRequest, "month must be YYYY-MM")
		return
	}
	ids := slices.Compact(slices.Sorted(slices.Values(req.ClientIDs)))
	if len(ids) == 0 || len(ids) > maxBillingRunClients || slices.ContainsFunc(ids, func(id string) bool { return !mustUUID(id) }) {
		fail(w, http.StatusBadRequest, "clientIds must list up to 500 clients")
		return
	}
	names, err := e.clientNames(ids)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load clients")
		return
	}
	items := make([]BillingRunResult, 0, len(ids))
	counts := map[string]int{}
	for _, id := range ids {
		normal, outages, err := e.clientInvoices(id, m)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not run billing")
			return
		}
		for _, asOutages := range []bool{false, true} {
			if asOutages && !outages || !asOutages && !normal {
				continue
			}
			res, err := e.billClient(m, BillingRunResult{ClientID: id, ClientName: names[id], Outages: asOutages})
			if err != nil {
				fail(w, http.StatusInternalServerError, "could not run billing")
				return
			}
			counts[res.Outcome]++
			items = append(items, res)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"month": m.Key, "items": items,
		"issued": counts[outcomeIssued], "drafts": counts[outcomeDraft], "failed": counts[outcomeFailed]})
}

func (e actionEnv) clientNames(ids []string) (map[string]string, error) {
	rows, err := e.Q.Query(e.Ctx, `SELECT id::text, first_name || ' ' || last_name FROM clients
		WHERE tenant_id=$1 AND id::text = ANY($2)`, e.Claims.TenantID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}
