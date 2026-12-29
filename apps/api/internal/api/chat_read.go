package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// The read state serves the person alone: it is in no change log and no event,
// and the requests that keep it up to date are not in the access log.
//
// A room is read up to a message of its history. Replies are read per thread,
// so reading the room leaves what was answered in a thread; the dot of the room
// disappears all the same, as the history shows the message it stands under.

// ChatUnread is what a person has not read of a room: a dot, and the number of
// messages that mention them or answer theirs.
type ChatUnread struct {
	ID       string `json:"id"`
	Unread   bool   `json:"unread"`
	Mentions int    `json:"mentions"`
}

// chatUnread sums up every room of the caller. Muted rooms count like others.
func (s *Server) chatUnread(r *http.Request) ([]ChatUnread, error) {
	c := claimsFrom(r.Context())
	rows, err := s.q(r).Query(r.Context(), `WITH mine AS (
			SELECT r.id, r.tenant_id, coalesce(st.last_read_seq, 0) AS read
			FROM chat_rooms r
			LEFT JOIN chat_read_states st ON st.room_id = r.id AND st.user_id = $1::uuid
			WHERE `+callerInChatRoom+`
		), for_me AS (
			SELECT m.id, m.room_id, m.parent_id, m.seq FROM chat_messages m
			-- cardinality picks the index of the messages that name somebody;
			-- row level security keeps the array operator out of an index.
			WHERE m.tenant_id = $3 AND cardinality(m.mentions) > 0 AND m.mentions @> ARRAY[$1::uuid] AND m.author_id IS DISTINCT FROM $1::uuid
			UNION
			SELECT m.id, m.room_id, m.parent_id, m.seq FROM chat_messages p
			JOIN chat_messages m ON m.parent_id = p.id
			WHERE p.tenant_id = $3 AND p.author_id = $1::uuid
				AND m.author_id IS DISTINCT FROM $1::uuid AND m.deleted_at IS NULL
		), counted AS (
			SELECT f.room_id, count(*) AS n FROM for_me f
			JOIN mine ON mine.id = f.room_id
			LEFT JOIN chat_thread_read_states t ON t.message_id = f.parent_id AND t.user_id = $1::uuid
			WHERE f.seq > CASE WHEN f.parent_id IS NULL THEN mine.read ELSE coalesce(t.last_read_seq, 0) END
			GROUP BY f.room_id
		)
		SELECT mine.id::text, counted.n IS NOT NULL OR EXISTS (SELECT 1 FROM chat_messages m
				WHERE m.tenant_id = mine.tenant_id AND m.room_id = mine.id AND m.seq > mine.read
					AND `+chatCountsAsUnread("$1")+`),
			coalesce(counted.n, 0)::int
		FROM mine LEFT JOIN counted ON counted.room_id = mine.id
		ORDER BY 1`, c.UserID, c.roleKeyList(), c.TenantID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[ChatUnread])
}

// firstUnreadChat is the oldest message of the history, or of the thread under
// parent, that the caller has not read, "" when there is none.
func (s *Server) firstUnreadChat(r *http.Request, room, parent string) (string, error) {
	c := claimsFrom(r.Context())
	where := `m.parent_id IS NULL AND m.seq > coalesce((SELECT last_read_seq FROM chat_read_states
		WHERE room_id = $1 AND user_id = $2), 0)`
	args := []any{room, c.UserID}
	if parent != "" {
		where = `m.parent_id = $3 AND m.seq > coalesce((SELECT last_read_seq FROM chat_thread_read_states
			WHERE message_id = $3 AND user_id = $2), 0)`
		args = append(args, parent)
	}
	var id string
	err := s.q(r).QueryRow(r.Context(), `SELECT m.id::text FROM chat_messages m
		WHERE m.room_id = $1 AND `+where+` AND `+chatCountsAsUnread("$2")+`
		ORDER BY m.seq LIMIT 1`, args...).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// chatCountsAsUnread tells whether the message m is news to the user: notes,
// own and deleted messages are not.
func chatCountsAsUnread(user string) string {
	return `m.author_id IS DISTINCT FROM ` + user + `::uuid AND m.event IS NULL AND m.deleted_at IS NULL`
}

// getChatCounters is polled by the navigation.
func (s *Server) getChatCounters(w http.ResponseWriter, r *http.Request) {
	rooms, err := s.chatUnread(r)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load chat rooms")
		return
	}
	total := 0
	for _, room := range rooms {
		total += room.Mentions
	}
	noteUnlogged(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"mentions": total, "rooms": rooms})
}

