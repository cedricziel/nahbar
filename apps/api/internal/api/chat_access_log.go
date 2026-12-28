package api

import (
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// The access log tells who opened a room, wrote there and reacted, which shows
// who belongs to it and what they read. It names the ids of a room and of its
// messages to members of the room only; while the chat is off, to nobody.

// hiddenChatIDs are those of ids that name a room the reader is outside of, or
// a message of one.
func (cr changeReader) hiddenChatIDs(ids []string) (rooms, messages map[string]bool, err error) {
	rows, err := cr.q.Query(cr.ctx, `SELECT id::text, true FROM chat_rooms
			WHERE id = ANY($1::uuid[]) AND id <> ALL($2::uuid[])
		UNION ALL SELECT id::text, false FROM chat_messages
			WHERE id = ANY($1::uuid[]) AND room_id <> ALL($2::uuid[])`, ids, cr.chatRooms)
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

// namesChatMessages reports whether an entry's ids may name a message. The
// sender chooses a message id, so one hides nothing elsewhere: a message named
// like a client must not take the client out of the log.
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
