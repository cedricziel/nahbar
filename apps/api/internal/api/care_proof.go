package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/pdf"
)

// The service proof (Leistungsnachweis) of a client for one month, openspec
// change "leistungsfreigabe". Its status is derived from what people did:
//
//	offen        neither signed nor noted on paper, and not every completed visit signed, or an outage in the month
//	freigegeben  the client signed the month, every completed visit is signed, or the paper note is set
//	gesperrt     the month was released for billing
const (
	proofOpen   = "offen"
	proofSigned = "freigegeben"
	proofLocked = "gesperrt"
)

// UnsignedVisit is a completed visit without the client's signature.
type UnsignedVisit struct {
	ID           string    `json:"id"`
	PlannedStart time.Time `json:"plannedStart"`
}

// CareProof is the service proof of one client and month. The signature image
// stays in the database; the proof only says when it was given.
type CareProof struct {
	ClientID       string          `json:"clientId"`
	ClientName     string          `json:"clientName"`
	Month          string          `json:"month"`
	Status         string          `json:"status"`
	VisitCount     int             `json:"visitCount"`
	UnsignedVisits []UnsignedVisit `json:"unsignedVisits"`
	SignedAt       *time.Time      `json:"signedAt,omitempty"`
	PaperAt        *time.Time      `json:"paperAt,omitempty"`
	LockedAt       *time.Time      `json:"lockedAt,omitempty"`
	// Assignments is what the client chose with the month's signature, absent
	// when she was not asked; AssignmentDefaults preselects the next choice.
	Assignments        *Assignments `json:"assignments,omitempty"`
	AssignmentDefaults Assignments  `json:"assignmentDefaults"`
	// billedToPayer says that the client's invoices go to her Kostenträger.
	billedToPayer bool
	// outages of the visit count: an outage has no visit to sign, so only the
	// month's signature or the paper note covers it.
	outages int
}

func (p CareProof) derivedStatus() string {
	switch {
	case p.LockedAt != nil:
		return proofLocked
	case p.SignedAt != nil || p.PaperAt != nil:
		return proofSigned
	case p.VisitCount > 0 && p.outages == 0 && len(p.UnsignedVisits) == 0:
		return proofSigned
	}
	return proofOpen
}

// assignmentWithdrawn says that the client took the § 45b assignment out while
// her invoices still go to the Kostenträger.
func (p CareProof) assignmentWithdrawn() bool {
	return p.billedToPayer && p.Assignments != nil && !p.Assignments.Entlastung
}

// parseProofMonth reads YYYY-MM as the first day of that month in local time,
// the time zone the visits' days are counted in.
func parseProofMonth(s string) (time.Time, bool) {
	month, err := time.ParseInLocation("2006-01", s, time.Local)
	return month, err == nil
}

func monthStart(t time.Time) time.Time {
	t = t.In(time.Local)
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local)
}

func germanMonth(month time.Time) string {
	return fmt.Sprintf("%s %d", germanMonths[month.Month()-1], month.Year())
}

