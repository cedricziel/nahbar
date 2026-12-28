package api

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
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

// chatRoomRow is a room with what its membership means for the caller.
type chatRoomRow struct {
	ID, Name, Purpose, Kind string
	RoleKeys                []string
	General, Archived       bool
	MemberCount             int
	IsMember                bool
	// Managed reports whether some member can manage rooms.
	Managed, Muted bool
}

// queryChatMembers runs query after chatMembership; its arguments start at $3.
func (s *Server) queryChatMembers(r *http.Request, query string, args ...any) (pgx.Rows, error) {
	return chatMembersQuery(r.Context(), s.q(r), query, args...)
}

// chatRooms loads the tenant's rooms, or the one named by id.
func (s *Server) chatRooms(r *http.Request, id string) ([]chatRoomRow, error) {
	where, args := "", []any{claimsFrom(r.Context()).UserID}
	if id != "" {
		where, args = "WHERE r.id = $4", append(args, id)
	}
	rows, err := s.queryChatMembers(r, `
		SELECT r.id::text, r.name, r.purpose, r.kind, r.role_keys, r.general, r.archived_at IS NOT NULL,
			count(m.user_id)::int, coalesce(bool_or(m.user_id = $3), false), coalesce(bool_or(m.manages), false),
			coalesce(bool_or(st.muted), false)
		FROM chat_rooms r
		LEFT JOIN members m ON m.room_id = r.id
		LEFT JOIN chat_read_states st ON st.room_id = r.id AND st.user_id = $3
		`+where+`
		GROUP BY r.id
		ORDER BY r.general DESC, lower(r.name), r.id`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[chatRoomRow])
}

// visibleTo reports whether the room exists for the caller: they belong to it,
// or they manage rooms and see that it is there.
func (row chatRoomRow) visibleTo(c *Caller) bool {
	return row.IsMember || can(c, "chatraeume.verwalten")
}

// routeChatRoom loads the room named in the URL. It answers the request itself
// and returns false when the room does not exist for the caller.
func (s *Server) routeChatRoom(w http.ResponseWriter, r *http.Request) (chatRoomRow, bool) {
	var rows []chatRoomRow
	var err error
	if id := chi.URLParam(r, "id"); mustUUID(id) {
		rows, err = s.chatRooms(r, id)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load chat room")
		return chatRoomRow{}, false
	}
	if len(rows) == 0 || !rows[0].visibleTo(claimsFrom(r.Context())) {
		fail(w, http.StatusNotFound, "chat room not found")
		return chatRoomRow{}, false
	}
	return rows[0], true
}

// memberChatRoom is routeChatRoom for what only members may do. Managing rooms
// does not open one.
func (s *Server) memberChatRoom(w http.ResponseWriter, r *http.Request) (chatRoomRow, bool) {
	room, ok := s.routeChatRoom(w, r)
	if ok && !room.IsMember {
		fail(w, http.StatusForbidden, "not a member of this chat room")
		return room, false
	}
	return room, ok
}
