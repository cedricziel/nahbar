package api

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// ChatDeletion is who removed the content of a message, and when.
type ChatDeletion struct {
	By ChatAuthor `json:"by"`
	At time.Time  `json:"at"`
}

// deleteChatMessage removes the content of a message for good and keeps its
// trace. An archived room allows it too.
func (s *Server) deleteChatMessage(w http.ResponseWriter, r *http.Request) {
	if !requireChatUse(w, r) || !s.lockChatRoom(w, r) {
		return
	}
	room, _, ok := s.messageRoom(w, r)
	if !ok {
		return
	}
	message, ok := s.chatMessage(w, r, room)
	if !ok {
		return
	}
	c := claimsFrom(r.Context())
	var err error
	if message.DeletedAt != nil {
		markReplayed(r.Context())
	} else {
		var rows pgx.Rows
		rows, err = s.q(r).Query(r.Context(), `UPDATE chat_messages m SET body = '', mentions = '{}', mention_at = '{}',
				visit_id = NULL, visit_start = NULL, visit_end = NULL, visit_service = '', deleted_at = now(), deleted_by = $2
			WHERE m.id = $1 RETURNING `+chatMessageColumns, message.ID, c.UserID)
		if err == nil {
			message, err = pgx.CollectExactlyOneRow(rows, scanChatMessage)
		}
		if err == nil {
			_, err = s.q(r).Exec(r.Context(), `DELETE FROM chat_reactions WHERE message_id = $1`, message.ID)
		}
		if err == nil {
			s.audit(r, "delete", "chat_message", message.ID, nil, map[string]any{"roomId": room})
		}
	}
	var view ChatEntry
	if err == nil {
		view, err = s.chatEntry(r, message)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not delete the chat message")
		return
	}
	writeJSON(w, http.StatusOK, view)
}