// careProofs builds the proofs of month for the clients with visits in it, or,
// with a clientID, the proof of that client even without visits. A permission
// narrows the clients to those with a visit of an employee its scope reaches.
func (e actionEnv) careProofs(month time.Time, clientID, scopePermission string) ([]CareProof, error) {
	join, where := "JOIN", "TRUE"
	args := []any{e.Claims.TenantID, month, month.AddDate(0, 1, 0), month.Format(dayLayout)}
	if clientID != "" {
		args = append(args, clientID)
		join, where = "LEFT JOIN", "c.id::text=$5"
	}
	if scopePermission != "" {
		where += ` AND EXISTS (SELECT 1 FROM visits sv JOIN employees se ON se.id=sv.employee_id
			WHERE sv.tenant_id=$1 AND sv.client_id=c.id AND sv.planned_start >= $2 AND sv.planned_start < $3
			  AND ` + teamScopeCond("se.team", "se.id", len(args)+1) + `)`
		args = append(args, teamScopeParams(e.Claims, scopePermission)...)
	}
	rows, err := e.Q.Query(e.Ctx, `
		SELECT c.id::text, c.first_name || ' ' || c.last_name,
		       COALESCE(m.counted, 0), COALESCE(m.outages, 0), COALESCE(m.unsigned, '[]'),
		       p.signed_at, p.paper_at, p.locked_at,
		       p.assignment_entlastung, p.assignment_verhinderung, c.billing_mode='assignment',
		       `+assignmentDefaults+`
		FROM clients c `+join+` (
			SELECT v.client_id,
			       count(*) FILTER (WHERE v.status='completed' OR (`+outageVisit+`))::int AS counted,
			       count(*) FILTER (WHERE `+outageVisit+`)::int AS outages,
			       COALESCE(jsonb_agg(jsonb_build_object('id', v.id, 'plannedStart', v.planned_start)
			                          ORDER BY v.planned_start)
			                FILTER (WHERE v.status='completed' AND v.signature_data=''), '[]'::jsonb)::text AS unsigned
			FROM visits v
			WHERE v.tenant_id=$1 AND v.planned_start >= $2 AND v.planned_start < $3
			GROUP BY v.client_id) m ON m.client_id=c.id
		LEFT JOIN care_proofs p ON p.tenant_id=c.tenant_id AND p.client_id=c.id AND p.month=$4::date
		WHERE c.tenant_id=$1 AND `+where+`
		ORDER BY c.last_name, c.first_name, c.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CareProof{}
	for rows.Next() {
		p := CareProof{Month: month.Format("2006-01")}
		var unsigned string
		var entlastung, verhinderung *bool
		if err := rows.Scan(&p.ClientID, &p.ClientName, &p.VisitCount, &p.outages, &unsigned, &p.SignedAt, &p.PaperAt, &p.LockedAt,
			&entlastung, &verhinderung, &p.billedToPayer, &p.AssignmentDefaults.Entlastung, &p.AssignmentDefaults.Verhinderung); err != nil {
			return nil, err
		}
		p.Assignments = chosenAssignments(entlastung, verhinderung)
		if err := json.Unmarshal([]byte(unsigned), &p.UnsignedVisits); err != nil {
			return nil, err
		}
		p.Status = p.derivedStatus()
		out = append(out, p)
	}
	return out, rows.Err()
}

// careProof is the proof of one client, or false when the caller's scope does
// not reach the client in that month.
func (e actionEnv) careProof(clientID string, month time.Time, scopePermission string) (CareProof, bool, error) {
	proofs, err := e.careProofs(month, clientID, scopePermission)
	if err != nil || len(proofs) == 0 {
		return CareProof{}, false, err
	}
	return proofs[0], true, nil
}

// proofScope is the permission that narrows what the caller reads of the
// proofs of other people's clients: none for those who read all service
// proofs, the review permission for the rest.
func proofScope(c *Caller) (string, bool) {
	switch {
	case scopeOf(c, "leistungsnachweise.lesen") == ScopeAll:
		return "", true
	case can(c, "leistungen.freigeben"):
		return "leistungen.freigeben", true
	}
	return "", false
}

func (s *Server) getCareProof(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	monthKey := r.URL.Query().Get("month")
	if monthKey == "" {
		monthKey = time.Now().In(time.Local).Format("2006-01")
	}
	month, ok := parseProofMonth(monthKey)
	if !ok {
		fail(w, http.StatusBadRequest, "month must be YYYY-MM")
		return
	}
	scope := ""
	if isClientAccount(c) {
		if !can(c, "leistungsnachweise.lesen") || c.ClientID != id {
			fail(w, http.StatusNotFound, "client not found")
			return
		}
	} else if scope, ok = proofScope(c); !ok {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	proof, found, err := s.env(r).careProof(id, month, scope)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load service proof")
		return
	}
	if !found {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	writeJSON(w, http.StatusOK, proof)
}

// listCareProofs shows where signatures are missing in a month: the clients
// in the caller's scope whose proof is still open. It also names those who took
// the § 45b assignment out although they are billed to the Kostenträger.
func (s *Server) listCareProofs(w http.ResponseWriter, r *http.Request) {
	month, ok := parseProofMonth(r.URL.Query().Get("month"))
	if !ok {
		fail(w, http.StatusBadRequest, "month must be YYYY-MM")
		return
	}
	proofs, err := s.env(r).careProofs(month, "", "leistungen.freigeben")
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load service proofs")
		return
	}
	items := make([]CareProof, 0, len(proofs))
	withdrawn := []CareProof{}
	for _, p := range proofs {
		if p.assignmentWithdrawn() {
			withdrawn = append(withdrawn, p)
		}
		if p.Status == proofOpen && p.VisitCount > 0 {
			items = append(items, p)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"month": month.Format("2006-01"), "items": items, "total": len(items),
		"assignmentWithdrawn": withdrawn})
}

type signRequest struct {
	SignatureData string `json:"signatureData"`
}

type signMonthRequest struct {
	Month         string `json:"month"`
	SignatureData string `json:"signatureData"`
	// Assignments is missing from app versions that do not ask for it.
	Assignments *assignmentsRequest `json:"assignments"`
}

func (s *Server) signVisitAsClient(w http.ResponseWriter, r *http.Request) {
	var req signRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, refusal := s.env(r).signVisitAsClient(chi.URLParam(r, "id"), req.SignatureData)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, visitFor(claimsFrom(r.Context()), item))
}

func (s *Server) signCareProof(w http.ResponseWriter, r *http.Request) {
	var req signMonthRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	proof, refusal := s.env(r).signCareProof(chi.URLParam(r, "id"), req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, proof)
}

func (s *Server) notePaperSignature(w http.ResponseWriter, r *http.Request) {
	s.paperSignature(w, r, true)
}

func (s *Server) withdrawPaperSignature(w http.ResponseWriter, r *http.Request) {
	s.paperSignature(w, r, false)
}

func (s *Server) paperSignature(w http.ResponseWriter, r *http.Request, paper bool) {
	proof, refusal := s.env(r).setPaperSignature(chi.URLParam(r, "id"), r.URL.Query().Get("month"), paper)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, proof)
}

// monthLocked reports whether the client's proof of the month is released for billing.
func (e actionEnv) monthLocked(clientID string, month time.Time) (bool, error) {
	var locked bool
	err := e.Q.QueryRow(e.Ctx, `
		SELECT EXISTS (SELECT 1 FROM care_proofs
		               WHERE tenant_id=$1 AND client_id=$2 AND month=$3::date AND locked_at IS NOT NULL)`,
		e.Claims.TenantID, clientID, month.Format(dayLayout)).Scan(&locked)
	return locked, err
}

func requireSignature(s string) (string, *actionError) {
	signature := strings.TrimSpace(s)
	if signature == "" {
		return "", refuse(http.StatusBadRequest, "a signature is required")
	}
	return signature, nil
}

// signVisitAsClient lets a client sign a completed visit of her own, also
// weeks later, as long as its month is not released. A signature taken at
// check-out stays as it is.
func (e actionEnv) signVisitAsClient(id, signatureData string) (Visit, *actionError) {
	c := e.Claims
	if !isClientAccount(c) {
		return Visit{}, refuse(http.StatusForbidden, "only the client signs her visits")
	}
	signature, refusal := requireSignature(signatureData)
	if refusal != nil {
		return Visit{}, refusal
	}
	if !mustUUID(id) {
		return Visit{}, refuse(http.StatusNotFound, "visit not found")
	}
	var (
		clientID, status string
		signed           bool
		plannedStart     time.Time
	)
	err := e.Q.QueryRow(e.Ctx, `
		SELECT client_id::text, status, signature_data <> '', planned_start
		FROM visits WHERE tenant_id=$1 AND id=$2 FOR NO KEY UPDATE`, c.TenantID, id).
		Scan(&clientID, &status, &signed, &plannedStart)
	if errors.Is(err, pgx.ErrNoRows) {
		return Visit{}, refuse(http.StatusNotFound, "visit not found")
	}
	if err != nil {
		return Visit{}, refuse(http.StatusInternalServerError, "could not load visit")
	}
	if clientID != c.ClientID {
		return Visit{}, refuse(http.StatusForbidden, "visit is not yours")
	}
	if status != "completed" {
		return Visit{}, refuse(http.StatusConflict, "visit is not completed")
	}
	if signed {
		return Visit{}, refuse(http.StatusConflict, "visit is already signed")
	}
	locked, err := e.monthLocked(clientID, monthStart(plannedStart))
	if err != nil {
		return Visit{}, refuse(http.StatusInternalServerError, "could not check the month")
	}
	if locked {
		return Visit{}, refuse(http.StatusConflict, "month is locked")
	}
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE visits SET signature_data=$3, signed_at=now(), signature_source='client_app'
		WHERE tenant_id=$1 AND id=$2`, c.TenantID, id, signature); err != nil {
		return Visit{}, refuse(http.StatusInternalServerError, "could not save the signature")
	}
	e.audit("client_sign", "visit", id, nil, map[string]any{"signatureSource": "client_app"})
	return e.loadVisit(id)
}

