package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// Notices (openspec change "hinweise-in-der-app"): what the app tells a login
// about a change that concerns it. Each login reads and marks only its own.

// Notice kinds.
const (
	noticeVisitCancelled   = "visit_cancelled"
	noticeVisitsSuspended  = "visits_suspended"
	noticeVisitMoved       = "visit_moved"
	noticeVisitRemoved     = "visit_removed"
	noticeVisitAssigned    = "visit_assigned"
	noticeVisitSubstituted = "visit_substituted"

	noticeTravelStatementApproved = "travel_statement_approved"
)

// noticeListLimit bounds the list; retention deletes notices long before it matters.
const noticeListLimit = 100

type Notice struct {
	ID      string  `json:"id"`
	Kind    string  `json:"kind"`
	Text    string  `json:"text"`
	VisitID *string `json:"visitId,omitempty"`
	// EmployeeID is set on a notice that asks about an employee, such as the
	// decision on a fixed term.
	EmployeeID *string    `json:"employeeId,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
	ReadAt     *time.Time `json:"readAt,omitempty"`
}

const noticeColumns = `n.id::text, n.kind, n.text, n.visit_id::text, n.employee_id::text, n.created_at, n.read_at`

func scanNotice(row interface{ Scan(...any) error }) (Notice, error) {
	var n Notice
	err := row.Scan(&n.ID, &n.Kind, &n.Text, &n.VisitID, &n.EmployeeID, &n.CreatedAt, &n.ReadAt)
	return n, err
}

// listNotices answers the caller's notices, newest first, and how many of all
// of them are unread.
func (s *Server) listNotices(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	// From the Wednesday before, a planner's notices remind them of drafts in
	// the coming week.
	now := s.now(r)
	if _, err := s.env(r).planPublication(mondayOf(now.In(time.Local)).AddDate(0, 0, 7), now); err != nil {
		fail(w, http.StatusInternalServerError, "could not load notices")
		return
	}
	if err := s.env(r).contractDecisionNotices(now); err != nil {
		fail(w, http.StatusInternalServerError, "could not load notices")
		return
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT `+noticeColumns+` FROM notices n WHERE n.tenant_id=$1 AND n.user_id=$2
		ORDER BY n.created_at DESC, n.id LIMIT $3`, c.TenantID, c.UserID, noticeListLimit)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load notices")
		return
	}
	defer rows.Close()
	items := make([]Notice, 0, 16)
	for rows.Next() {
		n, err := scanNotice(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load notices")
			return
		}
		items = append(items, n)
	}
	if rows.Err() != nil {
		fail(w, http.StatusInternalServerError, "could not load notices")
		return
	}
	rows.Close()
	var unread int
	if err := s.q(r).QueryRow(r.Context(), `
		SELECT count(*) FROM notices WHERE tenant_id=$1 AND user_id=$2 AND read_at IS NULL`,
		c.TenantID, c.UserID).Scan(&unread); err != nil {
		fail(w, http.StatusInternalServerError, "could not load notices")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items), "unread": unread})
}

// readNotice marks the caller's notice as read. A notice of another login looks
// like none.
func (s *Server) readNotice(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "notice not found")
		return
	}
	n, err := scanNotice(s.q(r).QueryRow(r.Context(), `
		UPDATE notices n SET read_at=COALESCE(n.read_at, now())
		WHERE n.tenant_id=$1 AND n.user_id=$2 AND n.id=$3 RETURNING `+noticeColumns, c.TenantID, c.UserID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "notice not found")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not update notice")
		return
	}
	writeJSON(w, http.StatusOK, n)
}

// notifyEmployee gives every active login of the employee a notice. visitID may
// be empty for a notice that belongs to no single visit.
func (e actionEnv) notifyEmployee(employeeID, kind, text, visitID string) error {
	_, err := e.Q.Exec(e.Ctx, `
		INSERT INTO notices (tenant_id, user_id, kind, text, visit_id)
		SELECT u.tenant_id, u.id, $3, $4, NULLIF($5,'')::uuid
		FROM users u WHERE u.tenant_id=$1 AND u.employee_id=$2 AND u.active`,
		e.Claims.TenantID, employeeID, kind, text, visitID)
	return err
}

