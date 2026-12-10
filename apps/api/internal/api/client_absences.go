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

// noticeVisitsResumed tells a carer that suspended visits take place again.
const noticeVisitsResumed = "visits_resumed"

// maxAbsenceMonths is the longest an absence may last, so a typo in the year
// cannot suspend a client's visits for years.
const maxAbsenceMonths = 6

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

// clientAbsenceResult is what capturing, changing or lifting an absence did to
// the client's visits.
type clientAbsenceResult struct {
	Absence         ClientAbsence    `json:"absence"`
	SuspendedCount  int              `json:"suspendedCount"`
	ReinstatedCount int              `json:"reinstatedCount"`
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

func (s *Server) updateClientAbsence(w http.ResponseWriter, r *http.Request) {
	var req clientAbsenceRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	result, refusal := s.env(r).changeClientAbsence(chi.URLParam(r, "id"), chi.URLParam(r, "absenceId"), &req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) deleteClientAbsence(w http.ResponseWriter, r *http.Request) {
	result, refusal := s.env(r).changeClientAbsence(chi.URLParam(r, "id"), chi.URLParam(r, "absenceId"), nil)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// serviceDayStart is the start of the calendar day of d's date in the server's
// time zone.
func serviceDayStart(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.Local)
}

// startOfTomorrow ends today in the server's time zone: visits from then on
// are suspended by an absence, earlier ones are left to the office.
func startOfTomorrow() time.Time {
	return serviceDayStart(time.Now().AddDate(0, 0, 1))
}

// validateClientAbsence checks a captured absence. A change may end before
// today: that is how the office records that the client came back.
func validateClientAbsence(req clientAbsenceRequest, change bool) (start, end time.Time, fields fieldErrors) {
	fields = fieldErrors{}
	var err1, err2 error
	start, err1 = parseDate(req.StartDate)
	end, err2 = parseDate(req.EndDate)
	fields.ensure(err1 == nil, "startDate", "invalid")
	fields.ensure(err2 == nil, "endDate", "invalid")
	fields.ensure(clientAbsenceReasons[req.Reason], "reason", "invalid")
	if err1 == nil && err2 == nil {
		fields.ensure(!end.Before(start), "endDate", "invalid")
		fields.ensure(change || !serviceDayStart(end).AddDate(0, 0, 1).Before(startOfTomorrow()), "endDate", "out_of_range")
		fields.ensure(!end.After(start.AddDate(0, maxAbsenceMonths, 0)), "endDate", "too_long")
	}
	return start, end, fields
}

func refuseClientAbsenceFields(fields fieldErrors) *actionError {
	message := "Bitte Beginn, Ende und Grund prüfen. Das Ende darf nicht vor dem Beginn und beim Erfassen nicht vor heute liegen."
	if fields["endDate"] == "too_long" {
		message = fmt.Sprintf("Eine Abwesenheit darf höchstens %d Monate dauern. Bitte das Ende prüfen.", maxAbsenceMonths)
	}
	return &actionError{Status: http.StatusUnprocessableEntity, Body: map[string]any{"error": message, "fields": fields}}
}

// lockClient locks the client's row against a concurrent capture, change or
// series run, and returns her name. It answers 404 for an archived client.
func (e actionEnv) lockClient(clientID string) (string, *actionError) {
	if !mustUUID(clientID) {
		return "", refuse(http.StatusNotFound, "client not found")
	}
	var name string
	err := e.Q.QueryRow(e.Ctx, `
		SELECT first_name || ' ' || last_name FROM clients
		WHERE tenant_id=$1 AND id=$2 AND archived_at IS NULL FOR UPDATE`, e.Claims.TenantID, clientID).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", refuse(http.StatusNotFound, "client not found")
	}
	if err != nil {
		return "", refuse(http.StatusInternalServerError, "could not load client")
	}
	return name, nil
}

// overlapRefusal is the 409 for an absence that meets another one of the
// client, or nil. except is the absence being changed.
func (e actionEnv) overlapRefusal(clientID, except string, start, end time.Time) *actionError {
	var existing [2]time.Time
	err := e.Q.QueryRow(e.Ctx, `
		SELECT start_date, end_date FROM client_absences
		WHERE tenant_id=$1 AND client_id=$2 AND start_date <= $4 AND end_date >= $3 AND id::text <> $5
		ORDER BY start_date LIMIT 1`, e.Claims.TenantID, clientID, start, end, except).Scan(&existing[0], &existing[1])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return refuse(http.StatusInternalServerError, "could not check absences")
	}
	return &actionError{Status: http.StatusConflict, Body: map[string]any{
		"error": fmt.Sprintf("Für diesen Kunden besteht bereits eine Abwesenheit vom %s bis %s, die sich überschneidet.",
			existing[0].Format("02.01.2006"), existing[1].Format("02.01.2006")),
		"reason": "overlap",
	}}
}

