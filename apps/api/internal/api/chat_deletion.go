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
	s.answerChatDeletion(w, r, message)
}

// answerChatDeletion removes the content unless it is gone already, and answers
// with the trace. It reports whether this request removed it.
func (s *Server) answerChatDeletion(w http.ResponseWriter, r *http.Request, message chatMessageRow) bool {
	var err error
	removed := false
	if message.DeletedAt != nil {
		markReplayed(r.Context())
	} else {
		var rows pgx.Rows
		rows, err = s.q(r).Query(r.Context(), `UPDATE chat_messages m SET body = '', mentions = '{}', mention_at = '{}',
				visit_id = NULL, visit_start = NULL, visit_end = NULL, visit_service = '', deleted_at = now(), deleted_by = $2
			WHERE m.id = $1 RETURNING `+chatMessageColumns, message.ID, claimsFrom(r.Context()).UserID)
		if err == nil {
			message, err = pgx.CollectExactlyOneRow(rows, scanChatMessage)
		}
		if err == nil {
			_, err = s.q(r).Exec(r.Context(), `DELETE FROM chat_reactions WHERE message_id = $1`, message.ID)
		}
		if err == nil {
			removed = true
			s.audit(r, "delete", "chat_message", message.ID, nil, map[string]any{"roomId": message.RoomID})
		}
	}
	var view ChatEntry
	if err == nil {
		view, err = s.chatEntry(r, message)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not delete the chat message")
		return false
	}
	writeJSON(w, http.StatusOK, view)
	return removed
}
