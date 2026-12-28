package api

func (s *Server) chatRoutes(m moduleRouter) {
	m.get("/chat/rooms", "chat.nutzen", s.listChatRooms)
	m.post("/chat/rooms", "chatraeume.verwalten", s.idempotent(s.createChatRoom))
	m.put("/chat/rooms/{id}/mute", "chat.nutzen", s.muteChatRoom)
	m.get("/chat/rooms/{id}/members", "chat.nutzen", s.listChatRoomMembers)
	m.get("/chat/candidates", "chatraeume.verwalten", s.listChatCandidates)
}
