package api

import (
	"errors"
	"net/http"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// Care demand slots (openspec change "bedarf-einsaetze"): the care demand of a
// client is one to four slots, "Einsatz 1" to "Einsatz 4", each with its own
// rhythm, duration, service and number of carers, optionally a start time or
// time window and a regular carer. In the spec a slot is a "Bedarfseinsatz",
// because "Einsatz" is already the single visit of the roster.

const (
	maxCareSlots     = 4
	maxCareSlotLabel = 40
	slotTimeLayout   = "15:04"
)

// CareSlot is one slot of the care demand. The rhythm, duration, service and
// carers are those of CareDemand. TimeFrom alone is a start time; with TimeTo
// it is a window in which a series may start. EmployeeID is the regular
// carer; the name and whether the carer is still active only appear in answers.
type CareSlot struct {
	ID             string  `json:"id"`
	Position       int     `json:"position"`
	Label          string  `json:"label"`
	TimeFrom       *string `json:"timeFrom"`
	TimeTo         *string `json:"timeTo"`
	EmployeeID     *string `json:"employeeId"`
	EmployeeName   *string `json:"employeeName,omitempty"`
	EmployeeActive *bool   `json:"employeeActive,omitempty"`
	CareDemand
}

const careSlotColumns = `s.id::text, s.client_id::text, s.position, s.label, to_char(s.time_from, 'HH24:MI'), to_char(s.time_to, 'HH24:MI'),
	s.employee_id::text, e.first_name || ' ' || e.last_name, e.active,
	s.care_visits, s.care_interval_weeks, s.care_minutes, s.care_staff,
	s.care_service_type_id::text, st.name, st.active,
	s.care_pattern, s.care_weekdays, s.care_daily_kind, s.care_interval_days, s.care_month_ordinal, s.care_weekday, s.care_skip_holidays`

const careSlotFrom = `
	FROM client_care_slots s
	LEFT JOIN employees e ON e.tenant_id=s.tenant_id AND e.id=s.employee_id
	LEFT JOIN service_types st ON st.tenant_id=s.tenant_id AND st.id=s.care_service_type_id`

// scanCareSlot reads a row of careSlotColumns and returns it with its client.
func scanCareSlot(row interface{ Scan(...any) error }) (CareSlot, string, error) {
	var (
		slot    CareSlot
		client  string
		pattern careDemandRead
	)
	err := row.Scan(append([]any{
		&slot.ID, &client, &slot.Position, &slot.Label, &slot.TimeFrom, &slot.TimeTo,
		&slot.EmployeeID, &slot.EmployeeName, &slot.EmployeeActive,
		&slot.Visits, &slot.IntervalWeeks, &slot.Minutes, &slot.Staff,
		&slot.ServiceTypeID, &slot.ServiceTypeName, &slot.ServiceTypeActive,
	}, pattern.targets()...)...)
	if err != nil {
		return slot, client, err
	}
	pattern.apply(&slot.CareDemand)
	slot.settle()
	return slot, client, nil
}

// careSlotsOf reads the slots of the clients by position, grouped by client.
func (s *Server) careSlotsOf(r *http.Request, clientIDs ...string) (map[string][]CareSlot, error) {
	rows, err := s.q(r).Query(r.Context(), `SELECT `+careSlotColumns+careSlotFrom+`
		WHERE s.tenant_id=$1 AND s.client_id = ANY($2::text[]::uuid[]) ORDER BY s.client_id, s.position`,
		claimsFrom(r.Context()).TenantID, clientIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	slots := map[string][]CareSlot{}
	for rows.Next() {
		slot, client, err := scanCareSlot(rows)
		if err != nil {
			return nil, err
		}
		slots[client] = append(slots[client], slot)
	}
	return slots, rows.Err()
}

// attachCareSlots gives every client its slots. careDemand stays the demand of
// the first slot for app versions and tools that know one demand per client.
func (s *Server) attachCareSlots(r *http.Request, items []Client) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]string, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}
	slots, err := s.careSlotsOf(r, ids...)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].CareSlots = slots[items[i].ID]
		if items[i].CareSlots == nil {
			items[i].CareSlots = []CareSlot{}
			continue
		}
		items[i].CareDemand = items[i].CareSlots[0].CareDemand.orNil()
	}
	return nil
}

