package api

import (
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// The access log tells who opened a room, wrote there and reacted, which shows
// who belongs to it and what they read. It names the ids of a room and of its
// messages to members of the room only; while the chat is off, to nobody.

// recordsNamed selects those of the ids in $1 that name a record of another
// kind which the access log can speak of. It looks up keys only.
const recordsNamed = `SELECT id FROM clients WHERE id = ANY($1::uuid[])
	UNION ALL SELECT id FROM employees WHERE id = ANY($1::uuid[])
	UNION ALL SELECT id FROM users WHERE id = ANY($1::uuid[])
	UNION ALL SELECT id FROM visits WHERE id = ANY($1::uuid[])
	UNION ALL SELECT id FROM invoices WHERE id = ANY($1::uuid[])
	UNION ALL SELECT id FROM chat_rooms WHERE id = ANY($1::uuid[])`

// otherHistory adds to recordsNamed the ids in $1 the change history knows as
// something other than the chat.
const otherHistory = `
	UNION ALL SELECT entity_id FROM entity_changes
		WHERE entity_id = ANY($1::uuid[]) AND entity NOT LIKE 'chat\_%'`

// hiddenChatIDs are those of ids that name a room the reader is outside of, or
// a message of one, also of a purged message, which the history still places in
// its room. The sender chooses the id of a message, so one that also
// names another record, by its key or in the change history, hides nothing.
func (cr changeReader) hiddenChatIDs(ids []string) (rooms, messages map[string]bool, err error) {
	rows, err := cr.q.Query(cr.ctx, `SELECT id::text, true FROM chat_rooms
			WHERE id = ANY($1::uuid[]) AND id <> ALL($2::uuid[])
		UNION ALL SELECT id::text, false FROM chat_messages
			WHERE id = ANY($1::uuid[]) AND room_id <> ALL($2::uuid[]) AND id NOT IN (`+recordsNamed+otherHistory+`)
		UNION ALL SELECT entity_id::text, false FROM entity_changes
			WHERE entity = 'chat_message' AND entity_id = ANY($1::uuid[])
				AND COALESCE(after, before) ->> 'room_id' <> ALL(($2::uuid[])::text[])
				AND entity_id NOT IN (`+recordsNamed+otherHistory+`)`, ids, cr.chatRooms)
	if err != nil {
		return nil, nil, err
	}
	rooms, messages = map[string]bool{}, map[string]bool{}
	var id string
	var room bool
	_, err = pgx.ForEachRow(rows, []any{&id, &room}, func() error {
		if room {
			rooms[id] = true
		} else {
			messages[id] = true
		}
		return nil
	})
	return rooms, messages, err
}

// namesChatMessages reports whether an entry's ids may name a message.
func namesChatMessages(e accessEntryView) bool {
	return e.Tool != nil || strings.HasPrefix(e.Route, "/api/v1/chat/") || strings.HasPrefix(e.Route, "/api/v1/history/")
}

// redactAccess drops the hidden chat ids from the entries.
func (cr changeReader) redactAccess(entries []accessEntryView) error {
	var ids []string
	for _, e := range entries {
		ids = append(ids, e.EntityIDs...)
	}
	rooms, messages, err := cr.hiddenChatIDs(ids)
	if err != nil {
		return err
	}
	for i := range entries {
		e := &entries[i]
		e.EntityIDs = slices.DeleteFunc(e.EntityIDs, func(id string) bool {
			return rooms[id] || messages[id] && namesChatMessages(*e)
		})
	}
	return nil
}
