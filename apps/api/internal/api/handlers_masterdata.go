package api

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/addressbook"
	"matthias/api/internal/travel"
)

var clientSelect = `
	SELECT c.id::text, c.first_name, c.last_name, c.birth_date, c.care_level, c.care_level_since,
	       c.street, c.zip, c.city, c.lat, c.lng, c.geo_status, c.phone, c.email,
	       COALESCE(c.payer_id::text,''), COALESCE(p.name,''), c.billing_mode, c.assignment_signed,
	       c.assignment_valid_from, c.assignment_valid_until, c.budget_cents, c.verhinderung_budget_cents, c.relief_in_use, c.status, c.start_date, c.end_date,
	       c.notes, c.care_hints, c.contacts::text, c.insurance_number, c.identifier, c.archived_at, c.anonymized_at,
	       COALESCE((SELECT ROUND(SUM(EXTRACT(EPOCH FROM (v.planned_end - v.planned_start)) / 3600.0)::numeric, 1)
	                 FROM visits v WHERE v.client_id=c.id AND v.tenant_id=c.tenant_id
	                 AND v.status IN ('planned','in_progress','completed')
	                 AND v.planned_start >= date_trunc('month', CURRENT_DATE) AND v.planned_start < date_trunc('month', CURRENT_DATE) + interval '1 month'),0),
	       COALESCE((SELECT ROUND(SUM(EXTRACT(EPOCH FROM (v.actual_end - v.actual_start)) / 3600.0)::numeric, 1)
	                 FROM visits v WHERE v.client_id=c.id AND v.tenant_id=c.tenant_id
	                 AND v.status='completed' AND v.actual_end IS NOT NULL
	                 AND v.planned_start >= date_trunc('month', CURRENT_DATE) AND v.planned_start < date_trunc('month', CURRENT_DATE) + interval '1 month'),0),
	       c.substitute_wanted,
	       ARRAY(SELECT e::text FROM unnest(c.preferred_employee_ids) e),
	       ARRAY(SELECT e::text FROM unnest(c.excluded_employee_ids) e),
	       ph.client_id IS NOT NULL, COALESCE(` + strings.ReplaceAll(photoVersionSQL, "p.", "ph.") + `, ''),
	       ` + intakeColumns + `
	FROM clients c LEFT JOIN payers p ON p.id=c.payer_id
	LEFT JOIN client_photos ph ON ph.tenant_id=c.tenant_id AND ph.client_id=c.id`

type clientRequest struct {
	FirstName               string    `json:"firstName"`
	LastName                string    `json:"lastName"`
	BirthDate               string    `json:"birthDate"`
	CareLevel               int       `json:"careLevel"`
	CareLevelSince          *string   `json:"careLevelSince"`
	Street                  string    `json:"street"`
	Zip                     string    `json:"zip"`
	City                    string    `json:"city"`
	Lat                     float64   `json:"lat,omitzero"`
	Lng                     float64   `json:"lng,omitzero"`
	Phone                   string    `json:"phone"`
	Email                   string    `json:"email"`
	PayerID                 *string   `json:"payerId"`
	BillingMode             string    `json:"billingMode"`
	AssignmentSigned        bool      `json:"assignmentSigned"`
	AssignmentValidFrom     *string   `json:"assignmentValidFrom"`
	AssignmentValidUntil    *string   `json:"assignmentValidUntil"`
	BudgetCents             *int      `json:"budgetCents"`
	VerhinderungBudgetCents *int      `json:"verhinderungBudgetCents"`
	ReliefInUse             *bool     `json:"reliefInUse"`
	Status                  string    `json:"status"`
	StartDate               string    `json:"startDate"`
	EndDate                 *string   `json:"endDate"`
	Notes                   string    `json:"notes"`
	CareHints               string    `json:"careHints"`
	Contacts                []Contact `json:"contacts"`
	InsuranceNumber         string    `json:"insuranceNumber"`
	Identifier              string    `json:"identifier"`
	// The three wishes about a substitute; nil keeps the stored value on PUT.
	SubstituteWanted     *bool    `json:"substituteWanted"`
	PreferredEmployeeIDs []string `json:"preferredEmployeeIds"`
	ExcludedEmployeeIDs  []string `json:"excludedEmployeeIds"`
	// CareDemand: nil keeps the stored demand on PUT, null clears it.
	CareDemand *CareDemand `json:"careDemand"`
	// ClientIntake is the Erstgespräch; a missing key keeps the stored value.
	ClientIntake
}

