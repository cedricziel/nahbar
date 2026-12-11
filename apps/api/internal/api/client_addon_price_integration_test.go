package api

import (
	"bytes"
	"slices"
	"testing"
	"time"
)

// The agreements of the change anfahrtspauschale-abweichend: an own amount per
// visit for a client and a flat add-on, set by the office through the API.

func addonPricePath(client string) string { return "/api/v1/clients/" + client + "/addon-prices" }

func addonPriceBody(service string, cents int, from, to, note string) map[string]any {
	return map[string]any{"serviceTypeId": service, "amountCents": cents, "validFrom": from, "validTo": to, "note": note}
}

func fieldsOf(out map[string]any) map[string]any { return out["fields"].(map[string]any) }

// Story: anfahrtspauschale: Überschneidende Vereinbarung
func TestAnOverlappingAgreementIsRefusedAtValidFrom(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	flat := e.addFlatService(t, fx, "AP", 500)
	office := fx.Tokens["office"]
	e.expect(t, 201, "POST", addonPricePath(fx.ClientID), office, addonPriceBody(flat, 250, "2027-03-01", "", "gleicher Haushalt wie Frau Meier"))

	refused := e.expect(t, 422, "POST", addonPricePath(fx.ClientID), office, addonPriceBody(flat, 300, "2027-06-01", "", ""))

	if fieldsOf(refused)["validFrom"] != "overlap" ||
		refused["messages"].(map[string]any)["validFrom"] != "Der Zeitraum überschneidet sich mit einer bestehenden Vereinbarung." {
		t.Fatalf("answer = %v, want the overlap refused at the field Gültig ab", refused)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM client_addon_prices WHERE client_id=$1`, fx.ClientID); got != "1" {
		t.Fatalf("%s agreements, want only the first", got)
	}
}

func TestAgreementsOfOneClientMayFollowEachOtherAndDifferBetweenClients(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	flat := e.addFlatService(t, fx, "AP", 500)
	other := e.addClient(t, fx)
	office := fx.Tokens["office"]
	first := e.expect(t, 201, "POST", addonPricePath(fx.ClientID), office, addonPriceBody(flat, 250, "2027-03-01", "2027-03-31", ""))

	e.expect(t, 201, "POST", addonPricePath(fx.ClientID), office, addonPriceBody(flat, 0, "2027-04-01", "", ""))
	e.expect(t, 201, "POST", addonPricePath(other), office, addonPriceBody(flat, 300, "2027-03-01", "", ""))
	e.expect(t, 422, "POST", addonPricePath(fx.ClientID), office, addonPriceBody(flat, 300, "2027-03-31", "2027-04-02", ""))
	moved := e.expect(t, 200, "PUT", addonPricePath(fx.ClientID)+"/"+first["id"].(string), office, addonPriceBody(flat, 250, "2027-03-01", "2027-03-31", "nur noch hier"))

	if moved["note"] != "nur noch hier" || moved["amountCents"] != 250.0 {
		t.Fatalf("changed agreement = %v, want it saved without clashing with itself", moved)
	}
}

func TestAnAgreementNeedsAFlatActiveServiceAnAmountAndASaneRange(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	flat := e.addFlatService(t, fx, "AP", 500)
	retired := e.addFlatService(t, fx, "AQ", 500)
	e.expect(t, 200, "PUT", "/api/v1/service-types/"+retired, fx.Tokens["office"], func() map[string]any {
		body := flatServiceBody("AQ", "Anfahrtspauschale AQ", 500)
		body["active"] = false
		return body
	}())
	office := fx.Tokens["office"]
	negative := addonPriceBody(flat, -1, "2027-03-01", "", "")
	reversed := addonPriceBody(flat, 250, "2027-03-10", "2027-03-09", "")
	noAmount := map[string]any{"serviceTypeId": flat, "validFrom": "2027-03-01"}
	badDate := addonPriceBody(flat, 250, "01.03.2027", "", "")

	for name, c := range map[string]struct {
		body  map[string]any
		field string
	}{
		"a service by time":  {addonPriceBody(fx.ServiceID, 250, "2027-03-01", "", ""), "serviceTypeId"},
		"a retired service":  {addonPriceBody(retired, 250, "2027-03-01", "", ""), "serviceTypeId"},
		"an unknown service": {addonPriceBody("00000000-0000-0000-0000-000000000000", 250, "2027-03-01", "", ""), "serviceTypeId"},
		"a negative amount":  {negative, "amountCents"},
		"no amount":          {noAmount, "amountCents"},
		"an end before it":   {reversed, "validTo"},
		"a foreign date":     {badDate, "validFrom"},
	} {
		refused := e.expect(t, 422, "POST", addonPricePath(fx.ClientID), office, c.body)
		if _, ok := fieldsOf(refused)[c.field]; !ok {
			t.Errorf("%s: answer = %v, want the field %s refused", name, refused, c.field)
		}
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM client_addon_prices WHERE client_id='`+fx.ClientID+`'`); got != "0" {
		t.Fatalf("%s agreements saved from refused requests", got)
	}
	e.expect(t, 201, "POST", addonPricePath(fx.ClientID), office, addonPriceBody(flat, 0, "2027-03-01", "", ""))
}

