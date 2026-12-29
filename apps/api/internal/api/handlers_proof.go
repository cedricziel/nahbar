package api

import (
	"encoding/base64"
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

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
	e := s.env(r)
	if !s.clientExists(r, id) || (ownOnly(c, "leistungsnachweise.lesen") && c.ClientID != id) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	month := r.URL.Query().Get("month")
	start, err := time.ParseInLocation("2006-01", month, time.Local)
	if err != nil {
		fail(w, http.StatusBadRequest, "month must be YYYY-MM")
		return
	}
	insured, _, err := e.clientInsured(id, lastOfMonth(start))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load client")
		return
	}
	provider, err := e.letterhead()
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load provider")
		return
	}
	body, err := e.monthProofPDF(provider, insured, id, start)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not render pdf")
		return
	}
	writePDF(w, "Leistungsnachweis_"+month, body)
}

func lastOfMonth(start time.Time) string { return start.AddDate(0, 1, -1).Format(dayLayout) }

// monthProofPDF renders the Leistungsnachweis of a client for the month that
// begins at start.
func (e actionEnv) monthProofPDF(provider pdf.Provider, insured pdf.Insured, clientID string, start time.Time) ([]byte, error) {
	end := start.AddDate(0, 1, 0)
	visits, err := e.proofVisits("v.client_id=$2 AND v.planned_start >= $3 AND v.planned_start < $4",
		e.Claims.TenantID, clientID, start, end)
	if err != nil {
		return nil, err
	}
	proof := pdf.ServiceProof{
		Insured: insured,
		Period:  deDay(start) + " – " + deDay(end.AddDate(0, 0, -1)),
		Visits:  visits,
		From:    start,
		To:      end.AddDate(0, 0, -1),
	}
	if err := e.completeProof(&proof, clientID, "", start); err != nil {
		return nil, err
	}
	return pdf.ServiceProofPDF(provider, proof)
}

// completeProof adds what the Monatsblatt names besides the visits: the
// Kostenträger and how the month was released.
func (e actionEnv) completeProof(proof *pdf.ServiceProof, clientID, invoicePayerID string, month time.Time) error {
	payer, err := e.proofPayer(clientID, invoicePayerID, proof.Insured.InsuranceNumber != "")
	if err != nil {
		return err
	}
	proof.PayerName = payer
	var signed, paper *time.Time
	var entlastung, verhinderung *bool
	err = e.Q.QueryRow(e.Ctx, `SELECT signed_at, paper_at, assignment_entlastung, assignment_verhinderung
		FROM care_proofs WHERE tenant_id=$1 AND client_id=$2 AND month=$3::date`,
		e.Claims.TenantID, clientID, monthStart(month).Format("2006-01-02")).Scan(&signed, &paper, &entlastung, &verhinderung)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if signed != nil {
		proof.MonthSignedOn = signed.In(time.Local)
	}
	proof.Assignments = chosenAssignments(entlastung, verhinderung).printed()
	if paper != nil {
		proof.PaperNoteOn = paper.In(time.Local)
	}
	return nil
}

// proofPayer names the Kostenträger on a Leistungsnachweis: the client's
// Pflegekasse or private insurer, also when the month is billed privately;
// otherwise the payer of the invoice. "Selbstzahler" stands only for a client
// who has no insurer and no insurance number.
func (e actionEnv) proofPayer(clientID, invoicePayerID string, insured bool) (string, error) {
	rows, err := e.Q.Query(e.Ctx, `
		SELECT p.name, p.type FROM payers p
		WHERE p.tenant_id=$1 AND (p.id=(SELECT payer_id FROM clients WHERE tenant_id=$1 AND id=$2) OR p.id=NULLIF($3,'')::uuid)
		ORDER BY p.id=NULLIF($3,'')::uuid`, e.Claims.TenantID, clientID, invoicePayerID)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	name := ""
	for rows.Next() {
		var n, kind string
		if err := rows.Scan(&n, &kind); err != nil {
			return "", err
		}
		switch kind {
		case "pflegekasse", "private_insurance":
			return n, nil
		case "self_payer":
			if insured {
				continue
			}
		}
		if name == "" {
			name = n
		}
	}
	return name, rows.Err()
}

// visitBilledPrivately says whether the recipient of a visit is the client
// herself: the invoice that bills it, else the billing mode of the client.
// Used where the visits are joined with their client (c), invoice (i) and the
// invoice's payer (ip).
const visitBilledPrivately = `CASE WHEN v.invoice_id IS NOT NULL THEN (i.payer_id IS NULL OR ip.type='self_payer')
		                 ELSE c.billing_mode='private' END`

// proofVisits loads the completed visits and the outages matching cond, where
// $1 is the tenant. An outage stands on the day it was planned for.
func (e actionEnv) proofVisits(cond string, args ...any) ([]pdf.ProofVisit, error) {
	rows, err := e.Q.Query(e.Ctx, `
		SELECT COALESCE(v.actual_start, v.planned_start), COALESCE(v.actual_end, v.planned_end), s.name,
		       e.first_name || ' ' || e.last_name, v.signature_data,
		       v.manual_entry, v.correction_reason <> '', v.status='cancelled', v.staffing_pair_key IS NOT NULL,
		       COALESCE(v.staffing_pair_key::text, ''), s.category,
		       COALESCE(v.billed_minutes, `+billedMinutes+`)::int,
		       (`+addonCents()+` > 0)::int,
		       `+visitBilledPrivately+`,
		       CASE WHEN `+agreedAddonPrice()+` = `+addonCents()+` AND `+addonCents()+` > 0 THEN COALESCE(ad.name, '') ELSE '' END,
		       CASE WHEN `+agreedAddonPrice()+` = `+addonCents()+` THEN `+addonCents()+` ELSE 0 END
		FROM visits v
		JOIN service_types s ON s.id=v.service_type_id
		LEFT JOIN service_types ad ON ad.tenant_id=s.tenant_id AND ad.id=s.addon_service_type_id
		JOIN employees e ON e.id=v.employee_id
		JOIN clients c ON c.id=v.client_id
		LEFT JOIN invoices i ON i.id=v.invoice_id
		LEFT JOIN payers ip ON ip.id=i.payer_id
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
		if err := rows.Scan(&start, &end, &v.Service, &v.Employee, &signature, &v.Manual, &v.Corrected, &v.Outage, &v.DoubleStaffed, &v.PairKey, &v.Category, &v.BilledMinutes, &v.Travel, &v.Private, &v.AgreedService, &v.AgreedCents); err != nil {
			return nil, err
		}
		start, end = start.In(time.Local), end.In(time.Local)
		v.Date, v.Start, v.End = deDay(start), start.Format("15:04"), end.Format("15:04")
		v.Minutes = int(math.Round(end.Sub(start).Minutes()))
		if v.Outage {
			v.Start, v.End, v.Minutes = "–", "–", v.BilledMinutes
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
