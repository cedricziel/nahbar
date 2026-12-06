package api

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// Notices (openspec change "hinweise-in-der-app"): what the app tells a login
// about a change that concerns it. Each login reads and marks only its own.

// Notice kinds.
const (
	noticeVisitCancelled  = "visit_cancelled"
	noticeVisitsSuspended = "visits_suspended"
)

// noticeListLimit bounds the list; retention deletes notices long before it matters.
const noticeListLimit = 100

type Notice struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"`
	Text      string     `json:"text"`
	VisitID   *string    `json:"visitId,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
	ReadAt    *time.Time `json:"readAt,omitempty"`
}

const noticeColumns = `n.id::text, n.kind, n.text, n.visit_id::text, n.created_at, n.read_at`

func scanNotice(row interface{ Scan(...any) error }) (Notice, error) {
	var n Notice
	err := row.Scan(&n.ID, &n.Kind, &n.Text, &n.VisitID, &n.CreatedAt, &n.ReadAt)
	return n, err
}

// listNotices answers the caller's notices, newest first, and how many of all
// of them are unread.
func (s *Server) listNotices(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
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

var germanWeekdays = [...]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}

// serviceLocation is the time zone in which the service counts days and clocks.
var serviceLocation = budgetLocation

// noticeWhen is a visit's start as the notices name it, in the service's time zone.
func noticeWhen(start time.Time) string {
	local := start.In(serviceLocation)
	return fmt.Sprintf("%s, %s Uhr", germanWeekdays[local.Weekday()], local.Format("15:04"))
}
