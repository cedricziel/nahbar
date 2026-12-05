package api

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// Kinds of frozen invoice documents.
const (
	docInvoice = "invoice"
	docProof   = "proof"
)

// InvoiceDocument describes a PDF frozen when its invoice was issued. The
// bytes are served by the PDF endpoints; SHA256 lets an auditor check them.
type InvoiceDocument struct {
	Kind        string    `json:"kind"`
	Filename    string    `json:"filename"`
	SizeBytes   int       `json:"sizeBytes"`
	SHA256      string    `json:"sha256"`
	Backfilled  bool      `json:"backfilled"`
	RetainUntil string    `json:"retainUntil"`
	CreatedAt   time.Time `json:"createdAt"`
}

// documentName is the file name of an invoice document without extension.
func documentName(inv Invoice, kind string) string {
	switch {
	case kind == docProof && inv.Number == "":
		return "Leistungsnachweis"
	case kind == docProof:
		return "Leistungsnachweis_" + inv.Number
	case inv.Number == "":
		return "Rechnungsentwurf"
	}
	return "Rechnung_" + inv.Number
}

func (e actionEnv) render(inv Invoice, kind string) ([]byte, error) {
	if kind == docProof {
		return e.renderProof(inv)
	}
	return e.renderInvoice(inv)
}

// freezeDocuments renders the given documents of an issued invoice and stores
// them for good. It returns the checksum per kind; a kind already frozen is
// left as it is and missing from the result.
func (e actionEnv) freezeDocuments(id string, backfilled bool, kinds ...string) (map[string]string, error) {
	inv, err := scanInvoice(e.Q.QueryRow(e.Ctx, invoiceSelect+" WHERE i.tenant_id=$1 AND i.id=$2", e.Claims.TenantID, id))
	if err != nil {
		return nil, err
	}
	sums := make(map[string]string, len(kinds))
	for _, kind := range kinds {
		body, err := e.render(inv, kind)
		if err != nil {
			return nil, err
		}
		var sum string
		err = e.Q.QueryRow(e.Ctx, `
			INSERT INTO invoice_documents (tenant_id, invoice_id, kind, filename, data, backfilled)
			VALUES ($1,$2,$3,$4,$5,$6)
			ON CONFLICT (tenant_id, invoice_id, kind) DO NOTHING
			RETURNING sha256`,
			e.Claims.TenantID, id, kind, documentName(inv, kind)+".pdf", body, backfilled).Scan(&sum)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		sums[kind] = sum
	}
	return sums, nil
}

// invoiceDocument returns the frozen document of an issued invoice, or renders
// it from the current data for drafts and invoices issued without one.
func (e actionEnv) invoiceDocument(inv Invoice, kind string) ([]byte, error) {
	if inv.Status != "draft" {
		var body []byte
		err := e.Q.QueryRow(e.Ctx, `SELECT data FROM invoice_documents WHERE tenant_id=$1 AND invoice_id=$2 AND kind=$3`,
			e.Claims.TenantID, inv.ID, kind).Scan(&body)
		if err == nil {
			return body, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	return e.render(inv, kind)
}

func (e actionEnv) invoiceDocuments(id string) ([]InvoiceDocument, error) {
	rows, err := e.Q.Query(e.Ctx, `
		SELECT kind, filename, size_bytes, sha256, backfilled, to_char(retain_until,'YYYY-MM-DD'), created_at
		FROM invoice_documents WHERE tenant_id=$1 AND invoice_id=$2 ORDER BY kind`, e.Claims.TenantID, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var docs []InvoiceDocument
	for rows.Next() {
		var d InvoiceDocument
		if err := rows.Scan(&d.Kind, &d.Filename, &d.SizeBytes, &d.SHA256, &d.Backfilled, &d.RetainUntil, &d.CreatedAt); err != nil {
			return nil, err
		}
		docs = append(docs, d)
	}
	return docs, rows.Err()
}
