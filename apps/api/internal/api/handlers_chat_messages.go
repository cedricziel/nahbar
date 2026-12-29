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
	// Role is their first role, absent for a pseudonym.
	Role          string `json:"role,omitempty"`
	Pseudonymised bool   `json:"pseudonymised,omitempty"`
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
	// ParentID is set on a reply.
	ParentID  *string        `json:"parentId,omitempty"`
	Mentions  []ChatMention  `json:"mentions,omitempty"`
	Reactions []ChatReaction `json:"reactions,omitempty"`
	Replies   *ChatReplies   `json:"replies,omitempty"`
	Visit     *ChatVisit     `json:"visit,omitempty"`
	// Deletion is set on a deleted message, which shows no content.
	Deletion *ChatDeletion `json:"deletion,omitempty"`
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
	RoomID          string
	ID              string
	Seq             int64
	At              time.Time
	AuthorID        *string
	Body            string
	ParentID        *string
	Mentions        []string
	MentionAt       []int32
	DeletedAt       *time.Time
	DeletedBy       *string
	VisitID         *string
	VisitStart      *time.Time
	VisitEnd        *time.Time
	VisitService    string
	Event           *string
	EventUserIDs    []string
	EventMembership string
}

const chatMessageColumns = `m.room_id::text, m.id::text, m.seq, m.created_at, m.author_id::text, m.body,
	m.event, m.event_user_ids::text[], m.event_membership, m.parent_id::text, m.mentions::text[], m.mention_at, m.deleted_at,
	m.visit_id::text, m.visit_start, m.visit_end, m.visit_service,
	m.deleted_by::text`

func scanChatMessage(row pgx.CollectableRow) (m chatMessageRow, err error) {
	return m, row.Scan(&m.RoomID, &m.ID, &m.Seq, &m.At, &m.AuthorID, &m.Body, &m.Event, &m.EventUserIDs, &m.EventMembership, &m.ParentID, &m.Mentions, &m.MentionAt, &m.DeletedAt,
		&m.VisitID, &m.VisitStart, &m.VisitEnd, &m.VisitService, &m.DeletedBy)
}

// chatPage is a slice of the history, oldest first.
type chatPage struct {
	Items    []ChatEntry `json:"items"`
	HasOlder bool        `json:"hasOlder"`
	HasNewer bool        `json:"hasNewer"`
	// FirstUnreadID is where the unread part starts, which may be older than
	// this page.
	FirstUnreadID string `json:"firstUnreadId,omitempty"`
}

// chatPageRequest names the slice a caller asks for: the newest entries, those
// before or after one they have, or the oldest.
type chatPageRequest struct {
	before, after string
	oldest        bool
	limit         int
	// poll marks a request the app repeats by itself.
	poll bool
}

func readChatPageRequest(w http.ResponseWriter, r *http.Request) (chatPageRequest, bool) {
	f := newListFilters(r)
	f.only("before", "after", "from", "limit", "poll")
	p := chatPageRequest{before: f.uuid("before"), after: f.uuid("after"), limit: f.limit("limit", chatPageDefault, chatPageMax)}
	from := f.oneOf("from", "newest", "oldest")
	p.oldest = from == "oldest"
	// The app polls for what is new. Reading back is a view like any other,
	// whatever the request says about itself.
	p.poll = f.oneOf("poll", "true", "false") == "true" && p.before == "" && from == ""
	// A page starts at one place only.
	if p.before != "" && p.after != "" || p.oldest && p.before+p.after != "" {
		f.invalid = true
	}
	return p, !f.refused(w)
}

// chatPageOf loads a page of the room's history. It answers the request itself
// and returns false when it cannot.
// parent names the message whose replies are meant, "" the history itself.
func (s *Server) chatPageOf(w http.ResponseWriter, r *http.Request, room, parent string, p chatPageRequest) (chatPage, bool) {
	page := chatPage{}
	// Looked up before the page, so it never names a message newer than that.
	firstUnread, err := s.firstUnreadChat(r, room, parent)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load chat messages")
		return page, false
	}
	page.FirstUnreadID = firstUnread
	where, args := "m.room_id = $1 AND m.parent_id IS NULL", []any{room}
	if parent != "" {
		where, args = "m.room_id = $1 AND m.parent_id = $2", []any{room, parent}
	}
	forward := p.oldest || p.after != ""
	if cursor, field, cmp := p.before+p.after, "before", "<"; cursor != "" {
		if p.after != "" {
			field, cmp = "after", ">"
		}
		var seq int64
		n := "$" + itoa(len(args)+1)
		err := s.q(r).QueryRow(r.Context(), `SELECT m.seq FROM chat_messages m WHERE `+where+` AND m.id = `+n,
			append(slices.Clone(args), cursor)...).Scan(&seq)
		if errors.Is(err, pgx.ErrNoRows) {
			failValidation(w, fieldErrors{field: "unknown_reference"})
			return page, false
		}
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load chat messages")
			return page, false
		}
		where, args = where+" AND m.seq "+cmp+" "+n, append(args, seq)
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

