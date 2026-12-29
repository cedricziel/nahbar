package seed

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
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

// demoChatMessages fill the demo rooms: each is written by a holder of the role
// by, and reply answers it.
var demoChatMessages = []struct{ room, by, text, replyBy, reply string }{
	{room: "Allgemein", by: "pdl", text: "Die Dienstpläne für nächste Woche sind veröffentlicht."},
	{room: "Allgemein", by: "betreuungskraft", text: "Danke, habe meinen gesehen."},
	{room: "Frühdienst", by: "teamleitung", text: "Wer kann am Donnerstag früh übernehmen?",
		replyBy: "betreuungskraft", reply: "Ich kann ab 8 Uhr."},
	{room: "Pausenraum", by: "betreuungskraft", text: "Im Büro steht Kuchen. 🎉"},
}

// seedChatMessages writes the demo messages into the demo rooms that have none.
func seedChatMessages(ctx context.Context, q querier) error {
	// The rooms are picked before the first message makes them non-empty.
	rows, err := q.Query(ctx, `SELECT r.id::text FROM chat_rooms r JOIN tenants t ON t.id = r.tenant_id
		WHERE t.slug = ANY($1) AND NOT EXISTS (SELECT 1 FROM chat_messages m WHERE m.room_id = r.id AND m.event IS NULL)`, demoSlugs())
	if err != nil {
		return fmt.Errorf("demo chat rooms: %w", err)
	}
	empty, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("demo chat rooms: %w", err)
	}
	// author is the holder of the role in the parameter who writes as them.
	author := func(role string) string {
		return `(SELECT h.user_id FROM user_roles h WHERE h.tenant_id = r.tenant_id AND h.role_key = ` + role +
			` ORDER BY h.user_id LIMIT 1)`
	}
	for _, m := range demoChatMessages {
		if _, err := q.Exec(ctx, `
			WITH sent AS (
				INSERT INTO chat_messages (tenant_id, room_id, author_id, body)
				SELECT r.tenant_id, r.id, `+author("$3")+`, $4 FROM chat_rooms r WHERE r.id = ANY($1) AND r.name = $2
				RETURNING id, tenant_id, room_id
			)
			INSERT INTO chat_messages (tenant_id, room_id, parent_id, author_id, body)
			SELECT r.tenant_id, r.room_id, r.id, `+author("$5")+`, $6
			FROM sent r WHERE $6 <> ''`, empty, m.room, m.by, m.text, m.replyBy, m.reply); err != nil {
			return fmt.Errorf("demo chat message in %s: %w", m.room, err)
		}
	}
	return nil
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
	return seedChatMessages(ctx, q)
}
