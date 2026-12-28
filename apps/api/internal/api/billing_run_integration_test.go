package api

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/pdf/pdftest"
)

var november = time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC)

// billingRunFx is a tenant with one client per case the billing run tells apart.
type billingRunFx struct {
	tenantFx
	welfareID                                     string
	ready, noInsurance, private, notCovered, idle string
}

func (e *itEnv) newBillingRunFx(t *testing.T) billingRunFx {
	t.Helper()
	fx := billingRunFx{tenantFx: e.newTenant(t)}
	e.setBankDetails(t, fx.ID)
	fx.welfareID = e.scalar(t, `INSERT INTO payers (tenant_id, name, type) VALUES ($1,'Sozialamt Köln','social_welfare')
		RETURNING id::text`, fx.ID)
	fx.ready = fx.ClientID
	fx.noInsurance = e.addClient(t, fx.tenantFx)
	fx.private = e.addClient(t, fx.tenantFx)
	fx.notCovered = e.addClient(t, fx.tenantFx)
	fx.idle = e.addClient(t, fx.tenantFx)
	e.exec(t, `UPDATE clients SET last_name='Ohnenummer', insurance_number='' WHERE id=$1`, fx.noInsurance)
	e.exec(t, `UPDATE clients SET last_name='Privat', billing_mode='private' WHERE id=$1`, fx.private)
	e.exec(t, `UPDATE clients SET last_name='Abgelaufen', payer_id=$2 WHERE id=$1`, fx.notCovered, fx.welfareID)
	e.declareAssignment(t, fx.notCovered, budgetEntlastung, nil, "2026-10-31")

	e.addVisit(t, fx.tenantFx, fx.ready, "completed", november, 60)
	e.addVisit(t, fx.tenantFx, fx.ready, "completed", november.AddDate(0, 0, 7), 60)
	e.addVisit(t, fx.tenantFx, fx.ready, "completed", november.AddDate(0, 1, 0), 60) // December
	unsigned := e.addVisit(t, fx.tenantFx, fx.noInsurance, "completed", november, 30)
	e.exec(t, `UPDATE visits SET signature_data='' WHERE id=$1`, unsigned)
	e.addVisit(t, fx.tenantFx, fx.private, "completed", november, 90)
	e.addVisit(t, fx.tenantFx, fx.notCovered, "completed", november, 60)
	return fx
}

func reasonsOf(client map[string]any) []string {
	var out []string
	for _, b := range client["blockers"].([]any) {
		out = append(out, b.(map[string]any)["reason"].(string))
	}
	return out
}

// Story: monatsabrechnung: Gruppen und Summen
// Story: monatsabrechnung: Hinderungsgründe vorab
func TestBillingRunPreviewGroupsByPayerWithBlockers(t *testing.T) {
	e := newEnv(t)
	fx := e.newBillingRunFx(t)

	preview := e.expect(t, 200, "GET", "/api/v1/invoices/billing-run?month=2026-11", fx.Tokens["office"], nil)
	groups := preview["groups"].([]any)
	byPayer := map[string]map[string]any{}
	for _, g := range groups {
		g := g.(map[string]any)
		byPayer[g["payerKey"].(string)] = g
	}
	kasse, welfare, private := byPayer[fx.PayerID], byPayer[fx.welfareID], byPayer["private"]
	if len(groups) != 3 || kasse == nil || welfare == nil || private == nil {
		t.Fatalf("want groups Kasse, Sozialamt and private: %v", groups)
	}
	if kasse["payerName"] != "Kasse" || kasse["totalCents"] != 7500.0 || len(kasse["clients"].([]any)) != 2 {
		t.Fatalf("unexpected Kasse group: %v", kasse)
	}
	if private["payerName"] != "Selbstzahler" || private["totalCents"] != 4500.0 {
		t.Fatalf("unexpected private group: %v", private)
	}

	clients := map[string]map[string]any{}
	for _, g := range groups {
		for _, c := range g.(map[string]any)["clients"].([]any) {
			c := c.(map[string]any)
			clients[c["clientId"].(string)] = c
		}
	}
	if _, ok := clients[fx.idle]; ok {
		t.Error("a client without billable visits must not be listed")
	}
	ready := clients[fx.ready]
	if ready["visitCount"] != 2.0 || ready["totalCents"] != 6000.0 || len(reasonsOf(ready)) != 0 {
		t.Errorf("unexpected ready client: %v", ready)
	}
	if got := reasonsOf(clients[fx.noInsurance]); !slices.Equal(got, []string{"insurance_number_missing", "unsigned_visits"}) {
		t.Errorf("blockers of the client without insurance number: %v", got)
	}
	notCovered := clients[fx.notCovered]
	if got := reasonsOf(notCovered); !slices.Equal(got, []string{"assignment_not_covered"}) {
		t.Errorf("blockers of the client whose assignment ended: %v", got)
	}
	message := notCovered["blockers"].([]any)[0].(map[string]any)["message"].(string)
	if !strings.Contains(message, "Abtretungserklärung") {
		t.Errorf("blocker message is not the German refusal: %q", message)
	}

	if n := e.scalar(t, `SELECT count(*)::text FROM invoices WHERE tenant_id=$1`, fx.ID); n != "0" {
		t.Fatalf("the preview created %s invoices", n)
	}
}

