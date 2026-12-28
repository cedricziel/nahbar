package api

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"io"
	"slices"
	"strings"
	"testing"

	"matthias/api/internal/pdf/pdftest"
)

func previewClients(preview map[string]any) map[string]map[string]any {
	out := map[string]map[string]any{}
	for _, g := range preview["groups"].([]any) {
		for _, c := range g.(map[string]any)["clients"].([]any) {
			out[c.(map[string]any)["clientId"].(string)] = c.(map[string]any)
		}
	}
	return out
}

// Story: monatsabrechnung: Budget und Abtretung
func TestBillingRunPreviewNamesBudgetAndAssignmentTogether(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2026-11-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.declareAssignment(t, fx.ClientID, budgetEntlastung, nil, "2026-10-31")
	for day := range 6 {
		e.addVisit(t, fx, fx.ClientID, "completed", november.AddDate(0, 0, day), 60)
	}

	preview := e.expect(t, 200, "GET", "/api/v1/invoices/billing-run?month=2026-11", fx.Tokens["office"], nil)
	client := previewClients(preview)[fx.ClientID]
	got := reasonsOf(client)
	if !slices.Contains(got, "budget_exceeded") || !slices.Contains(got, "assignment_not_covered") {
		t.Fatalf("blockers = %v, want budget_exceeded and assignment_not_covered", got)
	}
	messages := ""
	for _, b := range client["blockers"].([]any) {
		messages += b.(map[string]any)["message"].(string) + "\n"
	}
	if !strings.Contains(messages, "Abtretungserklärung") || !strings.Contains(messages, "Budget") {
		t.Errorf("blocker messages are not German: %q", messages)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM invoices WHERE tenant_id=$1`, fx.ID); n != "0" {
		t.Fatalf("the preview created %s invoices", n)
	}
}

// Story: monatsabrechnung: Ohne Ausstellrecht
func TestBillingRunNeedsTheRightToIssue(t *testing.T) {
	e := newEnv(t)
	fx := e.newBillingRunFx(t)
	email := "office@" + fx.Slug + ".test"
	e.exec(t, `INSERT INTO roles (tenant_id, key, name, kind, permissions)
		VALUES ($1, 'nur-erstellen', 'Nur Erstellen', 'personal', '{rechnungen.lesen:alle,rechnungen.erstellen}')`, fx.ID)
	e.exec(t, `DELETE FROM user_roles WHERE user_id = (SELECT id FROM users WHERE email=$1)`, email)
	e.assignRole(t, fx.tenantFx, email, "nur-erstellen")
	token := e.token(t, email)
	body := map[string]any{"month": "2026-11", "clientIds": []string{fx.ready, fx.private}}

	e.expect(t, 200, "GET", "/api/v1/invoices/billing-run?month=2026-11", token, nil)
	e.expect(t, 403, "POST", "/api/v1/invoices/billing-run", token, body)
	if n := e.scalar(t, `SELECT count(*)::text FROM invoices WHERE tenant_id=$1`, fx.ID); n != "0" {
		t.Fatalf("the refused run created %s invoices", n)
	}
}

// Story: monatsabrechnung: PDF-Paket der AOK
func TestBillingRunBundleListsEveryInvoiceOfThePayer(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	second := e.addClient(t, fx)
	e.exec(t, `UPDATE clients SET last_name='Zweite' WHERE id=$1`, second)
	e.addVisit(t, fx, fx.ClientID, "completed", november, 60)
	e.addVisit(t, fx, second, "completed", november.AddDate(0, 0, 1), 120)
	office := fx.Tokens["office"]
	run := e.expect(t, 200, "POST", "/api/v1/invoices/billing-run", office,
		map[string]any{"month": "2026-11", "clientIds": []string{fx.ClientID, second}})
	if run["issued"] != 2.0 {
		t.Fatalf("run = %v, want two issued invoices", run)
	}
	scan, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(testSignature, "data:image/png;base64,"))
	e.exec(t, `INSERT INTO client_documents (tenant_id, client_id, kind, content_type, filename, size_bytes, data)
		VALUES ($1,$2,'abtretung','image/png','abtretung.png',$3,$4)`, fx.ID, second, len(scan), scan)
	numbers := e.scalar(t, `SELECT string_agg(number, ',' ORDER BY number) FROM invoices WHERE tenant_id=$1`, fx.ID)
	total := e.scalar(t, `SELECT to_char(sum(total_cents)/100.0, 'FM990D00') FROM invoices WHERE tenant_id=$1`, fx.ID)
	path := "/api/v1/invoices/billing-run/bundle?month=2026-11&payer=" + fx.PayerID

	rec := e.raw("GET", path, office)
	if rec.Code != 200 || strings.Count(pdftest.Text(rec.Body.Bytes()), "Rechnungsempfänger") < 2 {
		t.Fatalf("PDF bundle: %d, want both invoices behind the cover", rec.Code)
	}

	zr := e.raw("GET", path+"&format=zip", office)
	archive, err := zip.NewReader(bytes.NewReader(zr.Body.Bytes()), int64(zr.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range archive.File {
		names = append(names, f.Name)
	}
	proofs, assignments := 0, 0
	for _, n := range names {
		proofs += strings.Count(n, "_Leistungsnachweis.pdf")
		assignments += strings.Count(n, "_Abtretungserklaerung.png")
	}
	if names[0] != "00_Deckblatt.pdf" || proofs != 2 || assignments != 1 || len(names) != 6 {
		t.Errorf("ZIP entries = %v, want cover, two invoices, two proofs and one assignment", names)
	}

	cover := strings.Join(strings.Fields(pdftest.Text(zipEntry(t, archive.File[0]))), " ")
	for _, number := range strings.Split(numbers, ",") {
		if !strings.Contains(cover, number) {
			t.Errorf("the cover lacks invoice %s: %q", number, cover)
		}
	}
	if !strings.Contains(cover, "Gesamtbetrag "+strings.Replace(total, ".", ",", 1)) {
		t.Errorf("the cover lacks the total %s: %q", total, cover)
	}
}

func zipEntry(t *testing.T, f *zip.File) []byte {
	t.Helper()
	rc, err := f.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	body, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	return body
}
