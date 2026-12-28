package api

import (
	"cmp"
	"net/http"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/jackc/pgx/v5"
)

const (
	maxChatMentions = 50
	// maxMentionUnits bounds "@" and a name, so that a mention cannot swallow
	// a text.
	maxMentionUnits = 201
)

// chatMentionRequest names a person at [Start, End) of the text, in UTF-16 code
// units as the app counts them, the "@" included.
type chatMentionRequest struct {
	PersonID string `json:"personId"`
	Start    int    `json:"start"`
	End      int    `json:"end"`
}

// ChatMention is a person named in a text, under their name of now.
type ChatMention struct {
	PersonID string `json:"personId"`
	Name     string `json:"name"`
	Start    int    `json:"start"`
	End      int    `json:"end"`
	IsMe     bool   `json:"isMe"`
}

// cutMentions takes the mentions out of text: body is the text without them,
// ids who stood there and at where in body. ok is false for ranges that do not
// name a stretch of the text each.
func cutMentions(text string, mentions []chatMentionRequest) (body string, ids []string, at []int32, ok bool) {
	ids, at = []string{}, []int32{}
	if len(mentions) == 0 {
		return text, ids, at, true
	}
	if len(mentions) > maxChatMentions {
		return "", nil, nil, false
	}
	units := utf16.Encode([]rune(text))
	sorted := slices.SortedFunc(slices.Values(mentions), func(a, b chatMentionRequest) int { return cmp.Compare(a.Start, b.Start) })
	var kept []uint16
	done := 0
	for _, m := range sorted {
		if m.Start < done || m.End-m.Start < 2 || m.End-m.Start > maxMentionUnits || m.End > len(units) ||
			units[m.Start] != '@' || slices.Contains(units[m.Start:m.End], '\n') ||
			// The end must not part a surrogate pair.
			m.End < len(units) && units[m.End] >= 0xDC00 && units[m.End] <= 0xDFFF {
			return "", nil, nil, false
		}
		kept = append(kept, units[done:m.Start]...)
		ids, at = append(ids, strings.ToLower(m.PersonID)), append(at, int32(len(kept)))
		done = m.End
	}
	kept = append(kept, units[done:]...)
	return string(utf16.Decode(kept)), ids, at, true
}

// putMentions writes the names of now back into body.
func putMentions(body string, ids []string, at []int32, names map[string]string, me string) (string, []ChatMention) {
	mentions := []ChatMention{}
	if len(ids) == 0 {
		return body, mentions
	}
	units := utf16.Encode([]rune(body))
	var out []uint16
	done := 0
	for i, id := range ids {
		pos := min(max(int(at[i]), done), len(units))
		out = append(out, units[done:pos]...)
		done = pos
		m := ChatMention{PersonID: id, Name: chatName(names, id), Start: len(out), IsMe: id == me}
		out = append(out, utf16.Encode([]rune("@"+m.Name))...)
		m.End = len(out)
		mentions = append(mentions, m)
	}
	out = append(out, units[done:]...)
	return string(utf16.Decode(out)), mentions
}

// allChatMembers reports whether every one of ids belongs to the room.
func (s *Server) allChatMembers(r *http.Request, room string, ids []string) (bool, error) {
	distinct := slices.Compact(slices.Sorted(slices.Values(ids)))
	if slices.ContainsFunc(distinct, func(id string) bool { return !mustUUID(id) }) {
		return false, nil
	}
	if len(distinct) == 0 {
		return true, nil
	}
	rows, err := s.queryChatMembers(r, `SELECT user_id::text FROM members WHERE room_id = $3 AND user_id = ANY($4::uuid[])`, room, distinct)
	if err != nil {
		return false, err
	}
	found, err := pgx.CollectRows(rows, pgx.RowTo[string])
	return len(found) == len(distinct), err
}
