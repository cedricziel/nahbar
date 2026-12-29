package api

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"matthias/api/internal/zone"
)

// The access log is read through access_log_visible, which shows the caller's
// tenant only. Names are not stored in it: they are looked up when an entry is
// shown, so a person who was anonymised appears under the pseudonym of their
// login.

// accessEntryView is one entry of the access log as the endpoint and the tool
// show it.
type accessEntryView struct {
	ID         string    `json:"id"`
	At         time.Time `json:"at"`
	UserID     *string   `json:"userId"`
	UserName   *string   `json:"userName"`
	APIKeyID   *string   `json:"apiKeyId"`
	APIKeyName *string   `json:"apiKeyName"`
	Role       *string   `json:"role"`
	Channel    string    `json:"channel"`
	Method     string    `json:"method"`
	Route      string    `json:"route"`
	Entity     string    `json:"entity"`
	EntityIDs  []string  `json:"entityIds"`
	Tool       *string   `json:"tool"`
	Status     int       `json:"status"`
	DurationMS int       `json:"durationMs"`
	RequestID  *string   `json:"requestId"`
	ClientIP   *string   `json:"clientIp"`
}

// accessFilter holds the validated parameters of the access log feed.
type accessFilter struct {
	from, to, userID, entityID, entity, route string
	status                                    int
	cursorAt                                  time.Time
	cursorID                                  string
	limit                                     int
}

// parseAccessFilter validates the parameters; get returns a parameter's text or
// "" when it is absent.
func parseAccessFilter(get func(string) string) (accessFilter, string) {
	f := accessFilter{from: get("from"), to: get("to"), userID: get("userId"), entityID: get("entityId"),
		entity: get("entity"), route: get("route"), limit: changeFeedDefaultLimit}
	for name, day := range map[string]string{"from": f.from, "to": f.to} {
		if _, err := parseDate(day); day != "" && err != nil {
			return f, name + " must be a date like 2006-01-02"
		}
	}
	switch {
	case f.userID != "" && !uuidPattern.MatchString(f.userID):
		return f, "userId must be a UUID"
	case f.entityID != "" && !uuidPattern.MatchString(f.entityID):
		return f, "entityId must be a UUID"
	case len(f.entity) > 50:
		return f, "entity is too long"
	case len(f.route) > 200:
		return f, "route is too long"
	}
	if v := get("status"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 100 || n > 599 {
			return f, "status must be an HTTP status like 403"
		}
		f.status = n
	}
	if v := get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > changeFeedMaxLimit {
			return f, "limit must be between 1 and " + strconv.Itoa(changeFeedMaxLimit)
		}
		f.limit = n
	}
	if v := get("cursor"); v != "" {
		at, id, ok := decodeAccessCursor(v)
		if !ok {
			return f, "cursor must be a value from nextCursor"
		}
		f.cursorAt, f.cursorID = at, id
	}
	return f, ""
}

// The cursor is the position of the last entry of a page: its time and id.
func encodeAccessCursor(at time.Time, id string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(at.UTC().Format(time.RFC3339Nano) + "|" + id))
}

func decodeAccessCursor(s string) (time.Time, string, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return time.Time{}, "", false
	}
	atText, id, found := strings.Cut(string(raw), "|")
	at, err := time.Parse(time.RFC3339Nano, atText)
	if !found || err != nil || !uuidPattern.MatchString(id) {
		return time.Time{}, "", false
	}
	return at, id, true
}

// query selects the page; chatMessage says that the entity filter names a
// message the reader must not find in chat entries.
func (f accessFilter) query(chatMessage bool) (string, []any) {
	var args []any
	arg := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}
	where := []string{"true"}
	if f.userID != "" {
		where = append(where, "a.user_id = "+arg(f.userID)+"::uuid")
	}
	if f.entityID != "" {
		where = append(where, "a.entity_ids @> ARRAY["+arg(f.entityID)+"]::uuid[]")
	}
	if chatMessage {
		where = append(where, "a.tool IS NULL AND a.route NOT LIKE '/api/v1/chat/%' AND a.route NOT LIKE '/api/v1/history/%'")
	}
	if f.entity != "" {
		where = append(where, "a.entity = "+arg(f.entity))
	}
	if f.route != "" {
		where = append(where, "a.route = "+arg(f.route))
	}
	if f.status != 0 {
		where = append(where, "a.status = "+arg(f.status))
	}
	if f.from != "" {
		where = append(where, "a.at >= ("+arg(f.from)+"::date::timestamp AT TIME ZONE '"+zone.Name()+"')")
	}
	if f.to != "" {
		where = append(where, "a.at < (("+arg(f.to)+"::date + 1)::timestamp AT TIME ZONE '"+zone.Name()+"')")
	}
	if f.cursorID != "" {
		at, id := arg(f.cursorAt), arg(f.cursorID)
		where = append(where, "(a.at, a.id) < ("+at+"::timestamptz, "+id+"::uuid)")
	}
	return `
		SELECT a.id::text, a.at, a.user_id::text, u.name, a.api_key_id::text, k.name, a.role, a.channel, a.method, a.route,
		       a.entity, a.entity_ids::text[], a.tool, a.status, a.duration_ms, a.request_id, a.client_ip
		FROM access_log_visible a
		LEFT JOIN users u ON u.id = a.user_id
		LEFT JOIN api_keys k ON k.id = a.api_key_id
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY a.at DESC, a.id DESC LIMIT ` + strconv.Itoa(f.limit+1), args
}