// notifyClientSubstituted tells a client's app logins who now comes, naming the
// substitute by first name only. A client without a login gets no notice; the
// office marks the phone call instead.
func (e actionEnv) notifyClientSubstituted(clientID, substituteFirstName string, start time.Time, visitID string) error {
	if substituteFirstName == "" {
		return nil
	}
	local := start.In(time.Local)
	text := fmt.Sprintf("Ihr Termin am %s um %s Uhr wird von %s übernommen",
		germanWeekdays[local.Weekday()], local.Format("15:04"), substituteFirstName)
	_, err := e.Q.Exec(e.Ctx, `
		INSERT INTO notices (tenant_id, user_id, kind, text, visit_id)
		SELECT u.tenant_id, u.id, $3, $4, NULLIF($5,'')::uuid
		FROM users u WHERE u.tenant_id=$1 AND u.client_id=$2 AND u.active`,
		e.Claims.TenantID, clientID, noticeVisitSubstituted, text, visitID)
	return err
}

var germanWeekdays = [...]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}

// noticeWhen is a visit's start as the notices name it, in the server's time zone.
func noticeWhen(start time.Time) string {
	local := start.In(time.Local)
	return fmt.Sprintf("%s, %s Uhr", germanWeekdays[local.Weekday()], local.Format("15:04"))
}

// visitChange is a published visit before and after a move or a change of
// hands.
type visitChange struct {
	visitID, clientName      string
	fromEmployee, toEmployee string
	fromStart, toStart       time.Time
	fromEnd, toEnd           time.Time
}

// notifyVisitChange tells the carers of a published visit what changed: a new
// carer that the visit is theirs, the previous one that it is gone, and an
// unchanged carer that it moved. A draft must not get here; its carer does not
// see it.
func (e actionEnv) notifyVisitChange(ch visitChange) error {
	if !strings.EqualFold(ch.fromEmployee, ch.toEmployee) {
		// The visit stays linked so that erasing the client erases the notice;
		// the app does not open a visit that is gone.
		gone := fmt.Sprintf("Einsatz bei %s am %s, entfällt", ch.clientName, noticeWhen(ch.fromStart))
		if err := e.notifyEmployee(ch.fromEmployee, noticeVisitRemoved, gone, ch.visitID); err != nil {
			return err
		}
		return e.notifyEmployee(ch.toEmployee, noticeVisitAssigned,
			fmt.Sprintf("Neuer Einsatz bei %s, %s", ch.clientName, noticeWhen(ch.toStart)), ch.visitID)
	}
	if text := movedNotice(ch); text != "" {
		return e.notifyEmployee(ch.toEmployee, noticeVisitMoved, text, ch.visitID)
	}
	return nil
}

// movedNotice says how a visit moved, naming the day only when it changed;
// empty when neither start nor end moved.
func movedNotice(ch visitChange) string {
	from, to := ch.fromStart.In(time.Local), ch.toStart.In(time.Local)
	switch {
	case from.YearDay() != to.YearDay() || from.Year() != to.Year():
		return fmt.Sprintf("Einsatz bei %s verschoben: %s auf %s", ch.clientName, noticeWhen(from), noticeWhen(to))
	case !from.Equal(to):
		return fmt.Sprintf("Einsatz bei %s am %s verschoben: %s Uhr auf %s Uhr",
			ch.clientName, germanWeekdays[from.Weekday()], from.Format("15:04"), to.Format("15:04"))
	case !ch.fromEnd.Equal(ch.toEnd):
		return fmt.Sprintf("Einsatz bei %s am %s, endet jetzt um %s Uhr",
			ch.clientName, noticeWhen(from), ch.toEnd.In(time.Local).Format("15:04"))
	}
	return ""
}
