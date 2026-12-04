package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

// ContractEnd summarizes what ending a client's contract on EndDate does to
// the planning: the series that end or never start, the untouched planned
// visits after the end that are removed, and the visits changed one by one
// that stay planned for the office to settle.
type ContractEnd struct {
	EndDate        string          `json:"endDate"`
	SeriesEnded    int             `json:"seriesEnded"`
	RemovedVisits  []AffectedVisit `json:"removedVisits"`
	VisitsToReview []AffectedVisit `json:"visitsToReview"`
}

// clientResponse is a saved client plus, when the contract end was set or
// moved, what that did to the planning.
type clientResponse struct {
	Client
	ContractEnd *ContractEnd `json:"contractEnd,omitempty"`
}

const (
	// endingSeriesSQL selects the client's active series that run past $3.
	endingSeriesSQL = `tenant_id=$1 AND client_id=$2 AND active AND (valid_to IS NULL OR valid_to > $3::date)`
	// openVisitsAfterEndSQL selects the client's planned visits after $3 that
	// nobody has started or invoiced.
	openVisitsAfterEndSQL = `v.tenant_id=$1 AND v.client_id=$2 AND v.status='planned' AND v.actual_start IS NULL AND v.invoice_id IS NULL`
	// changedVisitSQL holds for a visit moved or handed over one by one.
	changedVisitSQL = `(v.rescheduled_from IS NOT NULL OR v.original_employee_id IS NOT NULL)`
)

// contractEndPreview answers what saving endDate as the client's contract end
// would change, without changing it.
func (s *Server) contractEndPreview(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !mustUUID(id) || !s.clientExists(r, id) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	end, err := parseDate(r.URL.Query().Get("endDate"))
	if err != nil {
		fail(w, http.StatusBadRequest, "endDate must be a date (YYYY-MM-DD)")
		return
	}
	impact, err := s.contractEndImpact(r, id, end)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not check the contract end")
		return
	}
	writeJSON(w, http.StatusOK, impact)
}

func (s *Server) clientExists(r *http.Request, id string) bool {
	var ok bool
	_ = s.q(r).QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM clients WHERE tenant_id=$1 AND id=$2)`,
		claimsFrom(r.Context()).TenantID, id).Scan(&ok)
	return ok
}

func (s *Server) contractEndImpact(r *http.Request, clientID string, end time.Time) (*ContractEnd, error) {
	tenantID := claimsFrom(r.Context()).TenantID
	out := &ContractEnd{EndDate: end.Format(dayLayout)}
	err := s.q(r).QueryRow(r.Context(), `SELECT count(*) FROM assignments WHERE `+endingSeriesSQL,
		tenantID, clientID, end).Scan(&out.SeriesEnded)
	if err != nil {
		return nil, err
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT v.id::text, cl.first_name || ' ' || cl.last_name, e.first_name || ' ' || e.last_name, st.name,
		       v.planned_start, v.planned_end, v.status, `+changedVisitSQL+`
		FROM visits v
		JOIN clients cl ON cl.id=v.client_id
		JOIN employees e ON e.id=v.employee_id
		JOIN service_types st ON st.id=v.service_type_id
		WHERE `+openVisitsAfterEndSQL+` AND `+afterExitSQL("v.planned_start", "$3::date")+`
		ORDER BY v.planned_start`, tenantID, clientID, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out.RemovedVisits, out.VisitsToReview = []AffectedVisit{}, []AffectedVisit{}
	for rows.Next() {
		var (
			v       AffectedVisit
			changed bool
		)
		if err := rows.Scan(&v.ID, &v.ClientName, &v.EmployeeName, &v.ServiceName, &v.PlannedStart, &v.PlannedEnd,
			&v.Status, &changed); err != nil {
			return nil, err
		}
		if changed {
			out.VisitsToReview = append(out.VisitsToReview, v)
		} else {
			out.RemovedVisits = append(out.RemovedVisits, v)
		}
	}
	return out, rows.Err()
}

// endPlanningAtContractEnd ends the client's series on the contract end (a
// series that would only start later is deactivated) and removes the
// untouched planned visits after it, as a series edit does. Visits already
// started, invoiced or changed one by one stay as they are.
func (s *Server) endPlanningAtContractEnd(r *http.Request, clientID string, end time.Time) (*ContractEnd, error) {
	impact, err := s.contractEndImpact(r, clientID, end)
	if err != nil {
		return nil, err
	}
	tenantID := claimsFrom(r.Context()).TenantID
	for _, sql := range []string{
		`UPDATE assignments SET active=false WHERE ` + endingSeriesSQL + ` AND valid_from > $3::date`,
		`UPDATE assignments SET valid_to=$3 WHERE ` + endingSeriesSQL,
		`DELETE FROM visits v WHERE ` + openVisitsAfterEndSQL + ` AND NOT ` + changedVisitSQL +
			` AND ` + afterExitSQL("v.planned_start", "$3::date"),
	} {
		if _, err := s.q(r).Exec(r.Context(), sql, tenantID, clientID, end); err != nil {
			return nil, err
		}
	}
	return impact, nil
}
