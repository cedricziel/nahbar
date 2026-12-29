package api

import "net/http"

func (s *Server) chatRoutes(m moduleRouter) {
	m.get("/chat/rooms", "chat.nutzen", s.listChatRooms)
	m.post("/chat/rooms", "chatraeume.verwalten", s.idempotent(s.createChatRoom))
	m.patch("/chat/rooms/{id}", "chatraeume.verwalten", s.updateChatRoom)
	m.post("/chat/rooms/{id}/takeover", "chatraeume.verwalten", s.takeOverChatRoom)
	m.post("/chat/rooms/{id}/archive", "chatraeume.verwalten", s.archiveChatRoom)
	m.put("/chat/rooms/{id}/mute", "chat.nutzen", s.muteChatRoom)
	m.get("/chat/rooms/{id}/members", "chat.nutzen", s.listChatRoomMembers)
	m.get("/chat/rooms/{id}/messages", "chat.nutzen", s.listChatMessages)
	m.post("/chat/rooms/{id}/messages", "chat.nutzen", s.sendChatMessage)
	m.get("/chat/rooms/{id}/messages/{messageId}/replies", "chat.nutzen", s.listChatReplies)
	m.post("/chat/rooms/{id}/messages/{messageId}/replies", "chat.nutzen", s.sendChatMessage)
	// A reaction is no event: it would keep who was in which room.
	m.private(http.MethodPost, "/chat/rooms/{id}/messages/{messageId}/reactions", "chat.nutzen", s.reactToChatMessage)
	m.delete("/chat/rooms/{id}/messages/{messageId}", "chatnachrichten.loeschen", s.deleteChatMessage)
	m.private(http.MethodPost, "/chat/rooms/{id}/read", "chat.nutzen", s.markChatRead)
	m.get("/chat/counters", "chat.nutzen", s.getChatCounters)
	m.get("/chat/candidates", "chatraeume.verwalten", s.listChatCandidates)
}
