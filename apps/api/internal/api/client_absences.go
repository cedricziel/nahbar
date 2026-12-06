package api

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// Planned absences of clients (openspec change "kundenabwesenheiten"): while a
// client is away, her planned visits are suspended and their carers told.

// absenceStatusReason is what a suspended visit says about itself.
const absenceStatusReason = "Kunde abwesend"

var clientAbsenceReasons = map[string]bool{"urlaub": true, "krankenhaus": true, "reha": true, "sonstiges": true}

type ClientAbsence struct {
	ID        string    `json:"id"`
	ClientID  string    `json:"clientId"`
	StartDate string    `json:"startDate"`
	EndDate   string    `json:"endDate"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"createdAt"`
}

type clientAbsenceRequest struct {
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	Reason    string `json:"reason"`
}

// UndecidedVisit is a visit of the absence that began or begins today and so
// is left to the office to cancel with a reason.
type UndecidedVisit struct {
	ID           string    `json:"id"`
	PlannedStart time.Time `json:"plannedStart"`
}

type clientAbsenceResult struct {
	Absence         ClientAbsence    `json:"absence"`
	SuspendedCount  int              `json:"suspendedCount"`
	UndecidedVisits []UndecidedVisit `json:"undecidedVisits"`
}

const clientAbsenceSelect = `
	SELECT id::text, client_id::text, to_char(start_date,'YYYY-MM-DD'), to_char(end_date,'YYYY-MM-DD'), reason, created_at
	FROM client_absences`

func scanClientAbsence(row interface{ Scan(...any) error }) (ClientAbsence, error) {
	var a ClientAbsence
	err := row.Scan(&a.ID, &a.ClientID, &a.StartDate, &a.EndDate, &a.Reason, &a.CreatedAt)
	return a, err
}

