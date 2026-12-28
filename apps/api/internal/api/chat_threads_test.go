package api

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/google/uuid"
)

func repliesPath(room, message string) string { return messagesPath(room) + "/" + message + "/replies" }

func (e *itEnv) reply(t *testing.T, token, room, parent, text string) string {
	t.Helper()
	id := uuid.NewString()
	e.expect(t, 201, "POST", repliesPath(room, parent), token, map[string]any{"id": id, "text": text})
	return id
}

func (e *itEnv) react(t *testing.T, token, room, message, emoji string) []any {
	t.Helper()
	out := e.expect(t, 200, "POST", messagesPath(room)+"/"+message+"/reactions", token, map[string]any{"emoji": emoji})
	return out["reactions"].([]any)
}

// Story: chat: Antwort auf eine Nachricht
func TestChatReplyStandsBelowItsMessage(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	field, pdl := fx.Tokens["field"], fx.Tokens["pdl"]
	question := e.say(t, pdl, room, "Wer kann Donnerstag?")
	first := e.reply(t, field, room, question, "Ich")
	e.reply(t, pdl, room, question, "Danke")
	e.say(t, pdl, room, "Anderes")

	history := e.history(t, field, room)
	if got := texts(history); !slices.Equal(got, []string{"Wer kann Donnerstag?", "Anderes"}) {
		t.Fatalf("history %v", got)
	}
	replies := history[0]["replies"].(map[string]any)
	var people []string
	for _, p := range replies["people"].([]any) {
		people = append(people, p.(map[string]any)["name"].(string))
	}
	if replies["count"] != float64(2) || replies["lastAt"] == nil || !slices.Equal(people, []string{"field", "pdl"}) || history[1]["replies"] != nil {
		t.Errorf("replies %v, on the other message %v", replies, history[1]["replies"])
	}
	for _, path := range []string{repliesPath(room, question), repliesPath(room, first)} {
		thread := e.expect(t, 200, "GET", path, field, nil)
		parent := thread["parent"].(map[string]any)
		got := items(t, thread)
		if parent["id"] != question || !slices.Equal(texts(got), []string{"Ich", "Danke"}) || got[0]["parentId"] != question {
			t.Errorf("%s: %v", path, thread)
		}
	}
	// A reply is no message to reply to, and a message id keeps its place.
	e.expect(t, 404, "POST", repliesPath(room, first), field, map[string]any{"id": uuid.NewString(), "text": "x"})
	e.expect(t, 404, "POST", repliesPath(room, uuid.NewString()), field, map[string]any{"id": uuid.NewString(), "text": "x"})
	e.expect(t, 200, "POST", repliesPath(room, question), field, map[string]any{"id": first, "text": "Ich"})
	e.expect(t, 422, "POST", messagesPath(room), field, map[string]any{"id": first, "text": "Ich"})

	other := e.privateRoom(t, fx, pdl, "Frühdienst", "field")
	e.expect(t, 404, "GET", repliesPath(other, question), field, nil)
	e.expect(t, 404, "POST", repliesPath(other, question), field, map[string]any{"id": uuid.NewString(), "text": "x"})
}

// Story: chat: Reaktion zurücknehmen
func TestChatReactionIsTakenBackWhenSetTwice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	field, pdl := fx.Tokens["field"], fx.Tokens["pdl"]
	message := e.say(t, pdl, room, "Feierabend")
	e.react(t, pdl, room, message, "👍")
	e.react(t, field, room, message, "👍")
	got := e.react(t, field, room, message, "☕")
	want := "[map[count:2 emoji:👍 mine:true names:[pdl field]] map[count:1 emoji:☕ mine:true names:[field]]]"
	if fmt.Sprint(got) != want {
		t.Errorf("reactions %v, want %s", got, want)
	}
	e.react(t, field, room, message, "👍")
	got = e.react(t, field, room, message, "☕")
	if want := "[map[count:1 emoji:👍 mine:false names:[pdl]]]"; fmt.Sprint(got) != want {
		t.Errorf("after taking both back %v", got)
	}
	if listed := e.history(t, field, room)[0]["reactions"]; fmt.Sprint(listed) != fmt.Sprint(got) {
		t.Errorf("the history lists %v", listed)
	}
	reply := e.reply(t, field, room, message, "schön")
	e.react(t, pdl, room, reply, "🎉")
	for _, emoji := range []string{"", "x", "ok 👍", "👍👍"} {
		e.expect(t, 422, "POST", messagesPath(room)+"/"+message+"/reactions", field, map[string]any{"emoji": emoji})
	}
	e.expect(t, 404, "POST", messagesPath(room)+"/"+uuid.NewString()+"/reactions", field, map[string]any{"emoji": "👍"})
}

// mention builds the request part naming the login at the first occurrence of
// written in text.
func (e *itEnv) mention(t *testing.T, fx tenantFx, name, text, written string) map[string]any {
	t.Helper()
	at := strings.Index(text, written)
	start := len(utf16.Encode([]rune(text[:at])))
	return map[string]any{"personId": e.chatUser(t, fx, name), "start": start, "end": start + len(utf16.Encode([]rune(written)))}
}

