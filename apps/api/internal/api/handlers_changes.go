package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

const (
	changeFeedDefaultLimit = 50
	changeFeedMaxLimit     = 200
	// maxGroupedChanges caps the data changes shown under one event; a series
	// edit can touch hundreds of rows. The event reports the real total.
	maxGroupedChanges = 50
)

var (
	entityNamePattern = regexp.MustCompile(`^[a-z_]{1,40}$`)
	changeChannels    = []string{"app", "api", "mcp", "assistant", "system", "public"}
	changeOps         = []string{"create", "update", "delete"}
)

// changeEntry is one data change as the feed and the version list show it.
type changeEntry struct {
	Seq           int64     `json:"seq"`
	TxID          string    `json:"txId"`
	At            time.Time `json:"at"`
	Op            string    `json:"op"`
	Entity        string    `json:"entity"`
	EntityID      string    `json:"entityId"`
	Version       int       `json:"version"`
	ChangedFields []string  `json:"changedFields"`
	ActorUserID   *string   `json:"actorUserId"`
	ActorName     *string   `json:"actorName"`
	APIKeyID      *string   `json:"apiKeyId"`
	Channel       string    `json:"channel"`
	RequestID     *string   `json:"requestId"`
}

// feedChange is a data change in the feed. Kind tells it apart from an event.
type feedChange struct {
	Kind string `json:"kind"`
	changeEntry
}

// feedEvent is a business event with the data changes of its transaction.
type feedEvent struct {
	Kind         string          `json:"kind"`
	Seq          int64           `json:"seq"`
	TxID         string          `json:"txId"`
	At           time.Time       `json:"at"`
	Action       string          `json:"action"`
	Entity       string          `json:"entity"`
	EntityID     *string         `json:"entityId"`
	ActorUserID  *string         `json:"actorUserId"`
	ActorName    *string         `json:"actorName"`
	APIKeyID     *string         `json:"apiKeyId"`
	Channel      *string         `json:"channel"`
	RequestID    *string         `json:"requestId"`
	Before       json.RawMessage `json:"before"`
	After        json.RawMessage `json:"after"`
	Changes      []changeEntry   `json:"changes"`
	ChangesTotal int             `json:"changesTotal"`
}

const changeColumns = `c.seq, c.tx_id::text, c.created_at, c.op, c.entity, c.entity_id::text, c.version, c.changed_fields,
	c.actor_user_id::text, c.actor_name, c.api_key_id::text, c.channel, c.request_id`

func scanChangeEntry(row pgx.Row, extra ...any) (changeEntry, error) {
	var c changeEntry
	dest := append([]any{&c.Seq, &c.TxID, &c.At, &c.Op, &c.Entity, &c.EntityID, &c.Version, &c.ChangedFields,
		&c.ActorUserID, &c.ActorName, &c.APIKeyID, &c.Channel, &c.RequestID}, extra...)
	return c, row.Scan(dest...)
}

// changeFilter holds the validated query parameters of the feed.
type changeFilter struct {
	from, to                             string
	entity, entityID, actor, op, channel string
	cursor                               int64
	limit                                int
}

func parseChangeFilter(r *http.Request) (changeFilter, string) {
	q := r.URL.Query()
	f := changeFilter{from: q.Get("from"), to: q.Get("to"), entity: q.Get("entity"), entityID: q.Get("entityId"),
		actor: q.Get("actorUserId"), op: q.Get("op"), channel: q.Get("channel"), limit: changeFeedDefaultLimit}
	for name, day := range map[string]string{"from": f.from, "to": f.to} {
		if _, err := parseDate(day); day != "" && err != nil {
			return f, name + " must be a date like 2006-01-02"
		}
	}
	switch {
	case f.entity != "" && !entityNamePattern.MatchString(f.entity):
		return f, "entity is not a valid entity name"
	case f.entityID != "" && !uuidPattern.MatchString(f.entityID):
		return f, "entityId must be a UUID"
	case f.actor != "" && !uuidPattern.MatchString(f.actor):
		return f, "actorUserId must be a UUID"
	case f.op != "" && !slices.Contains(changeOps, f.op):
		return f, "op must be create, update or delete"
	case f.channel != "" && !slices.Contains(changeChannels, f.channel):
		return f, "channel must be one of " + strings.Join(changeChannels, ", ")
	}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > changeFeedMaxLimit {
			return f, "limit must be between 1 and " + strconv.Itoa(changeFeedMaxLimit)
		}
		f.limit = n
	}
	if v := q.Get("cursor"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 1 {
			return f, "cursor must be a value from nextCursor"
		}
		f.cursor = n
	}
	return f, ""
}

