package api

import (
	"net/http"
	"slices"
	"time"

	"github.com/go-chi/chi/v5"
)

// Abtretungserklärung je Budget (openspec change "abtretung-bei-unterschrift"):
// with it the client has the Pflegekasse pay the provider from one budget.

const (
	budgetEntlastung   = "entlastung"
	budgetVerhinderung = "verhinderung"
	budgetUmwandlung   = "umwandlung"
)

var assignmentBudgets = []string{budgetEntlastung, budgetVerhinderung, budgetUmwandlung}

type AssignmentDeclaration struct {
	ID       string `json:"id"`
	ClientID string `json:"clientId"`
	Budget   string `json:"budget"`
	Source   string `json:"source"`
	// ValidFrom is null for declarations from before the start was required.
	ValidFrom  *string `json:"validFrom"`
	ValidUntil *string `json:"validUntil"`
	// DocumentID is the uploaded declaration, null while the document is missing.
	DocumentID *string `json:"documentId"`
	// Text is what the client signs digitally, SignedAt null while she has not
	// and SignedVia where she did; all empty on paper.
	Text      string     `json:"text,omitempty"`
	SignedAt  *time.Time `json:"signedAt"`
	SignedVia *string    `json:"signedVia"`
	CreatedAt time.Time  `json:"createdAt"`
}

func (d AssignmentDeclaration) awaitsSignature() bool {
	return d.Source == "digital" && d.SignedAt == nil
}

const assignmentDeclarationSelect = `
	SELECT d.id::text, d.client_id::text, d.budget, d.source, to_char(d.valid_from,'YYYY-MM-DD'),
	       to_char(d.valid_until,'YYYY-MM-DD'), d.document_id::text, d.text, d.signed_at, d.signed_via, d.created_at
	FROM assignment_declarations d`

// latestReliefDeclaration joins as ad the § 45b declaration the client gave
// last; client is the alias of clients in the query.
func latestReliefDeclaration(client string) string {
	return `
	LEFT JOIN LATERAL (SELECT d.id, d.valid_from, d.valid_until FROM assignment_declarations d
	                   WHERE d.tenant_id=` + client + `.tenant_id AND d.client_id=` + client + `.id AND d.budget='entlastung' AND ` + inForce + `
	                   ORDER BY d.valid_from DESC NULLS LAST, d.created_at DESC LIMIT 1) ad ON true`
}

func scanAssignmentDeclaration(row interface{ Scan(...any) error }) (AssignmentDeclaration, error) {
	var d AssignmentDeclaration
	err := row.Scan(&d.ID, &d.ClientID, &d.Budget, &d.Source, &d.ValidFrom, &d.ValidUntil, &d.DocumentID, &d.Text, &d.SignedAt, &d.SignedVia, &d.CreatedAt)
	return d, err
}

