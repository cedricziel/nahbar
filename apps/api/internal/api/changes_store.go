package api

import (
	"context"
	"encoding/json"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/zone"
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

// parseChangeFilter validates the filter parameters; get returns a parameter's
// text or "" when it is absent.
func parseChangeFilter(get func(string) string) (changeFilter, string) {
	f := changeFilter{from: get("from"), to: get("to"), entity: get("entity"), entityID: get("entityId"),
		actor: get("actorUserId"), op: get("op"), channel: get("channel"), limit: changeFeedDefaultLimit}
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
	if v := get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > changeFeedMaxLimit {
			return f, "limit must be between 1 and " + strconv.Itoa(changeFeedMaxLimit)
		}
		f.limit = n
	}
	if v := get("cursor"); v != "" {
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
func (f changeFilter) feedQuery(tenantID string, hidden []string, wageTeam *string, chatRooms []string) (string, []any) {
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
		start := "(" + p + "::date::timestamp AT TIME ZONE '" + zone.Name() + "')"
		change = append(change, "{c}.created_at >= "+start)
		event = append(event, "a.created_at >= "+start)
	}
	if f.to != "" {
		p := arg(f.to)
		end := "((" + p + "::date + 1)::timestamp AT TIME ZONE '" + zone.Name() + "')"
		change = append(change, "{c}.created_at < "+end)
		event = append(event, "a.created_at < "+end)
	}
	cursorEvent, cursorChange := "", ""
	if f.cursor > 0 {
		p := arg(f.cursor)
		cursorEvent, cursorChange = " AND a.seq < "+p, " AND c.seq < "+p
	}
	changeWhere, eventWhere := "", "true"
	rooms := arg(chatRooms)
	reach := " AND " + chatChangeReach("{c}", rooms)
	for _, entity := range hidden {
		reach += " AND {c}.entity <> '" + entity + "'"
	}
	if wageTeam != nil {
		reach += " AND " + wageReachCond("{c}", arg(*wageTeam))
	}
	if len(change) > 0 {
		conds := strings.Join(change, " AND ") + reach
		changeWhere = " AND " + strings.ReplaceAll(conds, "{c}", "c")
		eventWhere = "(" + strings.Join(event, " AND ") + " OR EXISTS (SELECT 1 FROM entity_changes c2 WHERE c2.tenant_id = a.tenant_id AND c2.tx_id = a.tx_id AND " +
			strings.ReplaceAll(conds, "{c}", "c2") + "))"
	} else {
		changeWhere = strings.ReplaceAll(reach, "{c}", "c")
	}
	for _, entity := range hidden {
		eventWhere = "a.entity <> '" + entity + "' AND " + eventWhere
	}
	if wageTeam != nil {
		eventWhere = "(a.entity <> '" + wageEntity + "' OR " + wageEventReach(arg(*wageTeam)) + ") AND " + eventWhere
	}
	eventWhere = chatEventReach("a", rooms) + " AND " + eventWhere
	limit := " LIMIT " + strconv.Itoa(f.limit+1)
	// Without a filter each side ends after a page of its own, so both walk their
	// index from the newest entry instead of reading the whole history. A filter
	// keeps the whole sides: one that matches rarely would make that walk read
	// every tenant's entries.
	eventPage, changePage := "", ""
	if len(change) == 0 {
		eventPage, changePage = " ORDER BY a.seq DESC"+limit, " ORDER BY c.seq DESC"+limit
	}
	return `
		SELECT kind, seq FROM (
			(SELECT 'event' AS kind, a.seq FROM audit_log a
			WHERE a.tenant_id = $1 AND ` + eventWhere + cursorEvent + `
			` + eventPage + `)
			UNION ALL
			(SELECT 'change', c.seq FROM entity_changes c
			WHERE c.tenant_id = $1` + changeWhere + cursorChange + `
			  AND NOT EXISTS (SELECT 1 FROM audit_log a2 WHERE a2.tenant_id = c.tenant_id AND a2.tx_id = c.tx_id
				AND ` + chatEventReach("a2", rooms) + `)
			` + changePage + `)
		) page ORDER BY seq DESC` + limit, args
}

// changeReader reads the change history for a request or an MCP tool call.
type changeReader struct {
	ctx      context.Context
	q        Querier
	tenantID string
	// wages lets the reader show the history of wage entries. They hold pay data
	// that only verguetung.lesen may see, so every other reader hides them.
	wages bool
	// wageTeam confines the wage entries to the employees of that team, for a
	// reader whose verguetung.lesen stops at the own team. Nil reaches all.
	wageTeam *string
	// documents does the same for the documents of an employee, which only
	// personalakte.lesen may see.
	documents bool
	// chatUser is the login whose chat rooms the reader sees in full, "" for
	// none. chatRooms are those rooms, loaded by withChatRooms.
	chatUser  string
	chatRooms []string
}

// wageEntity is the history entity of the wage entries.
const wageEntity = "employee_wage"

// documentEntity is the history entity of the documents of an employee.
const documentEntity = "employee_document"

// wageReachCond is the SQL condition that keeps a wage change of an employee
// outside the team. It leaves every other entity alone. The change names its
// employee in its state, so a deleted wage is still placed. teamParam is the
// placeholder of the team.
func wageReachCond(alias, teamParam string) string {
	return "(" + alias + ".entity <> '" + wageEntity + "' OR EXISTS (SELECT 1 FROM employees we WHERE we.tenant_id = " + alias + ".tenant_id" +
		" AND we.id = (COALESCE(" + alias + ".after, " + alias + ".before) ->> 'employee_id')::uuid" +
		" AND " + teamParam + " <> '' AND we.team = " + teamParam + "))"
}

// wageEventReach is wageReachCond for a business event on a wage entry: the
// wage names its employee in the event, in the audit data.
func wageEventReach(teamParam string) string {
	return "EXISTS (SELECT 1 FROM employees we WHERE we.tenant_id = a.tenant_id" +
		" AND we.id = (COALESCE(a.after, a.before) ->> 'employeeId')::uuid" +
		" AND " + teamParam + " <> '' AND we.team = " + teamParam + ")"
}

// wageHistoryReaches reports whether the wage entry id of the history belongs
// to an employee the reader's team scope reaches.
func (cr changeReader) wageHistoryReaches(id string) (bool, error) {
	if cr.wageTeam == nil {
		return true, nil
	}
	var ok bool
	err := cr.q.QueryRow(cr.ctx, `SELECT EXISTS (SELECT 1 FROM entity_changes c WHERE c.tenant_id = $1 AND c.entity = $2 AND c.entity_id = $3
		AND `+wageReachCond("c", "$4")+`)`, cr.tenantID, wageEntity, id, *cr.wageTeam).Scan(&ok)
	return ok, err
}

// requireWageReach answers pgx.ErrNoRows for the history of a wage entry
// outside the reader's team, so it looks like one that does not exist.
func (cr changeReader) requireWageReach(entity, id string) error {
	if entity != wageEntity {
		return nil
	}
	ok, err := cr.wageHistoryReaches(id)
	if err != nil {
		return err
	}
	if !ok {
		return pgx.ErrNoRows
	}
	return nil
}

// hidden lists the entities this reader may not see in any history.
func (cr changeReader) hidden() []string {
	var out []string
	if !cr.wages {
		out = append(out, wageEntity)
	}
	if !cr.documents {
		out = append(out, documentEntity)
	}
	return out
}

// feed returns one page of the change log and the cursor of the next page.
func (cr changeReader) feed(f changeFilter) ([]any, *string, error) {
	cr, err := cr.withChatRooms()
	if err != nil {
		return nil, nil, err
	}
	query, args := f.feedQuery(cr.tenantID, cr.hidden(), cr.wageTeam, cr.chatRooms)
	rows, err := cr.q.Query(cr.ctx, query, args...)
	if err != nil {
		return nil, nil, err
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
			return nil, nil, err
		}
		page = append(page, p)
	}
	rows.Close()
	if rows.Err() != nil {
		return nil, nil, rows.Err()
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
	events, err := cr.events(eventSeqs)
	if err != nil {
		return nil, nil, err
	}
	changes, err := cr.changes(changeSeqs)
	if err != nil {
		return nil, nil, err
	}
	out := make([]any, 0, len(page))
	for _, p := range page {
		if p.kind == "event" {
			out = append(out, events[p.seq])
		} else {
			out = append(out, feedChange{Kind: "change", changeEntry: changes[p.seq]})
		}
	}
	return out, next, nil
}

func (cr changeReader) events(seqs []int64) (map[int64]*feedEvent, error) {
	out := map[int64]*feedEvent{}
	if len(seqs) == 0 {
		return out, nil
	}
	member := chatEventMember("a", "$3")
	rows, err := cr.q.Query(cr.ctx, `
		SELECT `+member+`, a.seq, a.tx_id::text, a.created_at, a.action, a.entity, a.entity_id::text,
		       a.user_id::text, u.name, a.api_key_id::text, a.channel, a.request_id,
		       CASE WHEN a.action LIKE 'assistant.%' THEN jsonb_build_object('tool', a.before -> 'tool') ELSE a.before END,
		       CASE WHEN a.action LIKE 'assistant.%' THEN NULL ELSE a.after END
		FROM audit_log a LEFT JOIN users u ON u.id = a.user_id
		WHERE a.tenant_id = $1 AND a.seq = ANY($2)`, cr.tenantID, seqs, cr.chatRooms)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		e := &feedEvent{Kind: "event", Changes: []changeEntry{}}
		var inRoom bool
		if err := rows.Scan(&inRoom, &e.Seq, &e.TxID, &e.At, &e.Action, &e.Entity, &e.EntityID, &e.ActorUserID, &e.ActorName,
			&e.APIKeyID, &e.Channel, &e.RequestID, &e.Before, &e.After); err != nil {
			rows.Close()
			return nil, err
		}
		if !inRoom {
			redactEvent(e)
		}
		out[e.Seq] = e
	}
	rows.Close()
	if rows.Err() != nil {
		return nil, rows.Err()
	}

	// A transaction can write several events, a tool call for one. Its changes
	// belong to the first of them the reader may see, so each change is read together with the seq
	// of that event and kept only where the event is on this page.
	args := []any{cr.tenantID, seqs, append([]string{}, cr.hidden()...), cr.chatRooms}
	reach, visible := chatChangeReach("c", "$4"), chatEventReach("a", "$4")
	if cr.wageTeam != nil {
		reach, args = reach+" AND "+wageReachCond("c", "$5"), append(args, *cr.wageTeam)
	}
	grouped, err := cr.q.Query(cr.ctx, `
		SELECT `+changeColumns+`, count(*) OVER (PARTITION BY c.tx_id), row_number() OVER (PARTITION BY c.tx_id ORDER BY c.seq), first.seq
		FROM entity_changes c
		CROSS JOIN LATERAL (SELECT min(a.seq) AS seq FROM audit_log a WHERE a.tenant_id = $1 AND a.tx_id = c.tx_id AND `+visible+`) first
		WHERE c.tenant_id = $1 AND first.seq = ANY($2)
		  AND c.tx_id IN (SELECT tx_id FROM audit_log WHERE tenant_id = $1 AND seq = ANY($2))
		  AND c.entity <> ALL($3::text[]) AND `+reach+`
		ORDER BY c.seq`, args...)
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
		cr.redactChange(&c)
		e := out[owner]
		e.ChangesTotal = total
		if rank <= maxGroupedChanges {
			e.Changes = append(e.Changes, c)
		}
	}
	return out, grouped.Err()
}