// chatEntry is chatEntryViews for one entry.
func (s *Server) chatEntry(r *http.Request, row chatMessageRow) (ChatEntry, error) {
	views, err := s.chatEntryViews(r, []chatMessageRow{row})
	if err != nil {
		return ChatEntry{}, err
	}
	return views[0], nil
}

// chatEntryViews shows the entries as the caller sees them. What they need
// besides is loaded once for all of them.
func (s *Server) chatEntryViews(r *http.Request, rows []chatMessageRow) ([]ChatEntry, error) {
	// An idle poll finds nothing to look anything up for.
	if len(rows) == 0 {
		return []ChatEntry{}, nil
	}
	var people, ids, linked []string
	for _, m := range rows {
		ids = append(ids, m.ID)
		if m.VisitID != nil {
			linked = append(linked, *m.VisitID)
		}
		if m.AuthorID != nil {
			people = append(people, *m.AuthorID)
		}
		if m.DeletedBy != nil {
			people = append(people, *m.DeletedBy)
		}
		people = append(people, m.EventUserIDs...)
		people = append(people, m.Mentions...)
	}
	reactions, err := s.chatReactionsOf(r, ids)
	if err != nil {
		return nil, err
	}
	for _, x := range reactions {
		people = append(people, x.user)
	}
	replies, err := s.chatRepliesOf(r, ids)
	if err != nil {
		return nil, err
	}
	for _, thread := range replies {
		people = append(people, thread.people...)
	}
	names, err := s.chatNames(r, people)
	if err != nil {
		return nil, err
	}
	open, err := s.openVisits(r, linked)
	if err != nil {
		return nil, err
	}
	me := claimsFrom(r.Context()).UserID
	grouped := groupChatReactions(reactions, names, me)
	out := make([]ChatEntry, len(rows))
	for i, m := range rows {
		entry := ChatEntry{ID: m.ID, Type: "message", At: m.At, Author: chatAuthor(names, m.AuthorID), ParentID: m.ParentID,
			Reactions: grouped[m.ID]}
		entry.Text, entry.Mentions = putMentions(m.Body, m.Mentions, m.MentionAt, names, me)
		if thread, ok := replies[m.ID]; ok {
			entry.Replies = &thread.ChatReplies
			for _, id := range thread.people {
				entry.Replies.People = append(entry.Replies.People, chatAuthor(names, &id))
			}
		}
		if m.DeletedAt != nil {
			entry.Deletion = &ChatDeletion{By: chatAuthor(names, m.DeletedBy), At: *m.DeletedAt}
			entry.Mentions = nil
		}
		if m.VisitStart != nil {
			entry.Visit = &ChatVisit{ID: m.VisitID, Start: *m.VisitStart, End: *m.VisitEnd, Service: m.VisitService}
			if m.VisitID != nil {
				entry.Visit.Client, entry.Visit.Address = open[*m.VisitID].client, open[*m.VisitID].address
			}
		}
		if m.Event != nil {
			entry.Type, entry.Event = "note", *m.Event
			entry.Text = chatNote(entry.Author.Name, m, names)
		}
		out[i] = entry
	}
	return out, s.describeChatAuthors(r, people, out)
}

type chatThread struct {
	ChatReplies
	// people are who replied, in the order they first did.
	people []string
}

// chatRepliesOf sums up the replies below each of the messages, and lists who
// wrote them.
func (s *Server) chatRepliesOf(r *http.Request, messages []string) (map[string]*chatThread, error) {
	me := claimsFrom(r.Context()).UserID
	// new: not read yet and by someone else; named: of those, a mention of the
	// caller or an answer to their message.
	rows, err := s.q(r).Query(r.Context(), `SELECT m.parent_id::text, m.author_id::text, m.created_at, x.new,
			x.new AND (m.mentions @> ARRAY[$2::uuid] OR p.author_id IS NOT DISTINCT FROM $2::uuid)
		FROM chat_messages m
		JOIN chat_messages p ON p.id = m.parent_id
		LEFT JOIN chat_thread_read_states t ON t.message_id = m.parent_id AND t.user_id = $2::uuid
		CROSS JOIN LATERAL (SELECT m.seq > coalesce(t.last_read_seq, 0) AND `+chatCountsAsUnread("$2")+` AS new) x
		WHERE m.parent_id = ANY($1::uuid[]) ORDER BY m.seq`, messages, me)
	if err != nil {
		return nil, err
	}
	threads := map[string]*chatThread{}
	var parent string
	var author *string
	var at time.Time
	var unread, named bool
	_, err = pgx.ForEachRow(rows, []any{&parent, &author, &at, &unread, &named}, func() error {
		t := threads[parent]
		if t == nil {
			t = &chatThread{}
			threads[parent] = t
		}
		t.Count++
		t.LastAt = at
		t.Unread = t.Unread || unread
		if named {
			t.Mentions++
		}
		if author != nil && !slices.Contains(t.people, *author) {
			t.people = append(t.people, *author)
		}
		return nil
	})
	return threads, err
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
	if !s.noteChatRead(w, r, room, "", p.poll) {
		return
	}
	if page, ok := s.chatPageOf(w, r, room, "", p); ok {
		writeJSON(w, http.StatusOK, page)
	}
}

