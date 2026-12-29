package api

import (
	"net/http"
	"time"

	"matthias/api/internal/pdf"
)

// ProofCounts says how many clients with visits in a month signed it digitally
// and how many did not. A signature on paper counts as missing here.
type ProofCounts struct {
	Signed   int `json:"signed"`
	Unsigned int `json:"unsigned"`
}

// signedProofs lists the service proofs of the month that carry the client's
// digital signature, by client name, and counts the others.
func (e actionEnv) signedProofs(month time.Time) ([]CareProof, ProofCounts, error) {
	proofs, err := e.careProofs(month, "", "")
	if err != nil {
		return nil, ProofCounts{}, err
	}
	var (
		signed []CareProof
		counts ProofCounts
	)
	for _, p := range proofs {
		switch {
		case p.VisitCount == 0:
		case p.SignedAt == nil:
			counts.Unsigned++
		default:
			counts.Signed++
			signed = append(signed, p)
		}
	}
	return signed, counts, nil
}

// signedProofsPDF serves the digitally signed service proofs of a month
// (?month=YYYY-MM) as one PDF, across all payers and also before any invoice
// is issued.
func (s *Server) signedProofsPDF(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("month")
	month, ok := parseProofMonth(key)
	if !ok {
		fail(w, http.StatusBadRequest, "month must be YYYY-MM")
		return
	}
	e := s.env(r)
	proofs, _, err := e.signedProofs(month)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load service proofs")
		return
	}
	if len(proofs) == 0 {
		fail(w, http.StatusNotFound, "no signed service proofs in this month")
		return
	}
	provider, err := e.letterhead()
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load provider")
		return
	}
	parts := make([]pdf.Part, len(proofs))
	for i, p := range proofs {
		insured, _, err := e.clientInsured(p.ClientID, lastOfMonth(month))
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load service proofs")
			return
		}
		body, err := e.monthProofPDF(provider, insured, p.ClientID, month)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not render pdf")
			return
		}
		parts[i] = pdf.Part{Title: "Leistungsnachweis " + p.ClientName, ContentType: "application/pdf", Data: body}
	}
	body, err := pdf.Bundle(parts)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not render pdf")
		return
	}
	serveStoredFile(w, "application/pdf", "Leistungsnachweise_"+key+".pdf", body)
}
