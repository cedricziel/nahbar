package api

import (
	"strings"
	"testing"

	"matthias/api/internal/pdf/pdftest"
)

type unsignedDeclaration struct {
	tenantFx
	base, path string
	id         string
}

// prepareDeclaration has the office prepare the client's only § 45b
// declaration for her digital signature.
func (e *itEnv) prepareDeclaration(t *testing.T) unsignedDeclaration {
	t.Helper()
	fx := unsignedDeclaration{tenantFx: e.newTenant(t)}
	e.exec(t, `UPDATE tenants SET name='T.i.G. GmbH' WHERE id=$1`, fx.ID)
	e.exec(t, `DELETE FROM assignment_declarations WHERE client_id=$1`, fx.ClientID)
	fx.base = "/api/v1/clients/" + fx.ClientID + "/assignment-declarations"
	created := e.expect(t, 201, "POST", fx.base, fx.Tokens["office"],
		map[string]any{"source": "digital", "budget": "entlastung", "validFrom": "2026-03-01"})
	fx.id = created["id"].(string)
	fx.path = fx.base + "/" + fx.id
	want := "Ich beauftrage die Pflegekasse, die mir zustehenden Leistungen nach § 45b SGB XI ab dem 01.03.2026 bis auf Widerruf an die T.i.G. GmbH zu zahlen."
	if created["text"] != want || created["signedAt"] != nil {
		t.Fatalf("prepared declaration: %v", created)
	}
	return fx
}

func (e *itEnv) marchCovered(t *testing.T, clientID string) string {
	t.Helper()
	return e.scalar(t, `SELECT assignment_covers($1,'entlastung','2026-03-01','2026-03-31')::text`, clientID)
}

// Story: abtretung-bei-unterschrift: Digital unterschreiben und ausdrucken
func TestTheClientSignsHerDeclarationAndTheOfficePrintsIt(t *testing.T) {
	e := newEnv(t)
	fx := e.prepareDeclaration(t)
	client, office := fx.Tokens["client"], fx.Tokens["office"]

	if got := e.marchCovered(t, fx.ClientID); got != "false" {
		t.Fatal("a declaration nobody signed covers March")
	}
	e.expect(t, 404, "GET", fx.path+"/document", office, nil)
	e.expect(t, 400, "POST", fx.path+"/signature", client, map[string]any{"signatureData": ""})
	e.expect(t, 400, "POST", fx.path+"/signature", client, map[string]any{"signatureData": "data:image/png;base64,AA=="})

	signed := e.expect(t, 200, "POST", fx.path+"/signature", client, map[string]any{"signatureData": testSignature})
	if signed["signedVia"] != "own_login" || signed["signedAt"] == nil || signed["documentId"] == nil {
		t.Fatalf("signed declaration: %v", signed)
	}
	if got := e.marchCovered(t, fx.ClientID); got != "true" {
		t.Error("the signed declaration does not cover March")
	}

	e.exec(t, `UPDATE tenants SET name='Umbenannt' WHERE id=$1`, fx.ID)
	e.exec(t, `UPDATE clients SET last_name='Anders' WHERE id=$1`, fx.ClientID)
	for _, token := range []string{office, client} {
		rec := e.getRaw(t, fx.path+"/document", token)
		text := strings.Join(strings.Fields(pdftest.Text(rec.Body.Bytes())), " ")
		for _, want := range []string{signed["text"].(string), "Karl Kunde", "Digital unterschrieben im eigenen Zugang"} {
			if rec.Code != 200 || !strings.Contains(text, want) {
				t.Errorf("%d, the document lacks %q\n%s", rec.Code, want, text)
			}
		}
	}
	if user, _, _ := e.auditEntry(t, fx.ID, "sign", "assignment_declaration", fx.id); user == "" {
		t.Error("the signature is not in the protocol")
	}
}

// Story: abtretung-bei-unterschrift: Auf einem Gerät der Verwaltung unterschreiben
func TestTheClientSignsOnADeviceOfTheOffice(t *testing.T) {
	e := newEnv(t)
	fx := e.prepareDeclaration(t)
	body := map[string]any{"signatureData": testSignature}

	for _, role := range []string{"teamlead", "field"} {
		e.expect(t, 403, "POST", fx.path+"/signature", fx.Tokens[role], body)
		e.expect(t, 403, "GET", fx.path+"/document", fx.Tokens[role], nil)
	}
	foreign := e.newTenant(t)
	e.expect(t, 404, "POST", fx.path+"/signature", foreign.Tokens["office"], body)
	e.expect(t, 404, "POST", fx.path+"/signature", foreign.Tokens["client"], body)

	signed := e.expect(t, 200, "POST", fx.path+"/signature", fx.Tokens["office"], body)
	if signed["signedVia"] != "office_device" {
		t.Fatalf("signed declaration: %v", signed)
	}
	text := pdftest.Text(e.getRaw(t, fx.path+"/document", fx.Tokens["office"]).Body.Bytes())
	if !strings.Contains(text, "auf einem Gerät des Betreuungsdienstes") {
		t.Errorf("the document does not say where it was signed\n%s", text)
	}
	e.expect(t, 404, "GET", fx.path+"/document", foreign.Tokens["office"], nil)
}

