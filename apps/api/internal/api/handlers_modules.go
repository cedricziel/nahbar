package api

import (
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"
)

// ModuleState is a module of the catalog as the caller's tenant uses it.
// Enabled means the tenant has not switched it off; Active also needs every
// prerequisite to be active.
type ModuleState struct {
	Key      string   `json:"key"`
	Name     string   `json:"name"`
	Requires []string `json:"requires"`
	Enabled  bool     `json:"enabled"`
	Active   bool     `json:"active"`
}

// moduleStates is the catalog as the tenant may switch it.
func (s *Server) moduleStates(disabled []string) []ModuleState {
	active := s.activeModules(disabled)
	out := make([]ModuleState, 0, len(modules))
	for _, m := range modules {
		if s.withheld(m.Key) {
			continue
		}
		out = append(out, ModuleState{
			Key: m.Key, Name: m.Name, Requires: append([]string{}, m.Requires...),
			Enabled: !slices.Contains(disabled, m.Key), Active: slices.Contains(active, m.Key),
		})
	}
	return out
}

func (s *Server) listModules(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": s.moduleStates(claimsFrom(r.Context()).DisabledModules)})
}

// switchModule turns a module of the caller's tenant on or off. Switching off
// keeps the module's data; it refuses while an active module requires it.
// Switching on refuses while a prerequisite is inactive. kern stays on.
func (s *Server) switchModule(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	module, ok := moduleByKey[key]
	if !ok || s.withheld(key) {
		fail(w, http.StatusNotFound, "module not found")
		return
	}
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if err := decode(r, &req); err != nil || req.Enabled == nil {
		fail(w, http.StatusBadRequest, "enabled is required")
		return
	}
	if key == "kern" {
		fail(w, http.StatusConflict, "the core module cannot be switched off")
		return
	}
	disabled := claimsFrom(r.Context()).DisabledModules
	active := s.activeModules(disabled)
	var blocking []string
	if *req.Enabled {
		for _, req := range module.Requires {
			if !slices.Contains(active, req) {
				blocking = append(blocking, req)
			}
		}
	} else {
		for _, m := range modules {
			if slices.Contains(m.Requires, key) && slices.Contains(active, m.Key) {
				blocking = append(blocking, m.Key)
			}
		}
	}
	if len(blocking) > 0 {
		message := "active modules require this module"
		if *req.Enabled {
			message = "a required module is not active"
		}
		user := userMessages[message]
		writeJSON(w, http.StatusConflict, map[string]any{"error": message, "message": user.text, "reason": user.reason, "modules": blocking})
		return
	}

	next := slices.DeleteFunc(slices.Clone(disabled), func(m string) bool { return m == key })
	if !*req.Enabled {
		next = append(next, key)
	}
	if _, err := s.q(r).Exec(r.Context(), `UPDATE tenants SET disabled_modules=$1 WHERE id=$2`, next, claimsFrom(r.Context()).TenantID); err != nil {
		fail(w, http.StatusInternalServerError, "could not switch module")
		return
	}
	action := "disable"
	if *req.Enabled {
		action = "enable"
	}
	s.audit(r, action, "module", "", nil, map[string]any{"module": key})
	writeJSON(w, http.StatusOK, map[string]any{"items": s.moduleStates(next)})
}