func (s *Server) listClients(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if !can(c, "klienten.lesen") {
		fail(w, http.StatusForbidden, "field users do not manage client master data")
		return
	}

	var (
		where = []string{"c.tenant_id=$1"}
		args  = []any{c.TenantID}
	)
	if ownOnly(c, "klienten.lesen") {
		where = append(where, "c.id=$2")
		args = append(args, nilIfEmpty(c.ClientID))
	}
	where = append(where, archivedFilter(r, "c"))
	if q := strings.TrimSpace(r.URL.Query().Get("query")); q != "" {
		args = append(args, "%"+strings.ToLower(q)+"%")
		where = append(where, "(lower(c.first_name) LIKE $"+itoa(len(args))+" OR lower(c.last_name) LIKE $"+itoa(len(args))+" OR lower(c.city) LIKE $"+itoa(len(args))+")")
	}
	if status := r.URL.Query().Get("status"); status != "" && status != "all" {
		args = append(args, status)
		where = append(where, "c.status=$"+itoa(len(args)))
	}
	if level := r.URL.Query().Get("careLevel"); level != "" && level != "all" {
		args = append(args, level)
		where = append(where, "c.care_level=$"+itoa(len(args)))
	}
	if payer := r.URL.Query().Get("payerId"); payer != "" {
		args = append(args, payer)
		where = append(where, "c.payer_id=$"+itoa(len(args)))
	}

	filters := newListFilters(r)
	switch filters.oneOf("reliefInUse", "true", "false", "unknown") {
	case "true":
		where = append(where, "c.relief_in_use IS TRUE")
	case "false":
		where = append(where, "c.relief_in_use IS FALSE")
	case "unknown":
		where = append(where, "c.relief_in_use IS NULL")
	}
	if filters.refused(w) {
		return
	}

	rows, err := s.q(r).Query(r.Context(), clientSelect+" WHERE "+strings.Join(where, " AND ")+" ORDER BY c.last_name, c.first_name", args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load clients")
		return
	}
	defer rows.Close()

	items := make([]Client, 0, 64)
	for rows.Next() {
		item, err := scanClient(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read client")
			return
		}
		items = append(items, clientFor(c, item))
	}
	rows.Close()
	if err := s.attachCareSlots(r, items); err != nil {
		fail(w, http.StatusInternalServerError, "could not load care demand")
		return
	}
	if err := s.attachBudgets(r, items); err != nil {
		fail(w, http.StatusInternalServerError, "could not load budgets")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) getClient(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid client id")
		return
	}
	if !can(c, "klienten.lesen") || (ownOnly(c, "klienten.lesen") && c.ClientID != id) {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	item, err := s.loadClient(r, id)
	if err != nil {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) createClient(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req clientRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	req.normalize()
	errs := validateClient(req)
	if err := s.checkPayer(r, req.PayerID, "", errs); err != nil {
		fail(w, http.StatusInternalServerError, "could not check payer")
		return
	}
	if err := s.checkWishes(r, req, errs); err != nil {
		fail(w, http.StatusInternalServerError, "could not check substitute wishes")
		return
	}
	if err := s.checkServiceType(r, req.CareDemand, nil, errs); err != nil {
		fail(w, http.StatusInternalServerError, "could not check service type")
		return
	}
	if len(errs) > 0 {
		failClientValidation(w, errs)
		return
	}
	req.settleContractEnd()
	start := parseDateOrToday(req.StartDate)
	end, _ := parseOptionalDate(req.EndDate)
	contacts, _ := json.Marshal(defaultContacts(req.Contacts))

	var id string
	wanted := req.SubstituteWanted == nil || *req.SubstituteWanted
	args := append([]any{
		c.TenantID, req.FirstName, req.LastName, req.BirthDate, req.CareLevel, req.Street, req.Zip, req.City,
		req.Lat, req.Lng, req.Phone, req.Email, req.PayerID, req.BillingMode, req.AssignmentSigned,
		req.BudgetCents, req.VerhinderungBudgetCents, req.Status, start, end, req.Notes, string(contacts), req.InsuranceNumber,
		nilIfEmpty(derefString(req.AssignmentValidFrom)), nilIfEmpty(derefString(req.AssignmentValidUntil)),
		wanted, req.PreferredEmployeeIDs, req.ExcludedEmployeeIDs, req.CareHints,
		req.ReliefInUse, req.Identifier, nilIfEmpty(derefString(req.CareLevelSince)),
	}, req.ClientIntake.args()...)
	err := s.q(r).QueryRow(r.Context(), `
		INSERT INTO clients (tenant_id, first_name, last_name, birth_date, care_level, street, zip, city, lat, lng,
			phone, email, payer_id, billing_mode, assignment_signed, budget_cents, verhinderung_budget_cents,
			status, start_date, end_date, notes, contacts, insurance_number, assignment_valid_from, assignment_valid_until,
			substitute_wanted, preferred_employee_ids, excluded_employee_ids, care_hints, relief_in_use, identifier, care_level_since, `+intakeInsertColumns+`)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,
			$26,$27::text[]::uuid[],$28::text[]::uuid[],$29,$30,$31,$32,
			`+placeholders(33, len(intakeColumnNames))+`)
		RETURNING id::text`, args...).Scan(&id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create client")
		return
	}
	if err := addressbook.Client.Refresh(r.Context(), s.q(r), c.TenantID, id, addressbook.Place{}, req.point()); err != nil {
		fail(w, http.StatusInternalServerError, "could not look up the address")
		return
	}
	if err := s.writeFlatCareDemand(r, id, req.CareDemand); err != nil {
		fail(w, http.StatusInternalServerError, "could not create care demand")
		return
	}
	s.audit(r, "create", "client", id, nil, req.withoutPosition())
	item, _ := s.loadClient(r, id)
	writeJSON(w, http.StatusCreated, item)
}

// updateClient applies the sent fields on top of the stored client, so
// clients that only know a subset of the fields cannot blank the others.
func (s *Server) updateClient(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	if !s.lockRow(w, r, "clients", id, "client") {
		return
	}
	current, err := s.loadStoredClient(r, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load client")
		return
	}
	if current.ArchivedAt != nil {
		fail(w, http.StatusConflict, "an archived client is read-only")
		return
	}
	place, err := addressbook.Client.Load(r.Context(), s.q(r), c.TenantID, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load client")
		return
	}
	before := current.request()
	req := current.request() // separate copy: decoding writes through pointer fields
	req.Contacts = nil       // a decoded array must not inherit fields of the stored elements
	req.ClientIntake.expectDependents()
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if req.Contacts == nil {
		req.Contacts = current.Contacts
	}
	req.ClientIntake.settle(*current.ClientIntake)
	req.normalize()
	errs := validateClient(req)
	if err := s.checkPayer(r, req.PayerID, derefString(current.PayerID), errs); err != nil {
		fail(w, http.StatusInternalServerError, "could not check payer")
		return
	}
	if err := s.checkWishes(r, req, errs); err != nil {
		fail(w, http.StatusInternalServerError, "could not check substitute wishes")
		return
	}
	if err := s.checkServiceType(r, req.CareDemand, current.CareDemand, errs); err != nil {
		fail(w, http.StatusInternalServerError, "could not check service type")
		return
	}
	if len(errs) > 0 {
		failClientValidation(w, errs)
		return
	}
	req.settleContractEnd()
	start := parseDateOrToday(req.StartDate)
	end, _ := parseOptionalDate(req.EndDate)
	contacts, _ := json.Marshal(defaultContacts(req.Contacts))
	args := append([]any{
		req.FirstName, req.LastName, req.BirthDate, req.CareLevel, req.Street, req.Zip, req.City,
		req.Lat, req.Lng, req.Phone, req.Email, req.PayerID, req.BillingMode, req.AssignmentSigned,
		req.BudgetCents, req.VerhinderungBudgetCents, req.Status, start, end, req.Notes, string(contacts), req.InsuranceNumber,
		c.TenantID, id, nilIfEmpty(derefString(req.AssignmentValidFrom)), nilIfEmpty(derefString(req.AssignmentValidUntil)),
		req.SubstituteWanted == nil || *req.SubstituteWanted, req.PreferredEmployeeIDs, req.ExcludedEmployeeIDs, req.CareHints,
		req.ReliefInUse, req.Identifier, nilIfEmpty(derefString(req.CareLevelSince)),
	}, req.ClientIntake.args()...)
	tag, err := s.q(r).Exec(r.Context(), `
		UPDATE clients SET first_name=$1, last_name=$2, birth_date=$3, care_level=$4, street=$5, zip=$6, city=$7,
			lat=$8, lng=$9, phone=$10, email=$11, payer_id=$12, billing_mode=$13, assignment_signed=$14,
			budget_cents=$15, verhinderung_budget_cents=$16, status=$17, start_date=$18, end_date=$19,
			notes=$20, contacts=$21, insurance_number=$22, assignment_valid_from=$25, assignment_valid_until=$26,
			substitute_wanted=$27, preferred_employee_ids=$28::text[]::uuid[], excluded_employee_ids=$29::text[]::uuid[], care_hints=$30,
			relief_in_use=$31, identifier=$32, care_level_since=$33,
			`+intakeAssignments(34)+`
		WHERE tenant_id=$23 AND id=$24`, args...)
	if err != nil || tag.RowsAffected() == 0 {
		fail(w, http.StatusInternalServerError, "could not update client")
		return
	}
	if err := addressbook.Client.Refresh(r.Context(), s.q(r), c.TenantID, id, place, req.point()); err != nil {
		fail(w, http.StatusInternalServerError, "could not look up the address")
		return
	}
	// A client with several Einsätze has no single flat demand: a form that sends none keeps them all.
	keepSlots := req.CareDemand == nil && len(current.CareSlots) > 1
	if !keepSlots && !sameDemand(current.CareDemand, req.CareDemand) {
		switch err := s.writeFlatCareDemand(r, id, req.CareDemand); {
		case errors.Is(err, errSeveralCareSlots):
			writeGerman(w, http.StatusConflict, map[string]any{"error": severalCareSlotsMessage})
			return
		case err != nil:
			fail(w, http.StatusInternalServerError, "could not update care demand")
			return
		}
	}
	s.audit(r, "update", "client", id, before.withoutPosition(), req.withoutPosition())
	resp := clientResponse{}
	if end != nil && (current.EndDate == nil || !current.EndDate.Equal(*end)) {
		if resp.ContractEnd, err = s.endPlanningAtContractEnd(r, id, *end); err != nil {
			fail(w, http.StatusInternalServerError, "could not end planning at the contract end")
			return
		}
		s.audit(r, "end_planning_at_contract_end", "client", id, nil, resp.ContractEnd)
	}
	resp.Client, _ = s.loadClient(r, id)
	writeJSON(w, http.StatusOK, resp)
}

func (req clientRequest) point() travel.Point { return travel.Point{Lat: req.Lat, Lng: req.Lng} }

// withoutPosition is the request as the audit trail may keep it.
func (req clientRequest) withoutPosition() clientRequest {
	req.Lat, req.Lng = 0, 0
	return req
}

// request converts a stored client back into the shape accepted by PUT.
func (c Client) request() clientRequest {
	req := clientRequest{
		FirstName: c.FirstName, LastName: c.LastName, BirthDate: c.BirthDate.Format(dayLayout),
		CareLevel: c.CareLevel, CareLevelSince: formatOptionalDate(c.CareLevelSince), Street: c.Street, Zip: c.Zip, City: c.City, Lat: c.Lat, Lng: c.Lng,
		Phone: c.Phone, Email: c.Email, BillingMode: c.BillingMode,
		AssignmentSigned: c.AssignmentSigned, BudgetCents: c.BudgetCents,
		VerhinderungBudgetCents: c.VerhinderungBudgetCents, ReliefInUse: c.ReliefInUse, Status: c.Status,
		StartDate: c.StartDate.Format(dayLayout), Notes: c.Notes, CareHints: c.CareHints, Contacts: c.Contacts,
		InsuranceNumber:     c.InsuranceNumber,
		Identifier:          c.Identifier,
		AssignmentValidFrom: formatOptionalDate(c.AssignmentValidFrom), AssignmentValidUntil: formatOptionalDate(c.AssignmentValidUntil),
		SubstituteWanted: c.SubstituteWanted, PreferredEmployeeIDs: c.PreferredEmployeeIDs, ExcludedEmployeeIDs: c.ExcludedEmployeeIDs,
		CareDemand: c.CareDemand.clone(),
	}
	if c.ClientIntake != nil {
		req.ClientIntake = c.ClientIntake.clone()
	}
	if c.PayerID != nil && *c.PayerID != "" {
		payer := *c.PayerID
		req.PayerID = &payer
	}
	if c.EndDate != nil {
		end := c.EndDate.Format(dayLayout)
		req.EndDate = &end
	}
	return req
}

// checkPayer verifies that a client's payer belongs to the tenant and is
// active. A payer the client already has stays valid after deactivation. The
// row stays locked until the client write commits, so deletePayer cannot
// deactivate it in between.
func (s *Server) checkPayer(r *http.Request, payerID *string, currentID string, errs fieldErrors) error {
	if payerID == nil || *payerID == "" || *payerID == currentID {
		return nil
	}
	if !mustUUID(*payerID) {
		errs.add("payerId", "invalid")
		return nil
	}
	var active bool
	err := s.q(r).QueryRow(r.Context(), `SELECT active FROM payers WHERE tenant_id=$1 AND id=$2 FOR SHARE`,
		claimsFrom(r.Context()).TenantID, *payerID).Scan(&active)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		errs.add("payerId", "unknown_reference")
	case err != nil:
		return err
	case !active:
		errs.add("payerId", "inactive")
	}
	return nil
}

// checkWishes verifies that every preferred and excluded employee belongs to
// the tenant. A duplicate on both sides is caught by validateClient, which
// answers 422.
func (s *Server) checkWishes(r *http.Request, req clientRequest, errs fieldErrors) error {
	for _, wish := range []struct {
		field string
		ids   []string
	}{{"preferredEmployeeIds", req.PreferredEmployeeIDs}, {"excludedEmployeeIds", req.ExcludedEmployeeIDs}} {
		unique := make(map[string]bool, len(wish.ids))
		for _, id := range wish.ids {
			if !mustUUID(id) {
				errs.add(wish.field, "invalid")
				continue
			}
			unique[id] = true
		}
		if len(unique) == 0 {
			continue
		}
		var have int
		if err := s.q(r).QueryRow(r.Context(),
			`SELECT count(*) FROM employees WHERE tenant_id=$1 AND id::text = ANY($2)`,
			claimsFrom(r.Context()).TenantID, keysOf(unique)).Scan(&have); err != nil {
			return err
		}
		if have != len(unique) {
			errs.add(wish.field, "unknown_reference")
		}
	}
	return nil
}

func keysOf(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	return out
}

// lockRow takes a row lock on a tenant's record so that concurrent partial
// updates serialize instead of overwriting each other. It answers the request
// and returns false when the record is missing or the lookup fails.
func (s *Server) lockRow(w http.ResponseWriter, r *http.Request, table, id, noun string) bool {
	var found int
	err := s.q(r).QueryRow(r.Context(), `SELECT 1 FROM `+table+` WHERE tenant_id=$1 AND id=$2 FOR UPDATE`,
		claimsFrom(r.Context()).TenantID, id).Scan(&found)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		fail(w, http.StatusNotFound, noun+" not found")
	case err != nil:
		fail(w, http.StatusInternalServerError, "could not load "+noun)
	default:
		return true
	}
	return false
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// loadClient reads one client of the caller's tenant with its budget figures.
// loadStoredClient reads a client with its care slots, as stored.
func (s *Server) loadStoredClient(r *http.Request, id string) (Client, error) {
	item, err := scanClient(s.q(r).QueryRow(r.Context(), clientSelect+" WHERE c.tenant_id=$1 AND c.id=$2", claimsFrom(r.Context()).TenantID, id))
	if err != nil {
		return item, err
	}
	items := []Client{item}
	err = s.attachCareSlots(r, items)
	return items[0], err
}

func (s *Server) loadClient(r *http.Request, id string) (Client, error) {
	item, err := s.loadStoredClient(r, id)
	if err != nil {
		return item, err
	}
	items := []Client{item}
	err = s.attachBudgets(r, items)
	if err != nil {
		return items[0], err
	}
	return clientFor(claimsFrom(r.Context()), items[0]), nil
}

// clientFor drops the substitute wishes for a caller who may not edit clients.
// Field staff and team leads without the right never see whom a client prefers.
func clientFor(c *Caller, item Client) Client {
	if ownOnly(c, "klienten.lesen") {
		item.ClientIntake = nil // health data a client's own login never gets
		item.HasPhoto, item.PhotoVersion = false, ""
		item.Identifier = "" // the office's own free text
	}
	if !can(c, "klienten.bearbeiten") {
		item.CareHints = ""
		item.SubstituteWanted = nil
		item.PreferredEmployeeIDs = nil
		item.ExcludedEmployeeIDs = nil
	}
	return item
}

func scanClient(row interface{ Scan(...any) error }) (Client, error) {
	var item Client
	var contacts, tasks, healthNotes string
	var intake ClientIntake
	err := row.Scan(append([]any{
		&item.ID, &item.FirstName, &item.LastName, &item.BirthDate, &item.CareLevel, &item.CareLevelSince,
		&item.Street, &item.Zip, &item.City, &item.Lat, &item.Lng, &item.PositionStatus, &item.Phone, &item.Email,
		&item.PayerID, &item.PayerName, &item.BillingMode, &item.AssignmentSigned,
		&item.AssignmentValidFrom, &item.AssignmentValidUntil, &item.BudgetCents, &item.VerhinderungBudgetCents, &item.ReliefInUse, &item.Status, &item.StartDate, &item.EndDate,
		&item.Notes, &item.CareHints, &contacts, &item.InsuranceNumber, &item.Identifier, &item.ArchivedAt, &item.AnonymizedAt, &item.PlannedHours, &item.ActualHours,
		&item.SubstituteWanted, &item.PreferredEmployeeIDs, &item.ExcludedEmployeeIDs,
	}, append([]any{&item.HasPhoto, &item.PhotoVersion}, intake.scanTargets(&tasks, &healthNotes)...)...)...)
	if err != nil {
		return item, err
	}
	intake.finish(tasks, healthNotes)
	item.ClientIntake = &intake
	if item.PreferredEmployeeIDs == nil {
		item.PreferredEmployeeIDs = []string{}
	}
	if item.ExcludedEmployeeIDs == nil {
		item.ExcludedEmployeeIDs = []string{}
	}
	_ = json.Unmarshal([]byte(contacts), &item.Contacts)
	if item.Contacts == nil {
		item.Contacts = []Contact{}
	}
	return item, nil
}

// normalize accepts an insurance number in lower case or with surrounding
// spaces, and treats an own budget amount of 0 as none: the app never sends
// the Verhinderungspflege amount, and 0 used to mean "not checked".
func (r *clientRequest) normalize() {
	r.ClientIntake.normalize()
	r.InsuranceNumber = strings.ToUpper(strings.TrimSpace(r.InsuranceNumber))
	r.Identifier = strings.TrimSpace(r.Identifier)
	for _, amount := range []**int{&r.BudgetCents, &r.VerhinderungBudgetCents} {
		if *amount != nil && **amount == 0 {
			*amount = nil
		}
	}
	if r.PreferredEmployeeIDs == nil {
		r.PreferredEmployeeIDs = []string{}
	}
	if r.ExcludedEmployeeIDs == nil {
		r.ExcludedEmployeeIDs = []string{}
	}
}

// settleContractEnd ends a client whose contract ends today or earlier, and
// gives a client set to ended without an end date today's date (or its start,
// if that lies ahead). Dates must be validated first.
func (req *clientRequest) settleContractEnd() {
	now := today()
	switch {
	case req.EndDate != nil && *req.EndDate != "" && *req.EndDate <= now:
		req.Status = "ended"
	case req.Status == "ended" && (req.EndDate == nil || *req.EndDate == ""):
		end := max(now, req.StartDate)
		req.EndDate = &end
	}
}

// maxIdentifierLength matches the check on clients.identifier.
const maxIdentifierLength = 100

const identifierLengthMessage = "Die Kennung darf höchstens 100 Zeichen lang sein"

func validateClient(req clientRequest) fieldErrors {
	errs := fieldErrors{}
	errs.ensure(utf8.RuneCountInString(req.CareHints) <= maxHintLength, "careHints", "too_long")
	errs.ensure(utf8.RuneCountInString(req.Identifier) <= maxIdentifierLength, "identifier", "too_long")
	errs.require("firstName", req.FirstName)
	errs.require("lastName", req.LastName)
	errs.ensure(len(req.FirstName) <= 100, "firstName", "invalid")
	errs.ensure(len(req.LastName) <= 100, "lastName", "invalid")
	if req.BirthDate == "" {
		errs.add("birthDate", "required")
	} else if born, err := parseDate(req.BirthDate); err != nil {
		errs.add("birthDate", "invalid")
	} else if isFutureDay(born) {
		errs.add("birthDate", "future")
	}
	errs.ensure(req.CareLevel >= 0 && req.CareLevel <= 5, "careLevel", "out_of_range")
	errs.ensure(req.InsuranceNumber == "" || insuranceNumberPattern.MatchString(req.InsuranceNumber), "insuranceNumber", "invalid")
	errs.zip("zip", req.Zip)
	errs.email("email", req.Email)
	errs.coordinates("lat", req.Lat, "lng", req.Lng)
	errs.ensure(req.BillingMode == "assignment" || req.BillingMode == "private", "billingMode", "invalid")
	errs.ensure(req.Status == "active" || req.Status == "paused" || req.Status == "ended", "status", "invalid")
	if req.BillingMode == "assignment" {
		errs.ensure(req.AssignmentSigned, "assignmentSigned", "required")
		errs.ensure(req.PayerID != nil && *req.PayerID != "", "payerId", "required")
	}
	errs.ensure(req.BudgetCents == nil || *req.BudgetCents >= 0, "budgetCents", "out_of_range")
	errs.ensure(req.VerhinderungBudgetCents == nil || *req.VerhinderungBudgetCents >= 0, "verhinderungBudgetCents", "out_of_range")
	errs.optionalDate("startDate", req.StartDate)
	if req.EndDate != nil {
		errs.optionalDate("endDate", *req.EndDate)
		if start, end := parseDateOrToday(req.StartDate), parseDateOrToday(*req.EndDate); *req.EndDate != "" && end.Before(start) {
			errs.add("endDate", "out_of_range")
		}
	}
	for _, field := range []struct {
		name  string
		value *string
	}{{"careLevelSince", req.CareLevelSince}, {"assignmentValidFrom", req.AssignmentValidFrom}, {"assignmentValidUntil", req.AssignmentValidUntil}} {
		if field.value != nil {
			errs.optionalDate(field.name, *field.value)
		}
	}
	if from, until := derefString(req.AssignmentValidFrom), derefString(req.AssignmentValidUntil); from != "" && until != "" && until < from {
		errs.add("assignmentValidUntil", "out_of_range")
	}
	for i, contact := range req.Contacts {
		prefix := "contacts[" + itoa(i) + "]."
		errs.require(prefix+"name", contact.Name)
		errs.email(prefix+"email", contact.Email)
		errs.zip(prefix+"zip", contact.Zip)
	}
	if bothWished(req.PreferredEmployeeIDs, req.ExcludedEmployeeIDs) {
		errs.add("excludedEmployeeIds", "duplicate")
	}
	req.CareDemand.validate(errs)
	req.ClientIntake.validate(errs)
	return errs
}

const futureBirthDateMessage = "Das Geburtsdatum darf nicht in der Zukunft liegen"

// failClientValidation answers a broken client payload, with the German wording
// the form shows at the one field whose rule needs explaining.
func failClientValidation(w http.ResponseWriter, errs fieldErrors) {
	messages := map[string]string{}
	if errs["excludedEmployeeIds"] == "duplicate" {
		messages["excludedEmployeeIds"] = "Diese Betreuungskraft ist zugleich als bevorzugt eingetragen."
	}
	if errs["birthDate"] == "future" {
		messages["birthDate"] = futureBirthDateMessage
	}
	if errs["careHints"] == "too_long" {
		messages["careHints"] = hintLengthMessage
	}
	if errs["identifier"] == "too_long" {
		messages["identifier"] = identifierLengthMessage
	}
	for field, message := range careDemandMessages {
		if errs[field] != "" {
			messages[field] = message
		}
	}
	for field, message := range intakeMessages {
		if errs[field] != "" {
			messages[field] = message
		}
	}
	if len(messages) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error": "validation failed", "fields": errs, "messages": messages,
		})
		return
	}
	failValidation(w, errs)
}

