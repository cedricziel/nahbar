package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"matthias/api/internal/addressbook"
	"matthias/api/internal/csvimport"
)

// importPreviewHandler and importRunHandler answer the two steps of one kind:
// the preview checks without writing, the import writes only when no row failed.
func (s *Server) importPreviewHandler(kindKey string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		kind := importKindByKey(kindKey)
		if !s.importKindAllowed(w, r, kind) {
			return
		}
		var req importRequest
		if err := decodeImport(w, r, &req); err != nil {
			fail(w, http.StatusBadRequest, "invalid payload")
			return
		}
		plan, err := s.planImport(r, kind, req)
		if err != nil {
			s.failImportPlan(w, err)
			return
		}
		writeJSON(w, http.StatusOK, plan.response(req.FileName))
	}
}

func (s *Server) importRunHandler(kindKey string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		kind := importKindByKey(kindKey)
		if !s.importKindAllowed(w, r, kind) {
			return
		}
		var req importRequest
		if err := decodeImport(w, r, &req); err != nil {
			fail(w, http.StatusBadRequest, "invalid payload")
			return
		}
		plan, err := s.planImport(r, kind, req)
		if err != nil {
			s.failImportPlan(w, err)
			return
		}
		if plan.message == "" && len(plan.issues) == 0 {
			result, err := s.commitImport(r, kind, req, plan)
			if errors.Is(err, errImportOutsideTeam) {
				fail(w, http.StatusForbidden, "you may not create logins outside your team")
				return
			}
			if err != nil {
				fail(w, http.StatusInternalServerError, "could not import")
				return
			}
			writeJSON(w, http.StatusOK, result)
			return
		}
		preview := plan.response(req.FileName)
		message := plan.message
		if message == "" {
			message = "Die Datei enthält Fehler. Es wurde nichts importiert."
		}
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error": message, "message": message, "errors": preview.Errors,
			"errorRows": preview.ErrorRows, "missingFields": preview.MissingFields,
			"missingColumns": preview.MissingColumns,
		})
	}
}

func (s *Server) failImportPlan(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errImportWageDenied):
		fail(w, http.StatusForbidden, "not allowed to import wages")
	case errors.Is(err, errImportPresetNotFound):
		fail(w, http.StatusNotFound, "preset not found")
	case errors.Is(err, csvimport.ErrTooLarge), errors.Is(err, csvimport.ErrTooManyRows),
		errors.Is(err, csvimport.ErrNoHeader), errors.Is(err, csvimport.ErrNoDelimiter):
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": err.Error(), "message": err.Error()})
	default:
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": err.Error(), "message": err.Error()})
	}
}

func (p *importPlan) errorRows() int {
	rows := map[int]bool{}
	for _, issue := range p.issues {
		rows[issue.Row] = true
	}
	return len(rows)
}

func (p *importPlan) response(fileName string) importPreview {
	if fileName == "" {
		fileName = "import.csv"
	}
	delimiter := ""
	switch p.table.Delimiter {
	case ',':
		delimiter = ","
	case ';':
		delimiter = ";"
	}
	return importPreview{
		Kind: p.kind.Key, FileName: fileName, Columns: p.table.Columns, Input: p.table.Input,
		Delimiter: delimiter, Sheets: p.table.Sheets, Sheet: p.table.Sheet, Mapping: p.mapping, MissingFields: p.missingFields,
		MissingColumns: p.missingColumns, Message: p.message, Rows: p.preview,
		TotalRows: len(p.table.Rows), ErrorCount: len(p.issues), ErrorRows: p.errorRows(),
		Errors: p.issues,
	}
}

// errImportWageDenied refuses a mapping of wage columns without verguetung.bearbeiten.
var errImportWageDenied = errors.New("import maps wage columns without the right to edit wages")

// errImportOutsideTeam refuses an employee import that would create a login
// outside the caller's access scope.
var errImportOutsideTeam = errors.New("import creates a login outside the caller's team")

