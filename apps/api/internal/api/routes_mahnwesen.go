package api

func (s *Server) mahnwesenRoutes(m moduleRouter) {
	m.get("/dunning", "mahnungen.lesen", s.listDunning)
	m.put("/dunning/fees", "mahnwesen.einstellen", s.updateDunningFees)
	m.get("/invoices/{id}/dunning", "mahnungen.lesen", s.listInvoiceDunning)
	m.post("/invoices/{id}/dunning", "mahnungen.erstellen", s.escalateDunning)
	m.get("/invoices/{id}/dunning/{level}/pdf", "mahnungen.lesen", s.dunningLetterPDF)
}
