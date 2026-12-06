package api

import (
	"fmt"
	"net/http"
	"time"
)

// The plan of a week is due by the end of the Thursday before it (openspec
// change "planveroeffentlichung"). From the Wednesday before, whoever may
// publish it sees how many visits of the week in their scope are still drafts
// and gets one notice about it. Days follow the server's time zone (TZ).

const noticePlanDeadline = "plan_deadline"

// testNowHeader carries the time a request is judged at when the server runs
// with TEST_CLOCK; the end-to-end stories set it to a Wednesday or a Friday.
const testNowHeader = "X-Test-Now"

// now is the time the request is judged at: the wall clock, or under
// TEST_CLOCK the time in the X-Test-Now header.
func (s *Server) now(r *http.Request) time.Time {
	if s.cfg.TestClock {
		if at, err := time.Parse(time.RFC3339, r.Header.Get(testNowHeader)); err == nil {
			return at
		}
	}
	return time.Now()
}

// SchedulePublication is what the week view tells a planner about publishing
// the week: the drafts in their scope, the deadline and, from the Wednesday
// before, the reminder.
type SchedulePublication struct {
	// Deadline is the end of the Thursday before the week.
	Deadline time.Time `json:"deadline"`
	Drafts   int       `json:"drafts"`
	// Reminder is empty, "n Einsätze noch im Entwurf, Frist: Donnerstag" or,
	// after the deadline, "… überfällig seit Donnerstag".
	Reminder string `json:"reminder"`
	// PublishedAt is the latest publication of a visit of the week in scope.
	PublishedAt *time.Time `json:"publishedAt"`
}

// planDeadline is when the reminder for the week starting on monday begins,
// when the plan is due and when the week is over.
type planDeadline struct{ remindFrom, due, weekEnd time.Time }

func deadlineOf(monday time.Time) planDeadline {
	m := time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, time.Local)
	return planDeadline{remindFrom: m.AddDate(0, 0, -5), due: m.AddDate(0, 0, -3), weekEnd: m.AddDate(0, 0, 7)}
}

// reminder is the text a planner sees at now about drafts in the week; empty
// before the Wednesday before, once the week is over or without drafts.
func (d planDeadline) reminder(drafts int, now time.Time) string {
	if drafts == 0 || now.Before(d.remindFrom) || !now.Before(d.weekEnd) {
		return ""
	}
	count := "1 Einsatz"
	if drafts != 1 {
		count = fmt.Sprintf("%d Einsätze", drafts)
	}
	if now.Before(d.due) {
		return count + " noch im Entwurf, Frist: Donnerstag"
	}
	return count + " noch im Entwurf, überfällig seit Donnerstag"
}

// planPublication answers the publication state of the week starting on
// monday for a caller who may publish it, and gives the caller the reminder
// notice once per week when one is due. Others get nil.
func (e actionEnv) planPublication(monday, now time.Time) (*SchedulePublication, error) {
	c := e.Claims
	scope := scopeOf(c, "dienstplan.bearbeiten")
	if scope == ScopeNone {
		return nil, nil
	}
	week := monday.Format(dayLayout)
	args := []any{c.TenantID, week}
	team := ""
	if scope == ScopeTeam {
		team = " AND " + teamScopeCond("e.team", "e.id", len(args)+1)
		args = append(args, teamScopeParams(c, "dienstplan.bearbeiten")...)
	}
	var drafts int
	var publishedAt *time.Time
	if err := e.Q.QueryRow(e.Ctx, `
		SELECT count(*) FILTER (WHERE v.status='planned' AND v.published_at IS NULL), max(v.published_at)
		FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.status <> 'cancelled'
		  AND v.planned_start >= $2::date AND v.planned_start < $2::date + 7`+team, args...).Scan(&drafts, &publishedAt); err != nil {
		return nil, err
	}
	d := deadlineOf(monday)
	p := &SchedulePublication{Deadline: d.due, Drafts: drafts, Reminder: d.reminder(drafts, now), PublishedAt: publishedAt}
	if p.Reminder == "" {
		return p, nil
	}
	_, err := e.Q.Exec(e.Ctx, `
		INSERT INTO notices (tenant_id, user_id, kind, text, week_start) VALUES ($1, $2, $3, $4, $5::date)
		ON CONFLICT (tenant_id, user_id, kind, week_start) WHERE week_start IS NOT NULL DO NOTHING`,
		c.TenantID, c.UserID, noticePlanDeadline, "Woche ab "+monday.Format("02.01.")+": "+p.Reminder, week)
	return p, err
}

// dropPlanReminder deletes the caller's unread reminder for the week they just
// published; it no longer holds drafts in their scope.
func (e actionEnv) dropPlanReminder(monday time.Time) error {
	_, err := e.Q.Exec(e.Ctx, `
		DELETE FROM notices WHERE tenant_id=$1 AND user_id=$2 AND kind=$3 AND week_start=$4::date AND read_at IS NULL`,
		e.Claims.TenantID, e.Claims.UserID, noticePlanDeadline, monday.Format(dayLayout))
	return err
}
