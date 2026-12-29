package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// ChatVisit is a visit linked in a message: day, time and service as they were
// when it was sent, and the client only for a reader who may open the visit.
type ChatVisit struct {
	// ID is nil once the visit is gone.
	ID      *string   `json:"id"`
	Start   time.Time `json:"start"`
	End     time.Time `json:"end"`
	Service string    `json:"service"`
	Client  string    `json:"client,omitempty"`
	Address string    `json:"address,omitempty"`
}

// openVisit is what the caller sees of a visit they may open.
type openVisit struct {
	start, end               time.Time
	service, client, address string
	// linkable says whether a message may name the visit: published and, as a
	// visit still to be replanned is not, binding.
	linkable bool
}

// openVisits are those of ids the caller may open, by the rules of getVisit.
func (s *Server) openVisits(r *http.Request, ids []string) (map[string]openVisit, error) {
	c := claimsFrom(r.Context())
	out := map[string]openVisit{}
	if len(ids) == 0 || !c.moduleActive("einsaetze") || !can(c, "einsaetze.lesen") {
		return out, nil
	}
	args := append([]any{ids, ownOnly(c, "einsaetze.lesen"), ownEmployeeID(c)}, teamScopeParams(c, "einsaetze.lesen")...)
	rows, err := s.q(r).Query(r.Context(), `SELECT v.id::text, v.planned_start, v.planned_end, s.name, v.published_at IS NOT NULL AND `+boundVisitSQL+`,
			c.first_name || ' ' || c.last_name, c.street, c.zip, c.city
		FROM visits v
		JOIN clients c ON c.id = v.client_id
		JOIN employees e ON e.id = v.employee_id
		JOIN service_types s ON s.id = v.service_type_id
		WHERE v.id = ANY($1::uuid[])
			AND (NOT $2 OR v.employee_id = $3::uuid AND v.published_at IS NOT NULL AND `+boundVisitSQL+`)
			AND `+teamScopeCond("e.team", "e.id", 4), args...)
	if err != nil {
		return nil, err
	}
	var id, street, zip, city string
	var v openVisit
	_, err = pgx.ForEachRow(rows, []any{&id, &v.start, &v.end, &v.service, &v.linkable, &v.client, &street, &zip, &city}, func() error {
		v.address = strings.Trim(street+", "+strings.TrimSpace(zip+" "+city), ", ")
		out[id] = v
		return nil
	})
	return out, err
}