// bothWished reports whether one employee is preferred and excluded at once.
func bothWished(preferred, excluded []string) bool {
	seen := make(map[string]bool, len(preferred))
	for _, id := range preferred {
		seen[id] = true
	}
	for _, id := range excluded {
		if seen[id] {
			return true
		}
	}
	return false
}

const employeeSelect = `
	SELECT e.id::text, e.first_name, e.last_name, e.email, e.phone, e.employment_type,
	       e.weekly_hours, e.vacation_days, e.vacation_carryover, e.qualifications::text,
	       e.team, e.location, e.home_address, e.home_lat, e.home_lng, e.geo_status, e.start_date, e.exit_date, e.contract_end, e.active,
	       e.archived_at, e.anonymized_at, e.unavailable_weekdays::int[], e.planning_note, e.max_weekly_hours::float8,
	       COALESCE((SELECT ROUND(SUM(EXTRACT(EPOCH FROM (v.planned_end-v.planned_start))/3600.0))
	                 FROM visits v WHERE v.employee_id=e.id AND v.tenant_id=e.tenant_id
	                 AND v.status IN ('planned','in_progress','completed')
	                 AND v.planned_start >= date_trunc('month', CURRENT_DATE) AND v.planned_start < date_trunc('month', CURRENT_DATE) + interval '1 month'),0),
	       COALESCE((SELECT ROUND(SUM(EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))/3600.0))
	                 FROM visits v WHERE v.employee_id=e.id AND v.tenant_id=e.tenant_id
	                 AND v.status='completed' AND v.actual_end IS NOT NULL
	                 AND v.planned_start >= date_trunc('month', CURRENT_DATE) AND v.planned_start < date_trunc('month', CURRENT_DATE) + interval '1 month'),0)
	FROM employees e`

