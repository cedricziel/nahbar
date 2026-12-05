package api

import (
	"slices"
	"testing"

	"matthias/api/internal/auth"
)

// legacyToolRoles is the Roles list each tool carried before it declared a
// permission.
var legacyToolRoles = map[string][]string{
	"whoami":                   legacyRoles,
	"dashboard_summary":        officePDLTeamlead,
	"list_clients":             officePDLTeamlead,
	"budget_warnings":          officePDLTeamlead,
	"list_today_visits":        staffRolesBefore,
	"list_pending_absences":    officePDLTeamlead,
	"approve_absence":          officePDLTeamlead,
	"list_open_invoices":       officePDL,
	"list_trips":               officePDLTeamlead,
	"approve_travel_statement": officePDLTeamlead,
	"plan_visit":               officePDLTeamlead,
	"create_client":            officePDL,
	"list_draft_invoices":      officePDL,
	"issue_invoice":            officePDL,
	"mark_invoice_paid":        officePDL,
	"reschedule_visit":         officePDLTeamlead,
	"substitute_visit":         officePDLTeamlead,
	"list_visits":              staffRolesBefore,
	"list_travel_statements":   staffRolesBefore,
	"list_absences":            staffRolesBefore,
	"absence_balance":          staffRolesBefore,
	"list_my_invoices":         {"client"},
	"list_my_visits":           {"client"},
	"reject_absence":           officePDLTeamlead,
	"cancel_absence":           staffRolesBefore,
	"request_absence":          staffRolesBefore,
	"reject_travel_statement":  officePDLTeamlead,
	"submit_travel_statement":  staffRolesBefore,
	"list_changes":             officePDL,
	"list_access":              officePDL,
	"entity_history":           officePDL,
	"entity_version":           officePDL,
}

// legacyGrants are the grants a token with the legacy role resolves to.
func legacyGrants(role string) Grants {
	return grantsOf(callerAs(role, auth.Claims{}))
}

func TestSystemRolesSeeExactlyTheLegacyTools(t *testing.T) {
	tools := allTools()
	if len(tools) != len(legacyToolRoles) {
		t.Fatalf("%d tools, %d in the legacy table", len(tools), len(legacyToolRoles))
	}
	for _, tool := range tools {
		roles, ok := legacyToolRoles[tool.Name]
		if !ok {
			t.Errorf("tool %s is not in the legacy table", tool.Name)
			continue
		}
		if tool.Permission != "" {
			if _, ok := permissionByKey[tool.Permission]; !ok {
				t.Errorf("tool %s needs unknown permission %q", tool.Name, tool.Permission)
			}
		}
		for _, role := range legacyRoles {
			g := legacyGrants(role)
			if got, want := tool.Allowed(g), slices.Contains(roles, role); got != want {
				t.Errorf("tool %s for %s: allowed=%v, want %v", tool.Name, role, got, want)
			}
			_, err := findTool(tool.Name, legacyCaller(role))
			if got := err == nil; got != slices.Contains(roles, role) {
				t.Errorf("findTool(%s) for %s: err=%v", tool.Name, role, err)
			}
		}
	}
}

func TestToolModuleFollowsItsPermission(t *testing.T) {
	for _, tool := range allTools() {
		want := "kern"
		if tool.Permission != "" {
			want = permissionByKey[tool.Permission].Module
		}
		if got := tool.Module(); got != want {
			t.Errorf("tool %s in module %s, want %s", tool.Name, got, want)
		}
	}
}
