package api

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

const (
	maxChatText     = 4000
	chatPageDefault = 50
	chatPageMax     = 200
)

// ChatAuthor is who wrote or did something, under their name of now.
type ChatAuthor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ChatEntry is one entry of the history of a room: a message, or a note about a
// change of its members. Entry ids are unique across both.
type ChatEntry struct {
	ID     string     `json:"id"`
	Type   string     `json:"type"`
	At     time.Time  `json:"at"`
	Author ChatAuthor `json:"author"`
	// Text of a note is the sentence to show.
	Text  string `json:"text"`
	Event string `json:"event,omitempty"`
}

// callerInChatRoom is the condition that the caller belongs to room r; $1 is
// their id and $2 their role keys. Unlike chatMembership it looks at the caller
// only, for the routes the app polls.
const callerInChatRoom = `(r.kind = 'alle' OR r.kind = 'rollen' AND r.role_keys && $2::text[]
	OR EXISTS (SELECT 1 FROM chat_room_members p WHERE p.room_id = r.id AND p.user_id = $1::uuid))`

// messageRoom is the room named in the URL, for members only. It answers the
// request itself like memberChatRoom.
func (s *Server) messageRoom(w http.ResponseWriter, r *http.Request) (id string, archived, ok bool) {
	if named := chi.URLParam(r, "id"); mustUUID(named) {
		c := claimsFrom(r.Context())
		err := s.q(r).QueryRow(r.Context(), `SELECT r.id::text, r.archived_at IS NOT NULL FROM chat_rooms r
			WHERE r.id = $3 AND `+callerInChatRoom, c.UserID, c.roleKeyList(), named).Scan(&id, &archived)
		if err == nil {
			return id, archived, true
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			fail(w, http.StatusInternalServerError, "could not load chat room")
			return "", false, false
		}
	}
	room, ok := s.memberChatRoom(w, r)
	return room.ID, room.Archived, ok
}

// chatMessageRow is a stored entry of a room.
type chatMessageRow struct {
	ID              string
	Seq             int64
	At              time.Time
	AuthorID        *string
	Body            string
	Event           *string
	EventUserIDs    []string
	EventMembership string
}

const chatMessageColumns = `m.id::text, m.seq, m.created_at, m.author_id::text, m.body,
	m.event, m.event_user_ids::text[], m.event_membership`

func scanChatMessage(row pgx.CollectableRow) (m chatMessageRow, err error) {
	err = row.Scan(&m.ID, &m.Seq, &m.At, &m.AuthorID, &m.Body, &m.Event, &m.EventUserIDs, &m.EventMembership)
	return m, err
}

// chatPage is a slice of the history, oldest first.
type chatPage struct {
	Items    []ChatEntry `json:"items"`
	HasOlder bool        `json:"hasOlder"`
	HasNewer bool        `json:"hasNewer"`
}

// chatPageRequest names the slice a caller asks for: the newest entries, those
// before or after one they have, or the oldest.
type chatPageRequest struct {
	before, after string
	oldest        bool
	limit         int
}

func readChatPageRequest(w http.ResponseWriter, r *http.Request) (chatPageRequest, bool) {
	f := newListFilters(r)
	f.only("before", "after", "from", "limit")
	p := chatPageRequest{before: f.uuid("before"), after: f.uuid("after"), limit: f.limit("limit", chatPageDefault, chatPageMax)}
	p.oldest = f.oneOf("from", "newest", "oldest") == "oldest"
	// A page starts at one place only.
	if p.before != "" && p.after != "" || p.oldest && p.before+p.after != "" {
		f.invalid = true
	}
	return p, !f.refused(w)
}

