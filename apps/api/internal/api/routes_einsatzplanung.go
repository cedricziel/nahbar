package api

func (s *Server) einsatzplanungRoutes(m moduleRouter) {
	m.get("/schedule", "dienstplan.lesen", s.schedule)
	m.post("/schedule/publish", "dienstplan.bearbeiten", s.publishSchedule)
	m.get("/assignments", "dienstplan.lesen", s.listAssignments)
	m.post("/assignments", "dienstplan.bearbeiten", s.createAssignment)
	m.post("/import/assignments/preview", "dienstplan.bearbeiten", s.importPreviewHandler("assignments"))
	m.post("/import/assignments", "dienstplan.bearbeiten", s.importRunHandler("assignments"))
	m.put("/assignments/{id}", "dienstplan.bearbeiten", s.updateAssignment)
	m.delete("/assignments/{id}", "dienstplan.bearbeiten", s.deleteAssignment)
	m.post("/assignments/{id}/split", "dienstplan.bearbeiten", s.splitAssignment)
	m.get("/clients/{id}/absences", "dienstplan.bearbeiten", s.listClientAbsences)
	m.post("/clients/{id}/absences", "dienstplan.bearbeiten", s.createClientAbsence)
	m.put("/clients/{id}/absences/{absenceId}", "dienstplan.bearbeiten", s.updateClientAbsence)
	m.delete("/clients/{id}/absences/{absenceId}", "dienstplan.bearbeiten", s.deleteClientAbsence)
	m.put("/clients/{id}/care-demand", "dienstplan.bearbeiten", s.putCareDemand)
	m.get("/clients/{id}/care-demand/candidates", "dienstplan.bearbeiten", s.careCandidates)
	m.post("/clients/{id}/care-demand/series", "dienstplan.bearbeiten", s.createCareSeries)
	m.get("/care-demand/open", "dienstplan.lesen", s.openCareDemand)
	m.get("/utilization", "dienstplan.lesen", s.utilization)
	m.get("/utilization/{id}", "dienstplan.lesen", s.utilizationDrilldown)
}