func (cr changeReader) changes(seqs []int64) (map[int64]changeEntry, error) {
	out := map[int64]changeEntry{}
	if len(seqs) == 0 {
		return out, nil
	}
	rows, err := cr.q.Query(cr.ctx,
		`SELECT `+changeColumns+` FROM entity_changes c WHERE c.tenant_id = $1 AND c.seq = ANY($2)`, cr.tenantID, seqs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		c, err := scanChangeEntry(rows)
		if err != nil {
			return nil, err
		}
		cr.redactChange(&c)
		out[c.Seq] = c
	}
	return out, rows.Err()
}

// history lists the versions of one entity, newest first, as the history
// endpoints and tools show them. A history that does not start with the
// creation belongs to a record that existed before capture began; since says
// from when it is complete. viewedBy lists who opened the record. It is empty
// when nothing was recorded.
func (cr changeReader) history(entity, id string) (map[string]any, error) {
	if slices.Contains(cr.hidden(), entity) {
		return nil, pgx.ErrNoRows
	}
	if err := cr.requireWageReach(entity, id); err != nil {
		return nil, err
	}
	if !isChatEntity(entity) {
		cr.chatUser = ""
	}
	cr, err := cr.withChatRooms()
	if err != nil {
		return nil, err
	}
	rows, err := cr.q.Query(cr.ctx, `SELECT `+changeColumns+` FROM entity_changes c
		WHERE c.tenant_id = $1 AND c.entity = $2 AND c.entity_id = $3 AND `+chatChangeReach("c", "$4")+`
		ORDER BY c.version DESC`,
		cr.tenantID, entity, id, cr.chatRooms)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	versions := []changeEntry{}
	for rows.Next() {
		c, err := scanChangeEntry(rows)
		if err != nil {
			return nil, err
		}
		cr.redactChange(&c)
		versions = append(versions, c)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	if len(versions) == 0 {
		return nil, pgx.ErrNoRows
	}
	// Who opened a room or a message would show who is in it and what they read.
	viewers := []viewer{}
	if !isChatEntity(entity) {
		if viewers, err = cr.viewedBy(id); err != nil {
			return nil, err
		}
	}
	first := versions[len(versions)-1]
	return map[string]any{
		"entity": entity, "entityId": id, "since": first.At,
		"complete": first.Version == 1 && first.Op == "create", "versions": versions, "viewedBy": viewers,
	}, nil
}

// versionDetail is one version with the states around it.
type versionDetail struct {
	changeEntry
	State         map[string]any `json:"state"`
	PreviousState map[string]any `json:"previousState"`
}

func (cr changeReader) version(entity, id string, version int) (versionDetail, error) {
	var d versionDetail
	if slices.Contains(cr.hidden(), entity) {
		return d, pgx.ErrNoRows
	}
	if err := cr.requireWageReach(entity, id); err != nil {
		return d, err
	}
	if !isChatEntity(entity) {
		cr.chatUser = ""
	}
	cr, err := cr.withChatRooms()
	if err != nil {
		return d, err
	}
	var before, after []byte
	c, err := scanChangeEntry(cr.q.QueryRow(cr.ctx, `SELECT `+changeColumns+`, c.before, c.after FROM entity_changes c
		WHERE c.tenant_id = $1 AND c.entity = $2 AND c.entity_id = $3 AND c.version = $4 AND `+chatChangeReach("c", "$5"),
		cr.tenantID, entity, id, version, cr.chatRooms), &before, &after)
	if err != nil {
		return d, err
	}
	cr.redactChange(&c)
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
	cr.redactStates(&d)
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

// compare lists the fields that differ between two versions of an entity.
func (cr changeReader) compare(entity, id string, from, to int) (map[string]any, error) {
	a, err := cr.version(entity, id, from)
	if err != nil {
		return nil, err
	}
	b, err := cr.version(entity, id, to)
	if err != nil {
		return nil, err
	}
	return map[string]any{"from": a.changeEntry, "to": b.changeEntry, "differences": differences(a.State, b.State)}, nil
}
