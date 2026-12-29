package erasure

import "context"

// AnonymizeLogin pseudonymises a blocked staff login that has no employee
// record, and takes it out of the chat as the erasure of an employee does. It
// can run again for a login it erased before, to clear what an earlier run left.
func AnonymizeLogin(ctx context.Context, db DB, tenantID, userID string, actor Actor) error {
	logins := touched{loginEntity: {userID}}
	stmts := []stmt{q(`SELECT scrub_audit_log(false, $1::uuid, $2)`, userID, ownActions)}
	stmts = append(stmts, leaveChat(tenantID, `id=$2`, userID, actor)...)
	stmts = append(stmts, q(`DELETE FROM notices WHERE tenant_id=$1 AND user_id=$2`, tenantID, userID),
		q(`SELECT erase_staff_login($1::uuid)`, userID))
	return run(ctx, db, append(stmts, logins.loginsErased(tenantID)...)...)
}
