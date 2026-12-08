package api

import (
	"strings"
	"testing"
)

// The approval tools run the same core as the REST actions, so an approval
// over MCP keeps the vacation balance and writes the same audit entry.
func TestApproveToolsMatchTheRESTActions(t *testing.T) {
	e := newEnv(t)
	rest, tool := e.newTeamScopeTenant(t), e.newTeamScopeTenant(t)

	e.expect(t, 200, "POST", "/api/v1/absences/"+rest.absenceA+"/approve", rest.Tokens["office"], nil)
	e.mcpJSON(t, tool.Tokens["office"], "approve_absence", map[string]any{"absenceId": tool.absenceA})
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+rest.statementA+"/approve", rest.Tokens["office"], nil)
	e.mcpJSON(t, tool.Tokens["office"], "approve_travel_statement", map[string]any{"statementId": tool.statementA})

	for _, entity := range []string{"absence", "travel_statement"} {
		a, b := e.trail(t, rest.ID, entity), e.trail(t, tool.ID, entity)
		if a != b || !strings.Contains(b, "approve") {
			t.Errorf("%s audit differs:\nREST %s\ntool %s", entity, a, b)
		}
	}
}

func TestApproveAbsenceToolKeepsTheVacationBalance(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	e.exec(t, `UPDATE employees SET vacation_days=0, vacation_carryover=0 WHERE id=$1`, fx.EmployeeID)

	text, isErr := e.mcpTool(t, fx.Tokens["office"], "approve_absence", map[string]any{"absenceId": fx.absenceA})
	if !isErr || !strings.Contains(text, "Resturlaub") {
		t.Fatalf("approving beyond the balance: err=%v %s", isErr, text)
	}
	if got := e.scalar(t, `SELECT status FROM absences WHERE id=$1`, fx.absenceA); got != "requested" {
		t.Fatalf("the absence is %s, want it untouched", got)
	}
	e.expect(t, 409, "POST", "/api/v1/absences/"+fx.absenceA+"/approve", fx.Tokens["office"], nil)
}
