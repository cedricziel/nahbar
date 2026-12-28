package api

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Who belongs to a chat room is computed with every request, so it follows new,
// changed and blocked logins at once. A login takes part when it is staff, can
// sign in and holds chat.nutzen through a system role or an own staff role.

// chatHolds is the condition that login u holds the permission %[1]s, through
// one of the system roles %[2]s or an own staff role.
const chatHolds = `EXISTS (
	SELECT 1 FROM user_roles h LEFT JOIN roles o ON o.tenant_id = h.tenant_id AND o.key = h.role_key
	WHERE h.user_id = u.id AND (h.role_key = ANY(%[2]s) OR (o.kind = 'personal' AND '%[1]s' = ANY(o.permissions))))`

var (
	// chatEligible selects the logins u that may take part; $1 is chatSystemRoles.
	chatEligible = `u.client_id IS NULL AND user_can_sign_in(u.id) AND ` + fmt.Sprintf(chatHolds, "chat.nutzen", "$1")

	// chatMembership prefixes a query with the CTEs staff (who may take part,
	// and whether they manage rooms) and members (who belongs to which room).
	// $1 and $2 are chatSystemRoles of chat.nutzen and chatraeume.verwalten.
	chatMembership = `WITH staff AS (
		SELECT u.id, u.name, ` + fmt.Sprintf(chatHolds, "chatraeume.verwalten", "$2") + ` AS manages
		FROM users u WHERE ` + chatEligible + `
	), members AS (
		SELECT r.id AS room_id, s.id AS user_id, s.name, s.manages
		FROM chat_rooms r JOIN staff s ON r.kind = 'alle'
			OR (r.kind = 'rollen' AND EXISTS (SELECT 1 FROM user_roles h WHERE h.user_id = s.id AND h.role_key = ANY(r.role_keys)))
			OR EXISTS (SELECT 1 FROM chat_room_members p WHERE p.room_id = r.id AND p.user_id = s.id)
	) `
)

// chatMembersQuery runs query after chatMembership; its arguments start at $3.
func chatMembersQuery(ctx context.Context, q Querier, query string, args ...any) (pgx.Rows, error) {
	return q.Query(ctx, chatMembership+query,
		append([]any{chatSystemRoles("chat.nutzen"), chatSystemRoles("chatraeume.verwalten")}, args...)...)
}

// chatSystemRoles are the system roles that hold permission.
func chatSystemRoles(permission string) []string {
	var keys []string
	for _, r := range systemRoles {
		if effectiveGrants(r.Key).scope(permission) != ScopeNone {
			keys = append(keys, r.Key)
		}
	}
	return keys
}
