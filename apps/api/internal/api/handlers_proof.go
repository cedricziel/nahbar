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
	if err != nil || (c.Role == "client" && c.ClientID != inv.ClientID) {
		fail(w, http.StatusNotFound, "invoice not found")
		return
	}
	visits, err := s.proofVisits(r, "v.invoice_id=$2", c.TenantID, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load visits")
		return
	}
	proof := pdf.ServiceProof{
		PayerName:     inv.PayerName,
		Period:        deDate(inv.PeriodStart) + " – " + deDate(inv.PeriodEnd),
		InvoiceNumber: inv.Number,
		Visits:        visits,
	}
	name := "Leistungsnachweis"
	if inv.Number != "" {
		name += "_" + inv.Number
	}
	s.writeProof(w, r, inv.ClientID, proof, name)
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
	if c.Role == "client" && c.ClientID != id {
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
	visits, err := s.proofVisits(r, "v.client_id=$2 AND v.planned_start >= $3 AND v.planned_start < $4",
		c.TenantID, id, start, end)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load visits")
		return
	}
	proof := pdf.ServiceProof{
		Period: deDay(start) + " – " + deDay(end.AddDate(0, 0, -1)),
		Visits: visits,
	}
	s.writeProof(w, r, id, proof, "Leistungsnachweis_"+month)
}

// writeProof fills in the letterhead and the insured client and sends the
// PDF. The payer defaults to the one on file.
func (s *Server) writeProof(w http.ResponseWriter, r *http.Request, clientID string, proof pdf.ServiceProof, filename string) {
	tenantID := claimsFrom(r.Context()).TenantID
	insured, payer, err := s.clientInsured(r, tenantID, clientID)
	if err != nil {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	proof.Insured = insured
	if proof.PayerName == "" {
		proof.PayerName = payer
	}
	provider, err := s.letterhead(r, tenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load provider")
		return
	}
	body, err := pdf.ServiceProofPDF(provider, proof)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not render pdf")
		return
	}
	writePDF(w, filename, body)
}

// proofVisits loads the completed visits matching cond, where $1 is the tenant.
func (s *Server) proofVisits(r *http.Request, cond string, args ...any) ([]pdf.ProofVisit, error) {
	rows, err := s.q(r).Query(r.Context(), `
		SELECT v.actual_start, v.actual_end, s.name, e.first_name || ' ' || e.last_name, v.signature_data
		FROM visits v
		JOIN service_types s ON s.id=v.service_type_id
		JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.status='completed'
		  AND v.actual_start IS NOT NULL AND v.actual_end IS NOT NULL AND `+cond+`
		ORDER BY v.actual_start`, args...)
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
		if err := rows.Scan(&start, &end, &v.Service, &v.Employee, &signature); err != nil {
			return nil, err
		}
		start, end = start.In(time.Local), end.In(time.Local)
		v.Date, v.Start, v.End = deDay(start), start.Format("15:04"), end.Format("15:04")
		v.Minutes = int(math.Round(end.Sub(start).Minutes()))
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
