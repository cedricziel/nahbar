package api

func (s *Server) abwesenheitenRoutes(m moduleRouter) {
	m.get("/absences", "", s.listAbsences)
	m.post("/absences", "", s.createAbsence)
	m.get("/absences/balance", "", s.absenceBalance)
	m.get("/absences/{id}/affected-visits", "", s.absenceAffectedVisits)
	m.post("/absences/{id}/cancel", "", s.cancelAbsence)
	m.post("/absences/{id}/approve", "abwesenheiten.freigeben", s.approveAbsence)
	m.post("/absences/{id}/reject", "abwesenheiten.freigeben", s.rejectAbsence)
}
