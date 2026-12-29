package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// The day review (Tagesprüfung), openspec change "leistungsfreigabe": the team
// lead sees the visits of a day with plan and actual times, releases them one
// by one or together, and corrects times. A released visit carries reviewed_at
// and reviewed_by until a correction takes the release back.

const reviewPermission = "leistungen.freigeben"

// maxReleaseBatch bounds how many visits one bulk release names.
const maxReleaseBatch = 500

// Highlights that make the team lead look twice at a visit.
const (
	highlightDeviation = "deviation"
	highlightCancelled = "cancelled"
	highlightMissed    = "missed"
)

// ReviewItem is one visit in the day review.
type ReviewItem struct {
	ID               string     `json:"id"`
	ClientID         string     `json:"clientId"`
	ClientName       string     `json:"clientName"`
	EmployeeID       string     `json:"employeeId"`
	EmployeeName     string     `json:"employeeName"`
	ServiceName      string     `json:"serviceName"`
	Status           string     `json:"status"`
	PlannedStart     time.Time  `json:"plannedStart"`
	PlannedEnd       time.Time  `json:"plannedEnd"`
	ActualStart      *time.Time `json:"actualStart"`
	ActualEnd        *time.Time `json:"actualEnd"`
	StatusReason     string     `json:"statusReason"`
	DeviationComment string     `json:"deviationComment"`
	CorrectionReason string     `json:"correctionReason"`
	Signed           bool       `json:"signed"`
	// Highlights name what differs from the plan: "deviation" for an actual
	// duration more than 30 minutes off the planned one, "cancelled", "missed".
	Highlights     []string   `json:"highlights"`
	ReviewedAt     *time.Time `json:"reviewedAt"`
	ReviewedByName string     `json:"reviewedByName"`
	// Km sums the trips to and from this visit; null when there are none.
	Km *float64 `json:"km"`
	// ShoppingTrips are the trips the carer drove with the client.
	ShoppingTrips []ReviewShoppingTrip `json:"shoppingTrips"`
	// StaffingPairKey is shared by the two rows of a double-staffed visit.
	StaffingPairKey string `json:"staffingPairKey"`
	// The Besonderheit of the carer (Notes) and of the office (TeamHint) with
	// author and time, as on Visit; empty when none is written.
	Notes      string     `json:"notes"`
	NotesBy    string     `json:"notesBy"`
	NotesAt    *time.Time `json:"notesAt"`
	TeamHint   string     `json:"teamHint"`
	TeamHintBy string     `json:"teamHintBy"`
	TeamHintAt *time.Time `json:"teamHintAt"`
}

// ReviewShoppingTrip is a trip the carer drove with the client on the visit.
type ReviewShoppingTrip struct {
	DistanceKm float64 `json:"distanceKm"`
	CompanyCar bool    `json:"companyCar"`
}

// ReviewWorkDay is a carer's work day that started on the reviewed date.
type ReviewWorkDay struct {
	ID           string     `json:"id"`
	EmployeeID   string     `json:"employeeId"`
	EmployeeName string     `json:"employeeName"`
	StartedAt    time.Time  `json:"startedAt"`
	EndedAt      *time.Time `json:"endedAt"`
	StartOrt     string     `json:"startOrt"`
	Backfilled   bool       `json:"backfilled"`
	Corrected    bool       `json:"corrected"`
}

func (i *ReviewItem) setHighlights() {
	i.Highlights = []string{}
	switch {
	case i.Status == "cancelled":
		i.Highlights = append(i.Highlights, highlightCancelled)
	case i.Status == "missed":
		i.Highlights = append(i.Highlights, highlightMissed)
	case i.ActualStart != nil && i.ActualEnd != nil &&
		deviationMinutes(i.ActualEnd.Sub(*i.ActualStart), i.PlannedEnd.Sub(i.PlannedStart)) > maxUncommentedDeviation:
		i.Highlights = append(i.Highlights, highlightDeviation)
	}
}

