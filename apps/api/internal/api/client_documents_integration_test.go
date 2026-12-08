package api

import (
	"bytes"
	"strings"
	"testing"
)

var pdfBytes = append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte{'x'}, 64)...)

// Story: kundenverwaltung: Vertragsdokument hochladen
// Story: kundenverwaltung: Unzulässiges Dokument
// Story: kundenverwaltung: Dokumente nur für Büro und PDL
func TestOfficeStoresAndServesClientDocuments(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	base := "/api/v1/clients/" + fx.ClientID + "/documents"

	status, doc, _ := e.postFile(t, base+"?kind=betreuungsvertrag", office, "", "Vertrag Kunde.pdf", pdfBytes)
	if status != 201 || doc["kind"] != "betreuungsvertrag" || doc["contentType"] != "application/pdf" ||
		doc["filename"] != "Vertrag Kunde.pdf" || doc["sizeBytes"] != float64(len(pdfBytes)) {
		t.Fatalf("upload: %d %v", status, doc)
	}
	if status, scan, _ := e.postFile(t, base+"?kind=abtretung", fx.Tokens["pdl"], "", "scan.jpg", jpegBytes); status != 201 ||
		scan["contentType"] != "image/jpeg" {
		t.Fatalf("pdl upload of a scan: %d %v", status, scan)
	}

	list := e.expect(t, 200, "GET", base, office, nil)
	if list["total"] != 2.0 {
		t.Fatalf("list: %v", list)
	}

	rec := e.getRaw(t, base+"/"+doc["id"].(string), office)
	if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), pdfBytes) || rec.Header().Get("Content-Type") != "application/pdf" ||
		!strings.Contains(rec.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("download: %d %v", rec.Code, rec.Header())
	}

	t.Run("rejects unknown kinds and file types", func(t *testing.T) {
		if status, out, _ := e.postFile(t, base+"?kind=rezept", office, "", "a.pdf", pdfBytes); status != 422 {
			t.Errorf("unknown kind: %d %v", status, out)
		}
		if status, out, _ := e.postFile(t, base+"?kind=vollmacht", office, "", "a.html", htmlBytes); status != 415 {
			t.Errorf("html: %d %v", status, out)
		}
		if status, _, _ := e.postFile(t, base+"?kind=vollmacht", office, "", "big.pdf",
			append(pdfBytes, bytes.Repeat([]byte{'x'}, maxAttachmentBytes)...)); status != 413 {
			t.Errorf("oversized file: %d", status)
		}
	})

	t.Run("other roles and tenants have no access", func(t *testing.T) {
		for _, role := range []string{"teamlead", "field", "client"} {
			e.expect(t, 403, "GET", base, fx.Tokens[role], nil)
		}
		other := e.newTenant(t)
		e.expect(t, 404, "GET", base, other.Tokens["office"], nil)
		if rec := e.getRaw(t, base+"/"+doc["id"].(string), other.Tokens["office"]); rec.Code != 404 {
			t.Errorf("foreign download: %d", rec.Code)
		}
		if status, _, _ := e.postFile(t, base+"?kind=vollmacht", other.Tokens["office"], "", "a.pdf", pdfBytes); status != 404 {
			t.Errorf("foreign upload: %d", status)
		}
	})
}
