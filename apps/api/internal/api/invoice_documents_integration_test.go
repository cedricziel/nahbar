package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"testing"

	"matthias/api/internal/pdf"
	"matthias/api/internal/pdf/pdftest"
)

func (e *itEnv) pdfBytes(t *testing.T, path, token string) []byte {
	t.Helper()
	rec := e.raw(http.MethodGet, path, token)
	if rec.Code != 200 {
		t.Fatalf("GET %s: %d %s", path, rec.Code, rec.Body.String())
	}
	return rec.Body.Bytes()
}

// moveEverything changes every address and the bank account an invoice prints.
func (e *itEnv) moveEverything(t *testing.T, fx tenantFx) {
	t.Helper()
	e.exec(t, `UPDATE clients SET street='Neue Allee 99', zip='50667', city='Köln' WHERE id=$1`, fx.ClientID)
	e.exec(t, `UPDATE payers SET street='Kassenweg 77', zip='50667', city='Köln' WHERE id=$1`, fx.PayerID)
	e.exec(t, `UPDATE tenants SET iban='DE02120300000000202051' WHERE id=$1`, fx.ID)
}

func documentOf(t *testing.T, inv map[string]any, kind string) map[string]any {
	t.Helper()
	docs, _ := inv["documents"].([]any)
	for _, raw := range docs {
		if d := raw.(map[string]any); d["kind"] == kind {
			return d
		}
	}
	t.Fatalf("invoice %v has no %s document: %v", inv["id"], kind, inv["documents"])
	return nil
}

func hexSHA256(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// Story: festgeschriebene-rechnungen: Ausstellen schreibt fest
// Story: festgeschriebene-rechnungen: Storno schreibt die Stornorechnung fest
// Story: festgeschriebene-rechnungen: Umzug nach dem Ausstellen
// Story: festgeschriebene-rechnungen: Entwurf zeigt aktuelle Daten
func TestIssuedInvoiceDocumentsStayUnchangedAfterMasterDataChanges(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET street='Alte Gasse 1', zip='40213', city='Düsseldorf' WHERE id=$1`, fx.ClientID)
	e.exec(t, `UPDATE payers SET street='Kassenplatz 1', zip='40213', city='Düsseldorf' WHERE id=$1`, fx.PayerID)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
	pdfPath, proofPath := "/api/v1/invoices/"+id+"/pdf", "/api/v1/invoices/"+id+"/proof.pdf"
	issuedPDF, issuedProof := e.pdfBytes(t, pdfPath, office), e.pdfBytes(t, proofPath, office)

	e.moveEverything(t, fx)
	e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 1, 0), 60)
	draft := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office,
		map[string]string{"clientId": fx.ClientID, "periodStart": "2026-04-01", "periodEnd": "2026-04-30"})

	if got := e.pdfBytes(t, pdfPath, office); !bytes.Equal(got, issuedPDF) {
		t.Errorf("invoice PDF changed after the master data changed:\n%s", pdftest.Text(got))
	}
	if got := e.pdfBytes(t, proofPath, office); !bytes.Equal(got, issuedProof) {
		t.Error("Leistungsnachweis changed after the master data changed")
	}
	if text := pdftest.Text(issuedPDF); !strings.Contains(text, "Kassenplatz 1") {
		t.Errorf("issued PDF lacks the address at issue time:\n%s", text)
	}
	if text := e.pdfText(t, "/api/v1/invoices/"+draft["id"].(string)+"/pdf", office); !strings.Contains(text, "Kassenweg 77") {
		t.Errorf("draft PDF does not show the new address:\n%s", text)
	}

	detail := e.expect(t, 200, "GET", "/api/v1/invoices/"+id, office, nil)
	if doc := documentOf(t, detail, "invoice"); doc["sha256"] != hexSHA256(issuedPDF) || doc["backfilled"] != false {
		t.Errorf("invoice document %v, want sha256 %s", doc, hexSHA256(issuedPDF))
	}
	if doc := documentOf(t, detail, "proof"); doc["sha256"] != hexSHA256(issuedProof) {
		t.Errorf("proof document %v, want sha256 %s", doc, hexSHA256(issuedProof))
	}
	if got := e.scalar(t, `SELECT after->>'invoiceSha256' FROM audit_log WHERE tenant_id=$1 AND entity_id=$2 AND action='issue'`,
		fx.ID, id); got != hexSHA256(issuedPDF) {
		t.Errorf("issue audit carries hash %q, want %s", got, hexSHA256(issuedPDF))
	}

	// Paying and cancelling keep the documents of the original.
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/pay", office, nil)
	credit := e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/cancel", office, map[string]string{"reason": "Fehler"})
	if got := e.pdfBytes(t, pdfPath, office); !bytes.Equal(got, issuedPDF) {
		t.Error("invoice PDF changed after the cancellation")
	}
	if got := e.pdfBytes(t, proofPath, office); !bytes.Equal(got, issuedProof) {
		t.Error("Leistungsnachweis changed after the cancellation released the visits")
	}
	creditID := credit["id"].(string)
	creditPDF := e.pdfBytes(t, "/api/v1/invoices/"+creditID+"/pdf", office)
	creditDetail := e.expect(t, 200, "GET", "/api/v1/invoices/"+creditID, office, nil)
	if doc := documentOf(t, creditDetail, "invoice"); doc["sha256"] != hexSHA256(creditPDF) {
		t.Errorf("credit note document %v, want sha256 %s", doc, hexSHA256(creditPDF))
	}
}

// Story: festgeschriebene-rechnungen: Ändern wird abgewiesen
// Story: festgeschriebene-rechnungen: Löschen vor Fristablauf wird abgewiesen
func TestInvoiceDocumentsCannotBeChangedOrDeleted(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
	ctx := context.Background()

	for _, sql := range []string{
		`UPDATE invoice_documents SET data='x' WHERE invoice_id=$1`,
		`UPDATE invoice_documents SET sha256='0' WHERE invoice_id=$1`,
		`DELETE FROM invoice_documents WHERE invoice_id=$1`,
	} {
		if _, err := e.owner.Exec(ctx, sql, id); err == nil {
			t.Errorf("owner could run %q", sql)
		}
		tx, err := e.app.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, fx.ID)
		if _, err := tx.Exec(ctx, sql, id); err == nil {
			t.Errorf("app role could run %q", sql)
		}
		_ = tx.Rollback(ctx)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM invoice_documents WHERE invoice_id=$1`, id); n != "2" {
		t.Fatalf("%s documents left, want 2", n)
	}
}