type employeeRequest struct {
	FirstName         string          `json:"firstName"`
	LastName          string          `json:"lastName"`
	Email             string          `json:"email"`
	Phone             string          `json:"phone"`
	EmploymentType    string          `json:"employmentType"`
	Honorary          *bool           `json:"honorary,omitempty"`
	Minijob           *bool           `json:"minijob,omitempty"`
	WeeklyHours       float64         `json:"weeklyHours"`
	VacationDays      float64         `json:"vacationDays"`
	VacationCarryover float64         `json:"vacationCarryover"`
	Qualifications    []Qualification `json:"qualifications"`
	Team              string          `json:"team"`
	Location          string          `json:"location"`
	HomeAddress       string          `json:"homeAddress"`
	HomeLat           float64         `json:"homeLat,omitzero"`
	HomeLng           float64         `json:"homeLng,omitzero"`
	StartDate         string          `json:"startDate"`
	ExitDate          *string         `json:"exitDate"`
	ContractEnd       *string         `json:"contractEnd"`
	Active            bool            `json:"active"`
	// UnavailableWeekdays, PlanningNote and MaxWeeklyHours steer the planning board.
	UnavailableWeekdays []int    `json:"unavailableWeekdays"`
	PlanningNote        string   `json:"planningNote"`
	MaxWeeklyHours      *float64 `json:"maxWeeklyHours"`
	// Personnel is applied on the stored personnel record. It never enters the audit log.
	Personnel json.RawMessage `json:"personnel,omitempty"`
}

