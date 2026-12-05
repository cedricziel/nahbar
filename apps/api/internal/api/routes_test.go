package api

import (
	"net/http"
	"testing"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/config"
)

// TestRoutesNeedTheLegacyPermissions checks the router against legacyRoutes:
// every authenticated route is registered once, with the permission whose
// grants TestSystemRolesGrantExactlyTheLegacyRoutes compared with the roles
// requireRoles let through.
func TestRoutesNeedTheLegacyPermissions(t *testing.T) {
	s := New(config.Config{}, nil)
	handler := s.Handler()

	want := map[string]string{}
	for _, r := range legacyRoutes {
		path := r.Pattern
		if path != "/mcp" {
			path = "/api/v1" + path
		}
		want[r.Method+" "+path] = r.Permission
	}
	got := map[string]routeSpec{}
	for _, spec := range s.routes {
		key := spec.Method + " " + spec.Pattern
		if _, dup := got[key]; dup {
			t.Errorf("%s registered twice", key)
		}
		got[key] = spec
		if _, ok := want[key]; !ok {
			t.Errorf("%s is not in legacyRoutes", key)
		}
		if p, ok := permissionByKey[spec.Permission]; ok && p.Module != spec.Module {
			t.Errorf("%s in module %s needs %s from module %s", key, spec.Module, spec.Permission, p.Module)
		}
	}
	for key, perm := range want {
		spec, ok := got[key]
		if !ok {
			t.Errorf("%s is missing from the router", key)
			continue
		}
		if spec.Permission != perm {
			t.Errorf("%s needs %q, want %q", key, spec.Permission, perm)
		}
	}

	served := 0
	_ = chi.Walk(handler.(chi.Routes), func(method, pattern string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if _, ok := got[method+" "+pattern]; ok {
			served++
		}
		return nil
	})
	if served != len(got) {
		t.Errorf("router serves %d of the %d recorded routes", served, len(got))
	}
}
