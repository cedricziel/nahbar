package api

import (
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// chatReactions are the emoji a person reacts with; the app bundles a glyph for
// each (chatReactions in apps/app/lib/chat_models.dart).
var chatReactions = []string{"👍", "\u2764\uFE0F", "😊", "😂", "🙏", "🙌", "🎉", "👀", "✅", "☕"}

// ChatReaction is one emoji on a message with who set it, first come first.
type ChatReaction struct {
	Emoji string   `json:"emoji"`
	Count int      `json:"count"`
	Mine  bool     `json:"mine"`
	Names []string `json:"names"`
}

// ChatReplies is what a message says about the replies below it.
type ChatReplies struct {
	Count  int          `json:"count"`
	LastAt time.Time    `json:"lastAt"`
	People []ChatAuthor `json:"people"`
	// Unread and Mentions are about the replies the caller has not read.
	Unread   bool `json:"unread"`
	Mentions int  `json:"mentions"`
}

// chatReactionRow is a stored reaction.
type chatReactionRow struct{ message, user, emoji string }

func (s *Server) chatReactionsOf(r *http.Request, messages []string) ([]chatReactionRow, error) {
	rows, err := s.q(r).Query(r.Context(), `SELECT message_id::text, user_id::text, emoji FROM chat_reactions
		WHERE message_id = ANY($1::uuid[]) ORDER BY created_at, id`, messages)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (x chatReactionRow, err error) {
		return x, row.Scan(&x.message, &x.user, &x.emoji)
	})
}

func groupChatReactions(rows []chatReactionRow, names map[string]string, me string) map[string][]ChatReaction {
	out := map[string][]ChatReaction{}
	for _, x := range rows {
		list := out[x.message]
		i := slices.IndexFunc(list, func(r ChatReaction) bool { return r.Emoji == x.emoji })
		if i < 0 {
			i, list = len(list), append(list, ChatReaction{Emoji: x.emoji, Names: []string{}})
		}
		list[i].Count++
		list[i].Mine = list[i].Mine || x.user == me
		list[i].Names = append(list[i].Names, chatName(names, x.user))
		out[x.message] = list
	}
	return out
}

// reactToChatMessage sets the caller's reaction, or takes it back when it is
// already set.
func (s *Server) reactToChatMessage(w http.ResponseWriter, r *http.Request) {
	// Read before locking: a client that stalls must not hold up the room.
	var req struct {
		Emoji string `json:"emoji"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	// The lock orders a reaction with an archiving and a deletion.
	if !s.lockChatRoom(w, r) {
		return
	}
	room, archived, ok := s.messageRoom(w, r)
	if !ok {
		return
	}
	if archived {
		fail(w, http.StatusConflict, "the chat room is archived")
		return
	}
	if !slices.Contains(chatReactions, req.Emoji) {
		failValidation(w, fieldErrors{"emoji": "invalid"})
		return
	}
	message, ok := s.chatMessage(w, r, room)
	if !ok {
		return
	}
	if message.DeletedAt != nil {
		fail(w, http.StatusConflict, "the chat message is deleted")
		return
	}
	c := claimsFrom(r.Context())
	tag, err := s.q(r).Exec(r.Context(), `DELETE FROM chat_reactions WHERE message_id=$1 AND user_id=$2 AND emoji=$3`,
		message.ID, c.UserID, req.Emoji)
	if err == nil && tag.RowsAffected() == 0 {
		_, err = s.q(r).Exec(r.Context(), `INSERT INTO chat_reactions (tenant_id, message_id, user_id, emoji) VALUES ($1,$2,$3,$4)`,
			c.TenantID, message.ID, c.UserID, req.Emoji)
	}
	var view ChatEntry
	if err == nil {
		view, err = s.chatEntry(r, message)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not save the chat reaction")
		return
	}
	writeJSON(w, http.StatusOK, view)
}

// chatMessage loads the message named in the URL.
func (s *Server) chatMessage(w http.ResponseWriter, r *http.Request, room string) (chatMessageRow, bool) {
	return s.chatMessageByID(w, r, room, chi.URLParam(r, "messageId"))
}

// chatMessageByID loads a message of the room. Notes and entries of other rooms
// are not there for it.
func (s *Server) chatMessageByID(w http.ResponseWriter, r *http.Request, room, id string) (chatMessageRow, bool) {
	var m chatMessageRow
	err := error(pgx.ErrNoRows)
	if mustUUID(id) {
		var rows pgx.Rows
		rows, err = s.q(r).Query(r.Context(), `SELECT `+chatMessageColumns+` FROM chat_messages m
			WHERE m.id = $1 AND m.room_id = $2 AND m.event IS NULL`, id, room)
		if err == nil {
			m, err = pgx.CollectExactlyOneRow(rows, scanChatMessage)
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "chat message not found")
		return m, false
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load chat messages")
		return m, false
	}
	return m, true
}