// settle puts the demand in the form the API shows: two carers or one, and
// the weekly pattern as the empty one.
func (d *CareDemand) settle() {
	d.Staff = d.staff()
	if d.Pattern == patternWeekly {
		d.Pattern = ""
	}
}

var careSlotMessages = map[string]string{
	"careSlot.limit":      "Ein Kunde hat höchstens vier Einsätze",
	"careSlot.time":       "Das Zeitfenster muss vor seinem Ende beginnen",
	"careSlot.employeeId": "Diese Betreuungskraft kann nicht Stammkraft sein",
}

var careSlotLabelMessages = map[string]string{
	"required":  "Bitte eine Bezeichnung angeben",
	"too_long":  "Die Bezeichnung darf höchstens 40 Zeichen lang sein",
	"duplicate": "Diese Bezeichnung gibt es bei diesem Kunden schon",
}

// failCareSlotValidation answers a slot that cannot be saved with the German
// wording of the broken rule.
func failCareSlotValidation(w http.ResponseWriter, errs fieldErrors) {
	messages := map[string]string{}
	for field, message := range careSlotMessages {
		if errs[field] != "" {
			messages[field] = message
		}
	}
	if code := errs["careSlot.label"]; code != "" {
		messages["careSlot.label"] = careSlotLabelMessages[code]
	}
	if code := errs["careSlot.time"]; code == "format" {
		messages["careSlot.time"] = "Die Zeit muss als HH:MM angegeben werden"
	}
	for field, message := range careDemandMessages {
		if errs[field] != "" {
			messages[field] = message
		}
	}
	writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "validation failed", "fields": errs, "messages": messages})
}

// careSlotTimes reads the time of a slot: both empty, a start time, or a window
// that starts before it ends. Times are kept as "HH:MM".
func careSlotTimes(from, to *string, errs fieldErrors) (*string, *string) {
	norm := func(v *string) *string {
		if v == nil || strings.TrimSpace(*v) == "" {
			return nil
		}
		t, err := time.Parse(slotTimeLayout, strings.TrimSpace(*v))
		if err != nil {
			errs.add("careSlot.time", "format")
			return nil
		}
		text := t.Format(slotTimeLayout)
		return &text
	}
	from, to = norm(from), norm(to)
	switch {
	case to != nil && from == nil, from != nil && to != nil && *from >= *to:
		errs.add("careSlot.time", "window")
	}
	return from, to
}

// checkRegularCarer accepts an active carer of the tenant whom the client has
// not excluded, or the one already stored, who may have left since.
func (s *Server) checkRegularCarer(r *http.Request, clientID string, id, stored *string, errs fieldErrors) error {
	if id == nil {
		return nil
	}
	if stored != nil && *stored == *id {
		return nil
	}
	if !mustUUID(*id) {
		errs.add("careSlot.employeeId", "invalid")
		return nil
	}
	var ok bool
	err := s.q(r).QueryRow(r.Context(), `
		SELECT EXISTS (SELECT 1 FROM employees e
			WHERE e.tenant_id=$1 AND e.id=$2 AND e.active AND e.archived_at IS NULL
			  AND NOT ($2::uuid = ANY(COALESCE((SELECT c.excluded_employee_ids FROM clients c WHERE c.tenant_id=$1 AND c.id=$3), '{}'))))`,
		claimsFrom(r.Context()).TenantID, *id, clientID).Scan(&ok)
	if err == nil && !ok {
		errs.add("careSlot.employeeId", "invalid")
	}
	return err
}