// chatPageOf loads a page of the room's history. It answers the request itself
// and returns false when it cannot.
func (s *Server) chatPageOf(w http.ResponseWriter, r *http.Request, room string, p chatPageRequest) (chatPage, bool) {
	page := chatPage{}
	where, args := "m.room_id = $1 AND m.parent_id IS NULL", []any{room}
	forward := p.oldest || p.after != ""
	if cursor, field, cmp := p.before+p.after, "before", "<"; cursor != "" {
		if p.after != "" {
			field, cmp = "after", ">"
		}
		var seq int64
		err := s.q(r).QueryRow(r.Context(), `SELECT m.seq FROM chat_messages m WHERE `+where+` AND m.id = $2`,
			room, cursor).Scan(&seq)
		if errors.Is(err, pgx.ErrNoRows) {
			failValidation(w, fieldErrors{field: "unknown_reference"})
			return page, false
		}
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load chat messages")
			return page, false
		}
		where, args = where+" AND m.seq "+cmp+" $2", append(args, seq)
	}
	order := "DESC"
	if forward {
		order = "ASC"
	}
	rows, err := s.q(r).Query(r.Context(), `SELECT `+chatMessageColumns+` FROM chat_messages m WHERE `+where+
		` ORDER BY m.seq `+order+` LIMIT `+itoa(p.limit+1), args...)
	var entries []chatMessageRow
	if err == nil {
		entries, err = pgx.CollectRows(rows, scanChatMessage)
	}
	more := len(entries) > p.limit
	if more {
		entries = entries[:p.limit]
	}
	if forward {
		page.HasOlder, page.HasNewer = p.after != "", more
	} else {
		slices.Reverse(entries)
		page.HasOlder, page.HasNewer = more, p.before != ""
	}
	if err == nil {
		page.Items, err = s.chatEntryViews(r, entries)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load chat messages")
		return page, false
	}
	return page, true
}

