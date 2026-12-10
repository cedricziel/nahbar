package api

import (
	"fmt"
)

// A permission held at scope team confines the caller to the team they lead
// and to their own records. The REST handlers and the tool registry (assistant
// and MCP) share these two forms of that rule, so a change here applies to
// both paths.

// canManageTeam reports whether the caller's permission reaches the employee
// with id employeeID in team. Only a team scope confines; own-scope checks
// happen separately.
func canManageTeam(c *Caller, permission, team, employeeID string) bool {
	return scopeOf(c, permission) != ScopeTeam || team == c.Team || (employeeID != "" && employeeID == c.EmployeeID)
}

// teamScopeParams are the three query parameters teamScopeCond refers to. The
// employee is NULL for a login without a link, which matches no row.
func teamScopeParams(c *Caller, permission string) []any {
	return []any{scopeOf(c, permission) == ScopeTeam, c.Team, nilIfEmpty(c.EmployeeID)}
}

// teamScopeCond is the SQL form of canManageTeam. scopedParam is the position
// of the first teamScopeParams value, the team and the employee follow at the
// next positions. It stays strict for a team lead without a team, who then
// reaches only employees without a team and their own records.
func teamScopeCond(teamColumn, employeeColumn string, scopedParam int) string {
	return fmt.Sprintf("(NOT $%d OR %s=$%d OR %s=$%d)", scopedParam, teamColumn, scopedParam+1, employeeColumn, scopedParam+2)
}

// canReadWageOf reports whether the caller's verguetung.lesen reaches the wage
// of an employee in team. A team scope stops at the own team, and a team lead
// without a team reaches nobody, not even the employees without one.
func canReadWageOf(c *Caller, team string) bool {
	switch scopeOf(c, "verguetung.lesen") {
	case ScopeAll:
		return true
	case ScopeTeam:
		return team != "" && team == c.Team
	}
	return false
}

// ownOnly reports whether permission confines the caller to the employee or
// client their login is linked to.
func ownOnly(c *Caller, permission string) bool {
	return scopeOf(c, permission) == ScopeOwn
}

// noEmployee is an employee ID nobody has. Filters that read an empty ID as
// "no filter" get it instead of the empty ID of an unlinked login.
const noEmployee = "00000000-0000-0000-0000-000000000000"

// ownEmployeeID is the employee an own scope confines the caller to. A login
// without a link reaches no employee's records.
func ownEmployeeID(c *Caller) string {
	if c.EmployeeID == "" {
		return noEmployee
	}
	return c.EmployeeID
}
