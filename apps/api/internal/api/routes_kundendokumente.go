package api

func (s *Server) kundendokumenteRoutes(m moduleRouter) {
	m.get("/clients/{id}/documents", "kundendokumente.lesen", s.listClientDocuments)
	m.post("/clients/{id}/documents", "kundendokumente.hochladen", s.uploadClientDocument)
	m.get("/clients/{id}/documents/{documentId}", "kundendokumente.lesen", s.downloadClientDocument)
	m.put("/clients/{id}/photo", "kundendokumente.hochladen", s.setClientPhoto)
	m.delete("/clients/{id}/photo", "kundendokumente.hochladen", s.removeClientPhoto)
}
