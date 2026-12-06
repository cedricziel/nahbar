package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/zone"
)

// AffectedVisit is a live visit that falls into an absence and needs a substitute.
type AffectedVisit struct {
	ID           string    `json:"id"`
	ClientName   string    `json:"clientName"`
	EmployeeName string    `json:"employeeName,omitempty"`
	ServiceName  string    `json:"serviceName"`
	PlannedStart time.Time `json:"plannedStart"`
	PlannedEnd   time.Time `json:"plannedEnd"`
	Status       string    `json:"status"`
}

// absenceAffectedVisits lists the employee's planned and running visits
// within a requested or approved absence, so the planner can assign
// substitutes before or when deciding. Decided or cancelled absences block
// nobody and report none.
func (s *Server) absenceAffectedVisits(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if !can(c, "abwesenheiten.lesen") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid absence id")
		return
	}
	var (
		employeeID, status, team string
		start, end               time.Time
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT a.employee_id::text, a.status, a.start_date, a.end_date, e.team
		FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND a.id=$2`, c.TenantID, id).Scan(&employeeID, &status, &start, &end, &team)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "absence not found")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load absence")
		return
	}
	if ownOnly(c, "abwesenheiten.lesen") && employeeID != c.EmployeeID {
		fail(w, http.StatusForbidden, "absence belongs to another employee")
		return
	}
	if !canManageTeam(c, "abwesenheiten.lesen", team, employeeID) {
		fail(w, http.StatusForbidden, "absence is not in your team")
		return
	}

	// Own-scope callers only know published visits, as in the visit list.
	published := ""
	if ownOnly(c, "abwesenheiten.lesen") {
		published = " AND v.published_at IS NOT NULL"
	}
	items := make([]AffectedVisit, 0, 8)
	if status == "requested" || status == "approved" {
		rows, err := s.q(r).Query(r.Context(), `
			SELECT v.id::text, cl.first_name || ' ' || cl.last_name, st.name, v.planned_start, v.planned_end, v.status
			FROM visits v
			JOIN clients cl ON cl.id=v.client_id
			JOIN service_types st ON st.id=v.service_type_id
			WHERE v.tenant_id=$1 AND v.employee_id=$2 AND v.status IN ('planned','in_progress')
			  AND v.planned_start >= ($3::date)::timestamp AT TIME ZONE '`+zone.Name()+`'
			  AND v.planned_start < ($4::date + 1)::timestamp AT TIME ZONE '`+zone.Name()+`'`+published+`
			ORDER BY v.planned_start`, c.TenantID, employeeID, start, end)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load affected visits")
			return
		}
		defer rows.Close()
		for rows.Next() {
			var v AffectedVisit
			if err := rows.Scan(&v.ID, &v.ClientName, &v.ServiceName, &v.PlannedStart, &v.PlannedEnd, &v.Status); err != nil {
				fail(w, http.StatusInternalServerError, "could not read affected visit")
				return
			}
			items = append(items, v)
		}
		if rows.Err() != nil {
			fail(w, http.StatusInternalServerError, "could not read affected visits")
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}
