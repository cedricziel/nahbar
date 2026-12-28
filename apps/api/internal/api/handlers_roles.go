package api

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// PermissionInfo is a permission of the catalog with the scopes a role may
// hold it with; an empty list means it is granted as a whole.
type PermissionInfo struct {
	Key    string   `json:"key"`
	Name   string   `json:"name"`
	Scopes []string `json:"scopes"`
}

type modulePermissions struct {
	Key         string           `json:"key"`
	Name        string           `json:"name"`
	Permissions []PermissionInfo `json:"permissions"`
}

type scopeInfo struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// listPermissions answers the catalog grouped by module, so the app can build
// the role editor from it.
func (s *Server) listPermissions(w http.ResponseWriter, _ *http.Request) {
	items := make([]modulePermissions, 0, len(modules))
	for _, m := range modules {
		if s.withheld(m.Key) {
			continue
		}
		group := modulePermissions{Key: m.Key, Name: m.Name, Permissions: []PermissionInfo{}}
		for _, p := range permissions {
			if p.Module != m.Key {
				continue
			}
			scopes := make([]string, len(p.Scopes))
			for i, sc := range p.Scopes {
				scopes[i] = sc.String()
			}
			group.Permissions = append(group.Permissions, PermissionInfo{Key: p.Key, Name: p.Name, Scopes: scopes})
		}
		items = append(items, group)
	}
	scopes := []scopeInfo{}
	for _, sc := range []Scope{ScopeAll, ScopeTeam, ScopeOwn} {
		scopes = append(scopes, scopeInfo{Key: sc.String(), Name: scopeLabels[sc]})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "scopes": scopes})
}

// RoleInfo is a system or own role of the tenant.
type RoleInfo struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	System      bool     `json:"system"`
	Permissions []string `json:"permissions"`
	UserCount   int      `json:"userCount"`
	id          string
	grants      Grants
}

func systemRoleInfo(r SystemRole) RoleInfo {
	g := systemRoleGrantsMap[r.Key]
	return RoleInfo{Key: r.Key, Name: r.Name, Kind: r.Kind, System: true, Permissions: g.grantStrings(), grants: g}
}

// tenantRoles lists the system roles in catalog order, then the tenant's own
// roles by name. Only own roles carry their number of logins.
func (s *Server) tenantRoles(r *http.Request) ([]RoleInfo, error) {
	out := []RoleInfo{}
	for _, sr := range systemRoles {
		out = append(out, systemRoleInfo(sr))
	}
	rows, err := s.q(r).Query(r.Context(), roleSelect+` ORDER BY lower(name), key`)
	if err != nil {
		return nil, err
	}
	own, err := pgx.CollectRows(rows, scanRole)
	if err != nil {
		return nil, err
	}
	return append(out, own...), nil
}

const roleSelect = `SELECT id::text, key, name, kind, permissions,
	(SELECT count(*)::int FROM user_roles ur WHERE ur.role_key = roles.key) FROM roles`

func scanRole(row pgx.CollectableRow) (RoleInfo, error) {
	var ri RoleInfo
	var stored []string
	if err := row.Scan(&ri.id, &ri.Key, &ri.Name, &ri.Kind, &stored, &ri.UserCount); err != nil {
		return ri, err
	}
	// A grant the catalog no longer knows gives nothing, as in newCaller.
	ri.grants, _ = parseGrants(stored)
	ri.Permissions = ri.grants.grantStrings()
	return ri, nil
}

// parseGrants reads grants against the catalog and returns the ones it
// rejects: unknown permissions or scopes and permissions listed twice.
func parseGrants(grants []string) (Grants, []string) {
	g := Grants{}
	var invalid []string
	for _, grant := range grants {
		key, scope, err := parseGrant(grant)
		if err != nil || g.has(key) {
			invalid = append(invalid, grant)
			continue
		}
		g[key] = scope
	}
	return g, invalid
}