// signCareProof records the client's signature under the service proof of a month.
func (e actionEnv) signCareProof(clientID string, req signMonthRequest) (CareProof, *actionError) {
	c := e.Claims
	if !isClientAccount(c) || c.ClientID != clientID {
		return CareProof{}, refuse(http.StatusForbidden, "only the client signs her service proof")
	}
	month, ok := parseProofMonth(req.Month)
	if !ok {
		return CareProof{}, refuse(http.StatusBadRequest, "month must be YYYY-MM")
	}
	signature, refusal := requireSignature(req.SignatureData)
	if refusal != nil {
		return CareProof{}, refusal
	}
	var choice assignmentsRequest
	if req.Assignments != nil {
		choice = *req.Assignments
		if choice.Entlastung == nil || choice.Verhinderung == nil {
			return CareProof{}, refuse(http.StatusBadRequest, "invalid payload")
		}
	}
	proof, _, err := e.careProof(clientID, month, "")
	if err != nil {
		return CareProof{}, refuse(http.StatusInternalServerError, "could not load service proof")
	}
	switch {
	case proof.LockedAt != nil:
		return CareProof{}, refuse(http.StatusConflict, "month is locked")
	case proof.VisitCount == 0:
		return CareProof{}, refuse(http.StatusConflict, "no completed visits in this month")
	}
	var id string
	err = e.Q.QueryRow(e.Ctx, `
		INSERT INTO care_proofs (tenant_id, client_id, month, signed_at, signature_data, assignment_entlastung, assignment_verhinderung)
		VALUES ($1,$2,$3::date,now(),$4,$5,$6)
		ON CONFLICT (tenant_id, client_id, month) DO UPDATE SET signed_at=now(), signature_data=$4,
			assignment_entlastung=$5, assignment_verhinderung=$6
		WHERE care_proofs.locked_at IS NULL
		RETURNING id::text`, c.TenantID, clientID, month.Format(dayLayout), signature,
		choice.Entlastung, choice.Verhinderung).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return CareProof{}, refuse(http.StatusConflict, "month is locked")
	}
	if err != nil {
		return CareProof{}, refuse(http.StatusInternalServerError, "could not save the signature")
	}
	e.audit("sign_month", "care_proof", id, nil, map[string]any{"clientId": clientID, "month": req.Month,
		"assignments": req.Assignments})
	return e.reloadProof(clientID, month)
}