func TestAnAgreementIsListedChangedAndDeleted(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	flat := e.addFlatService(t, fx, "AP", 500)
	office := fx.Tokens["office"]
	created := e.expect(t, 201, "POST", addonPricePath(fx.ClientID), office, addonPriceBody(flat, 250, "2027-03-01", "", "gleicher Haushalt wie Frau Meier"))
	id := created["id"].(string)

	list := items(t, e.expect(t, 200, "GET", addonPricePath(fx.ClientID), office, nil))
	if len(list) != 1 || list[0]["serviceTypeName"] != "Anfahrtspauschale AP" || list[0]["amountCents"] != 250.0 ||
		list[0]["validFrom"] != "2027-03-01" || list[0]["validTo"] != nil || list[0]["note"] != "gleicher Haushalt wie Frau Meier" {
		t.Fatalf("list = %v", list)
	}
	e.expect(t, 200, "PUT", addonPricePath(fx.ClientID)+"/"+id, office, addonPriceBody(flat, 300, "2027-03-01", "2027-12-31", ""))
	if got := items(t, e.expect(t, 200, "GET", addonPricePath(fx.ClientID), office, nil))[0]; got["amountCents"] != 300.0 || got["validTo"] != "2027-12-31" {
		t.Fatalf("changed agreement = %v", got)
	}
	e.expect(t, 404, "PUT", addonPricePath(fx.ClientID)+"/00000000-0000-0000-0000-000000000000", office, addonPriceBody(flat, 300, "2027-03-01", "", ""))

	e.expect(t, 204, "DELETE", addonPricePath(fx.ClientID)+"/"+id, office, nil)

	if got := items(t, e.expect(t, 200, "GET", addonPricePath(fx.ClientID), office, nil)); len(got) != 0 {
		t.Fatalf("list after the deletion = %v", got)
	}
}

func TestAnAgreementOfAnotherTenantStaysOutOfReach(t *testing.T) {
	e := newEnv(t)
	fx, other := e.newTenant(t), e.newTenant(t)
	flat := e.addFlatService(t, other, "AP", 500)
	created := e.expect(t, 201, "POST", addonPricePath(other.ClientID), other.Tokens["office"], addonPriceBody(flat, 250, "2027-03-01", "", ""))
	office := fx.Tokens["office"]

	e.expect(t, 404, "GET", addonPricePath(other.ClientID), office, nil)
	e.expect(t, 404, "PUT", addonPricePath(other.ClientID)+"/"+created["id"].(string), office, addonPriceBody(flat, 1, "2027-03-01", "", ""))
	e.expect(t, 404, "DELETE", addonPricePath(other.ClientID)+"/"+created["id"].(string), office, nil)
	e.expect(t, 422, "POST", addonPricePath(fx.ClientID), office, addonPriceBody(flat, 250, "2027-03-01", "", ""))
	if got := e.scalar(t, `SELECT amount_cents::text FROM client_addon_prices WHERE id=$1`, created["id"]); got != "250" {
		t.Fatalf("amount = %s, want the other tenant's agreement untouched", got)
	}
}

// Story: anfahrtspauschale: Teamleitung darf keine Vereinbarung festlegen
func TestOnlyTheOfficeSetsAnAgreement(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	flat := e.addFlatService(t, fx, "AP", 500)
	created := e.expect(t, 201, "POST", addonPricePath(fx.ClientID), fx.Tokens["office"], addonPriceBody(flat, 250, "2027-03-01", "", ""))
	id := created["id"].(string)

	for role, token := range fx.Tokens {
		if role == "office" {
			continue
		}
		e.expect(t, 403, "POST", addonPricePath(fx.ClientID), token, addonPriceBody(flat, 250, "2028-01-01", "", ""))
		e.expect(t, 403, "PUT", addonPricePath(fx.ClientID)+"/"+id, token, addonPriceBody(flat, 1, "2027-03-01", "", ""))
		e.expect(t, 403, "DELETE", addonPricePath(fx.ClientID)+"/"+id, token, nil)
	}

	if got := e.scalar(t, `SELECT count(*)::text || '/' || max(amount_cents)::text FROM client_addon_prices WHERE client_id=$1`, fx.ClientID); got != "1/250" {
		t.Fatalf("agreements = %s, want the office's one untouched", got)
	}
	e.expect(t, 200, "GET", addonPricePath(fx.ClientID), fx.Tokens["pdl"], nil)
	for _, role := range []string{"teamlead", "field"} {
		e.expect(t, 403, "GET", addonPricePath(fx.ClientID), fx.Tokens[role], nil)
	}
}