func (s *Server) commitImport(r *http.Request, kind *importKind, req importRequest, plan *importPlan) (importResult, error) {
	c := claimsFrom(r.Context())
	result := importResult{Kind: kind.Key, FileName: req.FileName, Errors: []importIssue{}, InvitationLinks: []importLink{}}
	var pending []pendingLinkDelivery
	if kind.Key == "employees" {
		allowed, err := s.importMayCreateLogins(r, plan.employees)
		if err != nil {
			return result, err
		}
		if !allowed {
			return result, errImportOutsideTeam
		}
	}
	switch kind.Key {
	case "clients":
		for _, planned := range plan.clients {
			if err := s.insertImportedClient(r, planned); err != nil {
				return result, err
			}
		}
		result.Imported = len(plan.clients)
	case "employees":
		for _, planned := range plan.employees {
			item, err := s.insertImportedEmployee(r, planned)
			if err != nil {
				return result, err
			}
			pending = append(pending, item)
			result.InvitationLinks = append(result.InvitationLinks, importLink{
				Name: planned.req.FirstName + " " + planned.req.LastName, Email: item.email, ExpiresAt: item.link.ExpiresAt,
			})
		}
		result.Imported = len(plan.employees)
		result.Accounts = len(plan.employees)
	case "assignments":
		for _, planned := range plan.assignments {
			id, err := s.insertAssignment(r, planned.req)
			if err != nil {
				return result, err
			}
			s.ensureVisits(r, c.TenantID, id)
		}
		result.Imported = len(plan.assignments)
	case "payers":
		updated, err := s.commitImportedPayers(r, plan.plannedPayers)
		if err != nil {
			return result, err
		}
		result.Imported, result.Updated = len(plan.plannedPayers), updated
	}
	s.audit(r, "import", kind.Entity, "", nil, map[string]any{
		"fileName": req.FileName, "rows": result.Imported, "kind": kind.Key,
	})
	if len(pending) > 0 {
		if err := s.commitBeforeDelivery(r); err != nil {
			return result, err
		}
		for i, delivery := range s.deliverLinks(r, pending) {
			result.InvitationLinks[i].Delivery = delivery
			if delivery.needsFallback() {
				result.InvitationLinks[i].Token = pending[i].link.Token
			}
		}
	}
	return result, nil
}

// importMayCreateLogins applies the containment createUser uses: the caller
// must reach the imported login, and a team-scoped caller may only create it
// for an employee of their own team. The employee row is not written yet, so a
// non-nil marker stands in for its ID; withinAccessScope reads the team.
func (s *Server) importMayCreateLogins(r *http.Request, employees []plannedEmployee) (bool, error) {
	c := claimsFrom(r.Context())
	catalog, err := s.roleCatalog(r)
	if err != nil {
		return false, err
	}
	for _, planned := range employees {
		marker := ""
		target := UserAccount{Team: planned.req.Team, employeeTeam: planned.req.Team, EmployeeID: &marker}
		if !reachOf(c).contains(target.reach(catalog, []string{"betreuungskraft"})) || !withinAccessScope(c, target) {
			return false, nil
		}
	}
	return true, nil
}

