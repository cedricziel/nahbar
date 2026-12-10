package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// holidayCancelReason is the reason a holiday visit is cancelled with.
const holidayCancelReason = "Feiertag"

type resolveUnplannedRequest struct {
	// Action is "keep" (let it take place on the holiday) or "cancel";
	// moving goes through PUT /visits/{id}/reschedule.
	Action            string `json:"action"`
	LockedMonthReason string `json:"lockedMonthReason"`
}

func (s *Server) resolveUnplanned(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req resolveUnplannedRequest
	if !mustUUID(id) || decode(r, &req) != nil || (req.Action != "keep" && req.Action != "cancel") {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	visit, refusal := s.env(r).resolveUnplanned(id, req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, visitFor(claimsFrom(r.Context()), visit))
}

// resolveUnplanned ends the unplanned state of a holiday visit: "keep" makes
// it a normal visit on the holiday, "cancel" calls it off with the reason
// "Feiertag" and without a cancellation fee. The partner visit of a double
// staffing gets the same decision. No notice goes out: nobody was told about
// the unplanned visit.
func (e actionEnv) resolveUnplanned(id string, req resolveUnplannedRequest) (Visit, *actionError) {
	c := e.Claims
	var (
		employeeID, clientID, team, status, reason string
		plannedStart                               time.Time
	)
	err := e.Q.QueryRow(e.Ctx, `
		SELECT v.employee_id::text, v.client_id::text, e.team, v.status, COALESCE(v.replan_reason, ''), v.planned_start
		FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.id=$2 FOR UPDATE OF v`, c.TenantID, id).
		Scan(&employeeID, &clientID, &team, &status, &reason, &plannedStart)
	if errors.Is(err, pgx.ErrNoRows) {
		return Visit{}, refuse(http.StatusNotFound, "visit not found")
	}
	if err != nil {
		return Visit{}, refuse(http.StatusInternalServerError, "could not load visit")
	}
	if !canManageTeam(c, "einsaetze.umplanen", team, employeeID) {
		return Visit{}, refuse(http.StatusForbidden, "visit belongs to another team")
	}
	if reason == "" || status != "planned" {
		return Visit{}, refuse(http.StatusConflict, "visit is already planned")
	}
	lockNote, refusal := e.guardLockedMonth(clientID, plannedStart, team, employeeID, req.LockedMonthReason)
	if refusal != nil {
		return Visit{}, refusal
	}
	ids := []string{id}
	if partner, err := e.partnerVisit(id); err != nil {
		return Visit{}, refuse(http.StatusInternalServerError, "could not load the staffing pair")
	} else if partner != nil && partner.status == "planned" {
		ids = append(ids, partner.id)
	}
	for _, visitID := range ids {
		if err := e.applyUnplannedDecision(visitID, req.Action); err != nil {
			return Visit{}, refuse(http.StatusInternalServerError, "could not resolve the unplanned visit")
		}
		e.audit("unplanned_"+req.Action, "visit", visitID, map[string]any{"replanReason": reason},
			withLockNote(map[string]any{"action": req.Action}, lockNote))
	}
	return e.loadVisit(id)
}

// applyUnplannedDecision clears the replan reason of a visit and, for "cancel",
// calls it off by the service, which carries no fee.
func (e actionEnv) applyUnplannedDecision(id, action string) error {
	if action == "cancel" {
		_, err := e.Q.Exec(e.Ctx, `
			UPDATE visits SET replan_reason=NULL, status='cancelled', status_reason=$3, short_notice=false,
			       cancelled_by='service', cancelled_at=now(), reviewed_at=now()
			WHERE tenant_id=$1 AND id=$2 AND replan_reason IS NOT NULL`, e.Claims.TenantID, id, holidayCancelReason)
		return err
	}
	_, err := e.Q.Exec(e.Ctx, `UPDATE visits SET replan_reason=NULL WHERE tenant_id=$1 AND id=$2 AND replan_reason IS NOT NULL`,
		e.Claims.TenantID, id)
	return err
}