// reviewItems lists the visits of the caller's scope that match where, which
// may use the parameters $5 and up, taken from extra.
func (e actionEnv) reviewItems(where string, extra ...any) ([]ReviewItem, error) {
	args := append([]any{e.Claims.TenantID}, teamScopeParams(e.Claims, reviewPermission)...)
	args = append(args, extra...)
	rows, err := e.Q.Query(e.Ctx, `
		SELECT v.id::text, c.id::text, c.first_name || ' ' || c.last_name, e.id::text, e.first_name || ' ' || e.last_name,
		       st.name, v.status, v.planned_start, v.planned_end, v.actual_start, v.actual_end,
		       v.status_reason, v.deviation_comment, v.correction_reason, v.signature_data <> '',
		       v.reviewed_at, COALESCE(u.name, ''),
		       (SELECT SUM(t.distance_km)::float8 FROM trips t WHERE t.tenant_id=v.tenant_id AND t.visit_id=v.id AND t.kind='travel'),
		       (SELECT COALESCE(jsonb_agg(jsonb_build_object('distanceKm', t.distance_km, 'companyCar', t.company_car)
		                                  ORDER BY t.created_at, t.id), '[]')
		        FROM trips t WHERE t.tenant_id=v.tenant_id AND t.visit_id=v.id AND t.kind='shopping' AND t.status='complete'),
		       COALESCE(v.staffing_pair_key::text, ''),
		       v.notes, COALESCE(nu.name, ''), v.notes_at, v.team_hint, COALESCE(hu.name, ''), v.team_hint_at
		FROM visits v
		JOIN clients c ON c.id=v.client_id
		JOIN employees e ON e.id=v.employee_id
		JOIN service_types st ON st.id=v.service_type_id
		LEFT JOIN users u ON u.tenant_id=v.tenant_id AND u.id=v.reviewed_by
		LEFT JOIN users nu ON nu.tenant_id=v.tenant_id AND nu.id=v.notes_by
		LEFT JOIN users hu ON hu.tenant_id=v.tenant_id AND hu.id=v.team_hint_by
		WHERE v.tenant_id=$1 AND `+teamScopeCond("e.team", "e.id", 2)+` AND `+where+`
		ORDER BY v.planned_start, c.last_name, c.first_name, v.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ReviewItem{}
	for rows.Next() {
		var i ReviewItem
		if err := rows.Scan(&i.ID, &i.ClientID, &i.ClientName, &i.EmployeeID, &i.EmployeeName,
			&i.ServiceName, &i.Status, &i.PlannedStart, &i.PlannedEnd, &i.ActualStart, &i.ActualEnd,
			&i.StatusReason, &i.DeviationComment, &i.CorrectionReason, &i.Signed,
			&i.ReviewedAt, &i.ReviewedByName, &i.Km, &i.ShoppingTrips, &i.StaffingPairKey,
			&i.Notes, &i.NotesBy, &i.NotesAt, &i.TeamHint, &i.TeamHintBy, &i.TeamHintAt); err != nil {
			return nil, err
		}
		i.setHighlights()
		out = append(out, i)
	}
	return out, rows.Err()
}

// listVisitReview shows the visits of one day, by default yesterday.
func (s *Server) listVisitReview(w http.ResponseWriter, r *http.Request) {
	date := time.Now().In(time.Local).AddDate(0, 0, -1)
	if key := r.URL.Query().Get("date"); key != "" {
		var err error
		if date, err = time.ParseInLocation(dayLayout, key, time.Local); err != nil {
			fail(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
			return
		}
	}
	from := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.Local)
	items, err := s.env(r).reviewItems("v.planned_start >= $5 AND v.planned_start < $6", from, from.AddDate(0, 0, 1))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load visits")
		return
	}
	workDays, err := s.env(r).reviewWorkDays(from, from.AddDate(0, 0, 1))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load work days")
		return
	}
	unreviewed := 0
	for _, i := range items {
		if i.ReviewedAt == nil {
			unreviewed++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"date": from.Format(dayLayout), "items": items, "total": len(items), "unreviewed": unreviewed,
		"workDays": workDays})
}

// reviewWorkDays lists the work days that started in [from, to) of the
// carers in the caller's scope.
func (e actionEnv) reviewWorkDays(from, to time.Time) ([]ReviewWorkDay, error) {
	args := append([]any{e.Claims.TenantID}, teamScopeParams(e.Claims, reviewPermission)...)
	rows, err := e.Q.Query(e.Ctx, `
		SELECT w.id::text, w.employee_id::text, e.first_name || ' ' || e.last_name, w.started_at, w.ended_at,
		       w.start_place, w.backfilled, w.corrected
		FROM work_days w JOIN employees e ON e.id=w.employee_id
		WHERE w.tenant_id=$1 AND `+teamScopeCond("e.team", "e.id", 2)+` AND w.started_at >= $5 AND w.started_at < $6
		ORDER BY w.started_at, w.id`, append(args, from, to)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ReviewWorkDay{}
	for rows.Next() {
		var d ReviewWorkDay
		if err := rows.Scan(&d.ID, &d.EmployeeID, &d.EmployeeName, &d.StartedAt, &d.EndedAt, &d.StartOrt, &d.Backfilled, &d.Corrected); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Server) reviewVisit(w http.ResponseWriter, r *http.Request) {
	item, refusal := s.env(r).reviewVisit(chi.URLParam(r, "id"))
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

type releaseVisitsRequest struct {
	VisitIDs []string `json:"visitIds"`
}

// RefusedRelease is a visit a bulk release left unreviewed, and why.
type RefusedRelease struct {
	VisitID string `json:"visitId"`
	Reason  string `json:"reason"`
	Message string `json:"message"`
}

// releaseVisits reviews the named visits one by one; a refused visit does not
// stop the others.
func (s *Server) releaseVisits(w http.ResponseWriter, r *http.Request) {
	var req releaseVisitsRequest
	if decode(r, &req) != nil || len(req.VisitIDs) == 0 || len(req.VisitIDs) > maxReleaseBatch {
		fail(w, http.StatusBadRequest, "visitIds must list up to 500 visits")
		return
	}
	env := s.env(r)
	released, refused := []string{}, []RefusedRelease{}
	for _, id := range req.VisitIDs {
		_, refusal := env.reviewVisit(id)
		switch {
		case refusal == nil:
			released = append(released, id)
		case refusal.Status >= http.StatusInternalServerError:
			refusal.write(w)
			return
		default:
			refused = append(refused, RefusedRelease{VisitID: id, Reason: refusal.Reason(), Message: refusal.Error()})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"released": released, "refused": refused})
}

// reviewVisit releases a finished visit of the caller's scope; a visit outside
// the scope does not exist for the caller. Releasing a released visit changes
// nothing.
func (e actionEnv) reviewVisit(id string) (ReviewItem, *actionError) {
	c := e.Claims
	if !mustUUID(id) {
		return ReviewItem{}, refuse(http.StatusNotFound, "visit not found")
	}
	var (
		status, team, employeeID string
		reviewed                 bool
	)
	err := e.Q.QueryRow(e.Ctx, `
		SELECT v.status, e.team, e.id::text, v.reviewed_at IS NOT NULL
		FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.id=$2 FOR NO KEY UPDATE OF v`, c.TenantID, id).
		Scan(&status, &team, &employeeID, &reviewed)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && !canManageTeam(c, reviewPermission, team, employeeID) {
		return ReviewItem{}, refuse(http.StatusNotFound, "visit not found")
	}
	if err != nil {
		return ReviewItem{}, refuse(http.StatusInternalServerError, "could not load visit")
	}
	if status == "planned" || status == "in_progress" {
		return ReviewItem{}, refuse(http.StatusConflict, "visit is not finished")
	}
	if !reviewed {
		if _, err := e.Q.Exec(e.Ctx, `UPDATE visits SET reviewed_at=now(), reviewed_by=$3 WHERE tenant_id=$1 AND id=$2`,
			c.TenantID, id, c.UserID); err != nil {
			return ReviewItem{}, refuse(http.StatusInternalServerError, "could not release the visit")
		}
		e.audit("review", "visit", id, nil, map[string]any{"status": status})
	}
	items, err := e.reviewItems("v.id::text=$5", id)
	if err != nil || len(items) != 1 {
		return ReviewItem{}, refuse(http.StatusInternalServerError, "could not load visit")
	}
	return items[0], nil
}
