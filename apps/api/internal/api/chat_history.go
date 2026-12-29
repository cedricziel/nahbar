package api

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// The change log tells someone who does not belong to a chat room that it is
// there, with its name, kind and whether it is archived, and who created or took
// it over. A change of the room that touches none of those three is absent for
// them. Of its messages they learn only that somebody deleted one, by whom and
// when; what the retention period removes is absent for them.
// Nobody learns there who muted or opened a room.

const (
	chatRoomEntity    = "chat_room"
	chatMessageEntity = "chat_message"
)

var (
	chatRoomFields     = []string{"id", "name", "kind", "archived_at"}
	chatDeletionFields = []string{"id", "room_id", "deleted_at", "deleted_by"}
	// chatRoomShown is chatRoomFields as the SQL array an update of a room must
	// touch for a reader outside it to see it; id never changes.
	chatRoomShown = "'{" + strings.Join(chatRoomFields, ",") + "}'::text[]"
)

// isChatEntity reports an entity whose history depends on who belongs to a room.
func isChatEntity(entity string) bool { return strings.HasPrefix(entity, "chat_") }

// chatReaderID is whose rooms the change log opens to the caller: none while
// the chat is off for them.
func chatReaderID(c *Caller) string {
	if c.moduleActive("chat") && can(c, "chat.nutzen") {
		return c.UserID
	}
	return ""
}

// withChatRooms loads the rooms the reader belongs to.
func (cr changeReader) withChatRooms() (changeReader, error) {
	cr.chatRooms = []string{}
	if cr.chatUser == "" {
		return cr, nil
	}
	rows, err := chatMembersQuery(cr.ctx, cr.q, `SELECT room_id::text FROM members WHERE user_id = $3`, cr.chatUser)
	if err != nil {
		return cr, err
	}
	cr.chatRooms, err = pgx.CollectRows(rows, pgx.RowTo[string])
	return cr, err
}

// chatChangeReach is the condition that keeps a data change of a chat room the
// reader may see. roomsParam is the placeholder of the rooms they belong to.
func chatChangeReach(alias, roomsParam string) string {
	return "(" + alias + ".entity NOT IN ('chat_room', 'chat_room_member', 'chat_message')" +
		" OR " + alias + ".entity = 'chat_room' AND (" + alias + ".op <> 'update' OR " + alias + ".changed_fields && " + chatRoomShown +
		" OR " + alias + ".entity_id = ANY(" + roomsParam + "::uuid[]))" +
		" OR " + alias + ".entity <> 'chat_room' AND COALESCE(" + alias + ".after, " + alias + ".before) ->> 'room_id' = ANY(" + roomsParam + "::text[])" +
		" OR " + alias + ".entity = 'chat_message' AND (" + alias + ".op = 'update'" +
		" AND " + alias + ".before ->> 'deleted_at' IS NULL AND " + alias + ".after ->> 'deleted_at' IS NOT NULL))"
}

// chatEventMember is whether the reader belongs to the room of the business
// event. The event names that room, so the message is looked up only for one
// that does not.
func chatEventMember(alias, roomsParam string) string {
	return "COALESCE(" + alias + ".entity IN ('chat_room', 'chat_room_member', 'chat_message') AND CASE WHEN " + alias + ".entity = 'chat_room' THEN " + alias + ".entity_id::text ELSE COALESCE(" +
		"COALESCE(" + alias + ".after, " + alias + ".before) ->> 'roomId', " +
		"(SELECT m.room_id::text FROM chat_messages m WHERE m.tenant_id = " + alias + ".tenant_id AND m.id = " + alias + ".entity_id)) END = ANY(" + roomsParam + "::text[]), false)"
}

// chatEventReach is chatChangeReach for business events. It drops for everyone
// the events a chat route leaves when it names no action: their entity is the
// module, and they tell who did something in a room and when.
func chatEventReach(alias, roomsParam string) string {
	return "(" + alias + ".entity <> 'chat' AND (" + alias + ".entity NOT IN ('chat_room', 'chat_room_member', 'chat_message') OR " +
		alias + ".entity = 'chat_message' AND " + alias + ".action = 'delete' OR " +
		alias + ".entity = 'chat_room' AND (" + alias + ".action <> 'update'" +
		" OR " + alias + ".before ->> 'name' IS DISTINCT FROM " + alias + ".after ->> 'name'" +
		" OR " + alias + ".before ->> 'kind' IS DISTINCT FROM " + alias + ".after ->> 'kind') OR " +
		chatEventMember(alias, roomsParam) + "))"
}

// redactChange drops the names of the fields of a room that a reader outside it
// does not see.
func (cr changeReader) redactChange(c *changeEntry) {
	if c.Entity == chatRoomEntity && !slices.Contains(cr.chatRooms, c.EntityID) {
		c.ChangedFields = slices.DeleteFunc(c.ChangedFields, func(f string) bool { return !slices.Contains(chatRoomFields, f) })
	}
}

// redactStates cuts the states of a version to what a reader outside the room
// sees.
func (cr changeReader) redactStates(d *versionDetail) {
	var keep []string
	room := d.EntityID
	switch d.Entity {
	case chatRoomEntity:
		keep = chatRoomFields
	case chatMessageEntity:
		keep = chatDeletionFields
		for _, state := range []map[string]any{d.PreviousState, d.State} {
			if id, ok := state["room_id"].(string); ok {
				room = id
			}
		}
	default:
		return
	}
	if slices.Contains(cr.chatRooms, room) {
		return
	}
	for _, state := range []map[string]any{d.PreviousState, d.State} {
		keepFields(state, keep)
	}
}

// redactEvent cuts the data of an event on a chat room the reader is outside of.
func redactEvent(e *feedEvent) {
	var keep []string
	switch e.Entity {
	case chatRoomEntity:
		keep = []string{"name", "kind"}
	case chatMessageEntity:
		keep = []string{"roomId"}
	default:
		return
	}
	for _, data := range []*json.RawMessage{&e.Before, &e.After} {
		var fields map[string]any
		if json.Unmarshal(*data, &fields) != nil || fields == nil {
			*data = nil
			continue
		}
		keepFields(fields, keep)
		*data, _ = json.Marshal(fields)
	}
}

func keepFields(state map[string]any, keep []string) {
	maps.DeleteFunc(state, func(field string, _ any) bool { return !slices.Contains(keep, field) })
}
