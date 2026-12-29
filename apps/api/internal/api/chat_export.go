package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

type chatExport struct {
	Messages  []chatExportMessage  `json:"messages"`
	Reactions []chatExportReaction `json:"reactions"`
	Notes     []chatExportNote     `json:"notes"`
}

type chatExportMessage struct {
	Room      string     `json:"room"`
	At        time.Time  `json:"at"`
	Text      string     `json:"text"`
	Reply     bool       `json:"reply,omitempty"`
	DeletedAt *time.Time `json:"deletedAt,omitempty"`
	Visit     *ChatVisit `json:"visit,omitempty"`
}

type chatExportReaction struct {
	Room  string    `json:"room"`
	At    time.Time `json:"at"`
	Emoji string    `json:"emoji"`
}

type chatExportNote struct {
	Room  string    `json:"room"`
	At    time.Time `json:"at"`
	Event string    `json:"event"`
}

// exportChat adds what the chat holds of an employee: their own messages and
// reactions, and the notes of rooms that name them. It holds no message of
// anyone else, and nothing of what they have read, which serves them alone.
func (s *Server) exportChat(r *http.Request, employeeID string, add func(string, []byte) error) error {
	tenant := claimsFrom(r.Context()).TenantID
	const logins = `(SELECT id FROM users WHERE tenant_id=$1 AND employee_id=$2)`
	out := chatExport{Messages: []chatExportMessage{}, Reactions: []chatExportReaction{}, Notes: []chatExportNote{}}

	rows, err := s.q(r).Query(r.Context(), `SELECT `+chatMessageColumns+`, x.name
		FROM chat_messages m JOIN chat_rooms x ON x.id = m.room_id
		WHERE m.tenant_id=$1 AND m.event IS NULL AND m.author_id IN `+logins+`
		ORDER BY m.created_at, m.seq`, tenant, employeeID)
	if err != nil {
		return err
	}
	var rooms []string
	messages, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (chatMessageRow, error) {
		var room string
		m, err := scanChatMessage(moreColumns{row.(pgx.Rows), []any{&room}})
		rooms = append(rooms, room)
		return m, err
	})
	if err != nil {
		return err
	}
	var mentioned []string
	for _, m := range messages {
		mentioned = append(mentioned, m.Mentions...)
	}
	names, err := s.chatPeople(r, mentioned)
	if err != nil {
		return err
	}
	for i, m := range messages {
		entry := chatExportMessage{Room: rooms[i], At: m.At, Reply: m.ParentID != nil, DeletedAt: m.DeletedAt}
		entry.Text, _ = putMentions(m.Body, m.Mentions, m.MentionAt, names, "")
		if m.VisitStart != nil {
			entry.Visit = &ChatVisit{Start: *m.VisitStart, End: *m.VisitEnd, Service: m.VisitService}
		}
		out.Messages = append(out.Messages, entry)
	}

	rows, err = s.q(r).Query(r.Context(), `SELECT x.name, c.created_at, c.emoji
		FROM chat_reactions c JOIN chat_messages m ON m.id = c.message_id JOIN chat_rooms x ON x.id = m.room_id
		WHERE c.tenant_id=$1 AND c.user_id IN `+logins+` ORDER BY c.created_at, c.id`, tenant, employeeID)
	if err != nil {
		return err
	}
	if out.Reactions, err = pgx.CollectRows(rows, pgx.RowToStructByPos[chatExportReaction]); err != nil {
		return err
	}
	rows, err = s.q(r).Query(r.Context(), `SELECT x.name, m.created_at, m.event
		FROM chat_messages m JOIN chat_rooms x ON x.id = m.room_id
		WHERE m.tenant_id=$1 AND m.event IS NOT NULL
		  AND (m.author_id IN `+logins+` OR m.event_user_ids && ARRAY`+logins+`)
		ORDER BY m.created_at, m.seq`, tenant, employeeID)
	if err != nil {
		return err
	}
	if out.Notes, err = pgx.CollectRows(rows, pgx.RowToStructByPos[chatExportNote]); err != nil {
		return err
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	return add("chat.json", data)
}