// accessFeed returns one page of the access log, newest first, and the cursor
// of the next page.
func (cr changeReader) accessFeed(f accessFilter) ([]accessEntryView, *string, error) {
	cr, err := cr.withChatRooms()
	if err != nil {
		return nil, nil, err
	}
	chatMessage := false
	if f.entityID != "" {
		rooms, messages, err := cr.hiddenChatIDs([]string{f.entityID})
		if err != nil {
			return nil, nil, err
		}
		// Finding entries by a hidden id would give it away.
		id := strings.ToLower(f.entityID)
		if rooms[id] {
			return []accessEntryView{}, nil, nil
		}
		chatMessage = messages[id]
	}
	query, args := f.query(chatMessage)
	rows, err := cr.q.Query(cr.ctx, query, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	items := []accessEntryView{}
	for rows.Next() {
		var v accessEntryView
		if err := rows.Scan(&v.ID, &v.At, &v.UserID, &v.UserName, &v.APIKeyID, &v.APIKeyName, &v.Role, &v.Channel, &v.Method,
			&v.Route, &v.Entity, &v.EntityIDs, &v.Tool, &v.Status, &v.DurationMS, &v.RequestID, &v.ClientIP); err != nil {
			return nil, nil, err
		}
		items = append(items, v)
	}
	if rows.Err() != nil {
		return nil, nil, rows.Err()
	}
	var next *string
	if len(items) > f.limit {
		items = items[:f.limit]
		last := items[len(items)-1]
		cursor := encodeAccessCursor(last.At, last.ID)
		next = &cursor
	}
	return items, next, cr.redactAccess(items)
}

// viewer is a person who opened a record, with how often and when last.
type viewer struct {
	UserID string    `json:"userId"`
	Name   string    `json:"name"`
	Count  int       `json:"count"`
	LastAt time.Time `json:"lastAt"`
}

// maxViewers bounds the list of viewers of one record.
const maxViewers = 50

// auditPermission guards the audit lookups: the change feed, the access log and
// the history of a record. Looking someone up there is no view of the record.
const auditPermission = "aenderungen.lesen"

// auditRoutes are the routes of the audit lookups, as the access log stores them.
var auditRoutes = []string{
	"/api/v1/changes", "/api/v1/access", "/api/v1/history/{entity}/{id}", "/api/v1/history/{entity}/{id}/{version}",
}

// readToolNames are the tools that only read and are not audit lookups; a call
// of one of them is a view.
func readToolNames() []string {
	var names []string
	for _, t := range allTools() {
		if !t.Write && t.Permission != auditPermission {
			names = append(names, t.Name)
		}
	}
	return names
}

// viewedBy lists who opened the record: successful GET requests and calls of
// read tools that named its id, most recent viewer first. Writes, refused
// requests and audit lookups are not views, and neither is a chat request: the
// record is not a chat one, and a message may be named like it.
func (cr changeReader) viewedBy(id string) ([]viewer, error) {
	rows, err := cr.q.Query(cr.ctx, `
		SELECT a.user_id::text, coalesce(u.name, ''), count(*), max(a.at)
		FROM access_log_visible a
		LEFT JOIN users u ON u.id = a.user_id
		WHERE a.entity_ids @> ARRAY[$1]::uuid[] AND a.status < 400 AND a.user_id IS NOT NULL
		  AND ((a.method = 'GET' AND a.tool IS NULL AND a.route <> ALL($3) AND a.route NOT LIKE '/api/v1/chat/%') OR a.tool = ANY($2))
		GROUP BY a.user_id, u.name ORDER BY max(a.at) DESC LIMIT `+strconv.Itoa(maxViewers), id, readToolNames(), auditRoutes)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []viewer{}
	for rows.Next() {
		var v viewer
		if err := rows.Scan(&v.UserID, &v.Name, &v.Count, &v.LastAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// listAccess is the access log of the tenant, newest first. Reading it is
// itself an entry of the access log.
func (s *Server) listAccess(w http.ResponseWriter, r *http.Request) {
	f, problem := parseAccessFilter(r.URL.Query().Get)
	if problem != "" {
		failWith(w, http.StatusBadRequest, problem, userMessage{text: "Bitte die Filter des Zugriffsprotokolls prüfen."})
		return
	}
	items, next, err := s.changeReader(r).accessFeed(f)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the access log")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "nextCursor": next})
}

func runListAccess(tc *ToolContext, args map[string]any) (any, error) {
	f, problem := parseAccessFilter(func(key string) string { return argText(args, key) })
	if problem != "" {
		return nil, errors.New(problem)
	}
	items, next, err := changeReaderOf(tc).accessFeed(f)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": items, "nextCursor": next}, nil
}