// careSlotWriteColumns are the columns a slot write sets besides the pattern
// ones, in the order of writeArgs.
const careSlotWriteColumns = `label, time_from, time_to, employee_id, care_visits, care_interval_weeks, care_minutes, care_staff, care_service_type_id`

func (s CareSlot) writeArgs() []any {
	return append([]any{s.Label, s.TimeFrom, s.TimeTo, s.EmployeeID, s.Visits, s.IntervalWeeks, s.Minutes, s.staff(), s.ServiceTypeID},
		s.patternArgs()...)
}

// careSlotInput decodes and checks the slot of a request for a client. kept is
// the stored slot of an update. It answers the problem itself and reports false.
func (s *Server) careSlotInput(w http.ResponseWriter, r *http.Request, clientID string, kept *CareSlot, others []CareSlot) (CareSlot, bool) {
	in := CareSlot{}
	if kept != nil {
		in = *kept
		in.CareDemand = CareDemand{}
		if demand := kept.CareDemand.clone(); demand != nil {
			in.CareDemand = *demand
		}
	}
	if err := decode(r, &in); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return in, false
	}
	errs := fieldErrors{}
	in.Label = strings.TrimSpace(in.Label)
	switch n := utf8.RuneCountInString(in.Label); {
	case n == 0:
		errs.add("careSlot.label", "required")
	case n > maxCareSlotLabel:
		errs.add("careSlot.label", "too_long")
	}
	for _, other := range others {
		if kept == nil || other.ID != kept.ID {
			if strings.EqualFold(other.Label, in.Label) {
				errs.add("careSlot.label", "duplicate")
			}
		}
	}
	in.TimeFrom, in.TimeTo = careSlotTimes(in.TimeFrom, in.TimeTo, errs)
	in.CareDemand.validate(errs)
	var storedDemand *CareDemand
	var storedCarer *string
	if kept != nil {
		storedDemand, storedCarer = &kept.CareDemand, kept.EmployeeID
	}
	if err := s.checkServiceType(r, &in.CareDemand, storedDemand, errs); err != nil {
		fail(w, http.StatusInternalServerError, "could not check service type")
		return in, false
	}
	if err := s.checkRegularCarer(r, clientID, in.EmployeeID, storedCarer, errs); err != nil {
		fail(w, http.StatusInternalServerError, "could not check regular carer")
		return in, false
	}
	if len(errs) > 0 {
		failCareSlotValidation(w, errs)
		return in, false
	}
	in.settle()
	return in, true
}

// careSlotClient locks the client of a slot route and answers when it does not
// exist, is archived or the caller may not see it.
func (s *Server) careSlotClient(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "client not found")
		return "", false
	}
	if !s.lockRow(w, r, "clients", id, "client") {
		return "", false
	}
	var archived bool
	err := s.q(r).QueryRow(r.Context(), `SELECT archived_at IS NOT NULL FROM clients WHERE tenant_id=$1 AND id=$2`,
		claimsFrom(r.Context()).TenantID, id).Scan(&archived)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		fail(w, http.StatusNotFound, "client not found")
		return "", false
	case err != nil:
		fail(w, http.StatusInternalServerError, "could not load client")
		return "", false
	case archived:
		fail(w, http.StatusConflict, "an archived client is read-only")
		return "", false
	}
	return id, true
}

func (s *Server) readCareSlot(r *http.Request, clientID, slotID string) (CareSlot, error) {
	slot, _, err := scanCareSlot(s.q(r).QueryRow(r.Context(), `SELECT `+careSlotColumns+careSlotFrom+`
		WHERE s.tenant_id=$1 AND s.client_id=$2 AND s.id=$3`, claimsFrom(r.Context()).TenantID, clientID, slotID))
	return slot, err
}