// listChatReplies is a thread: the message and its replies. Naming a reply
// opens its thread, so a link to either works.
func (s *Server) listChatReplies(w http.ResponseWriter, r *http.Request) {
	room, _, ok := s.messageRoom(w, r)
	if !ok {
		return
	}
	named, ok := s.chatMessage(w, r, room)
	if !ok {
		return
	}
	p, ok := readChatPageRequest(w, r)
	if !ok {
		return
	}
	parent := named.ID
	if named.ParentID != nil {
		parent = *named.ParentID
	}
	if !s.noteChatRead(w, r, room, parent, p.poll) {
		return
	}
	page, ok := s.chatPageOf(w, r, room, parent, p)
	if !ok {
		return
	}
	head := named
	if named.ParentID != nil {
		if head, ok = s.chatMessageByID(w, r, room, parent); !ok {
			return
		}
	}
	view, err := s.chatEntry(r, head)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load chat messages")
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Parent ChatEntry `json:"parent"`
		chatPage
	}{view, page})
}

type chatMessageRequest struct {
	// ID is chosen by the sender and stays with the message, so that a send
	// whose answer got lost can be repeated.
	ID       string               `json:"id"`
	Text     string               `json:"text"`
	Mentions []chatMentionRequest `json:"mentions"`
	VisitID  string               `json:"visitId"`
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
	// parent is nil for a message of the history itself.
	var parent *string
	if chi.URLParam(r, "messageId") != "" {
		answered, ok := s.chatMessage(w, r, room)
		if !ok {
			return
		}
		if answered.ParentID != nil {
			fail(w, http.StatusNotFound, "chat message not found")
			return
		}
		parent = &answered.ID
	}
	if !mustUUID(req.ID) {
		failChatMessageID(w)
		return
	}
	c := claimsFrom(r.Context())
	receipt := chatReceipt{}
	var same bool
	err := s.q(r).QueryRow(r.Context(), `SELECT id::text, created_at,
			room_id = $2 AND author_id = $3 AND event IS NULL AND parent_id IS NOT DISTINCT FROM $4::uuid
		FROM chat_messages WHERE id = $1`, req.ID, room, c.UserID, parent).Scan(&receipt.ID, &receipt.At, &same)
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
	if req.VisitID == "" {
		f.require("text", req.Text)
	}
	f.ensure(utf8.RuneCountInString(req.Text) <= maxChatText && !hasNUL(req.Text), "text", "invalid")
	body, mentioned, at, ok := cutMentions(req.Text, req.Mentions)
	f.ensure(ok, "mentions", "invalid")
	if len(f) > 0 {
		failValidation(w, f)
		return
	}
	member, err := s.allChatMembers(r, room, mentioned)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not send the chat message")
		return
	}
	if !member {
		failValidation(w, fieldErrors{"mentions": "unknown_reference"})
		return
	}
	var visitID, visitStart, visitEnd any
	visitService := ""
	if req.VisitID != "" {
		var open map[string]openVisit
		if mustUUID(req.VisitID) {
			if open, err = s.openVisits(r, []string{req.VisitID}); err != nil {
				fail(w, http.StatusInternalServerError, "could not send the chat message")
				return
			}
		}
		linked, found := open[strings.ToLower(req.VisitID)]
		if !found || !linked.linkable {
			failValidation(w, fieldErrors{"visitId": "unknown_reference"})
			return
		}
		visitID, visitStart, visitEnd, visitService = req.VisitID, linked.start, linked.end, linked.service
	}
	var taken bool
	if err := s.q(r).QueryRow(r.Context(), `SELECT EXISTS (`+recordsNamed+`)`, []string{req.ID}).Scan(&taken); err != nil {
		fail(w, http.StatusInternalServerError, "could not send the chat message")
		return
	}
	if taken {
		failChatMessageID(w)
		return
	}
	// The id of a message of another tenant conflicts without being visible.
	// The text travels as a parameter: the driver otherwise writes it into the
	// statement, which the database logs when it fails or is cancelled.
	err = s.q(r).QueryRow(r.Context(), `INSERT INTO chat_messages (id, tenant_id, room_id, author_id, body, parent_id, mentions, mention_at,
			visit_id, visit_start, visit_end, visit_service)
		VALUES ($1,$2,$3,$4,$5,$6,$7::uuid[],$8,$9,$10,$11,$12) ON CONFLICT (id) DO NOTHING RETURNING id::text, created_at`,
		pgx.QueryExecModeExec, req.ID, c.TenantID, room, c.UserID, body, parent, mentioned, at, visitID, visitStart, visitEnd, visitService).Scan(&receipt.ID, &receipt.At)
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
