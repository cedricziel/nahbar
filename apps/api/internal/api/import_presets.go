package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

var errImportPresetNotFound = errors.New("import preset not found")

type importPreset struct {
	ID        string            `json:"id"`
	Kind      string            `json:"kind"`
	Name      string            `json:"name"`
	Mapping   map[string]string `json:"mapping"`
	CreatedAt time.Time         `json:"createdAt"`
	UpdatedAt time.Time         `json:"updatedAt"`
}

const importPresetSelect = `SELECT id::text, kind, name, mapping::text, created_at, updated_at FROM import_presets`

func scanImportPreset(row pgx.Row) (importPreset, error) {
	var preset importPreset
	var mapping string
	err := row.Scan(&preset.ID, &preset.Kind, &preset.Name, &mapping, &preset.CreatedAt, &preset.UpdatedAt)
	if err != nil {
		return preset, err
	}
	if err := json.Unmarshal([]byte(mapping), &preset.Mapping); err != nil {
		return preset, err
	}
	if preset.Mapping == nil {
		preset.Mapping = map[string]string{}
	}
	return preset, nil
}

// loadImportPreset reads a preset of the caller's tenant. Another tenant's
// preset is invisible through row-level security, so it reads as not found.
func (s *Server) loadImportPreset(r *http.Request, id, kind string) (importPreset, error) {
	if !mustUUID(id) {
		return importPreset{}, errImportPresetNotFound
	}
	query := importPresetSelect + ` WHERE tenant_id=$1 AND id=$2::uuid`
	args := []any{claimsFrom(r.Context()).TenantID, id}
	if kind != "" {
		query += ` AND kind=$3`
		args = append(args, kind)
	}
	preset, err := scanImportPreset(s.q(r).QueryRow(r.Context(), query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return importPreset{}, errImportPresetNotFound
	}
	return preset, err
}

// importKindAllowed answers 403 unless the caller may import kind. The route
// guard covers the kind-specific import routes; the preset routes carry the
// kind in their payload, so they check it here.
func (s *Server) importKindAllowed(w http.ResponseWriter, r *http.Request, kind *importKind) bool {
	c := claimsFrom(r.Context())
	switch kind.Key {
	case "employees":
		if !can(c, kind.Permission) || !can(c, "zugaenge.verwalten") {
			fail(w, http.StatusForbidden, "not allowed for this role")
			return false
		}
	case "assignments":
		if !can(c, kind.Permission) || scopeOf(c, kind.Permission) != ScopeAll {
			fail(w, http.StatusForbidden, "not allowed for this role")
			return false
		}
	default:
		if !can(c, kind.Permission) {
			fail(w, http.StatusForbidden, "not allowed for this role")
			return false
		}
	}
	return true
}

func importKindFromQuery(r *http.Request) (*importKind, bool) {
	kind := importKindByKey(strings.TrimSpace(r.URL.Query().Get("kind")))
	return kind, kind != nil
}

func (s *Server) listImportPresets(w http.ResponseWriter, r *http.Request) {
	kind, ok := importKindFromQuery(r)
	if !ok {
		fail(w, http.StatusBadRequest, "kind must be clients, employees, assignments or payers")
		return
	}
	if !s.importKindAllowed(w, r, kind) {
		return
	}
	rows, err := s.q(r).Query(r.Context(), importPresetSelect+` WHERE tenant_id=$1 AND kind=$2 ORDER BY lower(name), id`,
		claimsFrom(r.Context()).TenantID, kind.Key)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load presets")
		return
	}
	defer rows.Close()
	items := []importPreset{}
	for rows.Next() {
		preset, err := scanImportPreset(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read preset")
			return
		}
		items = append(items, preset)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

type saveImportPresetRequest struct {
	Kind      string            `json:"kind"`
	Name      string            `json:"name"`
	Mapping   map[string]string `json:"mapping"`
	Overwrite bool              `json:"overwrite"`
}

func (s *Server) saveImportPreset(w http.ResponseWriter, r *http.Request) {
	var req saveImportPresetRequest
	if err := decodeImport(w, r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	kind := importKindByKey(strings.TrimSpace(req.Kind))
	if kind == nil {
		fail(w, http.StatusBadRequest, "kind must be clients, employees, assignments or payers")
		return
	}
	if !s.importKindAllowed(w, r, kind) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	errs := fieldErrors{}
	if req.Name == "" {
		errs.add("name", "required")
	} else if len([]rune(req.Name)) > 80 {
		errs.add("name", "invalid")
	}
	mapping := map[string]string{}
	for field, column := range req.Mapping {
		if _, known := kind.field(field); !known {
			errs.add("mapping", "invalid")
			continue
		}
		column = strings.TrimSpace(column)
		if column == "" || len([]rune(column)) > 200 {
			errs.add("mapping", "invalid")
			continue
		}
		mapping[field] = column
	}
	if len(mapping) == 0 {
		errs.add("mapping", "required")
	}
	if len(errs) > 0 {
		failValidation(w, errs)
		return
	}
	encoded, _ := json.Marshal(mapping)
	tenantID := claimsFrom(r.Context()).TenantID
	existing, err := s.loadImportPresetByName(r, kind.Key, req.Name)
	switch {
	case err == nil && !req.Overwrite:
		failConflict(w, "name", "duplicate")
		return
	case err == nil:
		_, err = s.q(r).Exec(r.Context(), `
			UPDATE import_presets SET mapping=$3, updated_at=now()
			WHERE tenant_id=$1 AND id=$2`, tenantID, existing.ID, string(encoded))
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not update preset")
			return
		}
		updated, err := s.loadImportPreset(r, existing.ID, kind.Key)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not reload preset")
			return
		}
		s.audit(r, "update", "import_preset", updated.ID, nil, map[string]any{"kind": kind.Key, "name": updated.Name})
		writeJSON(w, http.StatusOK, updated)
		return
	case !errors.Is(err, errImportPresetNotFound):
		fail(w, http.StatusInternalServerError, "could not check preset name")
		return
	}
	var id string
	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO import_presets (tenant_id, kind, name, mapping, created_by)
		VALUES ($1,$2,$3,$4,NULLIF($5,'')::uuid) RETURNING id::text`,
		tenantID, kind.Key, req.Name, string(encoded), claimsFrom(r.Context()).UserID).Scan(&id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not save preset")
		return
	}
	s.audit(r, "create", "import_preset", id, nil, map[string]any{"kind": kind.Key, "name": req.Name})
	created, err := s.loadImportPreset(r, id, kind.Key)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not reload preset")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) loadImportPresetByName(r *http.Request, kind, name string) (importPreset, error) {
	preset, err := scanImportPreset(s.q(r).QueryRow(r.Context(),
		importPresetSelect+` WHERE tenant_id=$1 AND kind=$2 AND lower(name)=lower($3)`,
		claimsFrom(r.Context()).TenantID, kind, name))
	if errors.Is(err, pgx.ErrNoRows) {
		return importPreset{}, errImportPresetNotFound
	}
	return preset, err
}

func (s *Server) deleteImportPreset(w http.ResponseWriter, r *http.Request) {
	preset, err := s.loadImportPreset(r, chi.URLParam(r, "id"), "")
	if errors.Is(err, errImportPresetNotFound) {
		fail(w, http.StatusNotFound, "preset not found")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load preset")
		return
	}
	kind := importKindByKey(preset.Kind)
	if kind == nil || !s.importKindAllowed(w, r, kind) {
		return
	}
	tag, err := s.q(r).Exec(r.Context(), `DELETE FROM import_presets WHERE tenant_id=$1 AND id=$2::uuid`,
		claimsFrom(r.Context()).TenantID, preset.ID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not delete preset")
		return
	}
	if tag.RowsAffected() == 0 {
		fail(w, http.StatusNotFound, "preset not found")
		return
	}
	s.audit(r, "delete", "import_preset", preset.ID, nil, nil)
	w.WriteHeader(http.StatusNoContent)
}

// decodeImport reads an import or preset body. The content may be 5 MB of CSV
// plus JSON escaping, so the usual 4 MB decoder limit is too small.
func decodeImport(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, importBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}