// createCareSlot adds a slot at the smallest free position, up to four.
func (s *Server) createCareSlot(w http.ResponseWriter, r *http.Request) {
	clientID, ok := s.careSlotClient(w, r)
	if !ok {
		return
	}
	slots, err := s.careSlotsOf(r, clientID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load care demand")
		return
	}
	existing := slots[clientID]
	position := 0
	for candidate := 1; candidate <= maxCareSlots && position == 0; candidate++ {
		taken := false
		for _, slot := range existing {
			taken = taken || slot.Position == candidate
		}
		if !taken {
			position = candidate
		}
	}
	if position == 0 {
		failCareSlotValidation(w, fieldErrors{"careSlot.limit": "too_many"})
		return
	}
	in, ok := s.careSlotInput(w, r, clientID, &CareSlot{Label: "Einsatz " + itoa(position), Position: position}, existing)
	if !ok {
		return
	}
	var id string
	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO client_care_slots (tenant_id, client_id, position, `+careSlotWriteColumns+`, `+careDemandPatternColumns+`)
		VALUES ($1, $2, $3, $4, $5::text::time, $6::text::time, $7, $8, $9, $10, $11, $12,
			$13::text, $14::smallint[], $15::text, $16::smallint, $17::smallint, $18::smallint, $19::boolean)
		RETURNING id::text`,
		append([]any{claimsFrom(r.Context()).TenantID, clientID, position}, in.writeArgs()...)...).Scan(&id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create care slot")
		return
	}
	created, err := s.readCareSlot(r, clientID, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load care slot")
		return
	}
	s.audit(r, "create_care_slot", "client", clientID, nil, map[string]any{"careSlot": created})
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) updateCareSlot(w http.ResponseWriter, r *http.Request) {
	clientID, ok := s.careSlotClient(w, r)
	if !ok {
		return
	}
	slotID := chi.URLParam(r, "slotId")
	slots, err := s.careSlotsOf(r, clientID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load care demand")
		return
	}
	var kept *CareSlot
	for i := range slots[clientID] {
		if slots[clientID][i].ID == slotID {
			kept = &slots[clientID][i]
		}
	}
	if kept == nil {
		fail(w, http.StatusNotFound, "care slot not found")
		return
	}
	in, ok := s.careSlotInput(w, r, clientID, kept, slots[clientID])
	if !ok {
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `
		UPDATE client_care_slots SET label=$4, time_from=$5::text::time, time_to=$6::text::time, employee_id=$7,
			care_visits=$8, care_interval_weeks=$9, care_minutes=$10, care_staff=$11, care_service_type_id=$12,
			(`+careDemandPatternColumns+`) = ($13::text, $14::smallint[], $15::text, $16::smallint, $17::smallint, $18::smallint, $19::boolean)
		WHERE tenant_id=$1 AND client_id=$2 AND id=$3`,
		append([]any{claimsFrom(r.Context()).TenantID, clientID, slotID}, in.writeArgs()...)...); err != nil {
		fail(w, http.StatusInternalServerError, "could not update care slot")
		return
	}
	updated, err := s.readCareSlot(r, clientID, slotID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load care slot")
		return
	}
	s.audit(r, "update_care_slot", "client", clientID, map[string]any{"careSlot": kept}, map[string]any{"careSlot": updated})
	writeJSON(w, http.StatusOK, updated)
}

// deleteCareSlot removes a slot. Series linked to it keep running and belong
// to no slot any more.
func (s *Server) deleteCareSlot(w http.ResponseWriter, r *http.Request) {
	clientID, ok := s.careSlotClient(w, r)
	if !ok {
		return
	}
	slotID := chi.URLParam(r, "slotId")
	if !mustUUID(slotID) {
		fail(w, http.StatusNotFound, "care slot not found")
		return
	}
	kept, err := s.readCareSlot(r, clientID, slotID)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "care slot not found")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load care slot")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `DELETE FROM client_care_slots WHERE tenant_id=$1 AND client_id=$2 AND id=$3`,
		claimsFrom(r.Context()).TenantID, clientID, slotID); err != nil {
		fail(w, http.StatusInternalServerError, "could not delete care slot")
		return
	}
	s.audit(r, "delete_care_slot", "client", clientID, map[string]any{"careSlot": kept}, nil)
	w.WriteHeader(http.StatusNoContent)
}

var errSeveralCareSlots = errors.New("the client has several care slots")

const severalCareSlotsMessage = "Bitte die Einsätze einzeln bearbeiten"

// sameDemand reports whether two demands say the same, ignoring what only
// answers carry.
func sameDemand(a, b *CareDemand) bool {
	return reflect.DeepEqual(a.clone(), b.clone())
}

// writeFlatCareDemand sets the demand of a client that knows one demand: it
// becomes the demand of its only slot, which it creates as "Einsatz 1" if
// needed, and nil removes that slot. Time, regular carer and label of the slot
// stay. With several slots it refuses, because it cannot tell which one is meant.
func (s *Server) writeFlatCareDemand(r *http.Request, clientID string, demand *CareDemand) error {
	slots, err := s.careSlotsOf(r, clientID)
	if err != nil {
		return err
	}
	tenant := claimsFrom(r.Context()).TenantID
	demand = demand.clone()
	switch existing := slots[clientID]; {
	case len(existing) > 1:
		return errSeveralCareSlots
	case len(existing) == 1 && demand == nil:
		_, err = s.q(r).Exec(r.Context(), `DELETE FROM client_care_slots WHERE tenant_id=$1 AND id=$2`, tenant, existing[0].ID)
	case len(existing) == 1:
		_, err = s.q(r).Exec(r.Context(), `
			UPDATE client_care_slots SET care_visits=$3, care_interval_weeks=$4, care_minutes=$5, care_staff=$6, care_service_type_id=$7,
				(`+careDemandPatternColumns+`) = ($8::text, $9::smallint[], $10::text, $11::smallint, $12::smallint, $13::smallint, $14::boolean)
			WHERE tenant_id=$1 AND id=$2`,
			append([]any{tenant, existing[0].ID, demand.Visits, demand.IntervalWeeks, demand.Minutes, demand.staff(), demand.ServiceTypeID},
				demand.patternArgs()...)...)
	case demand != nil:
		_, err = s.q(r).Exec(r.Context(), `
			INSERT INTO client_care_slots (tenant_id, client_id, position, label, care_visits, care_interval_weeks, care_minutes, care_staff,
				care_service_type_id, `+careDemandPatternColumns+`)
			VALUES ($1, $2, 1, 'Einsatz 1', $3, $4, $5, $6, $7, $8::text, $9::smallint[], $10::text, $11::smallint, $12::smallint, $13::smallint, $14::boolean)`,
			append([]any{tenant, clientID, demand.Visits, demand.IntervalWeeks, demand.Minutes, demand.staff(), demand.ServiceTypeID},
				demand.patternArgs()...)...)
	}
	return err
}

const foreignCareSlotMessage = "Dieser Einsatz gehört zu einem anderen Kunden"

// careSlotOfClient answers 422 unless the slot of the series, when it has one,
// is a slot of the series' own client.
func (s *Server) careSlotOfClient(w http.ResponseWriter, r *http.Request, req assignmentRequest) bool {
	if req.CareSlotID == nil || *req.CareSlotID == "" {
		return true
	}
	ok := mustUUID(*req.CareSlotID) && mustUUID(req.ClientID)
	if ok {
		err := s.q(r).QueryRow(r.Context(), `
			SELECT EXISTS (SELECT 1 FROM client_care_slots WHERE tenant_id=$1 AND id=$2::uuid AND client_id=$3::uuid)`,
			claimsFrom(r.Context()).TenantID, *req.CareSlotID, req.ClientID).Scan(&ok)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check care slot")
			return false
		}
	}
	if !ok {
		writeGerman(w, http.StatusUnprocessableEntity, map[string]any{"error": foreignCareSlotMessage})
	}
	return ok
}