func (s *Server) listAssignmentDeclarations(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	clientID := chi.URLParam(r, "id")
	if !mustUUID(clientID) || !s.clientExists(r, clientID) || (ownOnly(c, "klienten.lesen") && c.ClientID != clientID) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	items, err := s.env(r).assignmentDeclarations(clientID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load assignment declarations")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

// assignmentDeclarations lists the client's declarations by budget, newest first.
func (e actionEnv) assignmentDeclarations(clientID string) ([]AssignmentDeclaration, error) {
	rows, err := e.Q.Query(e.Ctx, assignmentDeclarationSelect+`
		WHERE d.tenant_id=$1 AND d.client_id=$2
		ORDER BY array_position($3::text[], d.budget), d.valid_from DESC NULLS LAST, d.created_at DESC`,
		e.Claims.TenantID, clientID, assignmentBudgets)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []AssignmentDeclaration{}
	for rows.Next() {
		d, err := scanAssignmentDeclaration(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, d)
	}
	return items, rows.Err()
}

type assignmentDeclarationRequest struct {
	// Source is "paper" for a declaration that is signed already, the default,
	// and "digital" for one the client is to sign.
	Source     string  `json:"source"`
	Budget     string  `json:"budget"`
	ValidFrom  *string `json:"validFrom"`
	ValidUntil *string `json:"validUntil"`
}

func (req assignmentDeclarationRequest) validate() fieldErrors {
	errs := fieldErrors{}
	errs.ensure(slices.Contains(assignmentBudgets, req.Budget), "budget", "invalid")
	errs.ensure(req.Source == "" || req.Source == "paper" || req.Source == "digital", "source", "invalid")
	from, until := derefString(req.ValidFrom), derefString(req.ValidUntil)
	errs.require("validFrom", from)
	errs.optionalDate("validFrom", from)
	errs.optionalDate("validUntil", until)
	errs.ensure(until == "" || until >= from, "validUntil", "out_of_range")
	// The digital text runs until the client withdraws it.
	errs.ensure(until == "" || req.Source != "digital", "validUntil", "invalid")
	return errs
}

func refuseDeclarationFields(errs fieldErrors) *actionError {
	return &actionError{Status: http.StatusUnprocessableEntity, Body: map[string]any{
		"error": "Bitte die markierten Angaben zur Abtretungserklärung prüfen.", "fields": errs}}
}

func (s *Server) createAssignmentDeclaration(w http.ResponseWriter, r *http.Request) {
	var req assignmentDeclarationRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	e, clientID := s.env(r), chi.URLParam(r, "id")
	if _, refusal := e.lockClient(clientID); refusal != nil {
		refusal.write(w)
		return
	}
	d, refusal := e.addDeclaration(clientID, req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

// addDeclaration records a declaration the client signed on paper, or prepares
// one for her digital signature. The caller holds the lock on the client.
func (e actionEnv) addDeclaration(clientID string, req assignmentDeclarationRequest) (AssignmentDeclaration, *actionError) {
	if errs := req.validate(); len(errs) > 0 {
		return AssignmentDeclaration{}, refuseDeclarationFields(errs)
	}
	if refusal := e.refuseDeclarationOverlap(clientID, "", req); refusal != nil {
		return AssignmentDeclaration{}, refusal
	}
	source, text := "paper", ""
	if req.Source == "digital" {
		provider, err := e.letterhead()
		if err != nil {
			return AssignmentDeclaration{}, refuse(http.StatusInternalServerError, "could not load provider")
		}
		source, text = req.Source, declarationText(req.Budget, *req.ValidFrom, provider.Name)
	}
	var id string
	if err := e.Q.QueryRow(e.Ctx, `
		INSERT INTO assignment_declarations (tenant_id, client_id, budget, valid_from, valid_until, created_by, source, text)
		VALUES ($1,$2,$3,$4::text::date,$5::text::date,NULLIF($6,'')::uuid,$7,$8) RETURNING id::text`,
		e.Claims.TenantID, clientID, req.Budget, req.ValidFrom, nilIfEmpty(derefString(req.ValidUntil)), e.Claims.UserID,
		source, text).Scan(&id); err != nil {
		return AssignmentDeclaration{}, refuse(http.StatusInternalServerError, "could not save assignment declaration")
	}
	return e.declarationSaved(id, "create", nil)
}

// refuseDeclarationOverlap is the 409 when the period meets another
// declaration of the client for the budget; except is the one being changed.
func (e actionEnv) refuseDeclarationOverlap(clientID, except string, req assignmentDeclarationRequest) *actionError {
	var overlaps bool
	if err := e.Q.QueryRow(e.Ctx, `
		SELECT EXISTS(SELECT 1 FROM assignment_declarations
		              WHERE tenant_id=$1 AND client_id=$2 AND budget=$3 AND id::text <> $4
		                AND daterange(valid_from, valid_until, '[]') && daterange($5::text::date, $6::text::date, '[]'))`,
		e.Claims.TenantID, clientID, req.Budget, except, nilIfEmpty(derefString(req.ValidFrom)), nilIfEmpty(derefString(req.ValidUntil))).
		Scan(&overlaps); err != nil {
		return refuse(http.StatusInternalServerError, "could not check assignment declarations")
	}
	if overlaps {
		return refuse(http.StatusConflict, "assignment declarations of a budget overlap")
	}
	return nil
}

func (e actionEnv) declaration(clientID, id string) (AssignmentDeclaration, *actionError) {
	if !mustUUID(id) {
		return AssignmentDeclaration{}, refuse(http.StatusNotFound, "assignment declaration not found")
	}
	d, err := scanAssignmentDeclaration(e.Q.QueryRow(e.Ctx, assignmentDeclarationSelect+`
		WHERE d.tenant_id=$1 AND d.client_id=$2 AND d.id=$3`, e.Claims.TenantID, clientID, id))
	if err != nil {
		return AssignmentDeclaration{}, refuse(http.StatusNotFound, "assignment declaration not found")
	}
	return d, nil
}

// declarationSaved loads the declaration after a change and audits it.
func (e actionEnv) declarationSaved(id, action string, before *AssignmentDeclaration) (AssignmentDeclaration, *actionError) {
	d, err := scanAssignmentDeclaration(e.Q.QueryRow(e.Ctx, assignmentDeclarationSelect+`
		WHERE d.tenant_id=$1 AND d.id=$2`, e.Claims.TenantID, id))
	if err != nil {
		return d, refuse(http.StatusInternalServerError, "could not load assignment declaration")
	}
	if before == nil {
		e.audit(action, "assignment_declaration", id, nil, d)
	} else {
		e.audit(action, "assignment_declaration", id, *before, d)
	}
	return d, nil
}

func (s *Server) withdrawAssignmentDeclaration(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ValidUntil string `json:"validUntil"`
	}
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	d, refusal := s.env(r).withdrawDeclaration(chi.URLParam(r, "id"), chi.URLParam(r, "declarationId"), req.ValidUntil)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// withdrawDeclaration ends the declaration with the given day, its last valid one.
func (e actionEnv) withdrawDeclaration(clientID, id, until string) (AssignmentDeclaration, *actionError) {
	if _, refusal := e.lockClient(clientID); refusal != nil {
		return AssignmentDeclaration{}, refusal
	}
	before, refusal := e.declaration(clientID, id)
	if refusal != nil {
		return before, refusal
	}
	if before.awaitsSignature() {
		return before, refuse(http.StatusConflict, "assignment declaration is not signed yet")
	}
	errs := fieldErrors{}
	errs.require("validUntil", until)
	errs.optionalDate("validUntil", until)
	errs.ensure(until >= derefString(before.ValidFrom), "validUntil", "out_of_range")
	if len(errs) > 0 {
		return before, refuseDeclarationFields(errs)
	}
	return e.setDeclarationPeriod(before, before.ValidFrom, &until, "withdraw")
}

func (e actionEnv) setDeclarationPeriod(before AssignmentDeclaration, from, until *string, action string) (AssignmentDeclaration, *actionError) {
	if refusal := e.refuseDeclarationOverlap(before.ClientID, before.ID,
		assignmentDeclarationRequest{Budget: before.Budget, ValidFrom: from, ValidUntil: until}); refusal != nil {
		return before, refusal
	}
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE assignment_declarations SET valid_from=$3::text::date, valid_until=$4::text::date, updated_at=now()
		WHERE tenant_id=$1 AND id=$2`, e.Claims.TenantID, before.ID, nilIfEmpty(derefString(from)), nilIfEmpty(derefString(until))); err != nil {
		return before, refuse(http.StatusInternalServerError, "could not save assignment declaration")
	}
	return e.declarationSaved(before.ID, action, &before)
}

// recordReliefDeclaration takes over what the client form says about the
// § 45b declaration: it records a missing one and corrects the dates of the
// one given last. A form that says nothing leaves the declarations alone.
func (e actionEnv) recordReliefDeclaration(clientID string, req clientRequest) *actionError {
	if req.BillingMode != "assignment" || !req.AssignmentSigned {
		return nil
	}
	from, until := nilIfBlank(req.AssignmentValidFrom), nilIfBlank(req.AssignmentValidUntil)
	declarations, err := e.assignmentDeclarations(clientID)
	if err != nil {
		return refuse(http.StatusInternalServerError, "could not load assignment declarations")
	}
	i := slices.IndexFunc(declarations, func(d AssignmentDeclaration) bool { return d.Budget == budgetEntlastung && !d.awaitsSignature() })
	if from == nil && (i < 0 || declarations[i].ValidFrom != nil) {
		return refuseDeclarationFields(fieldErrors{"assignmentValidFrom": "required"})
	}
	if i < 0 {
		_, refusal := e.addDeclaration(clientID, assignmentDeclarationRequest{Budget: budgetEntlastung, ValidFrom: from, ValidUntil: until})
		return refusal
	}
	latest := declarations[i]
	if derefString(latest.ValidFrom) == derefString(from) && derefString(latest.ValidUntil) == derefString(until) {
		return nil
	}
	if latest.SignedAt != nil && derefString(latest.ValidFrom) != derefString(from) {
		return refuse(http.StatusConflict, "a signed assignment declaration cannot be changed")
	}
	_, refusal := e.setDeclarationPeriod(latest, from, until, "update")
	return refusal
}

func nilIfBlank(s *string) *string {
	if derefString(s) == "" {
		return nil
	}
	return s
}
