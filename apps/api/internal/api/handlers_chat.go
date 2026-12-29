package api

import (
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// Kinds of chat room membership.
const (
	chatForAll    = "alle"
	chatForRoles  = "rollen"
	chatForPeople = "personen"
)

// ChatRoom is a room as the caller sees it. Someone who manages rooms without
// belonging to one learns its name, kind and size only.
type ChatRoom struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	MemberCount int    `json:"memberCount"`
	IsMember    bool   `json:"isMember"`
	// CanTakeOver is set on rooms the caller does not belong to.
	CanTakeOver *bool `json:"canTakeOver,omitempty"`
	*ChatRoomContent
	// Activity is set in the list, on the caller's rooms.
	*ChatRoomActivity
}

// ChatRoomContent is what only members see of a room.
type ChatRoomContent struct {
	Purpose  string   `json:"purpose"`
	RoleKeys []string `json:"roleKeys"`
	General  bool     `json:"general"`
	Archived bool     `json:"archived"`
	Muted    bool     `json:"muted"`
}

func (row chatRoomRow) view(c *Caller) ChatRoom {
	room := ChatRoom{ID: row.ID, Name: row.Name, Kind: row.Kind, MemberCount: row.MemberCount, IsMember: row.IsMember}
	if !row.IsMember {
		takeOver := !row.Managed && can(c, "chat.nutzen")
		room.CanTakeOver = &takeOver
		return room
	}
	room.ChatRoomContent = &ChatRoomContent{Purpose: row.Purpose, RoleKeys: append([]string{}, row.RoleKeys...),
		General: row.General, Archived: row.Archived, Muted: row.Muted}
	return room
}

