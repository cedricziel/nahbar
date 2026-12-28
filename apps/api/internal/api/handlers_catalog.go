package api

import (
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/db"
	"matthias/api/internal/fieldcheck"
)

// Leistungskatalog and Kostenträger: the reference data behind visits and invoices.

// baseVersionDay dates the first price version of a service type, so that
// every visit date resolves to a price.
const baseVersionDay = "2000-01-01"

var serviceCategories = map[string]bool{
	"einzelbetreuung": true, "gruppenbetreuung": true, "hauswirtschaft": true, "begleitung": true,
	"entlastung": true, "individuelle_hilfe": true, "verhinderungspflege": true,
}

// payerTypes are the kinds of payer with the labels the app shows for them.
var payerTypes = []struct{ key, label string }{
	{"pflegekasse", "Pflegekasse"}, {"private_insurance", "Private Pflegeversicherung"},
	{"social_welfare", "Sozialamt"}, {"municipality", "Kommune"},
	{"self_payer", "Selbstzahler"}, {"other", "Sonstiger"},
}

func isPayerType(value string) bool {
	for _, known := range payerTypes {
		if known.key == value {
			return true
		}
	}
	return false
}

// isPublicPayerType reports statutory payers (Pflegekasse, Sozialamt,
// Kommune). They cannot be charged dunning fees.
func isPublicPayerType(payerType string) bool {
	switch payerType {
	case "pflegekasse", "social_welfare", "municipality":
		return true
	}
	return false
}

// serviceTypeSelect expects the tenant as $1 and the pricing day as $2.
const serviceTypeSelect = `
	SELECT s.id::text, s.code, s.name, s.category, service_price_at(s.id, $2::date), s.unit, s.active,
	       COALESCE((SELECT to_char(max(v.valid_from), 'YYYY-MM-DD') FROM service_price_versions v
	                 WHERE v.service_type_id=s.id AND v.valid_from <= $2::date), ''),
	       n.price_cents, to_char(n.valid_from, 'YYYY-MM-DD'),
	       s.billing_unit, s.addon_service_type_id::text, ad.name
	FROM service_types s
	LEFT JOIN service_types ad ON ad.id=s.addon_service_type_id AND ad.tenant_id=s.tenant_id
	LEFT JOIN LATERAL (
		SELECT v.price_cents, v.valid_from FROM service_price_versions v
		WHERE v.service_type_id=s.id AND v.valid_from > $2::date ORDER BY v.valid_from LIMIT 1
	) n ON true`

type serviceTypeRequest struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	Unit       string `json:"unit"`
	PriceCents int    `json:"priceCents"`
	ValidFrom  string `json:"validFrom"`
	Active     *bool  `json:"active"`
	// BillingUnit is "minutes" (the default) or "per_visit"; left out on an
	// update it stays as it is.
	BillingUnit string `json:"billingUnit"`
	// AddonServiceTypeID is the flat service every billed visit of a service
	// by time triggers once; null removes it, leaving it out on an update keeps it.
	AddonServiceTypeID json.RawMessage `json:"addonServiceTypeId"`
}

