package erasure

import "context"

// AnonymizeLogin pseudonymises a blocked staff login that has no employee
// record, and takes it out of the chat as the erasure of an employee does.
func AnonymizeLogin(ctx context.Context, db DB, tenantID, userID string, actor Actor) error {
	logins := touched{loginEntity: {userID}}
	stmts := []stmt{q(`SELECT scrub_audit_log(false, $1::uuid, $2)`, userID, ownActions)}
	stmts = append(stmts, leaveChat(tenantID, `id=$2`, userID, actor)...)
	stmts = append(stmts, q(`SELECT erase_staff_login($1::uuid)`, userID))
	return run(ctx, db, append(stmts, logins.loginsErased(tenantID)...)...)
}