func (s *Server) listRoles(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	// The login editor needs the roles to pick from, the role editor to edit.
	if !can(c, "zugaenge.verwalten") && !can(c, "rollen.verwalten") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	roles, err := s.tenantRoles(r)
	if err == nil {
		err = s.countSystemRoles(r, roles)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load roles")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": roles})
}

// countSystemRoles fills in how many logins hold each system role.
func (s *Server) countSystemRoles(r *http.Request, roles []RoleInfo) error {
	keys := make([]string, 0, len(systemRoles))
	for _, role := range systemRoles {
		keys = append(keys, role.Key)
	}
	rows, err := s.q(r).Query(r.Context(), `SELECT role_key, count(*)::int FROM user_roles
		WHERE role_key = ANY($1) GROUP BY role_key`, keys)
	if err != nil {
		return err
	}
	held, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct {
		Key   string
		Count int
	}])
	if err != nil {
		return err
	}
	for _, h := range held {
		for i := range roles {
			if roles[i].System && roles[i].Key == h.Key {
				roles[i].UserCount = h.Count
			}
		}
	}
	return nil
}

type roleRequest struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	Permissions []string `json:"permissions"`
}

var roleKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,39}$`)

// validate checks the request and parses its grants; existing is the role
// being changed, whose key and kind stay as they are.
func (req *roleRequest) validate(existing *RoleInfo) (Grants, fieldErrors) {
	req.Name = strings.TrimSpace(req.Name)
	f := fieldErrors{}
	if existing != nil {
		f.ensure(req.Key == "" || req.Key == existing.Key, "key", "invalid")
		f.ensure(req.Kind == "" || req.Kind == existing.Kind, "kind", "invalid")
		req.Key, req.Kind = existing.Key, existing.Kind
	}
	_, system := systemRoleByKey[req.Key]
	f.require("key", req.Key)
	f.ensure(roleKeyPattern.MatchString(req.Key) && !system, "key", "invalid")
	f.require("name", req.Name)
	f.ensure(len([]rune(req.Name)) <= 80, "name", "invalid")
	f.ensure(req.Kind == kindStaff || req.Kind == kindClient, "kind", "invalid")
	g, invalid := parseGrants(req.Permissions)
	f.ensure(len(invalid) == 0, "permissions", "invalid")
	if req.Kind == kindClient {
		for permission := range g {
			f.ensure(!chatPermission(permission), "permissions", "invalid")
		}
	}
	return g, f
}

func (ri RoleInfo) audited() map[string]any {
	return map[string]any{"key": ri.Key, "name": ri.Name, "kind": ri.Kind, "permissions": ri.Permissions}
}

// mayDefine reports whether the caller may let a role hold grants. A role may
// end up with anybody, so a scoped grant needs the caller's widest scope.
func mayDefine(c *Caller, g Grants) bool {
	return reachOf(c).contains(reach{Grants: g})
}

func (s *Server) createRole(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req roleRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	g, f := req.validate(nil)
	if len(f) > 0 {
		failValidation(w, f)
		return
	}
	if !mayDefine(c, g) {
		fail(w, http.StatusForbidden, "you may not grant these permissions")
		return
	}
	held := Grants{}
	if req.Kind == kindStaff {
		held["chat.nutzen"] = ScopeAll
	}
	s.keepChatGrants(g, held)
	role := RoleInfo{Key: req.Key, Name: req.Name, Kind: req.Kind, Permissions: g.grantStrings(), grants: g}
	err := s.q(r).QueryRow(r.Context(), `
		INSERT INTO roles (tenant_id, key, name, kind, permissions) VALUES ($1,$2,$3,$4,$5) RETURNING id::text`,
		c.TenantID, role.Key, role.Name, role.Kind, role.Permissions).Scan(&role.id)
	if isUniqueViolation(err) {
		failConflict(w, "key", "duplicate")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create role")
		return
	}
	s.audit(r, "create", "role", role.id, nil, role.audited())
	writeJSON(w, http.StatusCreated, role)
}

// ownRole loads the tenant's own role named in the URL, locked against
// concurrent changes. It answers the request itself and returns false when the
// role is missing, is a system role or lies beyond the caller's rights.
func (s *Server) ownRole(w http.ResponseWriter, r *http.Request) (RoleInfo, bool) {
	key := chi.URLParam(r, "key")
	if _, system := systemRoleByKey[key]; system {
		fail(w, http.StatusForbidden, "system roles cannot be changed")
		return RoleInfo{}, false
	}
	rows, err := s.q(r).Query(r.Context(), roleSelect+` WHERE key=$1 FOR UPDATE`, key)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load role")
		return RoleInfo{}, false
	}
	role, err := pgx.CollectExactlyOneRow(rows, scanRole)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "role not found")
		return role, false
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load role")
		return role, false
	}
	if !mayDefine(claimsFrom(r.Context()), role.grants) {
		fail(w, http.StatusForbidden, "you may not grant these permissions")
		return role, false
	}
	return role, true
}

// updateRole renames a role or changes its grants. Logins holding it get the
// new grants with their next request, as session_access reads them each time.
func (s *Server) updateRole(w http.ResponseWriter, r *http.Request) {
	var req roleRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	before, ok := s.ownRole(w, r)
	if !ok {
		return
	}
	g, f := req.validate(&before)
	if len(f) > 0 {
		failValidation(w, f)
		return
	}
	if !mayDefine(claimsFrom(r.Context()), g) {
		fail(w, http.StatusForbidden, "you may not grant these permissions")
		return
	}
	s.keepChatGrants(g, before.grants)
	after := before
	after.Name, after.Permissions, after.grants = req.Name, g.grantStrings(), g
	if _, err := s.q(r).Exec(r.Context(), `UPDATE roles SET name=$1, permissions=$2, updated_at=now() WHERE id=$3`,
		after.Name, after.Permissions, after.id); err != nil {
		fail(w, http.StatusInternalServerError, "could not update role")
		return
	}
	s.audit(r, "update", "role", after.id, before.audited(), after.audited())
	writeJSON(w, http.StatusOK, after)
}

func (s *Server) deleteRole(w http.ResponseWriter, r *http.Request) {
	if err := s.lockChatRoomsNaming(r, chi.URLParam(r, "key")); err != nil {
		fail(w, http.StatusInternalServerError, "could not delete role")
		return
	}
	role, ok := s.ownRole(w, r)
	if !ok {
		return
	}
	if role.UserCount > 0 {
		fail(w, http.StatusConflict, "role is assigned")
		return
	}
	_, err := s.q(r).Exec(r.Context(), `DELETE FROM roles WHERE id=$1`, role.id)
	if err == nil {
		// A new role of the same key must not open the chat rooms of this one.
		_, err = s.q(r).Exec(r.Context(), `UPDATE chat_rooms SET role_keys = array_remove(role_keys, $1), updated_at = now()
			WHERE $1 = ANY(role_keys)`, role.Key)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not delete role")
		return
	}
	s.audit(r, "delete", "role", role.id, role.audited(), nil)
	w.WriteHeader(http.StatusNoContent)
}

// roleCatalog is the tenant's system and own roles by key.
type roleCatalog map[string]RoleInfo

func (s *Server) roleCatalog(r *http.Request) (roleCatalog, error) {
	roles, err := s.tenantRoles(r)
	if err != nil {
		return nil, err
	}
	rc := roleCatalog{}
	for _, role := range roles {
		rc[role.Key] = role
	}
	return rc, nil
}

// grants is the union of the roles' grants; per permission the widest scope
// wins. A key the tenant does not have gives nothing.
func (rc roleCatalog) grants(keys []string) Grants {
	out := Grants{}
	for _, key := range keys {
		out.widen(rc[key].grants)
	}
	return out
}

// refs describes role keys with the names the tenant gave its own roles.
func (rc roleCatalog) refs(keys []string) []RoleRef {
	refs := roleRefs(keys)
	for i := range refs {
		if role, ok := rc[refs[i].Key]; ok {
			refs[i].Name = role.Name
		}
	}
	return refs
}
