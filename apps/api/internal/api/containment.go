package api

// reach is what a login, or a role that no login stands behind, gets to: its
// grants and the records its scopes resolve to. A team scope covers the
// employees of Team and their clients plus the login's own records; an own
// scope covers the linked employee or client only.
type reach struct {
	Grants     Grants
	Team       string
	EmployeeID string
	ClientID   string
	// EmployeeTeam is the team of the linked employee, which decides whether
	// another login's team scope covers this login's own records.
	EmployeeTeam string
	// Login is false for a role on its own: it may end up with anybody, so
	// only the widest scope covers its scoped grants.
	Login bool
}

func reachOf(c *Caller) reach {
	return reach{Grants: c.Grants, Team: c.Team, EmployeeID: c.EmployeeID, ClientID: c.ClientID, Login: true}
}

// contains reports whether every record other reaches lies within what r
// reaches, permission by permission. This guards every grant of rights: the
// actor's reach must contain the target's before and after the change.
func (r reach) contains(other reach) bool {
	for perm, s := range other.Grants {
		if s != ScopeNone && !r.covers(perm, s, other) {
			return false
		}
	}
	return true
}

func (r reach) covers(perm string, s Scope, other reach) bool {
	mine := r.Grants[perm]
	switch {
	case mine == ScopeNone:
		return false
	case mine == ScopeAll || !permissionByKey[perm].scoped():
		return true
	case !other.Login || s == ScopeAll:
		return false
	}
	own := r.coversOwnRecordsOf(mine, other)
	if s == ScopeTeam {
		return mine == ScopeTeam && other.Team == r.Team && own
	}
	return own
}

// coversOwnRecordsOf reports whether r, holding a permission at scope mine,
// reaches the person other is linked to. A login without a link has no own
// records.
func (r reach) coversOwnRecordsOf(mine Scope, other reach) bool {
	switch {
	case other.EmployeeID != "":
		return other.EmployeeID == r.EmployeeID || (mine == ScopeTeam && other.EmployeeTeam == r.Team)
	case other.ClientID != "":
		return other.ClientID == r.ClientID
	}
	return true
}