func TestAClientSeesOnlyHerOwnAgreementWithoutItsNote(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	flat := e.addFlatService(t, fx, "AP", 500)
	other := e.addClient(t, fx)
	e.expect(t, 201, "POST", addonPricePath(fx.ClientID), fx.Tokens["office"], addonPriceBody(flat, 250, "2027-03-01", "", "gleicher Haushalt wie Frau Meier"))

	own := items(t, e.expect(t, 200, "GET", addonPricePath(fx.ClientID), fx.Tokens["client"], nil))

	if len(own) != 1 || own[0]["amountCents"] != 250.0 || own[0]["note"] != "" {
		t.Fatalf("own agreements = %v, want the amount without the note", own)
	}
	e.expect(t, 404, "GET", addonPricePath(other), fx.Tokens["client"], nil)
}

// Story: anfahrtspauschale: Änderung steht in der Historie
func TestAnAgreementChangeIsInTheHistoryAndTheChangeLog(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	flat := e.addFlatService(t, fx, "AP", 500)
	office := fx.Tokens["office"]
	created := e.expect(t, 201, "POST", addonPricePath(fx.ClientID), office, addonPriceBody(flat, 250, "2027-03-01", "", "gleicher Haushalt wie Frau Meier"))
	id := created["id"].(string)

	e.expect(t, 200, "PUT", addonPricePath(fx.ClientID)+"/"+id, office, addonPriceBody(flat, 300, "2027-03-01", "", "gleicher Haushalt wie Frau Meier"))

	history := e.expect(t, 200, "GET", "/api/v1/history/client_addon_price/"+id, office, nil)["versions"].([]any)
	if len(history) != 2 {
		t.Fatalf("history = %v, want two versions", history)
	}
	newest, oldest := history[0].(map[string]any), history[1].(map[string]any)
	if newest["op"] != "update" || newest["actorName"] != "office" || !slices.Equal(strs(newest["changedFields"]), []string{"amount_cents", "updated_at"}) ||
		oldest["op"] != "create" || oldest["actorName"] != "office" {
		t.Fatalf("versions = %v, want the creation and the change by the office", history)
	}
	for version, want := range map[int]float64{1: 250, 2: 300} {
		state := e.expect(t, 200, "GET", "/api/v1/history/client_addon_price/"+id+"/"+itoa(version), office, nil)["state"].(map[string]any)
		if state["amount_cents"] != want {
			t.Fatalf("state of version %d = %v, want %v cents", version, state, want)
		}
	}

	var named bool
	for _, entry := range items(t, e.expect(t, 200, "GET", "/api/v1/changes", office, nil)) {
		if entry["entity"] == "client_addon_price" && entry["action"] == "update" && entry["entityId"] == id {
			named = true
			if after, _ := entry["after"].(map[string]any); after != nil {
				if _, leaks := after["note"]; leaks {
					t.Fatalf("the audit entry carries the note: %v", entry)
				}
			}
		}
	}
	if !named {
		t.Fatalf("the change log of the tenant does not name the change of the agreement")
	}
}

const householdNote = "gleicher Haushalt wie Frau Meier"