// feedQuery builds the statement that picks the seq of one page of top-level
// entries. Those are business events and data changes that belong to no event.
// With filters, an event is listed when it matches itself or one of its data
// changes does, so filtering for invoice lines finds the event that caused them.
func (f changeFilter) feedQuery(tenantID string) (string, []any) {
	args := []any{tenantID}
	arg := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}
	// Conditions on a data change use the {c} alias placeholder so the same set
	// serves the standalone changes and the changes inside an event.
	var change, event []string
	add := func(value, changeCol, eventCol string) {
		if value != "" {
			p := arg(value)
			change = append(change, changeCol+" = "+p)
			if eventCol != "" {
				event = append(event, eventCol+" = "+p)
			}
		}
	}
	add(f.entity, "{c}.entity", "a.entity")
	if f.entityID != "" {
		p := arg(f.entityID)
		change = append(change, "{c}.entity_id = "+p+"::uuid")
		event = append(event, "a.entity_id = "+p+"::uuid")
	}
	if f.actor != "" {
		p := arg(f.actor)
		change = append(change, "{c}.actor_user_id = "+p+"::uuid")
		event = append(event, "a.user_id = "+p+"::uuid")
	}
	add(f.channel, "{c}.channel", "a.channel")
	add(f.op, "{c}.op", "")
	if f.op != "" {
		event = append(event, "false") // events have no operation of their own
	}
	if f.from != "" {
		p := arg(f.from)
		start := "(" + p + "::date::timestamp AT TIME ZONE '" + tripTimezone + "')"
		change = append(change, "{c}.created_at >= "+start)
		event = append(event, "a.created_at >= "+start)
	}
	if f.to != "" {
		p := arg(f.to)
		end := "((" + p + "::date + 1)::timestamp AT TIME ZONE '" + tripTimezone + "')"
		change = append(change, "{c}.created_at < "+end)
		event = append(event, "a.created_at < "+end)
	}
	cursorEvent, cursorChange := "", ""
	if f.cursor > 0 {
		p := arg(f.cursor)
		cursorEvent, cursorChange = " AND a.seq < "+p, " AND c.seq < "+p
	}
	changeWhere, eventWhere := "", "true"
	if len(change) > 0 {
		conds := strings.Join(change, " AND ")
		changeWhere = " AND " + strings.ReplaceAll(conds, "{c}", "c")
		eventWhere = "(" + strings.Join(event, " AND ") + " OR EXISTS (SELECT 1 FROM entity_changes c2 WHERE c2.tenant_id = a.tenant_id AND c2.tx_id = a.tx_id AND " +
			strings.ReplaceAll(conds, "{c}", "c2") + "))"
	}
	return `
		SELECT kind, seq FROM (
			SELECT 'event' AS kind, a.seq FROM audit_log a
			WHERE a.tenant_id = $1 AND ` + eventWhere + cursorEvent + `
			UNION ALL
			SELECT 'change', c.seq FROM entity_changes c
			WHERE c.tenant_id = $1` + changeWhere + cursorChange + `
			  AND NOT EXISTS (SELECT 1 FROM audit_log a2 WHERE a2.tenant_id = c.tenant_id AND a2.tx_id = c.tx_id)
		) page ORDER BY seq DESC LIMIT ` + strconv.Itoa(f.limit+1), args
}

