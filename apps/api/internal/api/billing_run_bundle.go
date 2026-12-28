package api

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"matthias/api/internal/pdf"
)

var germanMonths = [...]string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August",
	"September", "Oktober", "November", "Dezember"}

func (m billingMonth) german() string {
	return fmt.Sprintf("%s %d", germanMonths[m.Start.Month()-1], m.Start.Year())
}

// bundleDocument is one file of a payer's bundle.
type bundleDocument struct {
	Name string
	pdf.Part
}

var unsafeFilename = regexp.MustCompile(`[^A-Za-z0-9-]+`)

// billingBundle serves the issued and paid invoices of a month to one payer
// (or to the self-payers) as one PDF or as a ZIP: a cover sheet, then per
// invoice the invoice, its Leistungsnachweis and the client's latest
// Abtretungserklärung.
func (s *Server) billingBundle(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	m, ok := parseBillingMonth(q.Get("month"))
	if !ok {
		fail(w, http.StatusBadRequest, "month must be YYYY-MM")
		return
	}
	format := q.Get("format")
	if format == "" {
		format = "pdf"
	}
	if format != "pdf" && format != "zip" {
		fail(w, http.StatusBadRequest, "format must be pdf or zip")
		return
	}
	payer := q.Get("payer")
	if payer != privatePayer && !mustUUID(payer) {
		fail(w, http.StatusBadRequest, "payer must be a payer id or private")
		return
	}
	e := s.env(r)
	to := pdf.Recipient{Name: selfPayerName}
	if payer != privatePayer {
		var err error
		if to, err = e.payerRecipient(payer); err != nil {
			fail(w, http.StatusNotFound, "payer not found")
			return
		}
	}
	invoices, err := e.bundleInvoices(m, payer)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load invoices")
		return
	}
	if len(invoices) == 0 {
		fail(w, http.StatusNotFound, "no issued invoices for this payer and month")
		return
	}
	docs, err := e.bundleDocuments(m, to, invoices)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not render pdf")
		return
	}
	filename := "Sammelabrechnung_" + m.Key + "_" + strings.Trim(unsafeFilename.ReplaceAllString(to.Name, "_"), "_")
	if format == "zip" {
		body, err := zipDocuments(docs)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not write archive")
			return
		}
		serveStoredFile(w, "application/zip", filename+".zip", body)
		return
	}
	parts := make([]pdf.Part, len(docs))
	for i, d := range docs {
		parts[i] = d.Part
	}
	body, err := pdf.Bundle(parts)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not render pdf")
		return
	}
	serveStoredFile(w, "application/pdf", filename+".pdf", body)
}

func (e actionEnv) bundleInvoices(m billingMonth, payer string) ([]Invoice, error) {
	var payerID *string
	if payer != privatePayer {
		payerID = &payer
	}
	rows, err := e.Q.Query(e.Ctx, invoiceSelect+`
		WHERE i.tenant_id=$1 AND i.status IN ('issued','paid') AND i.cancels_invoice_id IS NULL
		  AND i.period_start BETWEEN $2 AND $3 AND i.payer_id IS NOT DISTINCT FROM $4::uuid
		ORDER BY c.last_name, c.first_name, i.number`, e.Claims.TenantID, m.Start, m.End, payerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Invoice
	for rows.Next() {
		inv, err := scanInvoice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, rows.Err()
}

func (e actionEnv) bundleDocuments(m billingMonth, to pdf.Recipient, invoices []Invoice) ([]bundleDocument, error) {
	provider, err := e.letterhead()
	if err != nil {
		return nil, err
	}
	assignments, err := e.latestAssignments(invoices)
	if err != nil {
		return nil, err
	}
	cover := pdf.BillingCover{Payer: to, Period: m.german()}
	var docs []bundleDocument
	for i, inv := range invoices {
		prefix := fmt.Sprintf("%02d_%s_", i+1, inv.Number)
		// Issued invoices come as frozen when they were issued.
		invoicePDF, err := e.invoiceDocument(inv, docInvoice)
		if err != nil {
			return nil, err
		}
		proofPDF, err := e.invoiceDocument(inv, docProof)
		if err != nil {
			return nil, err
		}
		insured, _, err := e.clientInsured(inv.ClientID)
		if err != nil {
			return nil, err
		}
		cover.Items = append(cover.Items, pdf.CoverItem{Number: inv.Number, Client: inv.ClientName,
			InsuranceNumber: insured.InsuranceNumber, AmountCents: inv.TotalCents})
		docs = append(docs,
			bundleDocument{prefix + "Rechnung.pdf", pdf.Part{Title: "Rechnung " + inv.Number, ContentType: "application/pdf", Data: invoicePDF}},
			bundleDocument{prefix + "Leistungsnachweis.pdf", pdf.Part{Title: "Leistungsnachweis " + inv.Number, ContentType: "application/pdf", Data: proofPDF}})
		if a, ok := assignments[inv.ClientID]; ok {
			a.Title = "Abtretungserklärung " + inv.ClientName
			docs = append(docs, bundleDocument{prefix + "Abtretungserklaerung" + documentExtension(a.ContentType), a})
		}
	}
	coverPDF, err := pdf.BillingCoverPDF(provider, cover)
	if err != nil {
		return nil, err
	}
	return slices.Insert(docs, 0, bundleDocument{"00_Deckblatt.pdf", pdf.Part{Title: "Deckblatt", ContentType: "application/pdf", Data: coverPDF}}), nil
}

func documentExtension(contentType string) string {
	if i := slices.IndexFunc(documentTypes, func(t fileType) bool { return t.contentType == contentType }); i >= 0 {
		return documentTypes[i].extension
	}
	return ""
}

// latestAssignments loads each client's newest Abtretungserklärung for
// § 45b, if the caller may read client documents.
func (e actionEnv) latestAssignments(invoices []Invoice) (map[string]pdf.Part, error) {
	c := e.Claims
	out := map[string]pdf.Part{}
	if !c.moduleActive("kundendokumente") || !can(c, "kundendokumente.lesen") {
		return out, nil
	}
	ids := make([]string, len(invoices))
	for i, inv := range invoices {
		ids[i] = inv.ClientID
	}
	rows, err := e.Q.Query(e.Ctx, `
		SELECT DISTINCT ON (client_id) client_id::text, content_type, data FROM client_documents cd
		WHERE tenant_id=$1 AND kind='abtretung' AND client_id::text = ANY($2)
		  AND NOT EXISTS (SELECT 1 FROM assignment_declarations d WHERE d.tenant_id=$1 AND d.document_id=cd.id AND d.budget<>'entlastung')
		ORDER BY client_id, created_at DESC, id`, c.TenantID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id string
			p  pdf.Part
		)
		if err := rows.Scan(&id, &p.ContentType, &p.Data); err != nil {
			return nil, err
		}
		out[id] = p
	}
	return out, rows.Err()
}

func zipDocuments(docs []bundleDocument) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, d := range docs {
		// PDFs and scans are compressed already.
		f, err := zw.CreateHeader(&zip.FileHeader{Name: d.Name, Method: zip.Store})
		if err != nil {
			return nil, err
		}
		if _, err := f.Write(d.Data); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
