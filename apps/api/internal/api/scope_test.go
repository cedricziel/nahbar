package api

import (
	"testing"

	"matthias/api/internal/auth"
)

func TestScopeHelpersKeepTheLegacyRoleRules(t *testing.T) {
	claims := func(role string) *Caller {
		return callerAs(role, auth.Claims{Team: "Nord", EmployeeID: "e1", ClientID: map[string]string{"client": "c1"}[role]})
	}
	for _, tc := range []struct {
		role                    string
		otherTeam, foreignVisit bool
		ownVisit, clientVisit   bool
	}{
		{role: "office", otherTeam: true, foreignVisit: true, ownVisit: true, clientVisit: true},
		{role: "pdl", otherTeam: true, foreignVisit: true, ownVisit: true, clientVisit: true},
		{role: "teamlead", otherTeam: false, foreignVisit: true, ownVisit: true, clientVisit: true},
		{role: "field", otherTeam: true, foreignVisit: false, ownVisit: true, clientVisit: false},
		{role: "client", otherTeam: true, foreignVisit: false, ownVisit: false, clientVisit: true},
	} {
		c := claims(tc.role)
		if got := canManageTeam(c, "einsaetze.umplanen", "Süd", "e2"); got != tc.otherTeam {
			t.Errorf("%s: canManageTeam(other team) = %v, want %v", tc.role, got, tc.otherTeam)
		}
		if !canManageTeam(c, "einsaetze.lesen", "Süd", "e2") {
			t.Errorf("%s: canManageTeam(other team) with the read grant = false; every role that reads visits reads them in all teams or is confined elsewhere", tc.role)
		}
		if !canManageTeam(c, "einsaetze.umplanen", "Nord", "e2") {
			t.Errorf("%s: canManageTeam(own team) = false", tc.role)
		}
		if got := visitScopeOK(c, "einsaetze.lesen", "e2", "c2"); got != tc.foreignVisit {
			t.Errorf("%s: foreign visit = %v, want %v", tc.role, got, tc.foreignVisit)
		}
		if got := visitScopeOK(c, "einsaetze.lesen", "e1", "c2"); got != tc.ownVisit {
			t.Errorf("%s: visit of the linked employee = %v, want %v", tc.role, got, tc.ownVisit)
		}
		if got := visitScopeOK(c, "einsaetze.lesen", "e2", "c1"); got != tc.clientVisit {
			t.Errorf("%s: visit of the linked client = %v, want %v", tc.role, got, tc.clientVisit)
		}
		if got, want := isClientAccount(c), tc.role == "client"; got != want {
			t.Errorf("%s: isClientAccount = %v", tc.role, got)
		}
	}
}

func TestTeamScopeIncludesTheHoldersOwnEmployee(t *testing.T) {
	lead := callerAs("teamlead", auth.Claims{Team: "Nord", EmployeeID: "e1"})
	if !canManageTeam(lead, "einsaetze.umplanen", "Süd", "e1") {
		t.Error("team lead cannot reach the linked employee of another team")
	}
	if canManageTeam(lead, "einsaetze.umplanen", "Süd", "e2") {
		t.Error("team lead reaches an employee of another team")
	}
	unlinked := callerAs("teamlead", auth.Claims{Team: "Nord"})
	if canManageTeam(unlinked, "einsaetze.umplanen", "Süd", "") {
		t.Error("an empty employee ID matched the unlinked team lead")
	}
}
