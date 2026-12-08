package api

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

// seedExportInvoices creates, in March 2026: an issued payer invoice, a paid
// private one, a cancelled one with its credit note, plus a draft and an April
// invoice that the March export must leave out.
func (e *itEnv) seedExportInvoices(t *testing.T, fx tenantFx) {
	t.Helper()
	e.exec(t, `UPDATE payers SET ik_number='108018007' WHERE id=$1`, fx.PayerID)
	ins := func(number, payer, status string, total int, issued, due, paid string) {
		e.exec(t, `INSERT INTO invoices (tenant_id, number, client_id, payer_id, period_start, period_end, status,
				subtotal_cents, total_cents, issued_at, due_date, paid_at)
			VALUES ($1, NULLIF($2,''), $3, NULLIF($4,'')::uuid, '2026-02-01', '2026-02-28', $5, $6, $6,
				NULLIF($7,'')::timestamptz, NULLIF($8,'')::date, NULLIF($9,'')::timestamptz)`,
			fx.ID, number, fx.ClientID, payer, status, total, issued, due, paid)
	}
	ins("RE-2026-0001", fx.PayerID, "issued", 7500, "2026-03-05 10:00+01", "2026-03-19", "")
	ins("RE-2026-0002", "", "paid", 4500, "2026-03-10 10:00+01", "2026-03-24", "2026-03-20 09:00+01")
	ins("RE-2026-0003", fx.PayerID, "cancelled", 3000, "2026-03-06 10:00+01", "2026-03-20", "")
	ins("ST-2026-0001", fx.PayerID, "issued", -3000, "2026-03-12 10:00+01", "2026-03-26", "")
	e.exec(t, `UPDATE invoices SET cancels_invoice_id=(SELECT id FROM invoices WHERE tenant_id=$1 AND number='RE-2026-0003')
		WHERE tenant_id=$1 AND number='ST-2026-0001'`, fx.ID)
	ins("", fx.PayerID, "draft", 1000, "", "", "")
	ins("RE-2026-0004", fx.PayerID, "issued", 6000, "2026-04-01 10:00+02", "2026-04-15", "")
}

const marchExport = "/api/v1/invoices/export?from=2026-03-01&to=2026-03-31&format="