func (s *Server) listClientAbsences(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	clientID := chi.URLParam(r, "id")
	if !mustUUID(clientID) || !s.clientExists(r, clientID) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	rows, err := s.q(r).Query(r.Context(), clientAbsenceSelect+` WHERE tenant_id=$1 AND client_id=$2 ORDER BY start_date DESC, id`,
		c.TenantID, clientID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load absences")
		return
	}
	defer rows.Close()
	items := make([]ClientAbsence, 0, 4)
	for rows.Next() {
		a, err := scanClientAbsence(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load absences")
			return
		}
		items = append(items, a)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) createClientAbsence(w http.ResponseWriter, r *http.Request) {
	var req clientAbsenceRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	result, refusal := s.env(r).createClientAbsence(chi.URLParam(r, "id"), req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

// serviceDayStart is the start of the calendar day of d's date in the service's
// time zone.
func serviceDayStart(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, serviceLocation)
}

// startOfTomorrow ends today in the service's time zone: visits from then on
// are suspended by an absence, earlier ones are left to the office.
func startOfTomorrow() time.Time {
	return serviceDayStart(time.Now().In(serviceLocation).AddDate(0, 0, 1))
}

func validateClientAbsence(req clientAbsenceRequest) (start, end time.Time, fields fieldErrors) {
	fields = fieldErrors{}
	var err1, err2 error
	start, err1 = parseDate(req.StartDate)
	end, err2 = parseDate(req.EndDate)
	fields.ensure(err1 == nil, "startDate", "invalid")
	fields.ensure(err2 == nil, "endDate", "invalid")
	fields.ensure(clientAbsenceReasons[req.Reason], "reason", "invalid")
	if err1 == nil && err2 == nil {
		fields.ensure(!end.Before(start), "endDate", "invalid")
		fields.ensure(!serviceDayStart(end).AddDate(0, 0, 1).Before(startOfTomorrow()), "endDate", "out_of_range")
	}
	return start, end, fields
}

func refuseClientAbsenceFields(fields fieldErrors) *actionError {
	return &actionError{Status: http.StatusUnprocessableEntity, Body: map[string]any{
		"error":  "Bitte Beginn, Ende und Grund prüfen. Das Ende darf nicht vor dem Beginn und nicht vor heute liegen.",
		"fields": fields,
	}}
}

// createClientAbsence records the absence and suspends the client's planned
// visits that begin in it after today. Visits of today and earlier days come
// back as undecided. A carer whose published visits were suspended gets one
// notice, which names no reason.
func (e actionEnv) createClientAbsence(clientID string, req clientAbsenceRequest) (clientAbsenceResult, *actionError) {
	c := e.Claims
	start, end, fields := validateClientAbsence(req)
	if len(fields) > 0 {
		return clientAbsenceResult{}, refuseClientAbsenceFields(fields)
	}
	if !mustUUID(clientID) {
		return clientAbsenceResult{}, refuse(http.StatusNotFound, "client not found")
	}
	var clientName string
	err := e.Q.QueryRow(e.Ctx, `
		SELECT first_name || ' ' || last_name FROM clients
		WHERE tenant_id=$1 AND id=$2 AND archived_at IS NULL FOR UPDATE`, c.TenantID, clientID).Scan(&clientName)
	if errors.Is(err, pgx.ErrNoRows) {
		return clientAbsenceResult{}, refuse(http.StatusNotFound, "client not found")
	}
	if err != nil {
		return clientAbsenceResult{}, refuse(http.StatusInternalServerError, "could not load client")
	}

	var existing [2]time.Time
	err = e.Q.QueryRow(e.Ctx, `
		SELECT start_date, end_date FROM client_absences
		WHERE tenant_id=$1 AND client_id=$2 AND start_date <= $4 AND end_date >= $3
		ORDER BY start_date LIMIT 1`, c.TenantID, clientID, start, end).Scan(&existing[0], &existing[1])
	if err == nil {
		return clientAbsenceResult{}, &actionError{Status: http.StatusConflict, Body: map[string]any{
			"error": fmt.Sprintf("Für diesen Kunden besteht bereits eine Abwesenheit vom %s bis %s, die sich überschneidet.",
				existing[0].Format("02.01.2006"), existing[1].Format("02.01.2006")),
			"reason": "overlap",
		}}
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return clientAbsenceResult{}, refuse(http.StatusInternalServerError, "could not check absences")
	}

	visits, refusal := e.plannedVisitsBetween(clientID, serviceDayStart(start), serviceDayStart(end).AddDate(0, 0, 1))
	if refusal != nil {
		return clientAbsenceResult{}, refusal
	}
	cutoff := startOfTomorrow()
	var suspended []absentVisit
	result := clientAbsenceResult{UndecidedVisits: []UndecidedVisit{}}
	for _, v := range visits {
		if !canManageTeam(c, "dienstplan.bearbeiten", v.team, v.employeeID) {
			return clientAbsenceResult{}, refuse(http.StatusForbidden, "client has visits of another team")
		}
		if v.plannedStart.Before(cutoff) {
			result.UndecidedVisits = append(result.UndecidedVisits, UndecidedVisit{ID: v.id, PlannedStart: v.plannedStart})
		} else {
			suspended = append(suspended, v)
		}
	}

	absence, err := scanClientAbsence(e.Q.QueryRow(e.Ctx, `
		INSERT INTO client_absences (tenant_id, client_id, start_date, end_date, reason, created_by)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id::text, client_id::text, to_char(start_date,'YYYY-MM-DD'), to_char(end_date,'YYYY-MM-DD'), reason, created_at`,
		c.TenantID, clientID, start, end, req.Reason, c.UserID))
	if err != nil {
		return clientAbsenceResult{}, refuse(http.StatusInternalServerError, "could not save absence")
	}
	result.Absence, result.SuspendedCount = absence, len(suspended)
	if len(suspended) > 0 {
		if err := e.suspendVisits(suspended); err != nil {
			return clientAbsenceResult{}, refuse(http.StatusInternalServerError, "could not suspend visits")
		}
		if err := e.notifyAbsence(clientName, start, end, suspended); err != nil {
			return clientAbsenceResult{}, refuse(http.StatusInternalServerError, "could not notify the employees")
		}
	}
	e.audit("create", "client_absence", absence.ID, nil, map[string]any{
		"clientId": clientID, "startDate": req.StartDate, "endDate": req.EndDate, "reason": req.Reason,
		"suspended": len(suspended), "undecided": len(result.UndecidedVisits)})
	return result, nil
}

type absentVisit struct {
	id, employeeID, team string
	plannedStart         time.Time
	published            bool
}

// plannedVisitsBetween locks the client's planned visits that start from
// (inclusive) until (exclusive), oldest first.
func (e actionEnv) plannedVisitsBetween(clientID string, from, until time.Time) ([]absentVisit, *actionError) {
	rows, err := e.Q.Query(e.Ctx, `
		SELECT v.id::text, v.employee_id::text, e.team, v.planned_start, v.published_at IS NOT NULL
		FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.client_id=$2 AND v.status='planned' AND v.planned_start >= $3 AND v.planned_start < $4
		ORDER BY v.planned_start, v.id FOR UPDATE OF v`, e.Claims.TenantID, clientID, from, until)
	if err != nil {
		return nil, refuse(http.StatusInternalServerError, "could not load visits")
	}
	defer rows.Close()
	var out []absentVisit
	for rows.Next() {
		var v absentVisit
		if err := rows.Scan(&v.id, &v.employeeID, &v.team, &v.plannedStart, &v.published); err != nil {
			return nil, refuse(http.StatusInternalServerError, "could not load visits")
		}
		out = append(out, v)
	}
	if rows.Err() != nil {
		return nil, refuse(http.StatusInternalServerError, "could not load visits")
	}
	return out, nil
}

func (e actionEnv) suspendVisits(visits []absentVisit) error {
	ids := make([]string, len(visits))
	for i, v := range visits {
		ids[i] = v.id
	}
	_, err := e.Q.Exec(e.Ctx, `
		UPDATE visits SET status='cancelled', status_reason=$3, cancelled_by='absence', cancelled_at=now(), short_notice=false
		WHERE tenant_id=$1 AND id = ANY($2::uuid[])`, e.Claims.TenantID, ids, absenceStatusReason)
	return err
}

// notifyAbsence gives each carer of a published suspended visit one notice.
func (e actionEnv) notifyAbsence(clientName string, start, end time.Time, visits []absentVisit) error {
	type carer struct {
		count int
		first string
	}
	byEmployee := map[string]*carer{}
	var order []string
	for _, v := range visits {
		if !v.published {
			continue
		}
		if byEmployee[v.employeeID] == nil {
			byEmployee[v.employeeID] = &carer{first: v.id}
			order = append(order, v.employeeID)
		}
		byEmployee[v.employeeID].count++
	}
	sort.Strings(order)
	for _, id := range order {
		n := byEmployee[id]
		what := fmt.Sprintf("%d Einsätze entfallen", n.count)
		if n.count == 1 {
			what = "1 Einsatz entfällt"
		}
		text := fmt.Sprintf("%s ist vom %s bis %s abwesend, %s", clientName, start.Format("02.01."), end.Format("02.01."), what)
		if err := e.notifyEmployee(id, noticeVisitsSuspended, text, n.first); err != nil {
			return err
		}
	}
	return nil
}

// absenceSpan is the time of one absence: from its first moment to its end,
// exclusive.
type absenceSpan struct{ from, until time.Time }

// absenceSpans lists the client's absences that touch the days from to to.
func (e actionEnv) absenceSpans(clientID string, from, to time.Time) ([]absenceSpan, error) {
	rows, err := e.Q.Query(e.Ctx, `
		SELECT start_date, end_date FROM client_absences
		WHERE tenant_id=$1 AND client_id=$2 AND start_date <= $4 AND end_date >= $3`, e.Claims.TenantID, clientID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var spans []absenceSpan
	for rows.Next() {
		var start, end time.Time
		if err := rows.Scan(&start, &end); err != nil {
			return nil, err
		}
		spans = append(spans, absenceSpan{serviceDayStart(start), serviceDayStart(end).AddDate(0, 0, 1)})
	}
	return spans, rows.Err()
}

// suspendedByAbsence reports whether a visit starting at start falls into one
// of the spans after the end of today.
func suspendedByAbsence(spans []absenceSpan, start time.Time) bool {
	if start.Before(startOfTomorrow()) {
		return false
	}
	for _, s := range spans {
		if !start.Before(s.from) && start.Before(s.until) {
			return true
		}
	}
	return false
}
