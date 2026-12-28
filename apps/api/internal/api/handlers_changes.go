package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

func (s *Server) changeReader(r *http.Request) changeReader {
	c := claimsFrom(r.Context())
	cr := changeReader{ctx: r.Context(), q: s.q(r), tenantID: c.TenantID, wages: can(c, "verguetung.lesen"), documents: can(c, "personalakte.lesen"), chatUser: chatReaderID(c)}
	if scopeOf(c, "verguetung.lesen") == ScopeTeam {
		cr.wageTeam = &c.Team
	}
	return cr
}

// listChanges is the tenant-wide change log: business events with the data
// changes of their transaction, newest first. A transaction that wrote several
// events carries its changes under the first of them.
//
// The cursor is a seq and serves paging in the app. seq does not follow commit
// order, so a reader that must not miss entries (sync, export, webhooks) cannot
// use this endpoint's cursor. It reads tx_id < pg_snapshot_xmin(pg_current_snapshot())
// and keeps the transaction id as its position, as the design describes.
func (s *Server) listChanges(w http.ResponseWriter, r *http.Request) {
	f, problem := parseChangeFilter(r.URL.Query().Get)
	if problem != "" {
		failWith(w, http.StatusBadRequest, problem, userMessage{text: "Bitte die Filter des Änderungsprotokolls prüfen."})
		return
	}
	items, next, err := s.changeReader(r).feed(f)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the change log")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "nextCursor": next})
}

// historyTarget reads and validates {entity} and {id} of the history routes.
func historyTarget(w http.ResponseWriter, r *http.Request) (entity, id string, ok bool) {
	entity, id = chi.URLParam(r, "entity"), chi.URLParam(r, "id")
	if !entityNamePattern.MatchString(entity) || !uuidPattern.MatchString(id) {
		fail(w, http.StatusBadRequest, "entity must be a name like client and id a UUID")
		return "", "", false
	}
	return entity, id, true
}

// failHistory answers a failed history read: 404 when nothing was recorded.
func failHistory(w http.ResponseWriter, err error, notFound string) {
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, notFound)
		return
	}
	fail(w, http.StatusInternalServerError, "could not read the history")
}

// entityHistory lists the versions of one entity, newest first.
func (s *Server) entityHistory(w http.ResponseWriter, r *http.Request) {
	entity, id, ok := historyTarget(w, r)
	if !ok {
		return
	}
	out, err := s.changeReader(r).history(entity, id)
	if err != nil {
		failHistory(w, err, "no history for this record")
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// entityVersion returns the state after one version. With ?compare=<version>
// it returns the fields that differ between the two versions instead.
func (s *Server) entityVersion(w http.ResponseWriter, r *http.Request) {
	entity, id, ok := historyTarget(w, r)
	if !ok {
		return
	}
	version, err := strconv.Atoi(chi.URLParam(r, "version"))
	if err != nil || version < 1 {
		fail(w, http.StatusBadRequest, "version must be a positive number")
		return
	}
	reader := s.changeReader(r)
	if v := r.URL.Query().Get("compare"); v != "" {
		other, err := strconv.Atoi(v)
		if err != nil || other < 1 {
			fail(w, http.StatusBadRequest, "compare must be a positive version number")
			return
		}
		out, err := reader.compare(entity, id, version, other)
		if err != nil {
			failHistory(w, err, "version not found")
			return
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	detail, err := reader.version(entity, id, version)
	if err != nil {
		failHistory(w, err, "version not found")
		return
	}
	writeJSON(w, http.StatusOK, detail)
}
