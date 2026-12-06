package api

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// Work days of the carers (openspec change "arbeitszeit"): the working time
// runs from the start at home or in the office until the carer ends it, over
// every visit and the drives between them.

// maxBackfillDays is how far back a carer may enter a forgotten start.
const maxBackfillDays = 7

// maxWorkDayRange bounds the days one list covers.
const maxWorkDayRange = 93

var startPlaces = map[string]bool{"home": true, "office": true}

type WorkDay struct {
	ID           string     `json:"id"`
	EmployeeID   string     `json:"employeeId"`
	EmployeeName string     `json:"employeeName"`
	StartedAt    time.Time  `json:"startedAt"`
	EndedAt      *time.Time `json:"endedAt"`
	StartOrt     string     `json:"startOrt"`
	Backfilled   bool       `json:"backfilled"`
	Corrected    bool       `json:"corrected"`
	// Minutes is the working time so far: until the end, or until now while
	// the day is open.
	Minutes int `json:"minutes"`
}

// startWorkDayRequest starts the caller's work day. Timestamp is the time the
// device took the tap while offline; StartedAt is a forgotten start entered
// afterwards, which marks the day as backfilled.
type startWorkDayRequest struct {
	StartOrt  string     `json:"startOrt"`
	Timestamp *time.Time `json:"timestamp"`
	StartedAt *time.Time `json:"startedAt"`
}

type endWorkDayRequest struct {
	Timestamp *time.Time `json:"timestamp"`
}

const workDaySelect = `
	SELECT w.id::text, w.employee_id::text, e.first_name || ' ' || e.last_name, w.started_at, w.ended_at,
	       w.start_place, w.backfilled, w.corrected,
	       (extract(epoch FROM COALESCE(w.ended_at, greatest(now(), w.started_at)) - w.started_at) / 60)::int
	FROM work_days w JOIN employees e ON e.tenant_id=w.tenant_id AND e.id=w.employee_id`

func scanWorkDay(row pgx.Row) (WorkDay, error) {
	var d WorkDay
	err := row.Scan(&d.ID, &d.EmployeeID, &d.EmployeeName, &d.StartedAt, &d.EndedAt, &d.StartOrt, &d.Backfilled, &d.Corrected, &d.Minutes)
	return d, err
}

func (e actionEnv) loadWorkDay(id string) (WorkDay, *actionError) {
	d, err := scanWorkDay(e.Q.QueryRow(e.Ctx, workDaySelect+` WHERE w.tenant_id=$1 AND w.id=$2`, e.Claims.TenantID, id))
	if err != nil {
		return WorkDay{}, refuse(http.StatusInternalServerError, "could not load work day")
	}
	return d, nil
}

func refuseWorkDayField(field, code, message string) *actionError {
	return &actionError{Status: http.StatusUnprocessableEntity, Body: map[string]any{
		"error": message, "fields": fieldErrors{field: code}}}
}

