package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/pdf"
)

// Assignments are the two assignments (Abtretungen) a client can give with the
// signature under a month, openspec change "abtretung-bei-unterschrift". They
// document her choice and do not decide who is billed: that stays with
// clients.billing_mode and the declarations in assignment_declarations.
type Assignments struct {
	Entlastung   bool `json:"entlastung"`
	Verhinderung bool `json:"verhinderung"`
}

// assignmentsRequest tells a missing answer from a "no".
type assignmentsRequest struct {
	Entlastung   *bool `json:"entlastung"`
	Verhinderung *bool `json:"verhinderung"`
}

// assignmentDefaults is the preselection of client c for the month from $2 up
// to $3: what the office set; without that, § 45b follows the signed
// declaration when it is valid on at least one day of the month.
const assignmentDefaults = `
	COALESCE(c.assignment_default_entlastung,
	         EXISTS (SELECT 1 FROM assignment_declarations d WHERE d.client_id=c.id AND d.budget='entlastung'
	                 AND daterange(d.valid_from, d.valid_until, '[]') && daterange($2::date, $3::date))),
	c.assignment_default_verhinderung`

// chosenAssignments is the choice stored with a signature, nil when the client
// was not asked.
func chosenAssignments(entlastung, verhinderung *bool) *Assignments {
	if entlastung == nil || verhinderung == nil {
		return nil
	}
	return &Assignments{Entlastung: *entlastung, Verhinderung: *verhinderung}
}

// printed names the chosen assignments the way the service proof lists them.
func (a *Assignments) printed() []string {
	var names []string
	if a != nil && a.Entlastung {
		names = append(names, pdf.AssignmentEntlastung)
	}
	if a != nil && a.Verhinderung {
		names = append(names, pdf.AssignmentVerhinderung)
	}
	return names
}

func (s *Server) setAssignmentDefaults(w http.ResponseWriter, r *http.Request) {
	var req assignmentsRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	saved, refusal := s.env(r).setAssignmentDefaults(chi.URLParam(r, "id"), req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

// setAssignmentDefaults fixes the preselection for the client's coming
// signatures and answers it for the current month. An assignment the request
// leaves out keeps what it follows now.
func (e actionEnv) setAssignmentDefaults(clientID string, req assignmentsRequest) (Assignments, *actionError) {
	if req.Entlastung == nil && req.Verhinderung == nil {
		return Assignments{}, refuse(http.StatusBadRequest, "invalid payload")
	}
	if !mustUUID(clientID) {
		return Assignments{}, refuse(http.StatusNotFound, "client not found")
	}
	var archived bool
	err := e.Q.QueryRow(e.Ctx, `SELECT archived_at IS NOT NULL FROM clients WHERE tenant_id=$1 AND id=$2 FOR NO KEY UPDATE`,
		e.Claims.TenantID, clientID).Scan(&archived)
	if errors.Is(err, pgx.ErrNoRows) {
		return Assignments{}, refuse(http.StatusNotFound, "client not found")
	}
	if err != nil {
		return Assignments{}, refuse(http.StatusInternalServerError, "could not load client")
	}
	if archived {
		return Assignments{}, refuse(http.StatusConflict, "an archived client is read-only")
	}
	var saved Assignments
	month := monthStart(time.Now())
	if err := e.Q.QueryRow(e.Ctx, `
		UPDATE clients c SET
			assignment_default_entlastung=COALESCE($5, c.assignment_default_entlastung),
			assignment_default_verhinderung=COALESCE($6, c.assignment_default_verhinderung)
		WHERE c.tenant_id=$1 AND c.id=$4
		RETURNING `+assignmentDefaults,
		e.Claims.TenantID, month.Format(dayLayout), month.AddDate(0, 1, 0).Format(dayLayout), clientID,
		req.Entlastung, req.Verhinderung).Scan(&saved.Entlastung, &saved.Verhinderung); err != nil {
		return Assignments{}, refuse(http.StatusInternalServerError, "could not update client")
	}
	e.audit("assignment_defaults", "client", clientID, nil, req)
	return saved, nil
}
