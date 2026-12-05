package api

func (s *Server) buchhaltungsexportRoutes(m moduleRouter) {
	m.get("/invoices/export", "buchhaltung.exportieren", s.exportInvoices)
	m.get("/invoices/export/settings", "buchhaltung.exportieren", s.getDATEVSettings)
	m.put("/invoices/export/settings", "buchhaltung.einstellen", s.updateDATEVSettings)
}