func (e actionEnv) reloadProof(clientID string, month time.Time) (CareProof, *actionError) {
	proof, _, err := e.careProof(clientID, month, "")
	if err != nil {
		return CareProof{}, refuse(http.StatusInternalServerError, "could not load service proof")
	}
	return proof, nil
}

// releaseLockKey names the advisory lock that serialises the release of a month
// against what its release reads: the release holds it exclusively, a change
// to the paper note holds it shared.
func (e actionEnv) releaseLockKey(month time.Time) string {
	return e.Claims.TenantID + ":release:" + month.Format("2006-01")
}

// setPaperSignature notes, or withdraws the note, that the client's signature
// for the month is on paper. Both leave an audit entry with who did it.
func (e actionEnv) setPaperSignature(clientID, monthKey string, paper bool) (CareProof, *actionError) {
	c := e.Claims
	month, ok := parseProofMonth(monthKey)
	if !ok {
		return CareProof{}, refuse(http.StatusBadRequest, "month must be YYYY-MM")
	}
	if !mustUUID(clientID) {
		return CareProof{}, refuse(http.StatusNotFound, "client not found")
	}
	// A release that runs meanwhile waits for this change, and one that ran
	// before is visible to it: the note never changes under a release that
	// counted it.
	if _, err := e.Q.Exec(e.Ctx, `SELECT pg_advisory_xact_lock_shared(hashtext($1))`, e.releaseLockKey(month)); err != nil {
		return CareProof{}, refuse(http.StatusInternalServerError, "could not check the month")
	}
	if _, found, err := e.careProof(clientID, month, "leistungen.freigeben"); err != nil {
		return CareProof{}, refuse(http.StatusInternalServerError, "could not load service proof")
	} else if !found {
		return CareProof{}, refuse(http.StatusNotFound, "client not found")
	}

	var id string
	var err error
	if paper {
		err = e.Q.QueryRow(e.Ctx, `
			INSERT INTO care_proofs (tenant_id, client_id, month, paper_at, paper_by)
			VALUES ($1,$2,$3::date,now(),$4)
			ON CONFLICT (tenant_id, client_id, month) DO UPDATE SET paper_at=now(), paper_by=$4
			WHERE care_proofs.locked_at IS NULL
			RETURNING id::text`, c.TenantID, clientID, month.Format(dayLayout), c.UserID).Scan(&id)
	} else {
		err = e.Q.QueryRow(e.Ctx, `
			UPDATE care_proofs SET paper_at=NULL, paper_by=NULL
			WHERE tenant_id=$1 AND client_id=$2 AND month=$3::date AND locked_at IS NULL AND paper_at IS NOT NULL
			RETURNING id::text`, c.TenantID, clientID, month.Format(dayLayout)).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			locked, lerr := e.monthLocked(clientID, month)
			if lerr != nil {
				return CareProof{}, refuse(http.StatusInternalServerError, "could not check the month")
			}
			if !locked {
				return e.reloadProof(clientID, month)
			}
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return CareProof{}, refuse(http.StatusConflict, "month is locked")
	}
	if err != nil {
		return CareProof{}, refuse(http.StatusInternalServerError, "could not save the paper note")
	}
	action := "paper_signature"
	if !paper {
		action = "paper_signature_withdrawn"
	}
	e.audit(action, "care_proof", id, nil, map[string]any{"clientId": clientID, "month": monthKey})
	return e.reloadProof(clientID, month)
}