// Anonymising a client empties the note of her agreements in the table and in
// their history; the amount and the period stay for the invoices.
// Story: anfahrtspauschale: Anonymisierung leert die Notiz
func TestAnonymisingAClientEmptiesTheNoteOfHerAgreements(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	flat := e.addFlatService(t, fx, "AP", 500)
	created := e.expect(t, 201, "POST", addonPricePath(fx.ClientID), fx.Tokens["office"], addonPriceBody(flat, 250, "2027-03-01", "", householdNote))
	e.expect(t, 200, "PUT", addonPricePath(fx.ClientID)+"/"+created["id"].(string), fx.Tokens["office"], addonPriceBody(flat, 300, "2027-03-01", "", householdNote))
	long := time.Now().AddDate(-12, 0, 0)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", long, 60)
	e.addIssuedInvoice(t, fx, fx.ClientID, visit, long, 4500)

	e.expect(t, 200, "POST", "/api/v1/clients/"+fx.ClientID+"/erasure", fx.Tokens["office"], map[string]string{"confirmName": "Karl Kunde"})

	if e.scalar(t, `SELECT (anonymized_at IS NOT NULL)::text FROM clients WHERE id=$1`, fx.ClientID) != "true" {
		t.Fatal("setup: the client was not anonymised")
	}
	if got := e.scalar(t, `SELECT amount_cents::text || '/' || valid_from::text || '/' || note FROM client_addon_prices WHERE client_id=$1`, fx.ClientID); got != "300/2027-03-01/" {
		t.Errorf("agreement = %q, want amount and period kept and the note empty", got)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='client_addon_price'
		AND (before ->> 'note' <> '' OR after ->> 'note' <> '')`, fx.ID); got != "0" {
		t.Errorf("%s history entries of the agreement still carry the note", got)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='client_addon_price'`, fx.ID); got == "0" {
		t.Errorf("the history of the agreement vanished, want its amounts kept")
	}
}

// Deleting a client without evidence takes the agreements and their history along.
// Story: anfahrtspauschale: Löschen nimmt die Vereinbarungen mit
func TestErasingAClientDeletesHerAgreementsAndTheirHistory(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	flat := e.addFlatService(t, fx, "AP", 500)
	e.expect(t, 201, "POST", addonPricePath(fx.ClientID), fx.Tokens["office"], addonPriceBody(flat, 250, "2027-03-01", "", householdNote))

	e.expect(t, 200, "POST", "/api/v1/clients/"+fx.ClientID+"/erasure", fx.Tokens["office"], map[string]string{"confirmName": "Karl Kunde"})

	if e.scalar(t, `SELECT count(*)::text FROM clients WHERE id=$1`, fx.ClientID) != "0" {
		t.Fatal("setup: the client without evidence was not deleted")
	}
	if got := e.scalar(t, `SELECT (SELECT count(*) FROM client_addon_prices WHERE tenant_id=$1)::text || '/' ||
		(SELECT count(*) FROM entity_changes WHERE tenant_id=$1 AND entity='client_addon_price')::text`, fx.ID); got != "0/0" {
		t.Errorf("rows/history entries left = %s, want none", got)
	}
}

// The agreements are data about the client: the access (Art. 15 GDPR) lists
// them with their note, and the audit entries of a deleted agreement too.
// Story: anfahrtspauschale: Datenauskunft nennt die Vereinbarungen
func TestTheClientExportListsTheAgreementsAndTheirAudit(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	flat := e.addFlatService(t, fx, "AP", 500)
	office := fx.Tokens["office"]
	e.expect(t, 201, "POST", addonPricePath(fx.ClientID), office, addonPriceBody(flat, 250, "2027-03-01", "2027-03-31", householdNote))
	dropped := e.expect(t, 201, "POST", addonPricePath(fx.ClientID), office, addonPriceBody(flat, 0, "2027-04-01", "", ""))
	e.expect(t, 204, "DELETE", addonPricePath(fx.ClientID)+"/"+dropped["id"].(string), office, nil)

	rec := e.getRaw(t, "/api/v1/clients/"+fx.ClientID+"/export", office)
	if rec.Code != 200 {
		t.Fatalf("export: status %d: %s", rec.Code, rec.Body.Bytes())
	}
	files := unzip(t, rec.Body.Bytes())

	for _, want := range []string{`"amount_cents": 250`, "2027-03-01", householdNote, `"service_type_name": "Anfahrtspauschale AP"`} {
		if !bytes.Contains(files["vereinbarungen.json"], []byte(want)) {
			t.Errorf("vereinbarungen.json lacks %q: %s", want, files["vereinbarungen.json"])
		}
	}
	if bytes.Contains(files["vereinbarungen.json"], []byte(`"tenant_id"`)) {
		t.Error("vereinbarungen.json carries the tenant id")
	}
	if got := bytes.Count(files["protokoll.json"], []byte(`"client_addon_price"`)); got != 3 {
		t.Errorf("protokoll.json names the agreements %d times, want the create, create and delete entries (3): %s", got, files["protokoll.json"])
	}
	if !bytes.Contains(files["protokoll.json"], []byte(`"amountCents": 0`)) {
		t.Error("protokoll.json lacks the data copy of the deleted agreement")
	}
}
