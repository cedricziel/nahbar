package api

func (s *Server) assistentRoutes(m moduleRouter) {
	m.get("/assistant/capabilities", "", s.assistantCapabilities)
	m.post("/assistant/chat", "", s.assistantChat)
	m.post("/assistant/confirm", "", s.assistantConfirm)
}

// mcpRoutes serves the MCP endpoint, which also accepts API keys.
func (s *Server) mcpRoutes(m moduleRouter) {
	m.post("/mcp", "", s.mcp)
}
