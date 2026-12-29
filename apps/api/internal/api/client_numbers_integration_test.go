package api

import (
	"context"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
)

const clientNumbersPath = "/api/v1/tenant/client-numbers"

func (e *itEnv) createNumbered(t *testing.T, token string) string {
	t.Helper()
	number, _ := e.expect(t, 201, "POST", "/api/v1/clients", token, clientBody())["clientNumber"].(string)
	return number
}

func (e *itEnv) setFormat(t *testing.T, want int, token, prefix string, next, digits int) map[string]any {
	t.Helper()
	return e.expect(t, want, "PUT", clientNumbersPath, token, map[string]any{"prefix": prefix, "nextNumber": next, "digits": digits})
}

func numberMessage(body map[string]any, field string) any {
	messages, _ := body["messages"].(map[string]any)
	return messages[field]
}

// Story: kundennummer: Neuer Kunde erhält die nächste Nummer
// Story: kundennummer: Nummer eines gelöschten Kunden
func TestClientNumbersCountUpAndAreNotGivenTwice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.setFormat(t, 200, office, "", 10235, 5)

	if got := e.createNumbered(t, office); got != "10235" {
		t.Fatalf("number = %q, want 10235", got)
	}
	e.exec(t, `DELETE FROM clients WHERE tenant_id=$1 AND client_number='10235'`, fx.ID)
	if got := e.createNumbered(t, office); got != "10236" {
		t.Errorf("number after deleting 10235 = %q, want 10236", got)
	}
}

func TestClientNumbersStartAt10001(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	if got := e.scalar(t, `SELECT client_number FROM clients WHERE id=$1`, fx.ClientID); got != "10001" {
		t.Errorf("first number = %q, want 10001", got)
	}
}

func TestClientNumberCannotBeChanged(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	path := "/api/v1/clients/" + fx.ClientID
	e.expect(t, 400, "PUT", path, fx.Tokens["office"], map[string]any{"clientNumber": "7"})
	got := e.expect(t, 200, "PUT", path, fx.Tokens["office"], map[string]any{"notes": "neu"})
	if got["clientNumber"] != "10001" || got["notes"] != "neu" {
		t.Errorf("after PUT: number %v, notes %v", got["clientNumber"], got["notes"])
	}
	if _, err := e.owner.Exec(context.Background(), `UPDATE clients SET client_number='7' WHERE id=$1`, fx.ClientID); err == nil {
		t.Error("the database accepted a changed number")
	}
}

// Story: kundennummer: Zwei Kunden gleichzeitig
func TestClientsCreatedAtOnceGetDifferentNumbers(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	const count = 8
	var wg sync.WaitGroup
	for range count {
		wg.Go(func() {
			if code, body := e.call(t, "POST", "/api/v1/clients", fx.Tokens["office"], clientBody()); code != 201 {
				t.Errorf("POST = %d %v", code, body)
			}
		})
	}
	wg.Wait()
	if got := e.scalar(t, `SELECT min(client_number) || '-' || max(client_number) || ' ' || count(DISTINCT client_number)
		FROM clients WHERE tenant_id=$1`, fx.ID); got != "10001-10009 9" {
		t.Errorf("numbers = %s, want 10001-10009 9", got)
	}
}

// Story: kundennummer: Vorsatz und Stellen festlegen
// Story: kundennummer: Zahl schon vergeben
func TestClientNumberFormat(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.setFormat(t, 200, office, "", 10240, 5)
	e.createNumbered(t, office)

	refused := e.setFormat(t, 422, office, "", 10100, 5)
	if got := numberMessage(refused, "nextNumber"); got != "Bereits vergeben, der kleinste mögliche Wert ist 10241" {
		t.Errorf("message = %v", got)
	}

	saved := e.setFormat(t, 200, office, "K-", 500, 5)
	if saved["example"] != "K-00500" {
		t.Errorf("example = %v", saved["example"])
	}
	if got := e.createNumbered(t, office); got != "K-00500" {
		t.Errorf("number = %q, want K-00500", got)
	}
	if got := e.expect(t, 200, "GET", clientNumbersPath, office, nil); got["nextNumber"] != 501.0 || got["example"] != "K-00501" {
		t.Errorf("settings afterwards = %v", got)
	}
	if got := e.scalar(t, `SELECT string_agg(client_number, ',' ORDER BY client_number) FROM clients WHERE tenant_id=$1`, fx.ID); got != "10001,10240,K-00500" {
		t.Errorf("numbers = %s", got)
	}
	for _, prefix := range []string{"K1", "zu lang als Vorsatz", "K;"} {
		if got := numberMessage(e.setFormat(t, 422, office, prefix, 1, 5), "prefix"); got == nil {
			t.Errorf("prefix %q: no message", prefix)
		}
	}
	e.setFormat(t, 422, office, "K-", 600, 10)
}