// Story: festgeschriebene-rechnungen: Altbestand
func TestBackfillFreezesInvoicesIssuedBefore(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	// Issued the way it was before documents were frozen.
	e.exec(t, `UPDATE invoices SET status='issued', number='RE-2020-0001', issued_at='2020-04-01', due_date='2020-04-15' WHERE id=$1`, id)
	cancelled := e.overdueInvoice(t, fx, "cancelled", 3000, 0)

	if _, err := BackfillInvoiceDocuments(context.Background(), e.app); err != nil {
		t.Fatal(err)
	}
	detail := e.expect(t, 200, "GET", "/api/v1/invoices/"+id, office, nil)
	if doc := documentOf(t, detail, "invoice"); doc["backfilled"] != true || doc["retainUntil"] != "2030-12-31" {
		t.Errorf("backfilled invoice document %v", doc)
	}
	documentOf(t, detail, "proof")
	if docs := e.expect(t, 200, "GET", "/api/v1/invoices/"+cancelled, office, nil)["documents"].([]any); len(docs) != 1 {
		t.Errorf("cancelled invoice has documents %v, want the invoice only", docs)
	}

	before := e.scalar(t, `SELECT count(*)::text FROM invoice_documents WHERE tenant_id=$1`, fx.ID)
	if _, err := BackfillInvoiceDocuments(context.Background(), e.app); err != nil {
		t.Fatal(err)
	}
	if after := e.scalar(t, `SELECT count(*)::text FROM invoice_documents WHERE tenant_id=$1`, fx.ID); after != before {
		t.Errorf("second run changed the count from %s to %s", before, after)
	}
}

// Story: vertragsgrundlage-rechnung: Festgeschriebene Rechnung bleibt
func TestFrozenInvoiceWithoutContractBasisIsServedByteEqual(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)

	// An invoice issued before the change froze a PDF without the line. The
	// document trigger forbids changing a frozen row, so the test swaps it
	// with the triggers off.
	legacy, err := pdf.InvoicePDF(pdf.Provider{Name: "Altbestand"}, pdf.Recipient{Name: "Kasse"}, pdf.Invoice{Number: "RE-ALT", Status: "issued"})
	if err != nil {
		t.Fatal(err)
	}
	e.exec(t, `ALTER TABLE invoice_documents DISABLE TRIGGER USER`)
	defer e.exec(t, `ALTER TABLE invoice_documents ENABLE TRIGGER USER`)
	e.exec(t, `UPDATE invoice_documents SET data=$2 WHERE invoice_id=$1 AND kind='invoice'`, id, legacy)

	got := e.pdfBytes(t, "/api/v1/invoices/"+id+"/pdf", office)
	if !bytes.Equal(got, legacy) {
		t.Errorf("the frozen invoice was rendered anew:\n%s", pdftest.Text(got))
	}
	if strings.Contains(pdftest.Text(got), "Vertragsgrundlage") {
		t.Error("the legacy document was expected to have no Vertragsgrundlage line")
	}

	// A rendering of today's data does carry the line, so the equality above
	// is the frozen document and not a coincidence.
	e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 1, 0), 60)
	draft := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office,
		map[string]string{"clientId": fx.ClientID, "periodStart": "2026-04-01", "periodEnd": "2026-04-30"})
	if text := e.pdfText(t, "/api/v1/invoices/"+draft["id"].(string)+"/pdf", office); !strings.Contains(text, "Vertragsgrundlage: § 45b SGB XI") {
		t.Errorf("a new invoice names no Vertragsgrundlage\n%s", text)
	}
}