func (s *Server) listWorkDays(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	query := r.URL.Query()
	today := serviceDayStart(time.Now()).Format(dayLayout)
	from, to := query.Get("from"), query.Get("to")
	if from == "" {
		from = today
	}
	if to == "" {
		to = from
	}
	fromDate, err1 := parseDate(from)
	toDate, err2 := parseDate(to)
	if err1 != nil || err2 != nil || toDate.Before(fromDate) {
		fail(w, http.StatusBadRequest, "from and to must be dates with from before to")
		return
	}
	if toDate.Sub(fromDate) > maxWorkDayRange*24*time.Hour {
		fail(w, http.StatusBadRequest, "work day range is too long")
		return
	}
	where := `w.tenant_id=$1 AND w.started_at >= $2 AND w.started_at < $3`
	args := []any{c.TenantID, serviceDayStart(fromDate), serviceDayStart(toDate).AddDate(0, 0, 1)}
	switch scopeOf(c, "einsaetze.lesen") {
	case ScopeOwn:
		args = append(args, ownEmployeeID(c))
		where += " AND w.employee_id=$" + itoa(len(args))
	case ScopeTeam:
		where += " AND " + teamScopeCond("e.team", "e.id", len(args)+1)
		args = append(args, teamScopeParams(c, "einsaetze.lesen")...)
	}
	if v := strings.TrimSpace(query.Get("employeeId")); v != "" {
		if !mustUUID(v) {
			fail(w, http.StatusBadRequest, "invalid employee id")
			return
		}
		args = append(args, v)
		where += " AND w.employee_id=$" + itoa(len(args))
	}
	rows, err := s.q(r).Query(r.Context(), workDaySelect+` WHERE `+where+` ORDER BY w.started_at, e.last_name, w.id`, args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load work days")
		return
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (WorkDay, error) { return scanWorkDay(row) })
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load work days")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) startWorkDay(w http.ResponseWriter, r *http.Request) {
	var req startWorkDayRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, refusal := s.env(r).startWorkDay(req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) endWorkDay(w http.ResponseWriter, r *http.Request) {
	var req endWorkDayRequest
	if err := decode(r, &req); err != nil && err != io.EOF {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, refusal := s.env(r).endWorkDay(chi.URLParam(r, "id"), req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// ownWorkDayCaller refuses a login linked to no employee: only carers keep
// their own work day.
func ownWorkDayCaller(c *Caller) *actionError {
	if c.EmployeeID == "" {
		return refuse(http.StatusForbidden, "only carers keep a work day")
	}
	return nil
}

// startWorkDay opens the caller's work day. A tap counts at the server's time,
// or at the device's time when that lies earlier on the same day; a backfilled
// start counts at the time entered and must lie before the first check-in of
// its day.
func (e actionEnv) startWorkDay(req startWorkDayRequest) (WorkDay, *actionError) {
	c := e.Claims
	if refusal := ownWorkDayCaller(c); refusal != nil {
		return WorkDay{}, refusal
	}
	if !startPlaces[req.StartOrt] {
		return WorkDay{}, refuseWorkDayField("startOrt", "invalid", "Bitte angeben, ob du von zu Hause oder vom Büro startest.")
	}
	now := time.Now()
	at, backfilled := deviceTime(req.Timestamp, now, now), req.StartedAt != nil
	if backfilled {
		at = *req.StartedAt
		if refusal := e.checkBackfill(at, now); refusal != nil {
			return WorkDay{}, refusal
		}
	}
	// work_days_one_open keeps a second open day out, also against two starts
	// sent at once.
	var id string
	err := e.Q.QueryRow(e.Ctx, `
		INSERT INTO work_days (tenant_id, employee_id, started_at, start_place, backfilled)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (tenant_id, employee_id) WHERE ended_at IS NULL DO NOTHING
		RETURNING id::text`, c.TenantID, c.EmployeeID, at, req.StartOrt, backfilled).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return WorkDay{}, refuse(http.StatusConflict, "the work day has already started")
	}
	if err != nil {
		return WorkDay{}, refuse(http.StatusInternalServerError, "could not start the work day")
	}
	action := "start"
	if backfilled {
		action = "backfill"
	}
	e.audit(action, "work_day", id, nil, map[string]any{
		"employeeId": c.EmployeeID, "startedAt": at, "startOrt": req.StartOrt, "backfilled": backfilled})
	return e.loadWorkDay(id)
}

// deviceTime is the time a device took a tap while offline when that lies no
// later than now and on the day of anchor, and now otherwise.
func deviceTime(claimed *time.Time, now, anchor time.Time) time.Time {
	if claimed == nil || claimed.After(now) || !sameServiceDay(*claimed, anchor) {
		return now
	}
	return *claimed
}

// checkBackfill refuses a backfilled start in the future, more than
// maxBackfillDays back, after the first check-in of its day or on a day that
// already has a work day.
func (e actionEnv) checkBackfill(at, now time.Time) *actionError {
	const message = "Der nachgetragene Start muss in der Vergangenheit, höchstens 7 Tage zurück und vor dem ersten Einsatz des Tages liegen."
	if at.After(now.Add(clockSkew)) || at.Before(serviceDayStart(now).AddDate(0, 0, -maxBackfillDays)) {
		return refuseWorkDayField("startedAt", "out_of_range", message)
	}
	dayStart := serviceDayStart(at.In(time.Local))
	var firstCheckIn *time.Time
	var dayTaken bool
	if err := e.Q.QueryRow(e.Ctx, `
		SELECT (SELECT min(actual_start) FROM visits
		        WHERE tenant_id=$1 AND employee_id=$2 AND actual_start >= $3 AND actual_start < $4
		          AND planned_start >= $3::timestamptz - interval '1 day' AND planned_start < $4::timestamptz + interval '1 day'),
		       EXISTS (SELECT 1 FROM work_days
		               WHERE tenant_id=$1 AND employee_id=$2 AND started_at >= $3 AND started_at < $4)`,
		e.Claims.TenantID, e.Claims.EmployeeID, dayStart, dayStart.AddDate(0, 0, 1)).Scan(&firstCheckIn, &dayTaken); err != nil {
		return refuse(http.StatusInternalServerError, "could not start the work day")
	}
	if firstCheckIn != nil && at.After(*firstCheckIn) {
		return refuseWorkDayField("startedAt", "after_first_visit", message)
	}
	if dayTaken {
		return refuse(http.StatusConflict, "this day already has a work day")
	}
	return nil
}

// endWorkDay closes the caller's work day at the server's time, or at the
// device's time when that lies on the day of the start. Ending a closed day
// leaves it as it is.
func (e actionEnv) endWorkDay(id string, req endWorkDayRequest) (WorkDay, *actionError) {
	c := e.Claims
	if refusal := ownWorkDayCaller(c); refusal != nil {
		return WorkDay{}, refusal
	}
	if !mustUUID(id) {
		return WorkDay{}, refuse(http.StatusNotFound, "work day not found")
	}
	var (
		employeeID string
		startedAt  time.Time
		endedAt    *time.Time
	)
	err := e.Q.QueryRow(e.Ctx, `SELECT employee_id::text, started_at, ended_at FROM work_days WHERE tenant_id=$1 AND id=$2 FOR UPDATE`,
		c.TenantID, id).Scan(&employeeID, &startedAt, &endedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return WorkDay{}, refuse(http.StatusNotFound, "work day not found")
	}
	if err != nil {
		return WorkDay{}, refuse(http.StatusInternalServerError, "could not load work day")
	}
	if employeeID != c.EmployeeID {
		return WorkDay{}, refuse(http.StatusForbidden, "work day belongs to someone else")
	}
	if endedAt != nil {
		return e.loadWorkDay(id)
	}
	at := deviceTime(req.Timestamp, time.Now(), startedAt)
	if at.Before(startedAt) {
		at = startedAt
	}
	if _, err := e.Q.Exec(e.Ctx, `UPDATE work_days SET ended_at=$3 WHERE tenant_id=$1 AND id=$2`, c.TenantID, id, at); err != nil {
		return WorkDay{}, refuse(http.StatusInternalServerError, "could not end the work day")
	}
	e.audit("end", "work_day", id, map[string]any{"endedAt": nil}, map[string]any{"endedAt": at})
	return e.loadWorkDay(id)
}

// correctWorkDayRequest changes the times or the start place of a work day.
// A field left out keeps its value; the reason is required.
type correctWorkDayRequest struct {
	StartedAt *time.Time `json:"startedAt"`
	EndedAt   *time.Time `json:"endedAt"`
	StartOrt  string     `json:"startOrt"`
	Reason    string     `json:"reason"`
}

func (s *Server) correctWorkDay(w http.ResponseWriter, r *http.Request) {
	var req correctWorkDayRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, refusal := s.env(r).correctWorkDay(chi.URLParam(r, "id"), req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// correctWorkDay sets the times or the start place of a work day within the
// caller's reach and marks it as corrected. The audit entry holds the old and
// the new values with the reason.
func (e actionEnv) correctWorkDay(id string, req correctWorkDayRequest) (WorkDay, *actionError) {
	c := e.Claims
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		return WorkDay{}, refuseWorkDayField("reason", "required", "Bitte einen Grund für die Korrektur angeben.")
	}
	if req.StartOrt != "" && !startPlaces[req.StartOrt] {
		return WorkDay{}, refuseWorkDayField("startOrt", "invalid", "Bitte „Zuhause“ oder „Büro“ als Startort wählen.")
	}
	if !mustUUID(id) {
		return WorkDay{}, refuse(http.StatusNotFound, "work day not found")
	}
	var (
		before WorkDay
		team   string
	)
	err := e.Q.QueryRow(e.Ctx, `
		SELECT w.employee_id::text, e.team, w.started_at, w.ended_at, w.start_place
		FROM work_days w JOIN employees e ON e.tenant_id=w.tenant_id AND e.id=w.employee_id
		WHERE w.tenant_id=$1 AND w.id=$2 FOR UPDATE OF w`, c.TenantID, id).
		Scan(&before.EmployeeID, &team, &before.StartedAt, &before.EndedAt, &before.StartOrt)
	if errors.Is(err, pgx.ErrNoRows) {
		return WorkDay{}, refuse(http.StatusNotFound, "work day not found")
	}
	if err != nil {
		return WorkDay{}, refuse(http.StatusInternalServerError, "could not load work day")
	}
	if !canManageTeam(c, "arbeitszeit.korrigieren", team, before.EmployeeID) {
		return WorkDay{}, refuse(http.StatusForbidden, "work day belongs to another team")
	}
	after := before
	if req.StartedAt != nil {
		after.StartedAt = *req.StartedAt
	}
	if req.EndedAt != nil {
		after.EndedAt = req.EndedAt
	}
	if req.StartOrt != "" {
		after.StartOrt = req.StartOrt
	}
	now := time.Now().Add(clockSkew)
	switch {
	case after.StartedAt.After(now):
		return WorkDay{}, refuseWorkDayField("startedAt", "out_of_range", "Der Start darf nicht in der Zukunft liegen.")
	case after.EndedAt != nil && (after.EndedAt.After(now) || !after.EndedAt.After(after.StartedAt)):
		return WorkDay{}, refuseWorkDayField("endedAt", "out_of_range", "Das Ende muss nach dem Start und darf nicht in der Zukunft liegen.")
	case after.EndedAt != nil && after.EndedAt.Sub(after.StartedAt) > maxVisitDuration:
		return WorkDay{}, refuseWorkDayField("endedAt", "too_long", "Ein Arbeitstag darf höchstens 24 Stunden dauern.")
	}
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE work_days SET started_at=$3, ended_at=$4, start_place=$5, corrected=true, correction_reason=$6
		WHERE tenant_id=$1 AND id=$2`, c.TenantID, id, after.StartedAt, after.EndedAt, after.StartOrt, reason); err != nil {
		return WorkDay{}, refuse(http.StatusInternalServerError, "could not correct the work day")
	}
	e.audit("correct", "work_day", id,
		map[string]any{"startedAt": before.StartedAt, "endedAt": before.EndedAt, "startOrt": before.StartOrt},
		map[string]any{"startedAt": after.StartedAt, "endedAt": after.EndedAt, "startOrt": after.StartOrt, "reason": reason})
	return e.loadWorkDay(id)
}