// markChatRead moves the read state of the caller up to the message: that of
// the room for an entry of the history, that of the thread for a reply.
func (s *Server) markChatRead(w http.ResponseWriter, r *http.Request) {
	room, _, ok := s.messageRoom(w, r)
	if !ok {
		return
	}
	var req struct {
		MessageID string `json:"messageId"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	c := claimsFrom(r.Context())
	var seq int64
	var parent *string
	err := error(pgx.ErrNoRows)
	if mustUUID(req.MessageID) {
		err = s.q(r).QueryRow(r.Context(), `SELECT seq, parent_id::text FROM chat_messages WHERE id = $1 AND room_id = $2`,
			req.MessageID, room).Scan(&seq, &parent)
	}
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		failValidation(w, fieldErrors{"messageId": "unknown_reference"})
		return
	case err != nil:
	case parent != nil:
		_, err = s.q(r).Exec(r.Context(), `INSERT INTO chat_thread_read_states (tenant_id, room_id, message_id, user_id, last_read_seq)
			VALUES ($1,$2,$3,$4,$5) ON CONFLICT (message_id, user_id)
			DO UPDATE SET last_read_seq = EXCLUDED.last_read_seq
			WHERE chat_thread_read_states.last_read_seq < EXCLUDED.last_read_seq`,
			c.TenantID, room, *parent, c.UserID, seq)
	default:
		// Up to the next entry of the history the person has not got: replies
		// written since belong to the messages they saw.
		_, err = s.q(r).Exec(r.Context(), `INSERT INTO chat_read_states (tenant_id, room_id, user_id, last_read_seq)
			SELECT $1, $2::uuid, $3, coalesce(
				(SELECT min(seq) - 1 FROM chat_messages WHERE tenant_id = $1 AND room_id = $2::uuid AND parent_id IS NULL AND seq > $4),
				(SELECT last_seq FROM chat_rooms WHERE id = $2::uuid))
			ON CONFLICT (room_id, user_id)
			DO UPDATE SET last_read_seq = EXCLUDED.last_read_seq
			WHERE chat_read_states.last_read_seq < EXCLUDED.last_read_seq`,
			c.TenantID, room, c.UserID, seq)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not save the chat read state")
		return
	}
	noteUnlogged(r.Context())
	w.WriteHeader(http.StatusNoContent)
}

// chatOpenedWithin is how long after opening a room or a thread its polls stay
// out of the access log. A session ends long before.
const chatOpenedWithin = 24 * time.Hour

// noteChatRead settles whether reading the room, or the thread under the
// message named by thread, goes into the access log: the app marks its automatic
// polls with ?poll=true, and they stay out when the caller has opened the same
// with a logged request. Every other read opens it.
func (s *Server) noteChatRead(w http.ResponseWriter, r *http.Request, room, thread string, poll bool) bool {
	c := claimsFrom(r.Context())
	var opened bool
	var err error
	if poll {
		table, column, id := "chat_read_states", "room_id", room
		if thread != "" {
			table, column, id = "chat_thread_read_states", "message_id", thread
		}
		err = s.q(r).QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM `+table+`
			WHERE `+column+` = $1 AND user_id = $2 AND opened_at > now() - make_interval(secs => $3))`,
			id, c.UserID, chatOpenedWithin.Seconds()).Scan(&opened)
	}
	switch {
	case err == nil && opened:
		noteUnlogged(r.Context())
	case err == nil && thread != "":
		_, err = s.q(r).Exec(r.Context(), `INSERT INTO chat_thread_read_states (tenant_id, room_id, message_id, user_id, opened_at)
			VALUES ($1,$2,$3,$4,now()) ON CONFLICT (message_id, user_id) DO UPDATE SET opened_at = EXCLUDED.opened_at`,
			c.TenantID, room, thread, c.UserID)
	case err == nil:
		_, err = s.q(r).Exec(r.Context(), `INSERT INTO chat_read_states (tenant_id, room_id, user_id, opened_at)
			VALUES ($1,$2,$3,now()) ON CONFLICT (room_id, user_id) DO UPDATE SET opened_at = EXCLUDED.opened_at`,
			c.TenantID, room, c.UserID)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load chat messages")
		return false
	}
	return true
}

// ChatPreview is the last message of a room, for the list of rooms.
type ChatPreview struct {
	Author  ChatAuthor `json:"author"`
	Text    string     `json:"text"`
	At      time.Time  `json:"at"`
	Deleted bool       `json:"deleted"`
}

// ChatRoomActivity is what the list of rooms says about each of the caller's.
type ChatRoomActivity struct {
	Unread      bool         `json:"unread"`
	Mentions    int          `json:"mentions"`
	LastMessage *ChatPreview `json:"lastMessage,omitempty"`
}

const maxChatPreview = 200

func (s *Server) chatActivity(r *http.Request) (map[string]*ChatRoomActivity, error) {
	unread, err := s.chatUnread(r)
	if err != nil {
		return nil, err
	}
	out := map[string]*ChatRoomActivity{}
	ids := make([]string, len(unread))
	for i, room := range unread {
		ids[i] = room.ID
		out[room.ID] = &ChatRoomActivity{Unread: room.Unread, Mentions: room.Mentions}
	}
	c := claimsFrom(r.Context())
	rows, err := s.q(r).Query(r.Context(), `SELECT last.* FROM unnest($1::uuid[]) AS room(id)
		CROSS JOIN LATERAL (SELECT `+chatMessageColumns+` FROM chat_messages m
			WHERE m.tenant_id = $2 AND m.room_id = room.id AND m.parent_id IS NULL AND m.event IS NULL
			ORDER BY m.seq DESC LIMIT 1) last`, ids, c.TenantID)
	if err != nil {
		return nil, err
	}
	last, err := pgx.CollectRows(rows, scanChatMessage)
	if err != nil {
		return nil, err
	}
	views, err := s.chatEntryViews(r, last)
	if err != nil {
		return nil, err
	}
	for i, v := range views {
		out[last[i].RoomID].LastMessage = &ChatPreview{Author: v.Author, Text: truncateRunes(v.Text, maxChatPreview), At: v.At, Deleted: v.Deletion != nil}
	}
	return out, nil
}
