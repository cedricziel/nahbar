package api

func (s *Server) mahnwesenRoutes(m moduleRouter) {
	m.get("/dunning", "mahnungen.lesen", s.listDunning)
	m.put("/dunning/fees", "mahnwesen.einstellen", s.updateDunningFees)
	m.get("/invoices/{id}/dunning", "mahnungen.lesen", s.listInvoiceDunning)
	m.post("/invoices/{id}/dunning", "mahnungen.erstellen", s.escalateDunning)
	m.put("/invoices/{id}/dunning-block", "mahnungen.erstellen", s.setDunningBlock)
	m.delete("/invoices/{id}/dunning-block", "mahnungen.erstellen", s.clearDunningBlock)
	m.get("/invoices/{id}/dunning/{level}/pdf", "mahnungen.lesen", s.dunningLetterPDF)
}
