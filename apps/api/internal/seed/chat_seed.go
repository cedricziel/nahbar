package seed

import (
	"context"
	"fmt"
)

// demoChatRooms are the rooms of the demo tenants besides "Allgemein". A room
// of selected people takes the holders of people.
var demoChatRooms = []struct {
	name, purpose, kind string
	roles, people       []string
}{
	{name: "Frühdienst", purpose: "Absprachen für die frühen Einsätze", kind: "personen", people: []string{"teamleitung", "betreuungskraft"}},
	{name: "Leitung", purpose: "Planung und Vertretungen", kind: "rollen", roles: []string{"pdl", "teamleitung"}},
	{name: "Pausenraum", purpose: "Alles, was nicht dienstlich ist", kind: "alle"},
}

// seedChatRooms gives the demo tenants their rooms; a tenant that has a room of
// that name keeps it as it is.
func seedChatRooms(ctx context.Context, q querier) error {
	for _, room := range demoChatRooms {
		if _, err := q.Exec(ctx, `
			WITH added AS (
				INSERT INTO chat_rooms (tenant_id, name, purpose, kind, role_keys)
				SELECT t.id, $2, $3, $4, $5 FROM tenants t
				WHERE t.slug = ANY($1) AND NOT EXISTS (SELECT 1 FROM chat_rooms r WHERE r.tenant_id = t.id AND r.name = $2)
				RETURNING id, tenant_id
			)
			INSERT INTO chat_room_members (tenant_id, room_id, user_id)
			SELECT a.tenant_id, a.id, h.user_id FROM added a
			JOIN (SELECT DISTINCT tenant_id, user_id FROM user_roles WHERE role_key = ANY($6)) h ON h.tenant_id = a.tenant_id`,
			demoSlugs(), room.name, room.purpose, room.kind,
			append([]string{}, room.roles...), append([]string{}, room.people...)); err != nil {
			return fmt.Errorf("chat room %s: %w", room.name, err)
		}
	}
	return nil
}