// Story: buchhaltungsexport: Zeitraum mit Storno
// Story: buchhaltungsexport: Anderer Mandant
// Story: buchhaltungsexport: Private Rechnung
func TestInvoiceExportCSVListsIssuedInvoicesOfThePeriod(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.seedExportInvoices(t, fx)
	other := e.newTenant(t)
	e.seedExportInvoices(t, other)

	rec := e.raw("GET", marchExport+"csv", fx.Tokens["pdl"])
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Header().Get("Content-Disposition"), "rechnungen_2026-03-01_2026-03-31.csv") {
		t.Fatalf("unexpected disposition %q", rec.Header().Get("Content-Disposition"))
	}
	body := rec.Body.String()
	if !strings.HasPrefix(body, "\xEF\xBB\xBF") {
		t.Fatal("csv must start with a UTF-8 BOM")
	}
	want := strings.Join([]string{
		"Rechnungsnummer;Rechnungsdatum;Fällig am;Empfänger;IK;Klient;Netto;Brutto;Status;Bezahlt am;Storno zu",
		"RE-2026-0001;05.03.2026;19.03.2026;Kasse;108018007;Karl Kunde;75,00;75,00;ausgestellt;;",
		"RE-2026-0003;06.03.2026;20.03.2026;Kasse;108018007;Karl Kunde;30,00;30,00;storniert;;",
		"RE-2026-0002;10.03.2026;24.03.2026;Privat;;Karl Kunde;45,00;45,00;bezahlt;20.03.2026;",
		"ST-2026-0001;12.03.2026;26.03.2026;Kasse;108018007;Karl Kunde;-30,00;-30,00;ausgestellt;;RE-2026-0003",
	}, "\n") + "\n"
	if got := strings.TrimPrefix(body, "\xEF\xBB\xBF"); got != want {
		t.Fatalf("csv mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='export' AND entity='invoice'
		AND after->>'format'='csv'`, fx.ID); n != "1" {
		t.Fatalf("want one audit entry, got %s", n)
	}
}

// Story: buchhaltungsexport: Storno als Gegenbuchung
// Story: buchhaltungsexport: Beraternummer ändern
func TestInvoiceExportDATEVMatchesGoldenFile(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.seedExportInvoices(t, fx)
	e.seedExportInvoices(t, e.newTenant(t))
	e.expect(t, 200, "PUT", "/api/v1/invoices/export/settings", fx.Tokens["office"],
		map[string]int{"consultantNumber": 4711, "clientNumber": 815, "revenueAccount": 8100, "debtorAccount": 10000})

	rec := e.raw("GET", marchExport+"datev", fx.Tokens["office"])
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/csv; charset=windows-1252" {
		t.Fatalf("unexpected content type %q", ct)
	}
	if !strings.Contains(rec.Header().Get("Content-Disposition"), "EXTF_Buchungsstapel_2026-03-01_2026-03-31.csv") {
		t.Fatalf("unexpected disposition %q", rec.Header().Get("Content-Disposition"))
	}
	decoded, err := charmap.Windows1252.NewDecoder().Bytes(rec.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	got := regexp.MustCompile(`^("EXTF";700;21;"Buchungsstapel";13;)\d{17};`).
		ReplaceAllString(string(decoded), "${1}<ERZEUGT>;")
	want, err := os.ReadFile("testdata/datev_export.golden")
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Fatalf("DATEV export mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
	var debit, credit []string
	for _, line := range strings.Split(got, "\n") {
		switch {
		case strings.HasPrefix(line, `30,00;"S"`) && strings.Contains(line, `"RE-2026-0003"`):
			debit = strings.Split(line, ";")
		case strings.HasPrefix(line, `30,00;"H"`):
			credit = strings.Split(line, ";")
		}
	}
	if debit == nil || credit == nil || debit[10] != credit[10] || credit[10] != `"RE-2026-0003"` || credit[11] != `"ST-2026-0001"` {
		t.Fatalf("want the 30,00 invoice in Soll and its credit note in Haben under the same Belegfeld 1\ndebit %v\ncredit %v", debit, credit)
	}
}

func TestInvoiceExportValidatesParameters(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	for _, q := range []string{
		"from=2026-03-01&to=2026-03-31&format=xlsx",
		"from=2026-03-31&to=2026-03-01&format=csv",
		"from=2026-03&to=2026-03-31&format=csv",
	} {
		e.expect(t, 400, "GET", "/api/v1/invoices/export?"+q, office, nil)
	}
}

// Story: buchhaltungsexport: Jahreswechsel
func TestDATEVExportRefusesAPeriodAcrossTheYearEnd(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.seedExportInvoices(t, fx)
	const period = "/api/v1/invoices/export?from=2025-12-01&to=2026-01-31&format="

	e.expect(t, 400, "GET", period+"datev", fx.Tokens["office"], nil)

	// The CSV has no fiscal-year limit.
	if rec := e.raw("GET", period+"csv", fx.Tokens["office"]); rec.Code != 200 {
		t.Fatalf("csv across the year end: %d", rec.Code)
	}
}

// Story: buchhaltungsexport: Unberechtigte Rolle
func TestInvoiceExportIsRefusedToTeamLeadAndClient(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.seedExportInvoices(t, fx)
	for _, role := range []string{"teamlead", "client"} {
		for _, format := range []string{"csv", "datev"} {
			e.expect(t, 403, "GET", marchExport+format, fx.Tokens[role], nil)
		}
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='export' AND entity='invoice'`, fx.ID); n != "0" {
		t.Fatalf("%s refused exports reached the audit trail", n)
	}
}