func TestBillingRunPreviewShowsBudgetShortfall(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2026-11-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	for day := range 6 {
		e.addVisit(t, fx, fx.ClientID, "completed", november.AddDate(0, 0, day), 60)
	}

	preview := e.expect(t, 200, "GET", "/api/v1/invoices/billing-run?month=2026-11", fx.Tokens["office"], nil)
	client := preview["groups"].([]any)[0].(map[string]any)["clients"].([]any)[0].(map[string]any)
	if got := reasonsOf(client); !slices.Equal(got, []string{"budget_exceeded"}) {
		t.Fatalf("want the budget blocker: %v", client)
	}
}

// Story: monatsabrechnung: Lauf mit gemischtem Ergebnis
// Story: monatsabrechnung: Nichts mehr abzurechnen
func TestBillingRunIssuesWhatPassesAndReportsTheRest(t *testing.T) {
	e := newEnv(t)
	fx := e.newBillingRunFx(t)
	body := map[string]any{"month": "2026-11",
		"clientIds": []string{fx.ready, fx.noInsurance, fx.private, fx.notCovered, fx.idle}}

	e.expect(t, 403, "POST", "/api/v1/invoices/billing-run", fx.Tokens["field"], body)
	run := e.expect(t, 200, "POST", "/api/v1/invoices/billing-run", fx.Tokens["office"], body)

	results := map[string]map[string]any{}
	for _, item := range run["items"].([]any) {
		item := item.(map[string]any)
		results[item["clientId"].(string)] = item
	}
	for id, want := range map[string]string{fx.ready: "issued", fx.private: "issued", fx.noInsurance: "draft",
		fx.notCovered: "draft", fx.idle: "failed"} {
		if got := results[id]["outcome"]; got != want {
			t.Errorf("client %s: outcome %v, want %s (%v)", id, got, want, results[id])
		}
	}
	if results[fx.ready]["number"] == "" || results[fx.ready]["totalCents"] != 6000.0 {
		t.Errorf("issued result lacks number or total: %v", results[fx.ready])
	}
	if results[fx.noInsurance]["reason"] != "insurance_number_missing" ||
		!strings.Contains(results[fx.noInsurance]["message"].(string), "Versichertennummer") {
		t.Errorf("draft result lacks the German reason: %v", results[fx.noInsurance])
	}
	if !strings.Contains(results[fx.idle]["message"].(string), "keine abrechenbaren Einsätze") {
		t.Errorf("failed result lacks the German reason: %v", results[fx.idle])
	}
	if run["issued"] != 2.0 || run["drafts"] != 2.0 || run["failed"] != 1.0 {
		t.Errorf("unexpected counts: %v", run)
	}

	statuses := e.scalar(t, `SELECT string_agg(c.last_name || ':' || i.status, ',' ORDER BY c.last_name)
		FROM invoices i JOIN clients c ON c.id=i.client_id WHERE i.tenant_id=$1`, fx.ID)
	if statuses != "Abgelaufen:draft,Kunde:issued,Ohnenummer:draft,Privat:issued" {
		t.Fatalf("unexpected invoices: %s", statuses)
	}
	if docs := e.scalar(t, `SELECT string_agg(d.kind, ',' ORDER BY d.kind) FROM invoice_documents d
		JOIN invoices i ON i.id=d.invoice_id WHERE i.client_id=$1`, fx.ready); docs != "invoice,proof" {
		t.Errorf("issuing through the run froze %q, want invoice and proof", docs)
	}
	if left := e.scalar(t, `SELECT count(*)::text FROM visits WHERE tenant_id=$1 AND invoice_id IS NULL
		AND status='completed' AND planned_start < '2026-12-01'`, fx.ID); left != "0" {
		t.Errorf("%s November visits are still unbilled", left)
	}
}

