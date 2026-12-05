package api

import "net/http"

func (s *Server) assistentRoutes(m moduleRouter) {
	m.get("/assistant/capabilities", "", s.assistantCapabilities)
	m.dispatch(http.MethodPost, "/assistant/chat", s.assistantChat)
	m.dispatch(http.MethodPost, "/assistant/confirm", s.assistantConfirm)
}

// mcpRoutes serves the MCP endpoint, which also accepts API keys.
func (s *Server) mcpRoutes(m moduleRouter) {
	m.dispatch(http.MethodPost, "/mcp", s.mcp)
}