// employeeListFilter is the WHERE clause the employee list and the personnel
// sheet export share: the search text, the team, active or all, and archived.
func employeeListFilter(r *http.Request, tenantID string) ([]string, []any) {
	var (
		where = []string{"e.tenant_id=$1"}
		args  = []any{tenantID}
	)
	if q := strings.TrimSpace(r.URL.Query().Get("query")); q != "" {
		args = append(args, "%"+strings.ToLower(q)+"%")
		where = append(where, "(lower(e.first_name) LIKE $"+itoa(len(args))+" OR lower(e.last_name) LIKE $"+itoa(len(args))+")")
	}
	if team := r.URL.Query().Get("team"); team != "" && team != "all" {
		args = append(args, team)
		where = append(where, "e.team=$"+itoa(len(args)))
	}
	if r.URL.Query().Get("active") != "all" {
		where = append(where, "e.active=true")
	}
	where = append(where, archivedFilter(r, "e"))
	return where, args
}

func (s *Server) listEmployees(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	// Only a tenant-wide grant lists employees; an own-scope caller opens
	// their own record by id.
	if scopeOf(c, "mitarbeitende.lesen") != ScopeAll {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	where, args := employeeListFilter(r, c.TenantID)
	rows, err := s.q(r).Query(r.Context(), employeeSelect+" WHERE "+strings.Join(where, " AND ")+" ORDER BY e.last_name, e.first_name", args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load employees")
		return
	}
	defer rows.Close()
	items := make([]Employee, 0, 48)
	for rows.Next() {
		item, err := scanEmployee(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read employee")
			return
		}
		items = append(items, item)
	}
	rows.Close()
	if err := s.setMonthTargets(r, items); err != nil {
		fail(w, http.StatusInternalServerError, "could not load employees")
		return
	}
	if err := s.setVacationFigures(r, items); err != nil {
		fail(w, http.StatusInternalServerError, "could not load employees")
		return
	}
	if err := s.currentWages(r, items); err != nil {
		fail(w, http.StatusInternalServerError, "could not load employees")
		return
	}
	if err := s.attachPersonnel(r, items); err != nil {
		fail(w, http.StatusInternalServerError, "could not load employees")
		return
	}
	if err := s.attachDocumentInfo(r, items); err != nil {
		fail(w, http.StatusInternalServerError, "could not load employees")
		return
	}
	if r.URL.Query().Get("reminders") == "due" {
		items = slices.DeleteFunc(items, func(e Employee) bool { return len(e.DocumentReminders) == 0 })
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) getEmployee(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !can(c, "mitarbeitende.lesen") || (ownOnly(c, "mitarbeitende.lesen") && c.EmployeeID != id) {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid employee id")
		return
	}
	item, err := s.employeeByID(r, id)
	if err != nil {
		fail(w, http.StatusNotFound, "employee not found")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) createEmployee(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req employeeRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if refusePersonnelWrite(w, r, req.Personnel) {
		return
	}
	fullTime, err := s.fullTimeHours(r)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the full-time hours")
		return
	}
	errs := req.check(fullTime)
	personnel, personnelErrs, perr := preparePersonnel(req.Personnel, Personnel{})
	if perr != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	for field, code := range personnelErrs {
		errs.add(field, code)
	}
	if len(errs) > 0 {
		failEmployeeValidation(w, errs)
		return
	}
	start := parseDateOrToday(req.StartDate)
	exit, _ := parseOptionalDate(req.ExitDate)
	contractEnd, _ := parseOptionalDate(req.ContractEnd)
	quals, _ := json.Marshal(defaultQualifications(req.Qualifications))
	var id string
	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO employees (tenant_id, first_name, last_name, email, phone, employment_type, weekly_hours,
			vacation_days, vacation_carryover, qualifications, team, location, home_address, home_lat, home_lng,
			start_date, exit_date, contract_end, active, unavailable_weekdays, planning_note, max_weekly_hours)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22) RETURNING id::text`,
		c.TenantID, req.FirstName, req.LastName, req.Email, req.Phone, req.EmploymentType, req.WeeklyHours,
		req.VacationDays, req.VacationCarryover, string(quals), req.Team, req.Location, req.HomeAddress,
		req.HomeLat, req.HomeLng, start, exit, contractEnd, req.Active,
		weekdayList(req.UnavailableWeekdays), req.PlanningNote, req.MaxWeeklyHours).Scan(&id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create employee")
		return
	}
	if personnel != nil {
		if err := s.savePersonnel(r, id, req.EmploymentType == "minijob", personnel.before, personnel.after); err != nil {
			fail(w, http.StatusInternalServerError, "could not save the personnel record")
			return
		}
	}
	if err := addressbook.Employee.Refresh(r.Context(), s.q(r), c.TenantID, id, addressbook.Place{}, req.point()); err != nil {
		fail(w, http.StatusInternalServerError, "could not look up the address")
		return
	}
	req.Personnel = nil
	s.audit(r, "create", "employee", id, nil, req.withoutPosition())
	item, _ := s.employeeByID(r, id)
	writeJSON(w, http.StatusCreated, item)
}

// updateEmployee applies the sent fields on top of the stored employee.
func (s *Server) updateEmployee(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "employee not found")
		return
	}
	if !s.lockRow(w, r, "employees", id, "employee") {
		return
	}
	current, err := scanEmployee(s.q(r).QueryRow(r.Context(), employeeSelect+" WHERE e.tenant_id=$1 AND e.id=$2", c.TenantID, id))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load employee")
		return
	}
	if current.ArchivedAt != nil {
		fail(w, http.StatusConflict, "an archived employee is read-only")
		return
	}
	place, err := addressbook.Employee.Load(r.Context(), s.q(r), c.TenantID, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load employee")
		return
	}
	before := current.request()
	req := before
	req.Qualifications = nil // a decoded array must not inherit fields of the stored elements
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if refusePersonnelWrite(w, r, req.Personnel) {
		return
	}
	if req.Qualifications == nil {
		req.Qualifications = current.Qualifications
	}
	fullTime, err := s.fullTimeHours(r)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the full-time hours")
		return
	}
	errs := req.check(fullTime)
	var personnel *preparedPersonnel
	if hasPersonnelBlock(req.Personnel) {
		stored, err := readPersonnel(r.Context(), s.q(r), c.TenantID, []string{id})
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load the personnel record")
			return
		}
		var personnelErrs fieldErrors
		if personnel, personnelErrs, err = preparePersonnel(req.Personnel, *stored[id]); err != nil {
			fail(w, http.StatusBadRequest, "invalid payload")
			return
		}
		for field, code := range personnelErrs {
			errs.add(field, code)
		}
	}
	if len(errs) > 0 {
		failEmployeeValidation(w, errs)
		return
	}
	start := parseDateOrToday(req.StartDate)
	exit, _ := parseOptionalDate(req.ExitDate)
	contractEnd, _ := parseOptionalDate(req.ContractEnd)
	quals, _ := json.Marshal(defaultQualifications(req.Qualifications))
	tag, err := s.q(r).Exec(r.Context(), `
		UPDATE employees SET first_name=$1, last_name=$2, email=$3, phone=$4, employment_type=$5,
			weekly_hours=$6, vacation_days=$7, vacation_carryover=$8, qualifications=$9, team=$10,
			location=$11, home_address=$12, home_lat=$13, home_lng=$14, start_date=$15, exit_date=$16, contract_end=$17, active=$18,
			unavailable_weekdays=$19, planning_note=$20, max_weekly_hours=$21
		WHERE tenant_id=$22 AND id=$23`,
		req.FirstName, req.LastName, req.Email, req.Phone, req.EmploymentType, req.WeeklyHours,
		req.VacationDays, req.VacationCarryover, string(quals), req.Team, req.Location, req.HomeAddress,
		req.HomeLat, req.HomeLng, start, exit, contractEnd, req.Active,
		weekdayList(req.UnavailableWeekdays), req.PlanningNote, req.MaxWeeklyHours, c.TenantID, id)
	if err != nil || tag.RowsAffected() == 0 {
		fail(w, http.StatusInternalServerError, "could not update employee")
		return
	}
	if personnel != nil {
		if err := s.savePersonnel(r, id, req.EmploymentType == "minijob", personnel.before, personnel.after); err != nil {
			fail(w, http.StatusInternalServerError, "could not save the personnel record")
			return
		}
	}
	if err := addressbook.Employee.Refresh(r.Context(), s.q(r), c.TenantID, id, place, req.point()); err != nil {
		fail(w, http.StatusInternalServerError, "could not look up the address")
		return
	}
	req.Personnel = nil
	s.audit(r, "update", "employee", id, before.withoutPosition(), req.withoutPosition())
	resp := employeeResponse{}
	if exit != nil && (current.ExitDate == nil || !current.ExitDate.Equal(*exit)) {
		if resp.ExitPlanning, err = s.endPlanningAtExit(r, id, *exit); err != nil {
			fail(w, http.StatusInternalServerError, "could not end planning at the exit date")
			return
		}
		s.audit(r, "end_planning_at_exit", "employee", id, nil, resp.ExitPlanning)
	}
	resp.Employee, _ = s.employeeByID(r, id)
	writeJSON(w, http.StatusOK, resp)
}

// employeeResponse is a saved employee plus, when the exit date was set or
// moved, what that did to the existing planning.
type employeeResponse struct {
	Employee
	ExitPlanning *ExitPlanning `json:"exitPlanning,omitempty"`
}

// endPlanningAtExit ends the employee's series that run past exit on the exit
// day and counts the planned visits after it that nobody has started or
// invoiced. Those visits stay planned with the employee; the week view flags
// them as needing a substitute.
func (s *Server) endPlanningAtExit(r *http.Request, employeeID string, exit time.Time) (*ExitPlanning, error) {
	tenantID := claimsFrom(r.Context()).TenantID
	tag, err := s.q(r).Exec(r.Context(), `
		UPDATE assignments SET valid_to=$3
		WHERE tenant_id=$1 AND employee_id=$2 AND active=true AND (valid_to IS NULL OR valid_to > $3)`,
		tenantID, employeeID, exit)
	if err != nil {
		return nil, err
	}
	out := &ExitPlanning{SeriesEnded: int(tag.RowsAffected())}
	err = s.q(r).QueryRow(r.Context(), `
		SELECT count(*) FROM visits
		WHERE tenant_id=$1 AND employee_id=$2 AND status='planned' AND actual_start IS NULL AND invoice_id IS NULL
		  AND `+afterExitSQL("planned_start", "$3::date"),
		tenantID, employeeID, exit).Scan(&out.VisitsNeedingSubstitute)
	return out, err
}

func (req employeeRequest) point() travel.Point {
	return travel.Point{Lat: req.HomeLat, Lng: req.HomeLng}
}

// withoutPosition is the request as the audit trail may keep it.
func (req employeeRequest) withoutPosition() employeeRequest {
	req.HomeLat, req.HomeLng = 0, 0
	return req
}

// request converts a stored employee back into the shape accepted by PUT.
func (e Employee) request() employeeRequest {
	return employeeRequest{
		FirstName: e.FirstName, LastName: e.LastName, Email: e.Email, Phone: e.Phone,
		EmploymentType: e.EmploymentType, WeeklyHours: e.WeeklyHours, VacationDays: e.VacationDays,
		VacationCarryover: e.VacationCarryover, Qualifications: e.Qualifications, Team: e.Team,
		Location: e.Location, HomeAddress: e.HomeAddress, HomeLat: e.HomeLat, HomeLng: e.HomeLng,
		StartDate: e.StartDate.Format(dayLayout), ExitDate: formatOptionalDate(e.ExitDate), ContractEnd: formatOptionalDate(e.ContractEnd), Active: e.Active,
		UnavailableWeekdays: e.UnavailableWeekdays, PlanningNote: e.PlanningNote, MaxWeeklyHours: e.MaxWeeklyHours,
	}
}

// employeeByID loads one employee of the caller's tenant with the current
// month's target hours.
func (s *Server) employeeByID(r *http.Request, id string) (Employee, error) {
	item, err := scanEmployee(s.q(r).QueryRow(r.Context(), employeeSelect+" WHERE e.tenant_id=$1 AND e.id=$2",
		claimsFrom(r.Context()).TenantID, id))
	if err != nil {
		return item, err
	}
	items := []Employee{item}
	if err = s.setMonthTargets(r, items); err == nil {
		err = s.setVacationFigures(r, items)
	}
	if err == nil {
		err = s.currentWages(r, items)
	}
	if err == nil {
		err = s.attachPersonnel(r, items)
	}
	if err == nil {
		err = s.attachDocumentInfo(r, items)
	}
	if err == nil {
		err = s.attachContractDecisions(r, items)
	}
	return items[0], err
}

// setMonthTargets sets the current month's target hours and utilization of
// items, pro-rated for start, exit and approved absences as in the
// utilization view.
func (s *Server) setMonthTargets(r *http.Request, items []Employee) error {
	month := parseMonth("")
	absences, err := s.approvedAbsences(r, month)
	if err != nil {
		return err
	}
	c := claimsFrom(r.Context())
	for i := range items {
		e := &items[i]
		var off []period
		if absencesVisible(c, e.Team, e.ID) {
			off = absences[e.ID]
		}
		e.TargetHours = round2(monthlyTarget(e.WeeklyHours, s.targetFactor(), e.StartDate, e.ExitDate, off, month))
		e.Utilization, _ = utilizationStatus(e.ActualHours, e.TargetHours)
	}
	return nil
}

// absencesVisible reports whether the caller may see an employee's absences,
// and so an absence-adjusted target: a team scope only within the own team,
// as in the absence and utilization APIs.
func absencesVisible(c *Caller, team, employeeID string) bool {
	return canManageTeam(c, "abwesenheiten.lesen", team, employeeID)
}

// scanEmployee reads a row of employeeSelect; target hours, utilization and
// the vacation account are left to setMonthTargets and setVacationFigures.
func scanEmployee(row interface{ Scan(...any) error }) (Employee, error) {
	var item Employee
	var quals string
	err := row.Scan(&item.ID, &item.FirstName, &item.LastName, &item.Email, &item.Phone, &item.EmploymentType,
		&item.WeeklyHours, &item.VacationDays, &item.VacationCarryover, &quals, &item.Team, &item.Location,
		&item.HomeAddress, &item.HomeLat, &item.HomeLng, &item.PositionStatus, &item.StartDate, &item.ExitDate, &item.ContractEnd, &item.Active,
		&item.ArchivedAt, &item.AnonymizedAt, &item.UnavailableWeekdays, &item.PlanningNote, &item.MaxWeeklyHours,
		&item.PlannedHours, &item.ActualHours)
	if err != nil {
		return item, err
	}
	item.Honorary, item.Minijob = item.EmploymentType == "honorary", item.EmploymentType == "minijob"
	_ = json.Unmarshal([]byte(quals), &item.Qualifications)
	if item.Qualifications == nil {
		item.Qualifications = []Qualification{}
	}
	if item.UnavailableWeekdays == nil {
		item.UnavailableWeekdays = []int{}
	}
	return item, nil
}

func validateEmployee(req employeeRequest) fieldErrors {
	errs := fieldErrors{}
	errs.require("firstName", req.FirstName)
	errs.require("lastName", req.LastName)
	errs.ensure(len(req.FirstName) <= 100, "firstName", "invalid")
	errs.ensure(len(req.LastName) <= 100, "lastName", "invalid")
	errs.email("email", req.Email)
	minHours := 1.0
	switch req.EmploymentType {
	case "honorary":
		minHours = 0
	case "full_time", "part_time", "minijob":
	default:
		errs.add("employmentType", "invalid")
	}
	errs.ensure(req.WeeklyHours >= minHours && req.WeeklyHours <= 60, "weeklyHours", "out_of_range")
	errs.ensure(req.VacationDays >= 0 && req.VacationDays <= 60, "vacationDays", "out_of_range")
	errs.ensure(req.VacationCarryover >= 0 && req.VacationCarryover <= 60, "vacationCarryover", "out_of_range")
	errs.coordinates("homeLat", req.HomeLat, "homeLng", req.HomeLng)
	errs.optionalDate("startDate", req.StartDate)
	if req.ExitDate != nil && *req.ExitDate != "" {
		exit, err := parseDate(*req.ExitDate)
		errs.ensure(err == nil, "exitDate", "invalid")
		errs.ensure(err != nil || !exit.Before(parseDateOrToday(req.StartDate)), "exitDate", "before_start")
	}
	if req.ContractEnd != nil && *req.ContractEnd != "" {
		end, err := parseDate(*req.ContractEnd)
		errs.ensure(err == nil, "contractEnd", "invalid")
		errs.ensure(err != nil || !end.Before(parseDateOrToday(req.StartDate)), "contractEnd", "before_start")
	}
	validateAvailability(errs, req)
	for i, q := range req.Qualifications {
		prefix := "qualifications[" + itoa(i) + "]."
		errs.require(prefix+"name", q.Name)
		if q.ValidUntil != nil {
			errs.optionalDate(prefix+"validUntil", *q.ValidUntil)
		}
	}
	return errs
}

func parseDate(s string) (time.Time, error) {
	return time.Parse(dayLayout, s)
}

func parseDateOrToday(s string) time.Time {
	if s == "" {
		return truncateDay(time.Now())
	}
	t, err := parseDate(s)
	if err != nil {
		return truncateDay(time.Now())
	}
	return t
}

func truncateDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func parseOptionalDate(s *string) (*time.Time, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	t, err := parseDate(*s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func formatOptionalDate(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(dayLayout)
	return &s
}

func defaultContacts(c []Contact) []Contact {
	if c == nil {
		return []Contact{}
	}
	return c
}

func defaultQualifications(q []Qualification) []Qualification {
	if q == nil {
		return []Qualification{}
	}
	return q
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func round2(v float64) float64 { return math.Round(v*100) / 100 }

type textError string

func (e textError) Error() string { return string(e) }
func errText(s string) error      { return textError(s) }

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
