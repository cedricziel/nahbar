package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/addressbook"
	"matthias/api/internal/travel"
)

// positionRequest sets the position of an address by hand: with coordinates,
// with an address nearby that the register knows, or back to the lookup.
type positionRequest struct {
	Lat       *float64 `json:"lat"`
	Lng       *float64 `json:"lng"`
	Street    string   `json:"street"`
	Zip       string   `json:"zip"`
	City      string   `json:"city"`
	Automatic bool     `json:"automatic"`
}

// plausibleLat and plausibleLng hold Germany and its surroundings. They catch
// swapped coordinates, which are valid numbers but lie in the Indian Ocean.
func plausibleLat(v float64) bool { return v >= 47 && v <= 55.5 }
func plausibleLng(v float64) bool { return v >= 5 && v <= 16 }

// setPosition answers PUT on the position of one kind of record. entity is the
// audit entity; table is ignored for the tenant itself.
func (s *Server) setPosition(rec addressbook.Record, table, entity string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenantID := claimsFrom(r.Context()).TenantID
		id := tenantID
		if rec != addressbook.Office {
			if id = chi.URLParam(r, "id"); !mustUUID(id) {
				fail(w, http.StatusNotFound, entity+" not found")
				return
			}
			var archived bool
			err := s.q(r).QueryRow(r.Context(), `SELECT archived_at IS NOT NULL FROM `+table+` WHERE tenant_id=$1 AND id=$2 FOR UPDATE`,
				tenantID, id).Scan(&archived)
			switch {
			case errors.Is(err, pgx.ErrNoRows):
				fail(w, http.StatusNotFound, entity+" not found")
				return
			case err != nil:
				fail(w, http.StatusInternalServerError, "could not load "+entity)
				return
			case archived && rec == addressbook.Client:
				fail(w, http.StatusConflict, "an archived client is read-only")
				return
			case archived:
				fail(w, http.StatusConflict, "an archived employee is read-only")
				return
			}
		}
		var req positionRequest
		if err := decode(r, &req); err != nil {
			fail(w, http.StatusBadRequest, "invalid payload")
			return
		}
		before, err := rec.Load(r.Context(), s.q(r), tenantID, id)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load the position")
			return
		}
		next, errs, err := s.chosenPosition(r, req, before.Address)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not look up the address")
			return
		}
		if len(errs) > 0 {
			failValidation(w, errs)
			return
		}
		if err := rec.Save(r.Context(), s.q(r), tenantID, id, next); err != nil {
			fail(w, http.StatusInternalServerError, "could not save the position")
			return
		}
		s.audit(r, "set_position", entity, id,
			map[string]any{"positionStatus": before.Status}, map[string]any{"positionStatus": next.Status})
		writeJSON(w, http.StatusOK, map[string]any{"positionStatus": next.Status})
	}
}

func (s *Server) chosenPosition(r *http.Request, req positionRequest, address addressbook.Address) (addressbook.Position, fieldErrors, error) {
	switch {
	case req.Automatic:
		p, err := addressbook.Find(r.Context(), s.q(r), address)
		return p, nil, err
	case req.Lat != nil && req.Lng != nil:
		p := travel.Point{Lat: *req.Lat, Lng: *req.Lng}
		if !plausibleLat(p.Lat) || !plausibleLng(p.Lng) {
			return addressbook.Position{}, fieldErrors{"coordinates": "out_of_range"}, nil
		}
		return addressbook.Position{Point: p, Status: addressbook.Manual}, nil, nil
	case req.Street != "":
		p, err := addressbook.Find(r.Context(), s.q(r), addressbook.Address{Street: req.Street, Zip: req.Zip, City: req.City})
		if err == nil && p.Status != addressbook.Found {
			return p, fieldErrors{"street": string(p.Status)}, nil
		}
		p.Status = addressbook.Manual
		return p, nil, err
	}
	return addressbook.Position{}, fieldErrors{"coordinates": "required"}, nil
}