// listChanges is the tenant-wide change log: business events with the data
// changes of their transaction, newest first. A transaction that wrote several
// events carries its changes under the first of them.
//
// The cursor is a seq and serves paging in the app. seq does not follow commit
// order, so a reader that must not miss entries (sync, export, webhooks) cannot
// use this endpoint's cursor. It reads tx_id < pg_snapshot_xmin(pg_current_snapshot())
// and keeps the transaction id as its position, as the design describes.
func (s *Server) listChanges(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	f, problem := parseChangeFilter(r)
	if problem != "" {
		failWith(w, http.StatusBadRequest, problem, userMessage{text: "Bitte die Filter des Änderungsprotokolls prüfen."})
		return
	}
	query, args := f.feedQuery(c.TenantID)
	rows, err := s.q(r).Query(r.Context(), query, args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the change log")
		return
	}
	type pageRow struct {
		kind string
		seq  int64
	}
	var page []pageRow
	for rows.Next() {
		var p pageRow
		if err := rows.Scan(&p.kind, &p.seq); err != nil {
			rows.Close()
			fail(w, http.StatusInternalServerError, "could not read the change log")
			return
		}
		page = append(page, p)
	}
	rows.Close()
	if rows.Err() != nil {
		fail(w, http.StatusInternalServerError, "could not read the change log")
		return
	}
	var next *string
	if len(page) > f.limit {
		page = page[:f.limit]
		last := strconv.FormatInt(page[len(page)-1].seq, 10)
		next = &last
	}

	var eventSeqs, changeSeqs []int64
	for _, p := range page {
		if p.kind == "event" {
			eventSeqs = append(eventSeqs, p.seq)
		} else {
			changeSeqs = append(changeSeqs, p.seq)
		}
	}
	events, err := s.loadFeedEvents(r, c.TenantID, eventSeqs)
	if err == nil {
		var changes map[int64]changeEntry
		changes, err = s.loadFeedChanges(r, c.TenantID, changeSeqs)
		if err == nil {
			out := make([]any, 0, len(page))
			for _, p := range page {
				if p.kind == "event" {
					out = append(out, events[p.seq])
				} else {
					out = append(out, feedChange{Kind: "change", changeEntry: changes[p.seq]})
				}
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": out, "nextCursor": next})
			return
		}
	}
	fail(w, http.StatusInternalServerError, "could not load the change log")
}

func (s *Server) loadFeedEvents(r *http.Request, tenantID string, seqs []int64) (map[int64]*feedEvent, error) {
	out := map[int64]*feedEvent{}
	if len(seqs) == 0 {
		return out, nil
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT a.seq, a.tx_id::text, a.created_at, a.action, a.entity, a.entity_id::text,
		       a.user_id::text, u.name, a.api_key_id::text, a.channel, a.request_id,
		       CASE WHEN a.action LIKE 'assistant.%' THEN jsonb_build_object('tool', a.before -> 'tool') ELSE a.before END,
		       CASE WHEN a.action LIKE 'assistant.%' THEN NULL ELSE a.after END
		FROM audit_log a LEFT JOIN users u ON u.id = a.user_id
		WHERE a.tenant_id = $1 AND a.seq = ANY($2)`, tenantID, seqs)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		e := &feedEvent{Kind: "event", Changes: []changeEntry{}}
		if err := rows.Scan(&e.Seq, &e.TxID, &e.At, &e.Action, &e.Entity, &e.EntityID, &e.ActorUserID, &e.ActorName,
			&e.APIKeyID, &e.Channel, &e.RequestID, &e.Before, &e.After); err != nil {
			rows.Close()
			return nil, err
		}
		out[e.Seq] = e
	}
	rows.Close()
	if rows.Err() != nil {
		return nil, rows.Err()
	}

	// A transaction can write several events, a tool call for one. Its changes
	// belong to the first of them, so each change is read together with the seq
	// of that event and kept only where the event is on this page.
	grouped, err := s.q(r).Query(r.Context(), `
		SELECT `+changeColumns+`, count(*) OVER (PARTITION BY c.tx_id), row_number() OVER (PARTITION BY c.tx_id ORDER BY c.seq), first.seq
		FROM entity_changes c
		CROSS JOIN LATERAL (SELECT min(a.seq) AS seq FROM audit_log a WHERE a.tenant_id = $1 AND a.tx_id = c.tx_id) first
		WHERE c.tenant_id = $1 AND first.seq = ANY($2)
		  AND c.tx_id IN (SELECT tx_id FROM audit_log WHERE tenant_id = $1 AND seq = ANY($2))
		ORDER BY c.seq`, tenantID, seqs)
	if err != nil {
		return nil, err
	}
	defer grouped.Close()
	for grouped.Next() {
		var total, rank int
		var owner int64
		c, err := scanChangeEntry(grouped, &total, &rank, &owner)
		if err != nil {
			return nil, err
		}
		e := out[owner]
		e.ChangesTotal = total
		if rank <= maxGroupedChanges {
			e.Changes = append(e.Changes, c)
		}
	}
	return out, grouped.Err()
}

func (s *Server) loadFeedChanges(r *http.Request, tenantID string, seqs []int64) (map[int64]changeEntry, error) {
	out := map[int64]changeEntry{}
	if len(seqs) == 0 {
		return out, nil
	}
	rows, err := s.q(r).Query(r.Context(),
		`SELECT `+changeColumns+` FROM entity_changes c WHERE c.tenant_id = $1 AND c.seq = ANY($2)`, tenantID, seqs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		c, err := scanChangeEntry(rows)
		if err != nil {
			return nil, err
		}
		out[c.Seq] = c
	}
	return out, rows.Err()
}

// historyTarget reads and validates {entity} and {id} of the history routes.
func historyTarget(w http.ResponseWriter, r *http.Request) (entity, id string, ok bool) {
	entity, id = chi.URLParam(r, "entity"), chi.URLParam(r, "id")
	if !entityNamePattern.MatchString(entity) || !uuidPattern.MatchString(id) {
		fail(w, http.StatusBadRequest, "entity must be a name like client and id a UUID")
		return "", "", false
	}
	return entity, id, true
}

// entityHistory lists the versions of one entity, newest first. A history
// that does not start with the creation belongs to a record that existed
// before capture began; since says from when it is complete.
func (s *Server) entityHistory(w http.ResponseWriter, r *http.Request) {
	entity, id, ok := historyTarget(w, r)
	if !ok {
		return
	}
	rows, err := s.q(r).Query(r.Context(), `SELECT `+changeColumns+` FROM entity_changes c
		WHERE c.tenant_id = $1 AND c.entity = $2 AND c.entity_id = $3 ORDER BY c.version DESC`,
		claimsFrom(r.Context()).TenantID, entity, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the history")
		return
	}
	defer rows.Close()
	versions := []changeEntry{}
	for rows.Next() {
		c, err := scanChangeEntry(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read the history")
			return
		}
		versions = append(versions, c)
	}
	if rows.Err() != nil {
		fail(w, http.StatusInternalServerError, "could not read the history")
		return
	}
	if len(versions) == 0 {
		fail(w, http.StatusNotFound, "no history for this record")
		return
	}
	first := versions[len(versions)-1]
	writeJSON(w, http.StatusOK, map[string]any{
		"entity": entity, "entityId": id, "since": first.At,
		"complete": first.Version == 1 && first.Op == "create", "versions": versions,
	})
}

// versionDetail is one version with the states around it.
type versionDetail struct {
	changeEntry
	State         map[string]any `json:"state"`
	PreviousState map[string]any `json:"previousState"`
}

func (s *Server) loadVersion(r *http.Request, entity, id string, version int) (versionDetail, error) {
	var d versionDetail
	var before, after []byte
	c, err := scanChangeEntry(s.q(r).QueryRow(r.Context(), `SELECT `+changeColumns+`, c.before, c.after FROM entity_changes c
		WHERE c.tenant_id = $1 AND c.entity = $2 AND c.entity_id = $3 AND c.version = $4`,
		claimsFrom(r.Context()).TenantID, entity, id, version), &before, &after)
	if err != nil {
		return d, err
	}
	d.changeEntry = c
	if len(before) > 0 {
		if err := json.Unmarshal(before, &d.PreviousState); err != nil {
			return d, err
		}
	}
	if len(after) > 0 {
		if err := json.Unmarshal(after, &d.State); err != nil {
			return d, err
		}
	}
	return d, nil
}

type fieldDifference struct {
	Field string `json:"field"`
	From  any    `json:"from"`
	To    any    `json:"to"`
}

// differences lists every field whose value differs between two states.
func differences(from, to map[string]any) []fieldDifference {
	fields := map[string]struct{}{}
	for k := range from {
		fields[k] = struct{}{}
	}
	for k := range to {
		fields[k] = struct{}{}
	}
	out := []fieldDifference{}
	for k := range fields {
		if !reflect.DeepEqual(from[k], to[k]) {
			out = append(out, fieldDifference{Field: k, From: from[k], To: to[k]})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Field < out[j].Field })
	return out
}

// entityVersion returns the state after one version. With ?compare=<version>
// it returns the fields that differ between the two versions instead.
func (s *Server) entityVersion(w http.ResponseWriter, r *http.Request) {
	entity, id, ok := historyTarget(w, r)
	if !ok {
		return
	}
	version, err := strconv.Atoi(chi.URLParam(r, "version"))
	if err != nil || version < 1 {
		fail(w, http.StatusBadRequest, "version must be a positive number")
		return
	}
	compare := 0
	if v := r.URL.Query().Get("compare"); v != "" {
		if compare, err = strconv.Atoi(v); err != nil || compare < 1 {
			fail(w, http.StatusBadRequest, "compare must be a positive version number")
			return
		}
	}
	from, err := s.loadVersion(r, entity, id, version)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "version not found")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the version")
		return
	}
	if compare == 0 {
		writeJSON(w, http.StatusOK, from)
		return
	}
	to, err := s.loadVersion(r, entity, id, compare)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "version to compare not found")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the version")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"from": from.changeEntry, "to": to.changeEntry, "differences": differences(from.State, to.State),
	})
}
