package api

import (
	"strings"
	"testing"
)

const restHeader = "Nachname;Vorname;Geburtsdatum;Pflegegrad;Pflegegrad seit;Beginn;Restbudget § 45b\n"

func (e *itEnv) importedClient(t *testing.T, fx tenantFx, lastName string) string {
	t.Helper()
	return e.scalar(t, `SELECT id::text FROM clients WHERE tenant_id=$1 AND last_name=$2`, fx.ID, lastName)
}

// Story: budgetkonto: Restbudget aus dem Import
func TestTheImportedRestOf2026IsItsOwnPotAndEditable(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	file := importPayload("kunden.csv", restHeader+
		"Meier;Renate;12.03.1940;2;;01.03.2024;262,00\n"+
		"Leer;Lotte;13.03.1940;2;;01.12.2026;\n"+
		"Null;Nora;14.03.1940;2;;01.03.2024;0,00\n", nil, "")
	e.expect(t, 200, "POST", "/api/v1/import/clients", fx.Tokens["office"], file)

	e.at("2027-02-10T10:00:00+01:00")
	rest := func(name string) map[string]any { return e.budgetAccount(t, fx, e.importedClient(t, fx, name), 2027) }
	if got := rest("Meier"); got["carryOverRemainingCents"] != 26200.0 || got["carryOverExpiresOn"] != "2027-06-30" || got["availableCents"] != 52400.0 {
		t.Fatalf("Meier = %v, want 262,00 € of 2026 beside the quarter", got)
	}
	if got := rest("Leer")["carryOverRemainingCents"]; got != 13100.0 {
		t.Fatalf("an empty cell keeps the computed rest, got %v", got)
	}
	if got := rest("Null")["carryOverRemainingCents"]; got != 0.0 {
		t.Fatalf("0,00 records that nothing is left, got %v", got)
	}

	path := "/api/v1/clients/" + e.importedClient(t, fx, "Meier") + "/budget-adjustments"
	changed := e.expect(t, 201, "POST", path, fx.Tokens["office"], map[string]any{"kind": "carry_over", "year": 2027, "amountCents": 10000})
	if changed["carryOverCents"] != 10000.0 {
		t.Fatalf("changed by hand = %v", changed)
	}
}

// Story: budgetkonto: Ungültiges Restbudget im Import
func TestAnInvalidRestOf2026StopsTheImport(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	file := importPayload("kunden.csv", restHeader+
		"Gut;Gerda;12.03.1940;2;;01.03.2024;262,00\n"+
		"Minus;Mia;13.03.1940;2;;01.03.2024;-5,00\n"+
		"Text;Tilda;14.03.1940;2;;01.03.2024;viel\n", nil, "")
	preview := e.expect(t, 200, "POST", "/api/v1/import/clients/preview", fx.Tokens["office"], file)
	for _, row := range []float64{2, 3} {
		if issue := findImportIssue(importErrors(t, preview), row); issue == nil || issue["column"] != "Restbudget § 45b" {
			t.Errorf("row %v: %v, want the field named", row, preview["errors"])
		}
	}
	e.expect(t, 422, "POST", "/api/v1/import/clients", fx.Tokens["office"], file)
	if n := e.scalar(t, `SELECT count(*)::text FROM clients WHERE tenant_id=$1 AND last_name IN ('Gut','Minus','Text')`, fx.ID); n != "0" {
		t.Fatalf("%s clients imported", n)
	}
}

// Story: budgetkonto: Datum beim Import
func TestTheImportSuggestsAndStoresPflegegradSeit(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	rows := restHeader + "Schulz;Hans;12.03.1940;1;01.09.2026;01.09.2026;\n"
	preview := e.expect(t, 200, "POST", "/api/v1/import/clients/preview", fx.Tokens["office"], importPayload("kunden.csv", rows, nil, ""))
	if mapping := preview["mapping"].(map[string]any); mapping["careLevelSince"] != "Pflegegrad seit" {
		t.Fatalf("mapping = %v", mapping)
	}
	e.expect(t, 200, "POST", "/api/v1/import/clients", fx.Tokens["office"], importPayload("kunden.csv", rows, nil, ""))
	client := e.expect(t, 200, "GET", "/api/v1/clients/"+e.importedClient(t, fx, "Schulz"), fx.Tokens["office"], nil)
	if client["careLevelSince"] != "2026-09-01T00:00:00Z" {
		t.Fatalf("careLevelSince = %v", client["careLevelSince"])
	}

	bad := importPayload("kunden.csv", strings.Replace(strings.Replace(rows, "Schulz", "Kurz", 1), "01.09.2026", "irgendwann", 1), nil, "")
	preview = e.expect(t, 200, "POST", "/api/v1/import/clients/preview", fx.Tokens["office"], bad)
	if issue := findImportIssue(importErrors(t, preview), 1); issue == nil || issue["column"] != "Pflegegrad seit" {
		t.Fatalf("errors = %v", preview["errors"])
	}
}
