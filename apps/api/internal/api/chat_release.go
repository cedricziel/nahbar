package api

import (
	"maps"
	"slices"

	"matthias/api/internal/auth"
)

// The operator can withhold the staff chat from the whole installation. A
// withheld module is inactive for every tenant and is offered in neither the
// module nor the role settings; the tenants' own settings stay untouched.
func (s *Server) withheld(module string) bool { return module == "chat" && s.cfg.ChatDisabled }

// activeModules is what a tenant that switched off disabled works with.
func (s *Server) activeModules(disabled []string) []string {
	if s.withheld("chat") {
		disabled = append(slices.Clip(disabled), "chat")
	}
	return activeModules(disabled)
}

// callerFor is newCaller without the withheld modules.
func (s *Server) callerFor(claims auth.Claims, a sessionAccess) *Caller {
	c := newCaller(claims, a)
	c.Modules = s.activeModules(a.DisabledModules)
	return c
}

// keepChatGrants settles a role's chat permissions while the chat is
// withheld: the role editor does not offer them then, so a request says nothing
// about them and the role keeps the ones in held.
func (s *Server) keepChatGrants(g, held Grants) {
	if !s.withheld("chat") {
		return
	}
	maps.DeleteFunc(g, func(permission string, _ Scope) bool { return chatPermission(permission) })
	for permission, scope := range held {
		if chatPermission(permission) {
			g[permission] = scope
		}
	}
}
