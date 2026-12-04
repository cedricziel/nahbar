package api

import (
	"fmt"

	"matthias/api/internal/auth"
)

// Team leads act on their own team only. The REST handlers and the tool
// registry (assistant and MCP) share these two forms of that rule, so a
// change here applies to both paths.

// canManageTeam reports whether the caller may act on an employee of team.
// Only team leads are confined; every other role passes.
func canManageTeam(c *auth.Claims, team string) bool {
	return c.Role != "teamlead" || team == c.Team
}

// teamScopeParams are the two query parameters teamScopeCond refers to.
func teamScopeParams(c *auth.Claims) []any {
	return []any{c.Role == "teamlead", c.Team}
}

// teamScopeCond is the SQL form of canManageTeam. scopedParam is the position
// of the first teamScopeParams value, the team follows at the next position.
// It stays strict for a team lead without a team, who then reaches only
// employees without a team.
func teamScopeCond(column string, scopedParam int) string {
	return fmt.Sprintf("(NOT $%d OR %s=$%d)", scopedParam, column, scopedParam+1)
}