// Story: kundennummer: Format ohne Berechtigung
func TestClientNumberFormatNeedsThePermission(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	for _, role := range []string{"pdl", "teamlead", "field", "client"} {
		e.setFormat(t, 403, fx.Tokens[role], "X-", 1, 5)
		e.expect(t, 403, "GET", clientNumbersPath, fx.Tokens[role], nil)
	}
	if got := e.scalar(t, `SELECT client_number_prefix FROM tenants WHERE id=$1`, fx.ID); got != "" {
		t.Errorf("prefix = %q, want it unchanged", got)
	}
}

func TestClientNumbersAreCountedPerTenant(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	e.setFormat(t, 200, a.Tokens["office"], "", 20000, 5)
	if got := e.createNumbered(t, b.Tokens["office"]); got != "10002" {
		t.Errorf("number in the other tenant = %q, want 10002", got)
	}
	e.inTenant(t, b.ID, func(tx pgx.Tx) {
		var foreign int
		if err := tx.QueryRow(context.Background(), `SELECT count(*) FROM client_number_series WHERE tenant_id<>$1`, b.ID).Scan(&foreign); err != nil || foreign != 0 {
			t.Errorf("sees %d counters of other tenants, err %v", foreign, err)
		}
	})
}

// Story: kundennummer: Nummern aus dem Altsystem
func TestCsvImportKeepsClientNumbers(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	// The first row has no number and must not take the one of the second.
	e.setFormat(t, 200, office, "", 20001, 5)
	e.expect(t, 200, "POST", "/api/v1/import/clients", office, importPayload("kunden.csv",
		"Nachname;Vorname;Geburtsdatum;Kundennummer;Kennung\n"+
			"Ohne;Otto;01.02.1940;;\n"+
			"Alt;Anna;02.02.1940;20001;Tour Süd\n"+
			"Alt;Bernd;03.02.1940;20050;\n", nil, ""))
	if got := e.scalar(t, `SELECT string_agg(first_name || '=' || client_number || '/' || identifier, ' ' ORDER BY first_name)
		FROM clients WHERE tenant_id=$1 AND last_name IN ('Alt','Ohne')`, fx.ID); got != "Anna=20001/Tour Süd Bernd=20050/ Otto=20051/" {
		t.Errorf("imported = %s", got)
	}
	if got := e.createNumbered(t, office); got != "20052" {
		t.Errorf("next number = %q, want 20052", got)
	}
}

// Story: kundennummer: Doppelte Nummer im Import
func TestCsvImportRefusesClientNumbersInUse(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	file := importPayload("kunden.csv", "Nachname;Vorname;Geburtsdatum;Kundennummer\n"+
		"Neu;Anna;01.02.1940;300\n"+
		"Neu;Bernd;02.02.1940;300\n"+
		"Neu;Carla;03.02.1940;10001\n"+
		"Neu;Dora;04.02.1940;3 00\n", nil, "")
	issues := importErrors(t, e.expect(t, 200, "POST", "/api/v1/import/clients/preview", office, file))
	reasons := map[any]int{}
	for _, issue := range issues {
		reasons[issue["reason"]]++
	}
	if reasons[clientNumberTwiceMessage] != 2 || reasons["Diese Kundennummer ist bereits vergeben"] != 1 || reasons[clientNumberFormatMessage] != 1 {
		t.Errorf("issues = %v", issues)
	}
	e.call(t, "POST", "/api/v1/import/clients", office, file)
	if got := e.scalar(t, `SELECT count(*)::text FROM clients WHERE tenant_id=$1 AND last_name='Neu'`, fx.ID); got != "0" {
		t.Errorf("%s clients were imported", got)
	}
}

func TestClientListFindsAClientByNumber(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.setFormat(t, 200, office, "KD-", 777, 3)
	e.createNumbered(t, office)
	got := e.expect(t, 200, "GET", "/api/v1/clients?query=kd-777", office, nil)
	if got["total"] != 1.0 {
		t.Errorf("total = %v, want 1", got["total"])
	}
}
