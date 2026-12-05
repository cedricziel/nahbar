package api

import "matthias/api/internal/auth"

// callerAs is a caller holding the system role that matches a legacy role name.
func callerAs(legacy string, c auth.Claims) *Caller {
	return newCaller(c, sessionAccess{RoleKeys: []string{systemRoleByLegacy[legacy].Key}})
}