// Story: abtretung-bei-unterschrift: Unterschriebene Erklärung bleibt unverändert
func TestASignedDeclarationOnlyEnds(t *testing.T) {
	e := newEnv(t)
	fx := e.prepareDeclaration(t)
	office := fx.Tokens["office"]
	body := map[string]any{"signatureData": testSignature}
	e.expect(t, 200, "POST", fx.path+"/signature", office, body)

	e.expect(t, 409, "POST", fx.path+"/signature", office, body)
	e.expect(t, 409, "DELETE", fx.path, office, nil)
	e.expect(t, 409, "PUT", "/api/v1/clients/"+fx.ClientID, office, map[string]any{"assignmentValidFrom": "2026-02-01"})
	documents := "/api/v1/clients/" + fx.ClientID + "/documents?kind=abtretung&declarationId=" + fx.id
	if status, out, _ := e.postFile(t, documents, office, "", "a.pdf", pdfBytes); status != 409 {
		t.Errorf("upload over a signed declaration: %d %v", status, out)
	}
	if _, err := e.owner.Exec(t.Context(), `UPDATE assignment_declarations SET text='anders' WHERE id=$1`, fx.id); err == nil {
		t.Error("the database lets a signed text change")
	}

	e.expect(t, 200, "POST", fx.path+"/withdrawal", office, map[string]any{"validUntil": "2026-03-15"})
	if got := e.marchCovered(t, fx.ClientID); got != "false" {
		t.Error("a declaration withdrawn on 15 March covers all of March")
	}
}

// Story: abtretung-bei-unterschrift: Nicht unterschriebene Erklärung zählt nicht
func TestAnUnsignedDeclarationIsDeletedNotWithdrawn(t *testing.T) {
	e := newEnv(t)
	fx := e.prepareDeclaration(t)
	office := fx.Tokens["office"]

	if out := e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, office, nil); out["assignmentSigned"] != false {
		t.Error("the client counts as signed")
	}
	e.expect(t, 409, "POST", fx.path+"/withdrawal", office, map[string]any{"validUntil": "2026-03-15"})
	e.expect(t, 403, "DELETE", fx.path, fx.Tokens["client"], nil)
	if status, _ := e.call(t, "DELETE", fx.path, office, nil); status != 204 {
		t.Fatalf("delete: %d", status)
	}
	if got := e.declarationsOf(t, office, fx.ClientID); len(got) != 0 {
		t.Errorf("declarations left: %v", got)
	}
	e.expect(t, 422, "POST", fx.base, office, map[string]any{
		"source": "digital", "budget": "entlastung", "validFrom": "2026-03-01", "validUntil": "2026-12-31"})
}

// The § 39 declaration is the newer document, the bundle still takes § 45b.
func TestTheBillingBundleTakesTheReliefDeclaration(t *testing.T) {
	e := newEnv(t)
	fx := e.newBillingRunFx(t)
	office := fx.Tokens["office"]
	e.exec(t, `DELETE FROM assignment_declarations WHERE client_id=$1`, fx.ready)
	base := "/api/v1/clients/" + fx.ready + "/assignment-declarations"
	for _, budget := range []string{"entlastung", "verhinderung"} {
		d := e.expect(t, 201, "POST", base, office,
			map[string]any{"source": "digital", "budget": budget, "validFrom": "2026-01-01"})
		e.expect(t, 200, "POST", base+"/"+d["id"].(string)+"/signature", office, map[string]any{"signatureData": testSignature})
	}
	e.expect(t, 200, "POST", "/api/v1/invoices/billing-run", office,
		map[string]any{"month": "2026-11", "clientIds": []string{fx.ready}})

	rec := e.getRaw(t, "/api/v1/invoices/billing-run/bundle?month=2026-11&payer="+fx.PayerID, office)
	text := strings.Join(strings.Fields(pdftest.Text(rec.Body.Bytes())), " ")
	if rec.Code != 200 || !strings.Contains(text, "Leistungen nach § 45b SGB XI ab dem") || strings.Contains(text, "Leistungen nach § 39 SGB XI ab dem") {
		t.Errorf("%d, the bundle lacks the § 45b declaration or takes another\n%s", rec.Code, text)
	}
}