// createClientAbsence records the absence and suspends the client's planned
// visits that begin in it after today. Visits of today and earlier days come
// back as undecided. A carer whose published visits were suspended gets one
// notice, which names no reason.
func (e actionEnv) createClientAbsence(clientID string, req clientAbsenceRequest) (clientAbsenceResult, *actionError) {
	c := e.Claims
	start, end, fields := validateClientAbsence(req, false)
	if len(fields) > 0 {
		return clientAbsenceResult{}, refuseClientAbsenceFields(fields)
	}
	clientName, refusal := e.lockClient(clientID)
	if refusal != nil {
		return clientAbsenceResult{}, refusal
	}
	if refusal := e.overlapRefusal(clientID, "", start, end); refusal != nil {
		return clientAbsenceResult{}, refusal
	}
	result := clientAbsenceResult{UndecidedVisits: []UndecidedVisit{}}
	suspended, refusal := e.visitsToSuspend(clientID, start, end, &result)
	if refusal != nil {
		return clientAbsenceResult{}, refusal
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
	if refusal := e.suspendAndNotify(clientName, start, end, suspended); refusal != nil {
		return clientAbsenceResult{}, refusal
	}
	e.audit("create", "client_absence", absence.ID, nil, map[string]any{
		"clientId": clientID, "startDate": req.StartDate, "endDate": req.EndDate, "reason": req.Reason,
		"suspended": len(suspended), "undecided": len(result.UndecidedVisits)})
	return result, nil
}

// changeClientAbsence changes the absence to req, or lifts it for a nil req.
// Visits the new span now covers are suspended like those of a capture. Visits
// this absence suspended and no absence covers any longer are planned again,
// unless they have begun or lie in a month already released for billing; the
// visits another absence or the office cancelled stay cancelled. A carer whose
// published visits were planned again gets one notice.
func (e actionEnv) changeClientAbsence(clientID, absenceID string, req *clientAbsenceRequest) (clientAbsenceResult, *actionError) {
	c := e.Claims
	var (
		start, end time.Time
		fields     fieldErrors
	)
	if req != nil {
		if start, end, fields = validateClientAbsence(*req, true); len(fields) > 0 {
			return clientAbsenceResult{}, refuseClientAbsenceFields(fields)
		}
	}
	clientName, refusal := e.lockClient(clientID)
	if refusal != nil {
		return clientAbsenceResult{}, refusal
	}
	if !mustUUID(absenceID) {
		return clientAbsenceResult{}, refuse(http.StatusNotFound, "absence not found")
	}
	before, err := scanClientAbsence(e.Q.QueryRow(e.Ctx, clientAbsenceSelect+`
		WHERE tenant_id=$1 AND client_id=$2 AND id=$3 FOR UPDATE`, c.TenantID, clientID, absenceID))
	if errors.Is(err, pgx.ErrNoRows) {
		return clientAbsenceResult{}, refuse(http.StatusNotFound, "absence not found")
	}
	if err != nil {
		return clientAbsenceResult{}, refuse(http.StatusInternalServerError, "could not load absence")
	}
	oldStart, _ := parseDate(before.StartDate)
	oldEnd, _ := parseDate(before.EndDate)

	result := clientAbsenceResult{Absence: before, UndecidedVisits: []UndecidedVisit{}}
	var suspended []absentVisit
	if req != nil {
		if refusal := e.overlapRefusal(clientID, absenceID, start, end); refusal != nil {
			return clientAbsenceResult{}, refusal
		}
		if suspended, refusal = e.visitsToSuspend(clientID, start, end, &result); refusal != nil {
			return clientAbsenceResult{}, refusal
		}
		result.Absence, err = scanClientAbsence(e.Q.QueryRow(e.Ctx, `
			UPDATE client_absences SET start_date=$4, end_date=$5, reason=$6
			WHERE tenant_id=$1 AND client_id=$2 AND id=$3
			RETURNING id::text, client_id::text, to_char(start_date,'YYYY-MM-DD'), to_char(end_date,'YYYY-MM-DD'), reason, created_at`,
			c.TenantID, clientID, absenceID, start, end, req.Reason))
	} else {
		_, err = e.Q.Exec(e.Ctx, `DELETE FROM client_absences WHERE tenant_id=$1 AND client_id=$2 AND id=$3`,
			c.TenantID, clientID, absenceID)
	}
	if err != nil {
		return clientAbsenceResult{}, refuse(http.StatusInternalServerError, "could not save absence")
	}
	result.SuspendedCount = len(suspended)
	if refusal := e.suspendAndNotify(clientName, start, end, suspended); refusal != nil {
		return clientAbsenceResult{}, refusal
	}

	reinstated, refusal := e.reinstateVisits(clientID, clientName, oldStart, oldEnd)
	if refusal != nil {
		return clientAbsenceResult{}, refusal
	}
	result.ReinstatedCount = reinstated

	if req == nil {
		e.audit("delete", "client_absence", absenceID, map[string]any{
			"clientId": clientID, "startDate": before.StartDate, "endDate": before.EndDate, "reason": before.Reason},
			map[string]any{"clientId": clientID, "reinstated": reinstated})
		return result, nil
	}
	e.audit("update", "client_absence", absenceID,
		map[string]any{"clientId": clientID, "startDate": before.StartDate, "endDate": before.EndDate, "reason": before.Reason},
		map[string]any{"clientId": clientID, "startDate": req.StartDate, "endDate": req.EndDate, "reason": req.Reason,
			"suspended": len(suspended), "reinstated": reinstated, "undecided": len(result.UndecidedVisits)})
	return result, nil
}

// visitsToSuspend locks the client's planned visits in start to end and splits
// them: those from tomorrow on are returned, those of today and earlier are
// added to result.UndecidedVisits. It refuses with 403 when one of them is
// beyond the caller's team.
func (e actionEnv) visitsToSuspend(clientID string, start, end time.Time, result *clientAbsenceResult) ([]absentVisit, *actionError) {
	visits, refusal := e.visitsBetween("planned", clientID, serviceDayStart(start), serviceDayStart(end).AddDate(0, 0, 1))
	if refusal != nil {
		return nil, refusal
	}
	cutoff := startOfTomorrow()
	var suspended []absentVisit
	for _, v := range visits {
		if !canManageTeam(e.Claims, "dienstplan.bearbeiten", v.team, v.employeeID) {
			return nil, refuse(http.StatusForbidden, "client has visits of another team")
		}
		if v.plannedStart.Before(cutoff) {
			result.UndecidedVisits = append(result.UndecidedVisits, UndecidedVisit{ID: v.id, PlannedStart: v.plannedStart})
		} else {
			suspended = append(suspended, v)
		}
	}
	return suspended, nil
}

func (e actionEnv) suspendAndNotify(clientName string, start, end time.Time, suspended []absentVisit) *actionError {
	if len(suspended) == 0 {
		return nil
	}
	if err := e.suspendVisits(suspended); err != nil {
		return refuse(http.StatusInternalServerError, "could not suspend visits")
	}
	if err := e.notifyAbsence(clientName, start, end, suspended); err != nil {
		return refuse(http.StatusInternalServerError, "could not notify the employees")
	}
	return nil
}

// reinstateVisits plans the suspended visits of the client in from to to again
// that no absence covers any longer and that are still ahead, outside a month
// released for billing. It returns how many it planned.
func (e actionEnv) reinstateVisits(clientID, clientName string, from, to time.Time) (int, *actionError) {
	visits, refusal := e.visitsBetween("cancelled", clientID, serviceDayStart(from), serviceDayStart(to).AddDate(0, 0, 1))
	if refusal != nil {
		return 0, refusal
	}
	spans, err := e.absenceSpans(clientID, from, to)
	if err != nil {
		return 0, refuse(http.StatusInternalServerError, "could not load absences")
	}
	now := time.Now()
	locked := map[string]bool{}
	var back []absentVisit
	for _, v := range visits {
		if !v.suspended || !v.plannedStart.After(now) || suspendedByAbsence(spans, v.plannedStart) {
			continue
		}
		month := monthStart(v.plannedStart).Format(dayLayout)
		isLocked, known := locked[month]
		if !known {
			if isLocked, err = e.monthIsLocked(clientID, v.plannedStart); err != nil {
				return 0, refuse(http.StatusInternalServerError, "could not check the month")
			}
			locked[month] = isLocked
		}
		if isLocked {
			continue
		}
		if !canManageTeam(e.Claims, "dienstplan.bearbeiten", v.team, v.employeeID) {
			return 0, refuse(http.StatusForbidden, "client has visits of another team")
		}
		back = append(back, v)
	}
	if len(back) == 0 {
		return 0, nil
	}
	if err := e.planVisitsAgain(back); err != nil {
		return 0, refuse(http.StatusInternalServerError, "could not plan visits again")
	}
	if err := e.notifyResumed(clientName, back); err != nil {
		return 0, refuse(http.StatusInternalServerError, "could not notify the employees")
	}
	return len(back), nil
}

type absentVisit struct {
	id, employeeID, team string
	plannedStart         time.Time
	published            bool
	// suspended is whether an absence suspended the visit.
	suspended bool
}

// visitsBetween locks the client's visits of the status that start from
// (inclusive) until (exclusive), oldest first.
func (e actionEnv) visitsBetween(status, clientID string, from, until time.Time) ([]absentVisit, *actionError) {
	rows, err := e.Q.Query(e.Ctx, `
		SELECT v.id::text, v.employee_id::text, e.team, v.planned_start, v.published_at IS NOT NULL, v.cancelled_by='absence'
		FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.client_id=$2 AND v.status=$5 AND v.planned_start >= $3 AND v.planned_start < $4
		ORDER BY v.planned_start, v.id FOR UPDATE OF v`, e.Claims.TenantID, clientID, from, until, status)
	if err != nil {
		return nil, refuse(http.StatusInternalServerError, "could not load visits")
	}
	defer rows.Close()
	var out []absentVisit
	for rows.Next() {
		var v absentVisit
		if err := rows.Scan(&v.id, &v.employeeID, &v.team, &v.plannedStart, &v.published, &v.suspended); err != nil {
			return nil, refuse(http.StatusInternalServerError, "could not load visits")
		}
		out = append(out, v)
	}
	if rows.Err() != nil {
		return nil, refuse(http.StatusInternalServerError, "could not load visits")
	}
	return out, nil
}

func idsOfVisits(visits []absentVisit) []string {
	ids := make([]string, len(visits))
	for i, v := range visits {
		ids[i] = v.id
	}
	return ids
}

// suspendVisits cancels the visits for the absence. They count as reviewed:
// nobody has to look at a visit that never took place, and an unreviewed one
// would keep its month from being released.
func (e actionEnv) suspendVisits(visits []absentVisit) error {
	_, err := e.Q.Exec(e.Ctx, `
		UPDATE visits SET status='cancelled', status_reason=$3, cancelled_by='absence', cancelled_at=now(), short_notice=false,
		       reviewed_at=now(), reviewed_by=NULL
		WHERE tenant_id=$1 AND id = ANY($2::uuid[])`, e.Claims.TenantID, idsOfVisits(visits), absenceStatusReason)
	return err
}

// planVisitsAgain undoes suspendVisits.
func (e actionEnv) planVisitsAgain(visits []absentVisit) error {
	_, err := e.Q.Exec(e.Ctx, `
		UPDATE visits SET status='planned', status_reason='', cancelled_by='', cancelled_at=NULL,
		       reviewed_at=NULL, reviewed_by=NULL
		WHERE tenant_id=$1 AND id = ANY($2::uuid[])`, e.Claims.TenantID, idsOfVisits(visits))
	return err
}

// carersOf groups the published visits by carer, in a stable order.
func carersOf(visits []absentVisit) (order []string, byEmployee map[string][]absentVisit) {
	byEmployee = map[string][]absentVisit{}
	for _, v := range visits {
		if !v.published {
			continue
		}
		if byEmployee[v.employeeID] == nil {
			order = append(order, v.employeeID)
		}
		byEmployee[v.employeeID] = append(byEmployee[v.employeeID], v)
	}
	sort.Strings(order)
	return order, byEmployee
}

// notifyAbsence gives each carer of a published suspended visit one notice.
func (e actionEnv) notifyAbsence(clientName string, start, end time.Time, visits []absentVisit) error {
	order, byEmployee := carersOf(visits)
	for _, id := range order {
		n := len(byEmployee[id])
		what := fmt.Sprintf("%d Einsätze entfallen", n)
		if n == 1 {
			what = "1 Einsatz entfällt"
		}
		text := fmt.Sprintf("%s ist vom %s bis %s abwesend, %s", clientName, start.Format("02.01."), end.Format("02.01."), what)
		if err := e.notifyEmployee(id, noticeVisitsSuspended, text, byEmployee[id][0].id); err != nil {
			return err
		}
	}
	return nil
}

// notifyResumed gives each carer of a published visit that is planned again
// one notice.
func (e actionEnv) notifyResumed(clientName string, visits []absentVisit) error {
	order, byEmployee := carersOf(visits)
	for _, id := range order {
		n := len(byEmployee[id])
		what := fmt.Sprintf("%d Einsätze finden wieder statt", n)
		if n == 1 {
			what = "1 Einsatz findet wieder statt"
		}
		if err := e.notifyEmployee(id, noticeVisitsResumed, fmt.Sprintf("%s: %s", clientName, what), byEmployee[id][0].id); err != nil {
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
	return !start.Before(startOfTomorrow()) && spanHolds(spans, start)
}

// spanHolds reports whether start falls into one of the spans.
func spanHolds(spans []absenceSpan, start time.Time) bool {
	for _, s := range spans {
		if !start.Before(s.from) && start.Before(s.until) {
			return true
		}
	}
	return false
}
