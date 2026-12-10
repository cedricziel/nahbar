package api

func (s *Server) einsaetzeRoutes(m moduleRouter) {
	m.get("/visits", "", s.listVisits)
	m.get("/visits/{id}", "", s.getVisit)
	m.post("/visits", "einsaetze.korrigieren", s.addVisitAfterTheFact)
	m.post("/visits/{id}/cancel", "einsaetze.korrigieren", s.cancelVisit)
	m.put("/visits/{id}/actual-times", "einsaetze.korrigieren", s.correctVisitTimes)
	m.post("/visits/{id}/substitute", "einsaetze.umplanen", s.substituteVisit)
	m.get("/visits/{id}/substitute-suggestions", "einsaetze.umplanen", s.substituteSuggestions)
	m.post("/visits/{id}/client-informed", "einsaetze.umplanen", s.markClientInformed)
	m.put("/visits/{id}/hint", "einsaetze.hinweisen", s.updateVisitHint)
	m.put("/visits/{id}/reschedule", "einsaetze.umplanen", s.rescheduleVisit)
	m.post("/visits/{id}/resolve-unplanned", "einsaetze.umplanen", s.resolveUnplanned)
	m.post("/visits/{id}/second-employee", "einsaetze.umplanen", s.addSecondEmployeeToVisit)
	m.post("/visits/{id}/checkin", "", s.idempotent(s.checkIn))
	m.post("/visits/{id}/checkout", "", s.idempotent(s.checkOut))
	m.put("/visits/{id}/notes", "einsaetze.durchfuehren", s.idempotent(s.updateVisitNotes))
	m.get("/visits/{id}/attachments", "anhaenge.lesen", s.listAttachments)
	m.post("/visits/{id}/attachments", "anhaenge.hochladen", s.idempotent(s.uploadAttachment))
	m.get("/visits/{id}/attachments/{attachmentId}", "anhaenge.lesen", s.downloadAttachment)

	m.get("/work-days", "einsaetze.lesen", s.listWorkDays)
	m.post("/work-days/start", "einsaetze.durchfuehren", s.idempotent(s.startWorkDay))
	m.post("/work-days/{id}/end", "einsaetze.durchfuehren", s.idempotent(s.endWorkDay))
	m.put("/work-days/{id}", "arbeitszeit.korrigieren", s.correctWorkDay)

	m.get("/clients/{id}/proof.pdf", "leistungsnachweise.lesen", s.clientProofPDF)

	m.post("/visits/{id}/client-signature", "leistungsnachweise.lesen", s.signVisitAsClient)
	m.get("/clients/{id}/care-proof", "", s.getCareProof)
	m.post("/clients/{id}/care-proof/signature", "leistungsnachweise.lesen", s.signCareProof)
	m.put("/clients/{id}/care-proof/paper", "leistungen.freigeben", s.notePaperSignature)
	m.delete("/clients/{id}/care-proof/paper", "leistungen.freigeben", s.withdrawPaperSignature)
	m.get("/care-proofs", "leistungen.freigeben", s.listCareProofs)
	m.get("/care-proofs/overview", "leistungen.freigeben", s.careProofOverview)
	m.post("/care-proofs/release", "leistungen.freigeben", s.releaseMonth)

	m.get("/visit-review", "leistungen.freigeben", s.listVisitReview)
	m.post("/visit-review/release", "leistungen.freigeben", s.releaseVisits)
	m.post("/visits/{id}/review", "leistungen.freigeben", s.reviewVisit)
	m.put("/visits/{id}/review-times", "leistungen.freigeben", s.correctReviewedTimes)
}
