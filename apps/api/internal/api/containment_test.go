package api

import "testing"

func grantsOfRoles(keys ...string) Grants { return effectiveGrants(keys...) }

func TestReachContainment(t *testing.T) {
	leadA := reach{Grants: grantsOfRoles("teamleitung"), Team: "A", EmployeeID: "e-lead-a", EmployeeTeam: "A", Login: true}
	leadB := reach{Grants: grantsOfRoles("teamleitung"), Team: "B", EmployeeID: "e-lead-b", EmployeeTeam: "B", Login: true}
	pdl := reach{Grants: grantsOfRoles("pdl"), Login: true}
	buero := reach{Grants: grantsOfRoles("buero"), Login: true}
	fieldA := reach{Grants: grantsOfRoles("betreuungskraft"), Team: "A", EmployeeID: "e-a", EmployeeTeam: "A", Login: true}
	fieldB := reach{Grants: grantsOfRoles("betreuungskraft"), Team: "B", EmployeeID: "e-b", EmployeeTeam: "B", Login: true}
	// A team lead of A whose own employee record sits in team B.
	leadAInB := reach{Grants: grantsOfRoles("teamleitung"), Team: "A", EmployeeID: "e-x", EmployeeTeam: "B", Login: true}
	// A team lead of B whose own employee record sits in team A.
	leadBInA := reach{Grants: grantsOfRoles("teamleitung"), Team: "B", EmployeeID: "e-y", EmployeeTeam: "A", Login: true}
	unlinkedField := reach{Grants: grantsOfRoles("betreuungskraft"), Login: true}
	client := reach{Grants: grantsOfRoles("kunde"), ClientID: "c-1", Login: true}

	for name, c := range map[string]struct {
		actor, target reach
		want          bool
	}{
		"buero contains pdl":                      {buero, pdl, true},
		"pdl contains pdl":                        {pdl, pdl, true},
		"pdl lacks the rights of buero":           {pdl, buero, false},
		"pdl contains a team lead":                {pdl, leadA, true},
		"pdl contains a client":                   {pdl, client, true},
		"team lead contains a lead of the team":   {leadA, leadA, true},
		"team lead lacks another team's lead":     {leadA, leadB, false},
		"team lead contains own team's staff":     {leadA, fieldA, true},
		"team lead lacks another team's staff":    {leadA, fieldB, false},
		"own records outside the team":            {leadA, leadAInB, false},
		"another team led from inside the team":   {leadA, leadBInA, false},
		"own scope without a link reaches none":   {leadA, unlinkedField, true},
		"staff cannot reach a lead":               {fieldA, leadA, false},
		"own scope contains the same person only": {fieldA, fieldA, true},
		"own scope lacks another person":          {fieldA, reach{Grants: fieldA.Grants, EmployeeID: "e-z", Login: true}, false},
		"team lead lacks a client":                {leadA, client, false},
	} {
		if got := c.actor.contains(c.target); got != c.want {
			t.Errorf("%s: contains = %v, want %v", name, got, c.want)
		}
	}
}

func TestRoleWithoutLoginNeedsTheWidestScope(t *testing.T) {
	leadA := reach{Grants: grantsOfRoles("teamleitung"), Team: "A", EmployeeID: "e", EmployeeTeam: "A", Login: true}
	pdl := reach{Grants: grantsOfRoles("pdl"), Login: true}
	teamRole := reach{Grants: grantsOfRoles("teamleitung")}
	ownRole := reach{Grants: Grants{"einsaetze.durchfuehren": ScopeOwn}}
	plain := reach{Grants: Grants{"feiertage.lesen": ScopeAll}}
	if leadA.contains(teamRole) {
		t.Error("a team scope contains a role with team scopes")
	}
	if leadA.contains(ownRole) {
		t.Error("a team scope contains a role with own scopes")
	}
	if !leadA.contains(plain) {
		t.Error("a held permission without scopes is not contained")
	}
	if !pdl.contains(teamRole) || !pdl.contains(ownRole) {
		t.Error("the widest scope does not contain a role")
	}
	if pdl.contains(reach{Grants: Grants{"rollen.verwalten": ScopeAll}}) {
		t.Error("pdl contains rollen.verwalten, which it lacks")
	}
}
