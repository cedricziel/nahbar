package db

import (
	"context"
	"strings"
	"testing"
)

// Story: chat: Eigene Rolle des Mandanten
func TestChatMigrationGivesOwnStaffRolesTheChat(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "093"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('Alt', 'alt') RETURNING id::text`)
	p.exec(`INSERT INTO roles (tenant_id, key, name, kind, permissions) VALUES
		($1, 'buchhaltung', 'Buchhaltung', 'personal', '{rechnungen.lesen:alle}'),
		($1, 'angehoerige', 'Angehörige', 'kunde', '{rechnungen.lesen:eigene}')`, tenant)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	grants := func(key string) string {
		return p.scalar(`SELECT array_to_string(permissions, ',') FROM roles WHERE tenant_id=$1 AND key=$2`, tenant, key)
	}
	if got := grants("buchhaltung"); got != "rechnungen.lesen:alle,chat.nutzen" {
		t.Errorf("own staff role holds %q, want its grants and chat.nutzen", got)
	}
	if got := grants("angehoerige"); got != "rechnungen.lesen:eigene" {
		t.Errorf("own client role holds %q, want it unchanged", got)
	}

	// Every tenant has the room, the existing one as well as a new one.
	later := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('Neu', 'neu') RETURNING id::text`)
	for _, id := range []string{tenant, later} {
		got := p.scalar(`SELECT string_agg(name || ' ' || kind || ' ' || general::text, ',') FROM chat_rooms WHERE tenant_id=$1`, id)
		if got != "Allgemein alle true" {
			t.Errorf("rooms of the tenant: %q, want Allgemein for everyone", got)
		}
	}
}

func TestGeneralChatRoomCannotBeArchivedOrNarrowed(t *testing.T) {
	p, tenant := migrated(t)
	for _, sql := range []string{
		`UPDATE chat_rooms SET archived_at = now() WHERE tenant_id=$1`,
		`UPDATE chat_rooms SET kind = 'personen' WHERE tenant_id=$1`,
		`INSERT INTO chat_rooms (tenant_id, name, kind, general) VALUES ($1, 'Zweiter', 'alle', true)`,
	} {
		if _, err := p.pool.Exec(context.Background(), sql, tenant); err == nil {
			t.Errorf("accepted: %s", sql)
		}
	}
}

func TestChatContentsStayOutOfTheHistory(t *testing.T) {
	p, tenant := migrated(t)
	user := p.scalar(`INSERT INTO users (tenant_id, email, name, role) VALUES ($1, 'u@t.test', 'U', 'office') RETURNING id::text`, tenant)
	room := p.scalar(`SELECT id::text FROM chat_rooms WHERE tenant_id=$1`, tenant)
	message := p.scalar(`INSERT INTO chat_messages (tenant_id, room_id, author_id, body, mentions, mention_at, visit_start, visit_service)
		VALUES ($1, $2, $3::uuid, 'geheimer Text', ARRAY[$3::uuid], '{0}', now(), 'Einzelbetreuung') RETURNING id::text`, tenant, room, user)
	p.exec(`INSERT INTO chat_reactions (tenant_id, message_id, user_id, emoji) VALUES ($1, $2, $3, '👍')`, tenant, message, user)
	p.exec(`INSERT INTO chat_read_states (tenant_id, room_id, user_id, last_read_seq, muted) VALUES ($1, $2, $3, 1, true)`, tenant, room, user)

	history := p.scalar(`SELECT coalesce(string_agg(coalesce(before::text,'') || coalesce(after::text,''), ' '), '')
		FROM entity_changes WHERE tenant_id=$1 AND entity LIKE 'chat%'`, tenant)
	for _, hidden := range []string{"geheimer", `"body"`, "mentions", "mention_at", "visit_", "Einzelbetreuung", "👍", "last_seq", "last_read_seq", "muted"} {
		if strings.Contains(history, hidden) {
			t.Errorf("the history holds %s: %s", hidden, history)
		}
	}
	if got := p.scalar(`SELECT string_agg(DISTINCT entity, ',' ORDER BY entity) FROM entity_changes
		WHERE tenant_id=$1 AND entity LIKE 'chat%'`, tenant); got != "chat_message,chat_room" {
		t.Errorf("recorded chat entities %q, want chat_message,chat_room", got)
	}
}

// A deleted message must not keep its text, mentions or visit reference.
func TestDeletedChatMessageCannotKeepContents(t *testing.T) {
	p, tenant := migrated(t)
	room := p.scalar(`SELECT id::text FROM chat_rooms WHERE tenant_id=$1`, tenant)
	message := p.scalar(`INSERT INTO chat_messages (tenant_id, room_id, body) VALUES ($1, $2, 'x') RETURNING id::text`, tenant, room)
	if _, err := p.pool.Exec(context.Background(), `UPDATE chat_messages SET deleted_at = now() WHERE id=$1`, message); err == nil {
		t.Error("a deleted message kept its text")
	}
	p.exec(`UPDATE chat_messages SET deleted_at = now(), body = '' WHERE id=$1`, message)
}
