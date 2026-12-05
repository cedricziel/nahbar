package api

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// routeSpec records how a route is guarded: its module and the permission
// the caller needs ("" for routes every signed-in caller reaches, where the
// handler narrows the data itself).
type routeSpec struct {
	Method, Pattern, Module, Permission string
}

// moduleRouter registers the routes of one module.
type moduleRouter struct {
	s      *Server
	r      chi.Router
	module string
	prefix string
}

// moduleRoutes lists each module's route registration in mounting order.
var moduleRoutes = []struct {
	module   string
	register func(*Server, moduleRouter)
}{
	{"kern", (*Server).kernRoutes},
	{"einsatzplanung", (*Server).einsatzplanungRoutes},
	{"einsaetze", (*Server).einsaetzeRoutes},
	{"abwesenheiten", (*Server).abwesenheitenRoutes},
	{"fahrtkosten", (*Server).fahrtkostenRoutes},
	{"abrechnung", (*Server).abrechnungRoutes},
	{"mahnwesen", (*Server).mahnwesenRoutes},
	{"buchhaltungsexport", (*Server).buchhaltungsexportRoutes},
	{"kundendokumente", (*Server).kundendokumenteRoutes},
	{"assistent", (*Server).assistentRoutes},
	{"webhooks", (*Server).webhooksRoutes},
}

func (s *Server) mountModules(r chi.Router, prefix string) {
	for _, m := range moduleRoutes {
		m.register(s, moduleRouter{s: s, r: r, module: m.module, prefix: prefix})
	}
}

// handle registers a route of the module, guarded by permission unless that
// is empty. A permission must belong to the catalog.
func (m moduleRouter) handle(method, pattern, permission string, h http.HandlerFunc) {
	if permission != "" {
		if _, ok := permissionByKey[permission]; !ok {
			panic(fmt.Sprintf("route %s %s: unknown permission %q", method, pattern, permission))
		}
	}
	m.s.routes = append(m.s.routes, routeSpec{Method: method, Pattern: m.prefix + pattern, Module: m.module, Permission: permission})
	r := m.r.With(moduleOn(m.module))
	if permission != "" {
		r = r.With(m.s.need(permission))
	}
	r.Method(method, pattern, h)
}

func (m moduleRouter) get(pattern, permission string, h http.HandlerFunc) {
	m.handle(http.MethodGet, pattern, permission, h)
}

func (m moduleRouter) post(pattern, permission string, h http.HandlerFunc) {
	m.handle(http.MethodPost, pattern, permission, h)
}

func (m moduleRouter) put(pattern, permission string, h http.HandlerFunc) {
	m.handle(http.MethodPut, pattern, permission, h)
}

func (m moduleRouter) patch(pattern, permission string, h http.HandlerFunc) {
	m.handle(http.MethodPatch, pattern, permission, h)
}

func (m moduleRouter) delete(pattern, permission string, h http.HandlerFunc) {
	m.handle(http.MethodDelete, pattern, permission, h)
}

// moduleOn answers 404 while the caller's tenant does not use the module, so
// an inactive module looks absent; it runs before the permission check.
func moduleOn(module string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !claimsFrom(r.Context()).moduleActive(module) {
				fail(w, http.StatusNotFound, "not found")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// need answers 403 unless the caller holds permission at some scope.
func (s *Server) need(permission string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !can(claimsFrom(r.Context()), permission) {
				fail(w, http.StatusForbidden, "not allowed for this role")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
