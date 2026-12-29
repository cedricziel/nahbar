package api

import (
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// lockChatRoom keeps other changes of the room named in the URL waiting until
// the request ends.
func (s *Server) lockChatRoom(w http.ResponseWriter, r *http.Request) bool {
	if id := chi.URLParam(r, "id"); mustUUID(id) {
		if _, err := s.q(r).Exec(r.Context(), `SELECT 1 FROM chat_rooms WHERE id=$1 FOR NO KEY UPDATE`, id); err != nil {
			fail(w, http.StatusInternalServerError, "could not load chat room")
			return false
		}
	}
	return true
}

// lockChatRoomsNaming locks the rooms that name the role, for its deletion
// before the role itself: a change of such a room locks it first and then the
// role, so the other order would deadlock.
func (s *Server) lockChatRoomsNaming(r *http.Request, role string) error {
	_, err := s.q(r).Exec(r.Context(), `SELECT 1 FROM chat_rooms WHERE $1 = ANY(role_keys) ORDER BY id FOR NO KEY UPDATE`, role)
	return err
}

// chatSelection are the people chosen for the room, whether or not they can
// sign in just now.
func (s *Server) chatSelection(r *http.Request, room string) ([]string, error) {
	rows, err := s.q(r).Query(r.Context(), `SELECT user_id::text FROM chat_room_members WHERE room_id=$1 ORDER BY 1`, room)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// selectChatPeople makes ids the selection of the room and reports who came and
// went.
func (s *Server) selectChatPeople(r *http.Request, room string, ids []string) (added, removed []string, err error) {
	rows, err := s.q(r).Query(r.Context(), `DELETE FROM chat_room_members
		WHERE room_id = $1 AND NOT user_id = ANY($2::uuid[])
		RETURNING user_id::text`, room, ids)
	if err != nil {
		return nil, nil, err
	}
	if removed, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
		return nil, nil, err
	}
	added, err = s.addChatPeople(r, room, ids)
	return added, removed, err
}

// noteChatRoom keeps a note in the room: the caller did event, to people or by
// changing the kind of membership.
func (s *Server) noteChatRoom(r *http.Request, room, event, membership string, people []string) error {
	c := claimsFrom(r.Context())
	_, err := s.q(r).Exec(r.Context(), `INSERT INTO chat_messages (tenant_id, room_id, author_id, event, event_membership, event_user_ids)
		VALUES ($1,$2,$3,$4,$5,$6)`, c.TenantID, room, c.UserID, event, membership, append([]string{}, people...))
	return err
}

func (s *Server) updateChatRoom(w http.ResponseWriter, r *http.Request) {
	// Read before locking: a client that stalls must not hold up the room.
	var req chatRoomRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if !s.lockChatRoom(w, r) {
		return
	}
	before, ok := s.memberChatRoom(w, r)
	if !ok {
		return
	}
	if before.Archived {
		fail(w, http.StatusConflict, "the chat room is archived")
		return
	}
	// Every tenant keeps the room "Allgemein" for everyone.
	if before.General && (req.Name != nil && strings.TrimSpace(*req.Name) != before.Name || req.Kind != nil && *req.Kind != before.Kind) {
		fail(w, http.StatusConflict, "the general chat room stays for everyone")
		return
	}
	selected, err := s.chatSelection(r, before.ID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not update chat room")
		return
	}
	room, f, err := s.settleChatRoom(r, req, before, selected)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not update chat room")
		return
	}
	if len(f) > 0 {
		failValidation(w, f)
		return
	}
	if err := s.applyChatRoom(r, before, room); err != nil {
		fail(w, http.StatusInternalServerError, "could not update chat room")
		return
	}
	// A selection the request leaves alone is logged as it stays.
	if room.People == nil && room.Kind == before.Kind {
		room.People = selected
	}
	s.audit(r, "update", "chat_room", before.ID,
		chatRoomSettings{Name: before.Name, Purpose: before.Purpose, Kind: before.Kind, RoleKeys: before.RoleKeys, People: selected}, room)
	s.answerChatRoom(w, r, http.StatusOK, before.ID)
}

// applyChatRoom stores the changed room and notes what changed about who is in it.
func (s *Server) applyChatRoom(r *http.Request, before chatRoomRow, room chatRoomSettings) error {
	if _, err := s.q(r).Exec(r.Context(), `UPDATE chat_rooms SET name=$2, purpose=$3, kind=$4, role_keys=$5, updated_at=now() WHERE id=$1`,
		before.ID, room.Name, room.Purpose, room.Kind, room.RoleKeys); err != nil {
		return err
	}
	if room.Kind != before.Kind {
		if _, err := s.q(r).Exec(r.Context(), `DELETE FROM chat_room_members WHERE room_id=$1`, before.ID); err != nil {
			return err
		}
		if _, err := s.addChatPeople(r, before.ID, room.People); err != nil {
			return err
		}
		return s.noteChatRoom(r, before.ID, "membership_changed", room.Kind, room.People)
	}
	if room.Kind == chatForRoles && !slices.Equal(before.RoleKeys, room.RoleKeys) {
		if err := s.noteChatRoom(r, before.ID, "membership_changed", room.Kind, nil); err != nil {
			return err
		}
	}
	if room.People == nil {
		return nil
	}
	added, removed, err := s.selectChatPeople(r, before.ID, room.People)
	if err == nil && len(added) > 0 {
		err = s.noteChatRoom(r, before.ID, "members_added", "", added)
	}
	if err == nil && len(removed) > 0 {
		err = s.noteChatRoom(r, before.ID, "members_removed", "", removed)
	}
	return err
}

// takeOverChatRoom lets someone who manages rooms join a room in which no
// member can manage it any more. Kind and selection of the room stay.
func (s *Server) takeOverChatRoom(w http.ResponseWriter, r *http.Request) {
	if !s.lockChatRoom(w, r) {
		return
	}
	room, ok := s.routeChatRoom(w, r)
	if !ok {
		return
	}
	c := claimsFrom(r.Context())
	if !requireChatUse(w, r) {
		return
	}
	if room.Managed {
		fail(w, http.StatusConflict, "the chat room still has a manager")
		return
	}
	_, err := s.addChatPeople(r, room.ID, []string{c.UserID})
	if err == nil {
		err = s.noteChatRoom(r, room.ID, "taken_over", "", []string{c.UserID})
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not take over chat room")
		return
	}
	s.audit(r, "takeover", "chat_room", room.ID, nil, nil)
	s.answerChatRoom(w, r, http.StatusOK, room.ID)
}

// archiveChatRoom keeps a room readable and closes it for new messages.
func (s *Server) archiveChatRoom(w http.ResponseWriter, r *http.Request) {
	if !s.lockChatRoom(w, r) {
		return
	}
	room, ok := s.memberChatRoom(w, r)
	if !ok {
		return
	}
	if room.General {
		fail(w, http.StatusConflict, "the general chat room stays for everyone")
		return
	}
	if !room.Archived {
		if _, err := s.q(r).Exec(r.Context(), `UPDATE chat_rooms SET archived_at=now(), updated_at=now() WHERE id=$1`, room.ID); err != nil {
			fail(w, http.StatusInternalServerError, "could not archive chat room")
			return
		}
		s.audit(r, "archive", "chat_room", room.ID, nil, nil)
		room.Archived = true
	}
	writeJSON(w, http.StatusOK, room.view(claimsFrom(r.Context())))
}
