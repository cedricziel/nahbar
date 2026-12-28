package api

func (s *Server) fahrtkostenRoutes(m moduleRouter) {
	m.get("/mileage-rates", "", s.listMileageRates)
	m.post("/mileage-rates", "kilometersaetze.festlegen", s.setMileageRate)

	m.get("/trips", "", s.listTrips)
	m.post("/visits/{id}/shopping-trips", "", s.idempotent(s.addShoppingTrip))
	m.post("/trips/{id}/correct", "fahrten.korrigieren", s.correctTrip)
	m.post("/trips/{id}/discard", "fahrten.korrigieren", s.discardTrip)
	m.get("/trips/{id}/corrections", "", s.tripCorrections)

	m.get("/travel-statements", "", s.listTravelStatements)
	m.post("/travel-statements/generate", "fahrtkostenabrechnungen.erstellen", s.generateTravelStatement)
	m.post("/travel-statements/{id}/submit", "", s.submitTravelStatement)
	m.post("/travel-statements/{id}/sign", "", s.idempotent(s.signTravelStatement))
	m.post("/travel-statements/{id}/approve", "fahrtkostenabrechnungen.freigeben", s.approveTravelStatement)
	m.post("/travel-statements/{id}/reject", "fahrtkostenabrechnungen.freigeben", s.rejectTravelStatement)
	m.get("/travel-statements/{id}/export.csv", "", s.exportTravelStatementCSV)
	m.get("/travel-statements/{id}/export.pdf", "", s.exportTravelStatementPDF)
	m.get("/travel-statements/export.csv", "fahrtkostenabrechnungen.exportieren", s.exportPayrollCSV)
}