func (s *Server) listChatRooms(w http.ResponseWriter, r *http.Request) {
	rows, err := s.chatRooms(r, "")
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load chat rooms")
		return
	}
	activity, err := s.chatActivity(r)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load chat rooms")
		return
	}
	c := claimsFrom(r.Context())
	items := []ChatRoom{}
	for _, row := range rows {
		if row.visibleTo(c) {
			room := row.view(c)
			room.ChatRoomActivity = activity[row.ID]
			items = append(items, room)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// answerChatRoom writes the room as it is now.
func (s *Server) answerChatRoom(w http.ResponseWriter, r *http.Request, status int, id string) {
	rows, err := s.chatRooms(r, id)
	if err != nil || len(rows) == 0 {
		fail(w, http.StatusInternalServerError, "could not load chat room")
		return
	}
	writeJSON(w, status, rows[0].view(claimsFrom(r.Context())))
}

type chatRoomRequest struct {
	Name     *string   `json:"name"`
	Purpose  *string   `json:"purpose"`
	Kind     *string   `json:"kind"`
	RoleKeys *[]string `json:"roleKeys"`
	UserIDs  *[]string `json:"userIds"`
}

// chatRoomSettings is a room as a request leaves it. People is the new
// selection, of a role room those who keep having taken it over, nil when the
// request does not change it.
type chatRoomSettings struct {
	Name     string   `json:"name"`
	Purpose  string   `json:"purpose"`
	Kind     string   `json:"kind"`
	RoleKeys []string `json:"roleKeys"`
	People   []string `json:"userIds,omitempty"`
}

// hasNUL reports a character that no text of the database can hold.
func hasNUL(s string) bool { return strings.ContainsRune(s, 0) }

// requireChatUse is the second right of the routes that manage rooms: whoever
// creates or takes over a room belongs to it, which takes chat.nutzen. It
// answers the request itself when the caller lacks it.
func requireChatUse(w http.ResponseWriter, r *http.Request) bool {
	if can(claimsFrom(r.Context()), "chat.nutzen") {
		return true
	}
	fail(w, http.StatusForbidden, "not allowed for this role")
	return false
}

// chatText is the trimmed value of a request field; kept when the field is absent.
func chatText(f fieldErrors, field string, value *string, kept string, max int) string {
	if value == nil {
		return kept
	}
	v := strings.TrimSpace(*value)
	f.ensure(utf8.RuneCountInString(v) <= max && !hasNUL(v), field, "invalid")
	return v
}

// settleChatRoom applies a request to the room before, the zero value for a new room.
// selected are the people already chosen for it.
func (s *Server) settleChatRoom(r *http.Request, req chatRoomRequest, before chatRoomRow, selected []string) (chatRoomSettings, fieldErrors, error) {
	f := fieldErrors{}
	out := chatRoomSettings{
		Name:     chatText(f, "name", req.Name, before.Name, 80),
		Purpose:  chatText(f, "purpose", req.Purpose, before.Purpose, 200),
		Kind:     before.Kind,
		RoleKeys: []string{},
	}
	f.require("name", out.Name)
	if req.Kind != nil {
		out.Kind = *req.Kind
	}
	switch out.Kind {
	case chatForAll, chatForRoles, chatForPeople:
	case "":
		f.add("kind", "required")
	default:
		f.add("kind", "invalid")
	}
	f.ensure(req.RoleKeys == nil || out.Kind == chatForRoles, "roleKeys", "invalid")
	f.ensure(req.UserIDs == nil || out.Kind == chatForPeople || out.Kind == chatForRoles && before.Kind == chatForRoles,
		"userIds", "invalid")
	var named []string
	if req.UserIDs != nil {
		ids := make([]string, 0, len(*req.UserIDs))
		for _, id := range *req.UserIDs {
			ids = append(ids, strings.ToLower(id))
		}
		// Not slices.Sorted: an empty selection must stay distinct from none.
		slices.Sort(ids)
		named = slices.Compact(ids)
	}

	switch out.Kind {
	case chatForRoles:
		out.RoleKeys = before.RoleKeys
		if req.RoleKeys != nil {
			out.RoleKeys = slices.Compact(slices.Sorted(slices.Values(*req.RoleKeys)))
			if slices.ContainsFunc(out.RoleKeys, hasNUL) {
				f.add("roleKeys", "invalid")
				break
			}
			catalog, err := s.roleCatalog(r)
			if err == nil {
				// The lock keeps a role from being deleted before the room names it.
				err = s.lockRoles(r, catalog, out.RoleKeys)
			}
			if err != nil {
				return out, f, err
			}
			for _, key := range out.RoleKeys {
				role, ok := catalog[key]
				f.ensure(ok, "roleKeys", "unknown_reference")
				f.ensure(!ok || role.Kind == kindStaff, "roleKeys", "invalid")
			}
		}
		// A room whose only role was deleted can still be renamed.
		f.ensure(len(out.RoleKeys) > 0 || req.RoleKeys == nil && before.Kind == chatForRoles, "roleKeys", "required")
		if req.UserIDs != nil && before.Kind == chatForRoles {
			f.ensure(!slices.ContainsFunc(named, func(id string) bool { return !slices.Contains(selected, id) }),
				"userIds", "unknown_reference")
			lapsed, err := s.lapsedChatPeople(r, before.ID)
			if err != nil {
				return out, f, err
			}
			out.People = slices.DeleteFunc(slices.Clone(selected), func(id string) bool {
				return slices.Contains(lapsed, id) && !slices.Contains(named, id)
			})
		}
	case chatForPeople:
		switch {
		case req.UserIDs != nil:
			out.People = named
			unknown, err := s.unknownChatPeople(r, out.People, selected)
			if err != nil {
				return out, f, err
			}
			f.ensure(!unknown, "userIds", "unknown_reference")
		case before.ID == "":
			out.People = []string{}
		case before.Kind != chatForPeople:
			// Turning another room into a selection needs the selection.
			f.add("userIds", "required")
		}
		// Whoever saves a selection stays in it: members cannot leave.
		if me := claimsFrom(r.Context()).UserID; out.People != nil && !slices.Contains(out.People, me) {
			out.People = append(out.People, me)
		}
	}
	return out, f, nil
}

// unknownChatPeople reports whether ids name anyone who is neither already
// selected nor may take part in the chat.
func (s *Server) unknownChatPeople(r *http.Request, ids, selected []string) (bool, error) {
	var add []string
	for _, id := range ids {
		if !mustUUID(id) {
			return true, nil
		}
		if !slices.Contains(selected, id) {
			add = append(add, id)
		}
	}
	if len(add) == 0 {
		return false, nil
	}
	var found int
	err := s.q(r).QueryRow(r.Context(), `SELECT count(*)::int FROM users u WHERE u.id = ANY($2::uuid[]) AND `+chatEligible,
		chatSystemRoles("chat.nutzen"), add).Scan(&found)
	return found != len(add), err
}

func (s *Server) addChatPeople(r *http.Request, room string, ids []string) ([]string, error) {
	rows, err := s.q(r).Query(r.Context(), `INSERT INTO chat_room_members (tenant_id, room_id, user_id)
		SELECT $1, $2, unnest($3::uuid[]) ON CONFLICT (room_id, user_id) DO NOTHING RETURNING user_id::text`,
		claimsFrom(r.Context()).TenantID, room, ids)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (s *Server) createChatRoom(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if !requireChatUse(w, r) {
		return
	}
	var req chatRoomRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	room, f, err := s.settleChatRoom(r, req, chatRoomRow{}, nil)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create chat room")
		return
	}
	if len(f) > 0 {
		failValidation(w, f)
		return
	}
	var id string
	err = s.q(r).QueryRow(r.Context(), `INSERT INTO chat_rooms (tenant_id, name, purpose, kind, role_keys)
		VALUES ($1,$2,$3,$4,$5) RETURNING id::text`, c.TenantID, room.Name, room.Purpose, room.Kind, room.RoleKeys).Scan(&id)
	if err == nil && room.Kind == chatForPeople {
		_, err = s.addChatPeople(r, id, room.People)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create chat room")
		return
	}
	s.audit(r, "create", "chat_room", id, nil, room)
	s.answerChatRoom(w, r, http.StatusCreated, id)
}

func (s *Server) muteChatRoom(w http.ResponseWriter, r *http.Request) {
	room, ok := s.memberChatRoom(w, r)
	if !ok {
		return
	}
	var req struct {
		Muted *bool `json:"muted"`
	}
	if err := decode(r, &req); err != nil || req.Muted == nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	c := claimsFrom(r.Context())
	if _, err := s.q(r).Exec(r.Context(), `INSERT INTO chat_read_states (tenant_id, room_id, user_id, muted) VALUES ($1,$2,$3,$4)
		ON CONFLICT (room_id, user_id) DO UPDATE SET muted = EXCLUDED.muted`, c.TenantID, room.ID, c.UserID, *req.Muted); err != nil {
		fail(w, http.StatusInternalServerError, "could not mute chat room")
		return
	}
	room.Muted = *req.Muted
	writeJSON(w, http.StatusOK, room.view(c))
}

// ChatPerson is a member of a room or someone who may be chosen for one.
type ChatPerson struct {
	UserID   string   `json:"userId"`
	Name     string   `json:"name"`
	RoleKeys []string `json:"roleKeys,omitempty"`
	// Inactive marks a person chosen for the room, or who took it over, who
	// cannot take part just now.
	Inactive bool `json:"inactive,omitempty" db:"-"`
}

// chatLapsed selects, after chatMembership, the logins u chosen for room $3, or
// who took it over, who cannot take part just now. One who holds a role of the
// room returns by that role and is not among them.
const chatLapsed = `FROM chat_room_members p JOIN chat_rooms r ON r.id = p.room_id JOIN users u ON u.id = p.user_id
	WHERE p.room_id = $3 AND NOT EXISTS (SELECT 1 FROM staff s WHERE s.id = u.id)
	AND NOT EXISTS (SELECT 1 FROM user_roles h WHERE h.user_id = u.id AND h.role_key = ANY(r.role_keys))`

func (s *Server) lapsedChatPeople(r *http.Request, room string) ([]string, error) {
	rows, err := s.queryChatMembers(r, `SELECT u.id::text `+chatLapsed, room)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (s *Server) listChatRoomMembers(w http.ResponseWriter, r *http.Request) {
	room, ok := s.memberChatRoom(w, r)
	if !ok {
		return
	}
	// A chosen person who cannot take part returns with the whole history, unless
	// a member who manages the room sees them here and removes them.
	inactive := room.Kind != chatForAll && can(claimsFrom(r.Context()), "chatraeume.verwalten")
	rows, err := s.queryChatMembers(r, `SELECT * FROM (
			SELECT user_id::text AS id, name, false FROM members WHERE room_id = $3
			UNION ALL
			SELECT u.id::text, u.name, true `+chatLapsed+` AND $4
		) listed ORDER BY lower(name), id`, room.ID, inactive)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load chat members")
		return
	}
	people, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (p ChatPerson, err error) {
		return p, row.Scan(&p.UserID, &p.Name, &p.Inactive)
	})
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load chat members")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": people})
}

// listChatCandidates is what the dialog for a room offers: everyone who may
// take part, with their roles for the member count, and the staff roles.
func (s *Server) listChatCandidates(w http.ResponseWriter, r *http.Request) {
	if !requireChatUse(w, r) {
		return
	}
	roles, err := s.tenantRoles(r)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load chat members")
		return
	}
	rows, err := s.q(r).Query(r.Context(), `SELECT u.id::text, u.name,
		ARRAY(SELECT h.role_key FROM user_roles h WHERE h.user_id = u.id ORDER BY 1)
		FROM users u WHERE `+chatEligible+` ORDER BY lower(u.name), u.id`, chatSystemRoles("chat.nutzen"))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load chat members")
		return
	}
	people, err := pgx.CollectRows(rows, pgx.RowToStructByPos[ChatPerson])
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load chat members")
		return
	}
	staff := []RoleRef{}
	for _, role := range roles {
		if role.Kind == kindStaff {
			staff = append(staff, RoleRef{Key: role.Key, Name: role.Name, System: role.System})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": people, "roles": staff})
}
