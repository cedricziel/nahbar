package api

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"golang.org/x/text/unicode/norm"
)

// Free text is linked to nobody, so a request for erasure or access of a person
// is served by searching it: across all rooms, for a stated reason, and on
// record. The text searched for names a person, so it stays out of every log:
// it arrives in the body, is matched here and never reaches the database.

const (
	privacyMinQuery  = 3
	privacyMaxReason = 200
	privacyMaxHits   = 200
	privacyEntity    = "privacy_search"
)

// ChatHit is a message the privacy search found.
type ChatHit struct {
	ID           string     `json:"id"`
	RoomID       string     `json:"roomId"`
	RoomName     string     `json:"roomName"`
	RoomArchived bool       `json:"roomArchived"`
	ParentID     *string    `json:"parentId,omitempty"`
	At           time.Time  `json:"at"`
	Author       ChatAuthor `json:"author"`
	Text         string     `json:"text"`
}

// searchForm is how the search compares text: without case, with composed
// umlauts and with single spaces.
func searchForm(s string) string {
	return strings.ToLower(norm.NFC.String(strings.Join(strings.Fields(s), " ")))
}

// addressWords are words of a search term that name nobody on their own.
var addressWords = map[string]bool{
	"frau": true, "herr": true, "herrn": true, "familie": true, "der": true, "die": true,
	"das": true, "den": true, "dem": true, "des": true, "und": true, "von": true, "vom": true,
	"bei": true, "mit": true, "für": true, "zum": true, "zur": true, "ist": true, "hat": true,
}

// repeats reports whether the reason holds the search term or one of the words
// in it that could name the person. Both are in searchForm.
func repeats(reason, query string) bool {
	words := strings.FieldsFunc(query, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	return strings.Contains(reason, query) || slices.ContainsFunc(words, func(word string) bool {
		return utf8.RuneCountInString(word) >= privacyMinQuery && !addressWords[word] && strings.Contains(reason, word)
	})
}

// privacyReasonOf checks the reason, which is kept on record: it must not be
// empty nor repeat the text searched for.
func privacyReasonOf(f fieldErrors, reason, query string) string {
	reason = strings.TrimSpace(reason)
	f.require("reason", reason)
	f.ensure(utf8.RuneCountInString(reason) <= privacyMaxReason && !hasNUL(reason) &&
		(query == "" || !repeats(searchForm(reason), query)), "reason", "invalid")
	return reason
}

func (s *Server) searchChatForPrivacy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Query  string `json:"query"`
		Reason string `json:"reason"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	query := searchForm(req.Query)
	f := fieldErrors{}
	f.ensure(utf8.RuneCountInString(query) >= privacyMinQuery, "query", "invalid")
	reason := privacyReasonOf(f, req.Reason, query)
	if len(f) > 0 {
		failValidation(w, f)
		return
	}
	hits, total, err := s.matchChatMessages(r, query)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not search the chat")
		return
	}
	s.audit(r, "search", privacyEntity, "", nil, map[string]any{"reason": reason, "hits": total})
	writeJSON(w, http.StatusOK, map[string]any{"items": hits, "total": total})
}

// matchChatMessages looks for query in the text of every message of the tenant
// as it reads, with the names of the mentioned people. It returns the newest
// hits and how many there are.
func (s *Server) matchChatMessages(r *http.Request, query string) ([]ChatHit, int, error) {
	tenant := claimsFrom(r.Context()).TenantID
	rows, err := s.q(r).Query(r.Context(), `SELECT id::text, name FROM users WHERE tenant_id=$1`, tenant)
	if err != nil {
		return nil, 0, err
	}
	names := map[string]string{}
	var id, name string
	if _, err := pgx.ForEachRow(rows, []any{&id, &name}, func() error {
		names[id] = name
		return nil
	}); err != nil {
		return nil, 0, err
	}
	rows, err = s.q(r).Query(r.Context(), `SELECT `+chatMessageColumns+`, x.name, x.archived_at IS NOT NULL
		FROM chat_messages m JOIN chat_rooms x ON x.id = m.room_id
		WHERE m.tenant_id=$1 AND m.event IS NULL AND m.deleted_at IS NULL
		ORDER BY m.created_at DESC, m.seq DESC`, tenant)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	hits, total := []ChatHit{}, 0
	for rows.Next() {
		var hit ChatHit
		m, err := scanChatMessage(moreColumns{rows, []any{&hit.RoomName, &hit.RoomArchived}})
		if err != nil {
			return nil, 0, err
		}
		text, _ := putMentions(m.Body, m.Mentions, m.MentionAt, names, "")
		if !strings.Contains(searchForm(text), query) {
			continue
		}
		total++
		if len(hits) < privacyMaxHits {
			hit.ID, hit.RoomID, hit.ParentID, hit.At, hit.Text = m.ID, m.RoomID, m.ParentID, m.At, text
			hit.Author = chatAuthor(names, m.AuthorID)
			hits = append(hits, hit)
		}
	}
	return hits, total, rows.Err()
}

// moreColumns scans a row that has further columns after those of the wrapped
// scan function.
type moreColumns struct {
	pgx.Rows
	extra []any
}

func (w moreColumns) Scan(dest ...any) error { return w.Rows.Scan(append(dest, w.extra...)...) }

// deleteChatPrivacyHit removes the content of a message in any room, with the
// trace a deletion in the room leaves.
func (s *Server) deleteChatPrivacyHit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string `json:"reason"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	f := fieldErrors{}
	reason := privacyReasonOf(f, req.Reason, "")
	if len(f) > 0 {
		failValidation(w, f)
		return
	}
	named := chi.URLParam(r, "messageId")
	var room string
	err := pgx.ErrNoRows
	if mustUUID(named) {
		err = s.q(r).QueryRow(r.Context(), `SELECT room_id::text FROM chat_messages
			WHERE tenant_id=$1 AND id=$2 AND event IS NULL`, claimsFrom(r.Context()).TenantID, named).Scan(&room)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "chat message not found")
		return
	}
	var message chatMessageRow
	if err == nil {
		// The room first, as every change of its messages does.
		_, err = s.q(r).Exec(r.Context(), `SELECT 1 FROM chat_rooms WHERE id=$1 FOR NO KEY UPDATE`, room)
	}
	if err == nil {
		var rows pgx.Rows
		rows, err = s.q(r).Query(r.Context(), `SELECT `+chatMessageColumns+` FROM chat_messages m WHERE m.id=$1`, named)
		if err == nil {
			message, err = pgx.CollectExactlyOneRow(rows, scanChatMessage)
		}
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not delete the chat message")
		return
	}
	// The event of the deletion shows readers outside the room the room only,
	// so the reason stands in an event of its own.
	if s.answerChatDeletion(w, r, message) {
		s.audit(r, "delete_hit", privacyEntity, "", nil, map[string]any{"reason": reason})
	}
}