func TestBillingRunValidatesItsInput(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 400, "GET", "/api/v1/invoices/billing-run?month=11-2026", office, nil)
	e.expect(t, 400, "POST", "/api/v1/invoices/billing-run", office, map[string]any{"month": "2026-11"})
	e.expect(t, 400, "POST", "/api/v1/invoices/billing-run", office,
		map[string]any{"month": "2026-11", "clientIds": []string{"not-a-uuid"}})
	for _, role := range []string{"field", "teamlead", "client"} {
		e.expect(t, 403, "GET", "/api/v1/invoices/billing-run?month=2026-11", fx.Tokens[role], nil)
	}
}

// Story: monatsabrechnung: ZIP-Paket
// Story: monatsabrechnung: Entwürfe zählen nicht
func TestBillingRunBundlePerPayer(t *testing.T) {
	e := newEnv(t)
	fx := e.newBillingRunFx(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "POST", "/api/v1/invoices/billing-run", office, map[string]any{"month": "2026-11",
		"clientIds": []string{fx.ready, fx.noInsurance, fx.private, fx.notCovered}})
	scan, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(testSignature, "data:image/png;base64,"))
	e.exec(t, `INSERT INTO client_documents (tenant_id, client_id, kind, content_type, filename, size_bytes, data)
		VALUES ($1,$2,'abtretung','image/png','abtretung.png',$3,$4)`, fx.ID, fx.ready, len(scan), scan)
	number := e.scalar(t, `SELECT number FROM invoices WHERE client_id=$1`, fx.ready)
	// A later letterhead change must not reach the issued documents.
	e.exec(t, `UPDATE tenants SET invoice_footer='Neue Fußzeile' WHERE id=$1`, fx.ID)
	base := "/api/v1/invoices/billing-run/bundle?month=2026-11&payer="

	rec := e.raw(http.MethodGet, base+fx.PayerID, office)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("PDF bundle: %d %s", rec.Code, rec.Body.String())
	}
	text := pdftest.Text(rec.Body.Bytes())
	for _, s := range []string{"Sammelabrechnung November 2026", "1 Rechnung", number, "Leistungsnachweis"} {
		if !strings.Contains(text, s) {
			t.Errorf("PDF bundle lacks %q", s)
		}
	}
	if strings.Contains(text, "Ohnenummer") {
		t.Error("the PDF bundle must not contain drafts")
	}

	rec = e.raw(http.MethodGet, base+fx.PayerID+"&format=zip", office)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/zip" {
		t.Fatalf("ZIP bundle: %d %s", rec.Code, rec.Body.String())
	}
	archive, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range archive.File {
		names = append(names, f.Name)
	}
	frozen := e.scalar(t, `SELECT encode(data, 'hex') FROM invoice_documents d JOIN invoices i ON i.id=d.invoice_id
		WHERE i.client_id=$1 AND d.kind='invoice'`, fx.ready)
	if got := zipEntryHex(t, archive.File[1]); got != frozen {
		t.Error("the bundle must carry the invoice PDF frozen at issue")
	}
	want := []string{"00_Deckblatt.pdf", "01_" + number + "_Rechnung.pdf", "01_" + number + "_Leistungsnachweis.pdf",
		"01_" + number + "_Abtretungserklaerung.png"}
	if !slices.Equal(names, want) {
		t.Errorf("ZIP entries %v, want %v", names, want)
	}

	if text := e.pdfText(t, base+"private", office); !strings.Contains(text, "Privat") {
		t.Errorf("private bundle lacks the self-payer: %q", text)
	}
	e.expect(t, 404, "GET", base+fx.welfareID, office, nil) // only a draft
	e.expect(t, 400, "GET", base+fx.PayerID+"&format=doc", office, nil)
	e.expect(t, 403, "GET", base+fx.PayerID, fx.Tokens["client"], nil)
}

func zipEntryHex(t *testing.T, f *zip.File) string {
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
	return hex.EncodeToString(body)
}