// Story: chat: Kundenname in einer Nachricht
func TestChatMentionsAreStoredWithoutTheName(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	pdl, field := fx.Tokens["pdl"], fx.Tokens["field"]
	e.exec(t, `UPDATE users SET name='Petra Sommer' WHERE id=$1`, e.chatUser(t, fx, "field"))
	// 😊 is two UTF-16 code units.
	text := "😊 @Petra Sommer und @office: Frau Meier, @Petra Sommer?"
	first := e.mention(t, fx, "field", text, "@Petra Sommer")
	second := e.mention(t, fx, "office", text, "@office")
	third := e.mention(t, fx, "field", text, "@Petra Sommer")
	offset := len(utf16.Encode([]rune(text[:strings.LastIndex(text, "@Petra")])))
	third["start"], third["end"] = offset, offset+13
	id := uuid.NewString()
	e.expect(t, 201, "POST", messagesPath(room), pdl, map[string]any{"id": id, "text": text, "mentions": []any{third, first, second}})

	stored := e.scalar(t, `SELECT body FROM chat_messages WHERE id=$1`, id)
	if stored != "😊  und : Frau Meier, ?" {
		t.Errorf("stored %q", stored)
	}
	entry := e.history(t, field, room)[0]
	if entry["text"] != text {
		t.Errorf("text %q", entry["text"])
	}
	got := entry["mentions"].([]any)
	if len(got) != 3 || fmt.Sprint(got[0]) != fmt.Sprintf("map[end:16 isMe:true name:Petra Sommer personId:%s start:3]", first["personId"]) {
		t.Errorf("mentions %v", got)
	}

	// The name of now is shown, and the offsets follow it.
	e.exec(t, `UPDATE users SET name='Pseudonym 7' WHERE id=$1`, e.chatUser(t, fx, "field"))
	entry = e.history(t, pdl, room)[0]
	if want := "😊 @Pseudonym 7 und @office: Frau Meier, @Pseudonym 7?"; entry["text"] != want {
		t.Errorf("text %q, want %q", entry["text"], want)
	}
	m := entry["mentions"].([]any)[1].(map[string]any)
	units := utf16.Encode([]rune(entry["text"].(string)))
	if got := string(utf16.Decode(units[int(m["start"].(float64)):int(m["end"].(float64))])); got != "@office" || m["isMe"] != false {
		t.Errorf("second mention covers %q", got)
	}
}

func TestChatMentionsAreChecked(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.privateRoom(t, fx, fx.Tokens["pdl"], "Frühdienst", "field")
	field := e.chatUser(t, fx, "field")
	at := func(person string, start, end int) map[string]any {
		return map[string]any{"personId": person, "start": start, "end": end}
	}
	for name, c := range map[string]struct {
		text     string
		mentions []any
		code     string
	}{
		"behind the end":   {"@ab", []any{at(field, 0, 4)}, "invalid"},
		"negative":         {"@ab", []any{at(field, -1, 2)}, "invalid"},
		"only the at":      {"@ab", []any{at(field, 0, 1)}, "invalid"},
		"not at an at":     {"a@b", []any{at(field, 0, 2)}, "invalid"},
		"overlapping":      {"@a@b", []any{at(field, 0, 3), at(field, 2, 4)}, "invalid"},
		"half a character": {"@😊", []any{at(field, 0, 2)}, "invalid"},
		"over two lines":   {"@a\nb", []any{at(field, 0, 4)}, "invalid"},
		"too many":         {strings.Repeat("@a", 51), slices.Repeat([]any{at(field, 0, 2)}, 51), "invalid"},
		"not a member":     {"@ab", []any{at(e.chatUser(t, fx, "teamlead"), 0, 3)}, "unknown_reference"},
		"a client":         {"@ab", []any{at(e.chatUser(t, fx, "client"), 0, 3)}, "unknown_reference"},
		"not an id":        {"@ab", []any{at("x", 0, 3)}, "unknown_reference"},
	} {
		out := e.expect(t, 422, "POST", messagesPath(room), fx.Tokens["pdl"],
			map[string]any{"id": uuid.NewString(), "text": c.text, "mentions": c.mentions})
		if got := out["fields"].(map[string]any)["mentions"]; got != c.code {
			t.Errorf("%s: %v, want %s", name, out, c.code)
		}
	}
}

func TestArchivedChatRoomRefusesRepliesAndReactions(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	room := e.privateRoom(t, fx, pdl, "Alt", "field")
	message := e.say(t, pdl, room, "vorher")
	e.reply(t, pdl, room, message, "Antwort")
	e.expect(t, 200, "POST", chatRoomsPath+"/"+room+"/archive", pdl, nil)

	for path, body := range map[string]map[string]any{
		repliesPath(room, message):                        {"id": uuid.NewString(), "text": "x"},
		messagesPath(room) + "/" + message + "/reactions": {"emoji": "👍"},
	} {
		if out := e.expect(t, 409, "POST", path, fx.Tokens["field"], body); out["reason"] != "room_archived" {
			t.Errorf("%s: %v", path, out)
		}
	}
	e.expect(t, 200, "GET", repliesPath(room, message), fx.Tokens["field"], nil)
}
