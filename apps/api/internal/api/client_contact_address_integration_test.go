package api

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

var daughterWithAddress = map[string]any{
	"name": "Tochter Anna", "relation": "Tochter", "phone": "0171 1", "email": "",
	"street": "Angehörigenweg 7", "zip": "41460", "city": "Neuss", "authorized": true,
}

func firstContact(t *testing.T, client map[string]any) map[string]any {
	t.Helper()
	contacts, _ := client["contacts"].([]any)
	if len(contacts) == 0 {
		t.Fatalf("no contact in %v", client)
	}
	return contacts[0].(map[string]any)
}

func TestClientContactAddress(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, path := fx.Tokens["office"], "/api/v1/clients/"+fx.ClientID
	save := func(t *testing.T, status int, contact map[string]any) map[string]any {
		t.Helper()
		return e.expect(t, status, "PUT", path, office, map[string]any{"contacts": []any{contact}})
	}

	// Story: kunden-eingabehilfen: Anschrift eines Angehörigen speichern
	t.Run("address is stored", func(t *testing.T) {
		save(t, http.StatusOK, daughterWithAddress)
		got := firstContact(t, e.expect(t, http.StatusOK, "GET", path, office, nil))
		for _, key := range []string{"street", "zip", "city"} {
			if got[key] != daughterWithAddress[key] {
				t.Errorf("%s = %v, want %v", key, got[key], daughterWithAddress[key])
			}
		}
	})

	// Story: kunden-eingabehilfen: Kontakt ohne Anschrift bleibt gültig
	t.Run("contact without address stays valid", func(t *testing.T) {
		e.exec(t, `UPDATE clients SET contacts='[{"name":"Sohn Ben"}]' WHERE id=$1`, fx.ClientID)
		got := firstContact(t, e.expect(t, http.StatusOK, "PUT", path, office, map[string]any{"notes": "neu"}))
		if got["name"] != "Sohn Ben" || got["street"] != "" || got["zip"] != "" || got["city"] != "" {
			t.Errorf("contact = %v", got)
		}
		save(t, http.StatusOK, map[string]any{"name": "Sohn Ben"})
	})

	// Story: kunden-eingabehilfen: Unbrauchbare Postleitzahl eines Kontakts
	t.Run("invalid postal code", func(t *testing.T) {
		got := save(t, http.StatusUnprocessableEntity, map[string]any{"name": "Sohn Ben", "zip": "4146"})
		if fields, _ := got["fields"].(map[string]any); fields["contacts[0].zip"] != "invalid" {
			t.Errorf("fields = %v", got)
		}
	})
}

// Story: kunden-eingabehilfen: Anschrift eines Kontakts in Auskunft und Löschung
func TestClientContactAddressInExportAndErasure(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	path := "/api/v1/clients/" + fx.ClientID
	e.expect(t, http.StatusOK, "PUT", path, fx.Tokens["office"], map[string]any{"contacts": []any{daughterWithAddress}})

	res := e.getRaw(t, path+"/export", fx.Tokens["pdl"])
	if res.Code != http.StatusOK {
		t.Fatalf("export: %d %s", res.Code, res.Body)
	}
	if files := unzip(t, res.Body.Bytes()); !strings.Contains(string(files["stammdaten.json"]), "Angehörigenweg 7") {
		t.Errorf("export misses the contact address: %s", files["stammdaten.json"])
	}

	long := time.Now().AddDate(-12, 0, 0)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", long, 60)
	e.addIssuedInvoice(t, fx, fx.ClientID, visit, long, 4500)
	e.exec(t, `UPDATE clients SET status='ended', end_date=$2 WHERE id=$1`, fx.ClientID, long)
	e.expect(t, http.StatusOK, "POST", path+"/erasure", fx.Tokens["pdl"], map[string]string{"confirmName": "Karl Kunde"})
	if n := e.scalar(t, `SELECT count(*)::text FROM (
			SELECT contacts::text AS t FROM clients WHERE id=$1
			UNION ALL SELECT coalesce(before::text,'')||coalesce(after::text,'') FROM audit_log WHERE tenant_id=$2
		) x WHERE t LIKE '%Angehörigenweg%'`, fx.ClientID, fx.ID); n != "0" {
		t.Errorf("the contact address survived erasure in %s rows", n)
	}
}

// Story: kunden-eingabehilfen: Keine Anschrift eines Angehörigen in der Feld-App
func TestFieldVisitCarriesNoContactAddress(t *testing.T) {
	w := newIntakeVisitWorld(t)
	w.e.expect(t, http.StatusOK, "PUT", "/api/v1/clients/"+w.fx.ClientID, w.fx.Tokens["office"],
		map[string]any{"contacts": []any{daughterWithAddress}})
	_, body := w.raw(t, http.StatusOK, "/api/v1/visits/"+w.visit, w.fx.Tokens["field"])
	if !strings.Contains(body, "Tochter Anna") {
		t.Fatalf("the visit lost the contact: %s", body)
	}
	if strings.Contains(body, "Angehörigenweg") || strings.Contains(body, "Neuss") {
		t.Errorf("the field app gets the contact address: %s", body)
	}
}