// monthsNotReleased lists, in order, the months among planned that the client's
// proof has not locked yet. Months before the tenant's introduction month need
// no release.
func (e actionEnv) monthsNotReleased(clientID string, planned []time.Time) ([]time.Time, error) {
	seen := map[string]bool{}
	var keys []string
	for _, p := range planned {
		if key := monthStart(p).Format(dayLayout); !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		return nil, nil
	}
	rows, err := e.Q.Query(e.Ctx, `
		SELECT to_char(m, 'YYYY-MM-DD') FROM unnest($3::text[]::date[]) m
		WHERE m >= (SELECT proof_gate_from FROM tenants WHERE id=$1)
		  AND NOT EXISTS (SELECT 1 FROM care_proofs p WHERE p.tenant_id=$1 AND p.client_id=$2
		                  AND p.month=m AND p.locked_at IS NOT NULL)
		ORDER BY m`, e.Claims.TenantID, clientID, keys)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []time.Time
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		month, _ := time.ParseInLocation(dayLayout, key, time.Local)
		out = append(out, month)
	}
	return out, rows.Err()
}

// invoiceMonthsNotReleased lists the months of the visits an invoice bills
// that are not released for billing.
func (e actionEnv) invoiceMonthsNotReleased(invoiceID, clientID string) ([]time.Time, error) {
	rows, err := e.Q.Query(e.Ctx, `SELECT planned_start FROM visits WHERE tenant_id=$1 AND invoice_id=$2`,
		e.Claims.TenantID, invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var planned []time.Time
	for rows.Next() {
		var start time.Time
		if err := rows.Scan(&start); err != nil {
			return nil, err
		}
		planned = append(planned, start)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return e.monthsNotReleased(clientID, planned)
}

// refuseMonthNotReleased is the 409 for an invoice of a month the team lead
// has not released for billing. Unlike unsigned visits it cannot be confirmed.
func refuseMonthNotReleased(months []time.Time) *actionError {
	labels := make([]string, len(months))
	keys := make([]string, len(months))
	for i, m := range months {
		labels[i], keys[i] = germanMonth(m), m.Format("2006-01")
	}
	return &actionError{Status: http.StatusConflict, Body: map[string]any{
		"error": "Leistungen nicht zur Abrechnung freigegeben: " + strings.Join(labels, ", ") +
			". Die Rechnung lässt sich erst ausstellen, wenn die Teamleitung den Monat freigegeben hat.",
		"reason": "month_not_released",
		"months": keys,
	}}
}

// OpenVisit is a visit that keeps a month from its release.
type OpenVisit struct {
	VisitID      string    `json:"visitId"`
	ClientID     string    `json:"clientId"`
	ClientName   string    `json:"clientName"`
	PlannedStart time.Time `json:"plannedStart"`
	// Reason is "not_completed" for a visit still planned or running and
	// "not_reviewed" for one nobody released after the day.
	Reason string `json:"reason"`
}

type releaseMonthRequest struct {
	Month string `json:"month"`
}

func (s *Server) releaseMonth(w http.ResponseWriter, r *http.Request) {
	var req releaseMonthRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	res, refusal := s.env(r).releaseMonth(req.Month)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// releaseMonth locks the service proofs of the month for every client in the
// caller's scope, or refuses and names what is open. Checking and locking share
// one transaction, serialised per tenant and month.
func (e actionEnv) releaseMonth(monthKey string) (map[string]any, *actionError) {
	c := e.Claims
	month, ok := parseProofMonth(monthKey)
	if !ok {
		return nil, refuse(http.StatusBadRequest, "month must be YYYY-MM")
	}
	if _, err := e.Q.Exec(e.Ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, e.releaseLockKey(month)); err != nil {
		return nil, refuse(http.StatusInternalServerError, "could not lock the month")
	}
	open, err := e.openVisits(month)
	if err != nil {
		return nil, refuse(http.StatusInternalServerError, "could not load visits")
	}
	proofs, err := e.careProofs(month, "", reviewPermission)
	if err != nil {
		return nil, refuse(http.StatusInternalServerError, "could not load service proofs")
	}
	missing := clientsMissingSignature(proofs)
	toLock := []string{}
	for _, p := range proofs {
		if p.Status == proofSigned || p.Status == proofOpen && p.VisitCount == 0 {
			toLock = append(toLock, p.ClientID)
		}
	}
	if len(open) > 0 || len(missing) > 0 {
		return nil, refuseMonthOpen(month, open, missing)
	}
	toLock, waiting, err := e.withoutOtherTeamsOpenVisits(month, toLock)
	if err != nil {
		return nil, refuse(http.StatusInternalServerError, "could not load visits")
	}
	if len(toLock) > 0 {
		if _, err := e.Q.Exec(e.Ctx, `
			INSERT INTO care_proofs (tenant_id, client_id, month, locked_at, locked_by)
			SELECT $1, id, $3::date, now(), $4 FROM unnest($2::text[]::uuid[]) id
			ON CONFLICT (tenant_id, client_id, month) DO UPDATE SET locked_at=now(), locked_by=$4
			WHERE care_proofs.locked_at IS NULL`,
			c.TenantID, toLock, month.Format(dayLayout), c.UserID); err != nil {
			return nil, refuse(http.StatusInternalServerError, "could not lock the month")
		}
	}
	e.audit("release_month", "care_proof", "", nil, map[string]any{"month": monthKey, "clients": len(toLock), "clientIds": toLock})
	return map[string]any{"month": monthKey, "lockedCount": len(toLock), "waitingCount": waiting}, nil
}

// clientsMissingSignature lists the clients whose proof has visits and is not
// yet signed, the ones that keep the release of the month.
func clientsMissingSignature(proofs []CareProof) []map[string]string {
	missing := []map[string]string{}
	for _, p := range proofs {
		if p.Status == proofOpen && p.VisitCount > 0 {
			missing = append(missing, map[string]string{"clientId": p.ClientID, "clientName": p.ClientName})
		}
	}
	return missing
}

// withoutOtherTeamsOpenVisits keeps from clientIDs those a release of the
// caller's scope may lock: a client with a visit in another team's scope that
// is still open or unreviewed waits for that team, whose release locks her.
func (e actionEnv) withoutOtherTeamsOpenVisits(month time.Time, clientIDs []string) (ready []string, waiting int, err error) {
	if len(clientIDs) == 0 {
		return nil, 0, nil
	}
	// The scope condition is NULL for a login without an employee link when
	// team and flag do not match, so it is coalesced before it is negated.
	args := []any{e.Claims.TenantID, month, month.AddDate(0, 1, 0), clientIDs}
	rows, err := e.Q.Query(e.Ctx, `
		SELECT DISTINCT v.client_id::text
		FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.planned_start >= $2 AND v.planned_start < $3
		  AND v.client_id = ANY($4::text[]::uuid[])
		  AND (v.status IN ('planned','in_progress') OR v.reviewed_at IS NULL)
		  AND NOT COALESCE(`+teamScopeCond("e.team", "e.id", 5)+`, false)`, append(args, teamScopeParams(e.Claims, reviewPermission)...)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	blocked := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, 0, err
		}
		blocked[id] = true
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	for _, id := range clientIDs {
		if !blocked[id] {
			ready = append(ready, id)
		}
	}
	return ready, len(blocked), nil
}

// openVisits lists the visits of the month in the caller's scope that are not
// completed or not yet reviewed.
func (e actionEnv) openVisits(month time.Time) ([]OpenVisit, error) {
	rows, err := e.Q.Query(e.Ctx, `
		SELECT v.id::text, c.id::text, c.first_name || ' ' || c.last_name, v.planned_start,
		       CASE WHEN v.status IN ('planned','in_progress') THEN 'not_completed' ELSE 'not_reviewed' END
		FROM visits v JOIN clients c ON c.id=v.client_id JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.planned_start >= $2 AND v.planned_start < $3
		  AND (v.status IN ('planned','in_progress') OR v.reviewed_at IS NULL)
		  AND `+teamScopeCond("e.team", "e.id", 4)+`
		ORDER BY c.last_name, c.first_name, v.planned_start, v.id`,
		append([]any{e.Claims.TenantID, month, month.AddDate(0, 1, 0)}, teamScopeParams(e.Claims, "leistungen.freigeben")...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []OpenVisit{}
	for rows.Next() {
		var v OpenVisit
		if err := rows.Scan(&v.VisitID, &v.ClientID, &v.ClientName, &v.PlannedStart, &v.Reason); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func refuseMonthOpen(month time.Time, open []OpenVisit, missing []map[string]string) *actionError {
	var parts []string
	if len(open) > 0 {
		parts = append(parts, pdf.Einsaetze(len(open))+" noch nicht geprüft oder abgeschlossen")
	}
	if len(missing) == 1 {
		parts = append(parts, "bei 1 Kundin fehlt die Unterschrift")
	} else if len(missing) > 1 {
		parts = append(parts, fmt.Sprintf("bei %d Kundinnen fehlt die Unterschrift", len(missing)))
	}
	return &actionError{Status: http.StatusConflict, Body: map[string]any{
		"error":             "Der Monat " + germanMonth(month) + " lässt sich noch nicht freigeben: " + strings.Join(parts, ", ") + ".",
		"reason":            "month_open",
		"openVisits":        open,
		"missingSignatures": missing,
	}}
}