func (s *Server) insertImportedClient(r *http.Request, planned plannedClient) error {
	req := planned.req
	req.settleContractEnd()
	start := parseDateOrToday(req.StartDate)
	end, _ := parseOptionalDate(req.EndDate)
	contacts, _ := json.Marshal(defaultContacts(req.Contacts))
	var id string
	err := s.q(r).QueryRow(r.Context(), `
		INSERT INTO clients (tenant_id, first_name, last_name, birth_date, care_level, street, zip, city, lat, lng,
			phone, email, payer_id, billing_mode, assignment_signed, budget_cents, verhinderung_budget_cents,
			status, start_date, end_date, notes, contacts, insurance_number, assignment_valid_from, assignment_valid_until,
			relief_in_use, identifier, care_level_since)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28)
		RETURNING id::text`,
		claimsFrom(r.Context()).TenantID, req.FirstName, req.LastName, req.BirthDate, req.CareLevel, req.Street,
		req.Zip, req.City, req.Lat, req.Lng, req.Phone, req.Email, req.PayerID, req.BillingMode, req.AssignmentSigned,
		req.BudgetCents, req.VerhinderungBudgetCents, req.Status, start, end, req.Notes, string(contacts),
		req.InsuranceNumber, nilIfEmpty(derefString(req.AssignmentValidFrom)), nilIfEmpty(derefString(req.AssignmentValidUntil)),
		req.ReliefInUse, req.Identifier, nilIfEmpty(derefString(req.CareLevelSince))).Scan(&id)
	if err != nil {
		return err
	}
	if err := addressbook.Client.Refresh(r.Context(), s.q(r), claimsFrom(r.Context()).TenantID, id, addressbook.Place{}, req.point()); err != nil {
		return err
	}
	if planned.rest2026 != nil {
		if _, err := s.storeBudgetAdjustment(r, id, budgetAdjustmentRequest{Kind: "carry_over", Fund: "entlastung",
			Year: 2027, AmountCents: *planned.rest2026, Note: "Aus dem Kundenimport"}, nil); err != nil {
			return err
		}
	}
	// The demand of an imported row is its "Einsatz 1".
	return s.writeFlatCareDemand(r, id, req.CareDemand)
}

func (s *Server) insertImportedEmployee(r *http.Request, planned plannedEmployee) (pendingLinkDelivery, error) {
	req := planned.req
	c := claimsFrom(r.Context())
	start := parseDateOrToday(req.StartDate)
	exit, _ := parseOptionalDate(req.ExitDate)
	contractEnd, _ := parseOptionalDate(req.ContractEnd)
	quals, _ := json.Marshal(defaultQualifications(req.Qualifications))
	var employeeID string
	err := s.q(r).QueryRow(r.Context(), `
		INSERT INTO employees (tenant_id, first_name, last_name, email, phone, employment_type, weekly_hours,
			vacation_days, vacation_carryover, qualifications, team, location, home_address, home_lat, home_lng,
			start_date, exit_date, contract_end, active)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19) RETURNING id::text`,
		c.TenantID, req.FirstName, req.LastName, req.Email, req.Phone, req.EmploymentType, req.WeeklyHours,
		req.VacationDays, req.VacationCarryover, string(quals), req.Team, req.Location, req.HomeAddress,
		req.HomeLat, req.HomeLng, start, exit, contractEnd, req.Active).Scan(&employeeID)
	if err != nil {
		return pendingLinkDelivery{}, err
	}
	if err := addressbook.Employee.Refresh(r.Context(), s.q(r), c.TenantID, employeeID, addressbook.Place{}, req.point()); err != nil {
		return pendingLinkDelivery{}, err
	}
	if w := planned.wage; w != nil {
		if _, err := s.q(r).Exec(r.Context(), `
			INSERT INTO employee_wages (tenant_id, employee_id, valid_from, hourly_cents, allowance_45b_cents, monthly_cents)
			VALUES ($1,$2,$3,$4,$5,$6)`, c.TenantID, employeeID, w.validFrom, w.hourly, w.allowance, w.monthly); err != nil {
			return pendingLinkDelivery{}, err
		}
	}
	name := req.FirstName + " " + req.LastName
	var userID string
	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO users (tenant_id, email, name, role, team, employee_id)
		VALUES ($1,$2,$3,'field',$4,$5) RETURNING id::text`,
		c.TenantID, req.Email, name, req.Team, employeeID).Scan(&userID)
	if err != nil {
		return pendingLinkDelivery{}, err
	}
	if err := s.writeRoles(r, userID, []string{"betreuungskraft"}); err != nil {
		return pendingLinkDelivery{}, err
	}
	link, err := s.issuePasswordLink(r, userID, "invite")
	if err != nil {
		return pendingLinkDelivery{}, err
	}
	return pendingLinkDelivery{userID: userID, email: req.Email, phone: req.Phone, link: link}, nil
}
