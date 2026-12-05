package api

import (
	"fmt"

	"matthias/api/internal/auth"
)

// A permission held at scope team confines the caller to the team they lead.
// The REST handlers and the tool registry (assistant and MCP) share these two
// forms of that rule, so a change here applies to both paths.

// canManageTeam reports whether the caller's permission reaches an employee of
// team. Only a team scope confines; own-scope checks happen separately.
func canManageTeam(c *auth.Claims, permission, team string) bool {
	return scopeOf(c, permission) != ScopeTeam || team == c.Team
}

// teamScopeParams are the two query parameters teamScopeCond refers to.
func teamScopeParams(c *auth.Claims, permission string) []any {
	return []any{scopeOf(c, permission) == ScopeTeam, c.Team}
}

// teamScopeCond is the SQL form of canManageTeam. scopedParam is the position
// of the first teamScopeParams value, the team follows at the next position.
// It stays strict for a team lead without a team, who then reaches only
// employees without a team.
func teamScopeCond(column string, scopedParam int) string {
	return fmt.Sprintf("(NOT $%d OR %s=$%d)", scopedParam, column, scopedParam+1)
}

// ownOnly reports whether permission confines the caller to the employee or
// client their login is linked to.
func ownOnly(c *auth.Claims, permission string) bool {
	return scopeOf(c, permission) == ScopeOwn
}
