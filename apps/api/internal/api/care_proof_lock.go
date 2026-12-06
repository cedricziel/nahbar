package api

import (
	"net/http"
	"strings"
	"time"
)

// The lock of a released month (openspec change "leistungsfreigabe"): once the
// team lead has released a month for billing, the visits of the clients in it
// change only on purpose and on the record.

// monthIsLocked reports whether the client's proof for the month of start is
// locked. It first takes the shared release lock, which makes the answer hold
// until the request ends: a release that runs meanwhile waits for it, and one
// that ran before is visible. Every path that changes a visit asks here.
func (e actionEnv) monthIsLocked(clientID string, start time.Time) (bool, error) {
	month := monthStart(start)
	if _, err := e.Q.Exec(e.Ctx, `SELECT pg_advisory_xact_lock_shared(hashtext($1))`, e.releaseLockKey(month)); err != nil {
		return false, err
	}
	return e.monthLocked(clientID, month)
}

// visitMonthLocked is monthIsLocked for an existing visit.
func (e actionEnv) visitMonthLocked(visitID string) (bool, error) {
	var (
		clientID string
		start    time.Time
	)
	if err := e.Q.QueryRow(e.Ctx, `SELECT client_id::text, planned_start FROM visits WHERE tenant_id=$1 AND id=$2`,
		e.Claims.TenantID, visitID).Scan(&clientID, &start); err != nil {
		return false, err
	}
	return e.monthIsLocked(clientID, start)
}

// guardLockedMonth lets a change to a visit of the client, planned at start and
// held by the employee of team, go ahead when its month is open. In a locked
// month only someone who reviews the visit's team may change it, and only with
// a justification, which is returned for the audit entry of the change.
func (e actionEnv) guardLockedMonth(clientID string, start time.Time, team, employeeID, justification string) (string, *actionError) {
	locked, err := e.monthIsLocked(clientID, start)
	if err != nil {
		return "", refuse(http.StatusInternalServerError, "could not check the month")
	}
	if !locked {
		return "", nil
	}
	c := e.Claims
	if isClientAccount(c) || !can(c, reviewPermission) || !canManageTeam(c, reviewPermission, team, employeeID) {
		return "", refuse(http.StatusConflict, "month is locked")
	}
	reason := strings.TrimSpace(justification)
	if reason == "" {
		return "", refuse(http.StatusConflict, "month is locked, a justification is required")
	}
	return reason, nil
}

// withLockNote adds the justification of a change in a locked month to the
// audit entry of the change.
func withLockNote(after map[string]any, note string) map[string]any {
	if note != "" {
		after["lockedMonthReason"] = note
	}
	return after
}
