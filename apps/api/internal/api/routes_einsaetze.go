package api

func (s *Server) einsaetzeRoutes(m moduleRouter) {
	m.get("/visits", "", s.listVisits)
	m.get("/visits/{id}", "", s.getVisit)
	m.post("/visits/{id}/substitute", "einsaetze.umplanen", s.substituteVisit)
	m.put("/visits/{id}/reschedule", "einsaetze.umplanen", s.rescheduleVisit)
	m.post("/visits/{id}/checkin", "", s.idempotent(s.checkIn))
	m.post("/visits/{id}/checkout", "", s.idempotent(s.checkOut))
	m.get("/visits/{id}/attachments", "anhaenge.lesen", s.listAttachments)
	m.post("/visits/{id}/attachments", "anhaenge.hochladen", s.idempotent(s.uploadAttachment))
	m.get("/visits/{id}/attachments/{attachmentId}", "anhaenge.lesen", s.downloadAttachment)

	m.get("/clients/{id}/proof.pdf", "leistungsnachweise.lesen", s.clientProofPDF)
}