// chatNames are the current names of the logins, a pseudonym for one that was
// anonymised.
func (s *Server) chatNames(r *http.Request, ids []string) (map[string]string, error) {
	rows, err := s.q(r).Query(r.Context(), `SELECT id::text, name FROM users WHERE id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	var id, name string
	_, err = pgx.ForEachRow(rows, []any{&id, &name}, func() error {
		names[id] = name
		return nil
	})
	return names, err
}

// chatEntryViews shows the entries as the caller sees them. What they need
// besides is loaded once for all of them.
func (s *Server) chatEntryViews(r *http.Request, rows []chatMessageRow) ([]ChatEntry, error) {
	// An idle poll finds nothing to look anything up for.
	if len(rows) == 0 {
		return []ChatEntry{}, nil
	}
	var people []string
	for _, m := range rows {
		if m.AuthorID != nil {
			people = append(people, *m.AuthorID)
		}
		people = append(people, m.EventUserIDs...)
	}
	names, err := s.chatNames(r, people)
	if err != nil {
		return nil, err
	}
	out := make([]ChatEntry, len(rows))
	for i, m := range rows {
		entry := ChatEntry{ID: m.ID, Type: "message", At: m.At, Author: chatAuthor(names, m.AuthorID), Text: m.Body}
		if m.Event != nil {
			entry.Type, entry.Event = "note", *m.Event
			entry.Text = chatNote(entry.Author.Name, m, names)
		}
		out[i] = entry
	}
	return out, nil
}

const chatUnknownPerson = "Unbekannt"

func chatAuthor(names map[string]string, id *string) ChatAuthor {
	if id == nil {
		return ChatAuthor{Name: chatUnknownPerson}
	}
	return ChatAuthor{ID: *id, Name: chatName(names, *id)}
}

func chatName(names map[string]string, id string) string {
	if name, ok := names[id]; ok {
		return name
	}
	return chatUnknownPerson
}

// chatNote is the sentence of a note: who changed what about the members.
func chatNote(actor string, m chatMessageRow, names map[string]string) string {
	people := make([]string, len(m.EventUserIDs))
	for i, id := range m.EventUserIDs {
		people[i] = chatName(names, id)
	}
	slices.Sort(people)
	listed := strings.Join(people, ", ")
	if n := len(people); n > 1 {
		listed = strings.Join(people[:n-1], ", ") + " und " + people[n-1]
	}
	switch *m.Event {
	case "members_added":
		return actor + " hat " + listed + " hinzugefügt"
	case "members_removed":
		return actor + " hat " + listed + " entfernt"
	case "taken_over":
		return actor + " hat den Raum übernommen"
	}
	switch m.EventMembership {
	case chatForAll:
		return actor + " hat den Raum für alle Mitarbeitenden geöffnet"
	case chatForRoles:
		return actor + " hat die Mitgliedschaft auf bestimmte Rollen geändert"
	}
	return actor + " hat die Mitgliedschaft auf bestimmte Personen geändert"
}

func (s *Server) listChatMessages(w http.ResponseWriter, r *http.Request) {
	room, _, ok := s.messageRoom(w, r)
	if !ok {
		return
	}
	p, ok := readChatPageRequest(w, r)
	if !ok {
		return
	}
	if page, ok := s.chatPageOf(w, r, room, p); ok {
		writeJSON(w, http.StatusOK, page)
	}
}

type chatMessageRequest struct {
	// ID is chosen by the sender and stays with the message, so that a send
	// whose answer got lost can be repeated.
	ID   string `json:"id"`
	Text string `json:"text"`
}

// chatReceipt answers a send. It carries no content, which must not outlive the
// message in anything that keeps answers.
type chatReceipt struct {
	ID string    `json:"id"`
	At time.Time `json:"at"`
}

func failChatMessageID(w http.ResponseWriter) {
	failValidation(w, fieldErrors{"id": "invalid"})
}

func (s *Server) sendChatMessage(w http.ResponseWriter, r *http.Request) {
	// Read before locking: a client that stalls must not hold up the room.
	var req chatMessageRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	// The lock orders a send with an archiving and with its own retry.
	if !s.lockChatRoom(w, r) {
		return
	}
	room, archived, ok := s.messageRoom(w, r)
	if !ok {
		return
	}
	if !mustUUID(req.ID) {
		failChatMessageID(w)
		return
	}
	c := claimsFrom(r.Context())
	receipt := chatReceipt{}
	var same bool
	err := s.q(r).QueryRow(r.Context(), `SELECT id::text, created_at,
			room_id = $2 AND author_id = $3 AND event IS NULL AND parent_id IS NULL
		FROM chat_messages WHERE id = $1`, req.ID, room, c.UserID).Scan(&receipt.ID, &receipt.At, &same)
	switch {
	case err == nil && same:
		markReplayed(r.Context())
		writeJSON(w, http.StatusOK, receipt)
		return
	case err == nil:
		failChatMessageID(w)
		return
	case !errors.Is(err, pgx.ErrNoRows):
		fail(w, http.StatusInternalServerError, "could not send the chat message")
		return
	}
	if archived {
		fail(w, http.StatusConflict, "the chat room is archived")
		return
	}
	f := fieldErrors{}
	f.require("text", req.Text)
	f.ensure(utf8.RuneCountInString(req.Text) <= maxChatText && !hasNUL(req.Text), "text", "invalid")
	if len(f) > 0 {
		failValidation(w, f)
		return
	}
	// The id of a message of another tenant conflicts without being visible.
	// The text travels as a parameter: the driver otherwise writes it into the
	// statement, which the database logs when it fails or is cancelled.
	err = s.q(r).QueryRow(r.Context(), `INSERT INTO chat_messages (id, tenant_id, room_id, author_id, body)
		VALUES ($1,$2,$3,$4,$5) ON CONFLICT (id) DO NOTHING RETURNING id::text, created_at`,
		pgx.QueryExecModeExec, req.ID, c.TenantID, room, c.UserID, req.Text).Scan(&receipt.ID, &receipt.At)
	if errors.Is(err, pgx.ErrNoRows) {
		failChatMessageID(w)
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not send the chat message")
		return
	}
	s.audit(r, "create", "chat_message", receipt.ID, nil, map[string]any{"roomId": room})
	writeJSON(w, http.StatusCreated, receipt)
}