type payerRequest struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	IKNumber string `json:"ikNumber"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Street   string `json:"street"`
	Zip      string `json:"zip"`
	City     string `json:"city"`
	Active   *bool  `json:"active"`
	// Left out, the following stay as they are.
	Notes           *string                `json:"notes"`
	Contacts        *[]PayerContact        `json:"contacts"`
	PaymentTermDays optionalDays           `json:"paymentTermDays"`
	Budgets         map[string]PayerBudget `json:"budgets"`
}

func scanServiceType(row interface{ Scan(...any) error }) (ServiceType, error) {
	var item ServiceType
	err := row.Scan(&item.ID, &item.Code, &item.Name, &item.Category, &item.PriceCents, &item.Unit,
		&item.Active, &item.ValidFrom, &item.NextPriceCents, &item.NextValidFrom,
		&item.BillingUnit, &item.AddonServiceTypeID, &item.AddonServiceTypeName)
	return item, err
}

func (s *Server) loadServiceType(r *http.Request, id, asOf string) (ServiceType, error) {
	return scanServiceType(s.q(r).QueryRow(r.Context(),
		serviceTypeSelect+" WHERE s.tenant_id=$1 AND s.id=$3", claimsFrom(r.Context()).TenantID, asOf, id))
}

func (s *Server) listServiceTypes(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	asOf := today()
	if q := r.URL.Query().Get("asOf"); q != "" {
		if _, err := parseDate(q); err != nil {
			fail(w, http.StatusBadRequest, "asOf must be a date (YYYY-MM-DD)")
			return
		}
		asOf = q
	}
	rows, err := s.q(r).Query(r.Context(), serviceTypeSelect+" WHERE s.tenant_id=$1 ORDER BY s.category, s.name", c.TenantID, asOf)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load service types")
		return
	}
	defer rows.Close()
	items := make([]ServiceType, 0, 12)
	for rows.Next() {
		item, err := scanServiceType(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read service type")
			return
		}
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func validateServiceType(req serviceTypeRequest) fieldErrors {
	errs := fieldErrors{}
	errs.require("code", req.Code)
	errs.ensure(len(req.Code) <= 20, "code", "invalid")
	errs.require("name", req.Name)
	errs.ensure(len(req.Name) <= 100, "name", "invalid")
	errs.ensure(serviceCategories[req.Category], "category", "invalid")
	errs.require("unit", req.Unit)
	errs.ensure(len(req.Unit) <= 20, "unit", "invalid")
	errs.ensure(req.PriceCents >= 0, "priceCents", "out_of_range")
	errs.optionalDate("validFrom", req.ValidFrom)
	return errs
}

func (r *serviceTypeRequest) normalize() {
	r.Code = strings.TrimSpace(r.Code)
	r.Name = strings.TrimSpace(r.Name)
	r.Unit = strings.TrimSpace(r.Unit)
	if r.Unit == "" {
		r.Unit = "hour"
	}
}

// Messages of the catalog fields whose rule needs explaining.
const (
	addonMessage = "Als Zusatzleistung ist nur eine aktive Leistung möglich, die pauschal je Einsatz abgerechnet wird " +
		"und selbst keine Zusatzleistung hat. Eine Zusatzleistung hat nur eine Leistung nach Zeit."
	billingUnitMessage = "Diese Leistung ist bei einer anderen als Zusatzleistung eingetragen und muss pauschal je Einsatz bleiben."
)

func failCatalogValidation(w http.ResponseWriter, errs fieldErrors) {
	messages := map[string]string{}
	if errs["addonServiceTypeId"] != "" {
		messages["addonServiceTypeId"] = addonMessage
	}
	if errs["billingUnit"] == "in_use" {
		messages["billingUnit"] = billingUnitMessage
	}
	if len(messages) == 0 {
		failValidation(w, errs)
		return
	}
	writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "validation failed", "fields": errs, "messages": messages})
}

// resolveBilling reads the billing unit and the add-on of a catalog request.
// selfID is empty for a new service; currentUnit and currentAddon are what
// an update leaves alone when the request does not mention them. It refuses
// an unknown unit, an add-on that is not an active flat service of the tenant
// without add-on of its own, an add-on on a flat service, and, for an
// existing service, the change to "by time" while another service names it.
func (s *Server) resolveBilling(r *http.Request, selfID, currentUnit string, currentAddon *string, req serviceTypeRequest) (string, *string, fieldErrors) {
	errs := fieldErrors{}
	unit := req.BillingUnit
	if unit == "" {
		unit = currentUnit
	}
	if unit != "minutes" && unit != "per_visit" {
		errs.add("billingUnit", "invalid")
		return unit, nil, errs
	}
	addon := currentAddon
	if len(req.AddonServiceTypeID) > 0 {
		addon = nil
		var named *string
		if err := json.Unmarshal(req.AddonServiceTypeID, &named); err != nil {
			errs.add("addonServiceTypeId", "invalid")
			return unit, nil, errs
		}
		if named != nil && *named != "" {
			addon = named
		}
	}
	c := claimsFrom(r.Context())
	if addon != nil {
		var ok bool
		if !mustUUID(*addon) || *addon == selfID || unit != "minutes" {
			errs.add("addonServiceTypeId", "invalid")
		} else if err := s.q(r).QueryRow(r.Context(), `
			SELECT EXISTS(SELECT 1 FROM service_types WHERE tenant_id=$1 AND id=$2 AND active
			              AND billing_unit='per_visit' AND addon_service_type_id IS NULL)`,
			c.TenantID, *addon).Scan(&ok); err != nil || !ok {
			errs.add("addonServiceTypeId", "invalid")
		}
	}
	if selfID != "" && unit == "minutes" {
		var named bool
		if err := s.q(r).QueryRow(r.Context(), `
			SELECT EXISTS(SELECT 1 FROM service_types WHERE tenant_id=$1 AND addon_service_type_id=$2)`,
			c.TenantID, selfID).Scan(&named); err == nil && named {
			errs.add("billingUnit", "in_use")
		}
	}
	if len(errs) > 0 {
		return unit, nil, errs
	}
	return unit, addon, errs
}

func isUniqueViolation(err error) bool { return db.IsUniqueViolation(err) }

func (s *Server) createServiceType(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req serviceTypeRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	req.normalize()
	if errs := validateServiceType(req); len(errs) > 0 {
		failValidation(w, errs)
		return
	}
	unit, addon, errs := s.resolveBilling(r, "", "minutes", nil, req)
	if len(errs) > 0 {
		failCatalogValidation(w, errs)
		return
	}
	validFrom := parseDateOrToday(req.ValidFrom).Format(dayLayout)
	active := req.Active == nil || *req.Active
	var id string
	err := s.q(r).QueryRow(r.Context(), `
		INSERT INTO service_types (tenant_id, code, name, category, price_cents, unit, active, billing_unit, addon_service_type_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9::uuid) RETURNING id::text`,
		c.TenantID, req.Code, req.Name, req.Category, req.PriceCents, req.Unit, active, unit, addon).Scan(&id)
	if err != nil {
		if isUniqueViolation(err) {
			failConflict(w, "code", "duplicate")
			return
		}
		fail(w, http.StatusInternalServerError, "could not create service type")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `
		INSERT INTO service_price_versions (tenant_id, service_type_id, price_cents, valid_from)
		VALUES ($1,$2,$3,$4::date)`, c.TenantID, id, req.PriceCents, validFrom); err != nil {
		fail(w, http.StatusInternalServerError, "could not record price")
		return
	}
	s.audit(r, "create", "service_type", id, nil, req)
	item, _ := s.loadServiceType(r, id, today())
	writeJSON(w, http.StatusCreated, item)
}

// updateServiceType changes catalogue data. A price differing from the one
// valid on validFrom adds a price version; earlier versions, and with them
// the prices already stored on visits, stay untouched.
func (s *Server) updateServiceType(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "service type not found")
		return
	}
	today := today()
	before, err := s.loadServiceType(r, id, today)
	if err != nil {
		fail(w, http.StatusNotFound, "service type not found")
		return
	}
	var req serviceTypeRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	req.normalize()
	if errs := validateServiceType(req); len(errs) > 0 {
		failValidation(w, errs)
		return
	}
	unit, addon, errs := s.resolveBilling(r, id, before.BillingUnit, before.AddonServiceTypeID, req)
	if len(errs) > 0 {
		failCatalogValidation(w, errs)
		return
	}
	validFrom := parseDateOrToday(req.ValidFrom).Format(dayLayout)

	// Catalogue entries created before price versions existed get their base version first.
	if _, err := s.q(r).Exec(r.Context(), `
		INSERT INTO service_price_versions (tenant_id, service_type_id, price_cents, valid_from)
		SELECT s.tenant_id, s.id, s.price_cents, $3::date FROM service_types s
		WHERE s.tenant_id=$1 AND s.id=$2
		  AND NOT EXISTS (SELECT 1 FROM service_price_versions v WHERE v.service_type_id=s.id)`,
		c.TenantID, id, baseVersionDay); err != nil {
		fail(w, http.StatusInternalServerError, "could not record price")
		return
	}
	var effective int
	if err := s.q(r).QueryRow(r.Context(), `SELECT service_price_at($1, $2::date)`, id, validFrom).Scan(&effective); err != nil {
		fail(w, http.StatusInternalServerError, "could not read price")
		return
	}
	if req.PriceCents != effective {
		if _, err := s.q(r).Exec(r.Context(), `
			INSERT INTO service_price_versions (tenant_id, service_type_id, price_cents, valid_from)
			VALUES ($1,$2,$3,$4::date)
			ON CONFLICT (service_type_id, valid_from) DO UPDATE SET price_cents=EXCLUDED.price_cents`,
			c.TenantID, id, req.PriceCents, validFrom); err != nil {
			fail(w, http.StatusInternalServerError, "could not record price")
			return
		}
	}
	_, err = s.q(r).Exec(r.Context(), `
		UPDATE service_types SET code=$1, name=$2, category=$3, unit=$4, active=COALESCE($5, active),
			price_cents=service_price_at(id, CURRENT_DATE), billing_unit=$8, addon_service_type_id=$9::uuid
		WHERE tenant_id=$6 AND id=$7`,
		req.Code, req.Name, req.Category, req.Unit, req.Active, c.TenantID, id, unit, addon)
	if err != nil {
		if isUniqueViolation(err) {
			failConflict(w, "code", "duplicate")
			return
		}
		fail(w, http.StatusInternalServerError, "could not update service type")
		return
	}
	s.audit(r, "update", "service_type", id, before, req)
	item, _ := s.loadServiceType(r, id, today)
	writeJSON(w, http.StatusOK, item)
}

// deleteServiceType removes unused catalogue entries and deactivates those
// that visits, assignments or invoice lines still reference.
func (s *Server) deleteServiceType(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "service type not found")
		return
	}
	var referenced bool
	err := s.q(r).QueryRow(r.Context(), `
		SELECT EXISTS(SELECT 1 FROM assignments WHERE tenant_id=$1 AND service_type_id=$2)
		    OR EXISTS(SELECT 1 FROM visits WHERE tenant_id=$1 AND service_type_id=$2)
		    OR EXISTS(SELECT 1 FROM invoice_lines WHERE tenant_id=$1 AND service_type_id=$2)`,
		c.TenantID, id).Scan(&referenced)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not check service type")
		return
	}
	s.removeOrDeactivate(w, r, "service_type", "service_types", id, referenced)
}

func (s *Server) removeOrDeactivate(w http.ResponseWriter, r *http.Request, entity, table, id string, referenced bool) {
	c := claimsFrom(r.Context())
	label := strings.ReplaceAll(entity, "_", " ")
	statement, result := `DELETE FROM `+table+` WHERE tenant_id=$1 AND id=$2`, "deleted"
	if referenced {
		statement, result = `UPDATE `+table+` SET active=false WHERE tenant_id=$1 AND id=$2`, "deactivated"
	}
	tag, err := s.q(r).Exec(r.Context(), statement, c.TenantID, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not remove "+label)
		return
	}
	if tag.RowsAffected() == 0 {
		fail(w, http.StatusNotFound, label+" not found")
		return
	}
	s.audit(r, result, entity, id, nil, nil)
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "result": result})
}

const payerSelect = `
	SELECT id::text, name, type, ik_number, email, phone, street, zip, city, active FROM payers`

func scanPayer(row interface{ Scan(...any) error }) (Payer, error) {
	var item Payer
	err := row.Scan(&item.ID, &item.Name, &item.Type, &item.IKNumber, &item.Email, &item.Phone,
		&item.Street, &item.Zip, &item.City, &item.Active)
	return item, err
}

func (s *Server) listPayers(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	rows, err := s.q(r).Query(r.Context(), payerSelect+` WHERE tenant_id=$1 ORDER BY name`, c.TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load payers")
		return
	}
	defer rows.Close()
	items := make([]Payer, 0, 12)
	for rows.Next() {
		item, err := scanPayer(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read payer")
			return
		}
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// validatePayer checks the payer fields; an IK number that did not change
// is not re-checked, so payers stored before the format check stay editable.
func validatePayer(req Payer, currentIK string) fieldErrors {
	errs := fieldErrors{}
	errs.require("name", req.Name)
	errs.ensure(len(req.Name) <= 150, "name", "invalid")
	errs.ensure(isPayerType(req.Type), "type", "invalid")
	errs.ensure(req.IKNumber == "" || req.IKNumber == currentIK || fieldcheck.IK.MatchString(req.IKNumber), "ikNumber", "invalid")
	errs.email("email", req.Email)
	errs.zip("zip", req.Zip)
	return errs
}

// getPayer answers a payer with its contacts and budgets. Contacts are for the
// office: a login that reaches only its own clients gets nothing.
func (s *Server) getPayer(w http.ResponseWriter, r *http.Request) {
	if scopeOf(claimsFrom(r.Context()), "klienten.lesen") != ScopeAll {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "payer not found")
		return
	}
	payer, err := s.loadPayer(r, id)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "payer not found")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load payer")
		return
	}
	writeJSON(w, http.StatusOK, payer)
}

func (s *Server) createPayer(w http.ResponseWriter, r *http.Request) {
	s.writePayer(w, r, newPayerDetail(), "create", http.StatusCreated)
}

func (s *Server) updatePayer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "payer not found")
		return
	}
	before, err := s.loadPayer(r, id)
	if err != nil {
		fail(w, http.StatusNotFound, "payer not found")
		return
	}
	s.writePayer(w, r, before, "update", http.StatusOK)
}

func (s *Server) writePayer(w http.ResponseWriter, r *http.Request, before PayerDetail, action string, status int) {
	var req payerRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	payer := before
	payer.Budgets = maps.Clone(before.Budgets)
	payer.apply(req)
	errs, err := s.payerErrors(r, payer, before, req.Budgets)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not check payer")
		return
	}
	if len(errs) > 0 {
		failValidation(w, errs)
		return
	}
	id, err := s.storePayer(r, payer)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not store payer")
		return
	}
	var prior any
	if action == "update" {
		prior = before
	}
	s.audit(r, action, "payer", id, prior, payer)
	stored, err := s.loadPayer(r, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load payer")
		return
	}
	writeJSON(w, status, stored)
}

// deletePayer removes an unused payer. One that clients, invoices or another
// payer's budgets refer to can only be deactivated.
func (s *Server) deletePayer(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "payer not found")
		return
	}
	// The lock holds back a client or invoice that is about to refer to it.
	if _, err := s.q(r).Exec(r.Context(), `SELECT 1 FROM payers WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, c.TenantID, id); err != nil {
		fail(w, http.StatusInternalServerError, "could not check payer")
		return
	}
	var referenced bool
	err := s.q(r).QueryRow(r.Context(), `
		SELECT EXISTS(SELECT 1 FROM clients WHERE tenant_id=$1 AND payer_id=$2)
		    OR EXISTS(SELECT 1 FROM invoices WHERE tenant_id=$1 AND payer_id=$2)`,
		c.TenantID, id).Scan(&referenced)
	if err == nil && !referenced {
		referenced, err = s.payerIsRecipient(r, id, "")
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not check payer")
		return
	}
	if referenced {
		fail(w, http.StatusConflict, "payer is in use")
		return
	}
	s.removeOrDeactivate(w, r, "payer", "payers", id, false)
}
