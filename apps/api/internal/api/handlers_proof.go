package api

import (
	"encoding/base64"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/pdf"
)

// invoiceProofPDF renders the Leistungsnachweis for the visits an invoice bills.
func (s *Server) invoiceProofPDF(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid invoice id")
		return
	}
	inv, err := scanInvoice(s.q(r).QueryRow(r.Context(), invoiceSelect+" WHERE i.tenant_id=$1 AND i.id=$2", c.TenantID, id))
	if err != nil || hiddenFromClient(c, inv) {
		fail(w, http.StatusNotFound, "invoice not found")
		return
	}
	body, err := s.env(r).invoiceDocument(inv, docProof)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not render pdf")
		return
	}
	writePDF(w, documentName(inv, docProof), body)
}

// clientProofPDF renders the Leistungsnachweis of a client's completed visits
// in one month (?month=YYYY-MM).
func (s *Server) clientProofPDF(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid client id")
		return
	}
	insured, payer, err := s.env(r).clientInsured(id)
	if err != nil || (ownOnly(c, "leistungsnachweise.lesen") && c.ClientID != id) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	month := r.URL.Query().Get("month")
	start, err := time.ParseInLocation("2006-01", month, time.Local)
	if err != nil {
		fail(w, http.StatusBadRequest, "month must be YYYY-MM")
		return
	}
	end := start.AddDate(0, 1, 0)
	visits, err := s.env(r).proofVisits("v.client_id=$2 AND v.planned_start >= $3 AND v.planned_start < $4",
		c.TenantID, id, start, end)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load visits")
		return
	}
	provider, err := s.env(r).letterhead()
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load provider")
		return
	}
	body, err := pdf.ServiceProofPDF(provider, pdf.ServiceProof{
		Insured:   insured,
		PayerName: payer,
		Period:    deDay(start) + " – " + deDay(end.AddDate(0, 0, -1)),
		Visits:    visits,
		From:      start,
		To:        end.AddDate(0, 0, -1),
	})
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not render pdf")
		return
	}
	writePDF(w, "Leistungsnachweis_"+month, body)
}

// proofVisits loads the completed visits and the outages matching cond, where
// $1 is the tenant. An outage stands on the day it was planned for.
func (e actionEnv) proofVisits(cond string, args ...any) ([]pdf.ProofVisit, error) {
	rows, err := e.Q.Query(e.Ctx, `
		SELECT COALESCE(v.actual_start, v.planned_start), COALESCE(v.actual_end, v.planned_end), s.name,
		       e.first_name || ' ' || e.last_name, v.signature_data,
		       v.manual_entry, v.correction_reason <> '', v.status='cancelled', v.staffing_pair_key IS NOT NULL,
		       COALESCE(v.staffing_pair_key::text, ''), s.category
		FROM visits v
		JOIN service_types s ON s.id=v.service_type_id
		JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND ((v.status='completed' AND v.actual_start IS NOT NULL AND v.actual_end IS NOT NULL)
		                          OR (`+outageVisit+`))
		  AND `+cond+`
		ORDER BY COALESCE(v.actual_start, v.planned_start)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	visits := make([]pdf.ProofVisit, 0, 32)
	for rows.Next() {
		var (
			start, end time.Time
			v          pdf.ProofVisit
			signature  string
		)
		if err := rows.Scan(&start, &end, &v.Service, &v.Employee, &signature, &v.Manual, &v.Corrected, &v.Outage, &v.DoubleStaffed, &v.PairKey, &v.Category); err != nil {
			return nil, err
		}
		start, end = start.In(time.Local), end.In(time.Local)
		v.Date, v.Start, v.End = deDay(start), start.Format("15:04"), end.Format("15:04")
		v.Minutes = int(math.Round(end.Sub(start).Minutes()))
		if v.Outage {
			v.Start, v.End, v.Minutes = "–", "–", outageMinutes
		}
		v.Signature = signaturePNG(signature)
		visits = append(visits, v)
	}
	return visits, rows.Err()
}

// signaturePNG decodes the data URL the field app sends at check-out. Data it
// cannot decode is passed on as is, so the document says it is unreadable
// rather than unsigned.
func signaturePNG(dataURL string) []byte {
	if dataURL == "" {
		return nil
	}
	_, payload, _ := strings.Cut(dataURL, ",")
	png, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return []byte(dataURL)
	}
	return png
}
