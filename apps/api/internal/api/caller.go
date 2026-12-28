package api

import (
	"context"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"matthias/api/internal/auth"
)

// RoleRef names one role of a login.
type RoleRef struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	System bool   `json:"system"`
}

// Caller is who makes a request and what they may do in it. The identity comes
// from the token or API key; roles, grants and modules from the database, read
// anew for every request so that changes apply at once.
type Caller struct {
	auth.Claims
	Roles           []RoleRef
	Grants          Grants
	Modules         []string
	DisabledModules []string
}

// kind is "kunde" for a login linked to a client and "personal" otherwise.
func (c *Caller) kind() string { return kindOf(c.ClientID) }

// roleKeyList lists the caller's role keys, sorted.
func (c *Caller) roleKeyList() []string {
	keys := make([]string, len(c.Roles))
	for i, r := range c.Roles {
		keys[i] = r.Key
	}
	slices.Sort(keys)
	return keys
}

// roleKeys joins the caller's role keys, sorted, as the audit log records them.
func (c *Caller) roleKeys() string { return strings.Join(c.roleKeyList(), ",") }

// roleRefs describes role keys when only the keys are at hand: system roles
// get their name, own roles show their key.
func roleRefs(keys []string) []RoleRef {
	refs := make([]RoleRef, len(keys))
	for i, key := range keys {
		refs[i] = RoleRef{Key: key, Name: key}
		if r, ok := systemRoleByKey[key]; ok {
			refs[i] = RoleRef{Key: key, Name: r.Name, System: true}
		}
	}
	return refs
}

// roleNames lists the caller's role names for people to read.
func (c *Caller) roleNames() string {
	names := make([]string, len(c.Roles))
	for i, r := range c.Roles {
		names[i] = r.Name
	}
	return strings.Join(names, ", ")
}

// moduleActive reports whether the tenant of the caller uses the module.
func (c *Caller) moduleActive(module string) bool { return slices.Contains(c.Modules, module) }

// sessionAccess is what session_access returns for a login.
type sessionAccess struct {
	TokenVersion    int
	RoleKeys        []string
	RoleNames       []*string
	CustomGrants    []string
	DisabledModules []string
}

const sessionAccessColumns = `a.token_version, a.role_keys, a.role_names, a.custom_grants, a.disabled_modules`

func (a *sessionAccess) scanTargets() []any {
	return []any{&a.TokenVersion, &a.RoleKeys, &a.RoleNames, &a.CustomGrants, &a.DisabledModules}
}

// newCaller combines the identity with the login's access: system roles take
// their grants from the catalog, own roles from the database. Per permission
// the widest scope wins.
func newCaller(claims auth.Claims, a sessionAccess) *Caller {
	c := &Caller{Claims: claims, Roles: roleRefs(a.RoleKeys),
		Modules: activeModules(a.DisabledModules), DisabledModules: a.DisabledModules}
	var system []string
	for i, r := range c.Roles {
		if r.System {
			system = append(system, r.Key)
		} else if i < len(a.RoleNames) && a.RoleNames[i] != nil {
			c.Roles[i].Name = *a.RoleNames[i]
		}
	}
	c.Grants = effectiveGrants(system...)
	for _, grant := range a.CustomGrants {
		key, scope, err := parseGrant(grant)
		if err != nil {
			// A grant the catalog no longer knows gives nothing.
			slog.Warn("ignoring an unknown grant of a role", "grant", grant, "error", err)
			continue
		}
		if scope > c.Grants[key] {
			c.Grants[key] = scope
		}
	}
	if isClientAccount(c) {
		maps.DeleteFunc(c.Grants, func(permission string, _ Scope) bool { return chatPermission(permission) })
	}
	return c
}

// loadCaller reads the login's access outside a request transaction; ok is
// false when the login may not sign in.
func (s *Server) loadCaller(ctx context.Context, claims auth.Claims) (*Caller, bool) {
	var a sessionAccess
	err := s.db.QueryRow(ctx, `SELECT `+sessionAccessColumns+` FROM session_access($1::uuid, $2::uuid) a`,
		claims.UserID, claims.TenantID).Scan(a.scanTargets()...)
	if err != nil {
		return nil, false
	}
	return s.callerFor(claims, a), true
}

// userOf is the caller as /me and the login answer describe them.
func userOf(c *Caller) User {
	user := User{
		ID: c.UserID, TenantID: c.TenantID, TenantName: c.TenantName, Name: c.Name,
		Email: c.Email, Team: c.Team, Kind: c.kind(), Roles: c.Roles,
		Permissions: c.Grants.grantStrings(), Modules: c.Modules,
	}
	if c.EmployeeID != "" {
		user.EmployeeID = &c.EmployeeID
	}
	if c.ClientID != "" {
		user.ClientID = &c.ClientID
	}
	return user
}
