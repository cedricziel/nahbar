package api

import (
	"testing"

	"matthias/api/internal/auth"
)

func TestChatPermissionsPerSystemRole(t *testing.T) {
	for _, tc := range []struct {
		role                string
		use, manage, delete bool
	}{
		{"buero", true, true, true},
		{"geschaeftsfuehrung", true, true, true},
		{"verwaltung", true, true, false},
		{"pdl", true, true, true},
		{"teamleitung", true, true, false},
		{"betreuungskraft", true, false, false},
		{"kunde", false, false, false},
	} {
		g := effectiveGrants(tc.role)
		for permission, want := range map[string]bool{
			"chat.nutzen": tc.use, "chatraeume.verwalten": tc.manage, "chatnachrichten.loeschen": tc.delete,
		} {
			if got := g.has(permission); got != want {
				t.Errorf("%s: %s = %v, want %v", tc.role, permission, got, want)
			}
			if permissionByKey[permission].Module != "chat" {
				t.Errorf("%s belongs to module %q, want chat", permission, permissionByKey[permission].Module)
			}
		}
	}
}

func TestClientRolesCannotHoldChatPermissions(t *testing.T) {
	for _, permission := range []string{"chat.nutzen", "chatraeume.verwalten", "chatnachrichten.loeschen"} {
		req := roleRequest{Key: "extern", Name: "Extern", Kind: kindClient, Permissions: []string{permission}}
		if _, f := req.validate(nil); f["permissions"] != "invalid" {
			t.Errorf("a client role accepted %s: %v", permission, f)
		}
		req = roleRequest{Key: "intern", Name: "Intern", Kind: kindStaff, Permissions: []string{permission}}
		if _, f := req.validate(nil); len(f) != 0 {
			t.Errorf("a staff role refused %s: %v", permission, f)
		}
	}
}

// A client login keeps no chat permission, whatever a role hands it.
func TestClientLoginNeverHoldsChatPermissions(t *testing.T) {
	c := newCaller(auth.Claims{ClientID: "client-1"}, sessionAccess{RoleKeys: []string{"buero"}, CustomGrants: []string{"chat.nutzen"}})
	for _, permission := range []string{"chat.nutzen", "chatraeume.verwalten", "chatnachrichten.loeschen"} {
		if can(c, permission) {
			t.Errorf("a client login holds %s", permission)
		}
	}
}
