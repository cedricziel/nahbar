package api

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// billedMarch generates and issues the invoice of March for the client and
// returns its id.
func (e *itEnv) billedMarch(t *testing.T, fx tenantFx) string {
	t.Helper()
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
	return id
}

// Story: leistungsnachweis-vordruck: Abgerechnete Stunden
func TestProofSheetBilledHoursMatchTheInvoice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 3, 2, 10, 2, 0, 0, time.UTC), 38)
	id := e.billedMarch(t, fx)
	office := fx.Tokens["office"]

	billed := 0
	for _, l := range e.expect(t, 200, "GET", "/api/v1/invoices/"+id, office, nil)["lines"].([]any) {
		billed += int(l.(map[string]any)["quantityMinutes"].(float64))
	}
	if billed != 45 {
		t.Fatalf("the invoice bills %d minutes, want 45", billed)
	}
	text := e.pdfText(t, "/api/v1/invoices/"+id+"/proof.pdf", office)
	for _, want := range []string{"38", fmt.Sprintf("abgerechnet: %d:%02d Std.", billed/60, billed%60), "tatsächlich: 0:38 Std."} {
		if !strings.Contains(text, want) {
			t.Errorf("proof lacks %q\n%s", want, text)
		}
	}
}

// Story: leistungsnachweis-vordruck: Vertragsart nach § 45b
func TestProofHeaderNamesThePflegekasseAndContract(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.billedMarch(t, fx)

	text := e.pdfText(t, "/api/v1/invoices/"+id+"/proof.pdf", fx.Tokens["office"])
	for _, want := range []string{"Kasse – § 45b SGB XI", "A123456780", "01.03.2026 – 31.03.2026"} {
		if !strings.Contains(text, want) {
			t.Errorf("proof lacks %q\n%s", want, text)
		}
	}
}

// Story: leistungsnachweis-vordruck: Kein Selbstzahler bei Versicherten
func TestProofNamesThePflegekasseWhenTheMonthIsBilledPrivately(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	selfPayer := e.scalar(t, `INSERT INTO payers (tenant_id, name, type) VALUES ($1,'Selbstzahler','self_payer') RETURNING id::text`, fx.ID)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	e.exec(t, `UPDATE clients SET billing_mode='private' WHERE id=$1`, fx.ClientID)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	e.exec(t, `UPDATE invoices SET payer_id=$2 WHERE id=$1`, id, selfPayer)

	for name, path := range map[string]string{
		"invoice": "/api/v1/invoices/" + id + "/proof.pdf",
		"month":   "/api/v1/clients/" + fx.ClientID + "/proof.pdf?month=2026-03",
	} {
		text := e.pdfText(t, path, office)
		if !strings.Contains(text, "Kasse – Privat") || strings.Contains(text, "Selbstzahler") || strings.Contains(text, "§ 45b SGB XI") {
			t.Errorf("proof per %s names the wrong payer or contract\n%s", name, text)
		}
	}
}

func TestProofOfAnUnbilledMonthFollowsTheBillingMode(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	path := "/api/v1/clients/" + fx.ClientID + "/proof.pdf?month=2026-03"
	office := fx.Tokens["office"]

	if text := e.pdfText(t, path, office); !strings.Contains(text, "Kasse – § 45b SGB XI") || strings.Contains(text, "Privat") {
		t.Errorf("a client with Abtretung is billed to the Kasse\n%s", text)
	}
	e.exec(t, `UPDATE clients SET billing_mode='private' WHERE id=$1`, fx.ClientID)
	if text := e.pdfText(t, path, office); !strings.Contains(text, "Kasse – Privat") || strings.Contains(text, "§ 45b SGB XI") {
		t.Errorf("a private client's month is Privat\n%s", text)
	}
}

func TestProofSaysSelbstzahlerOnlyWithoutInsurer(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	selfPayer := e.scalar(t, `INSERT INTO payers (tenant_id, name, type) VALUES ($1,'Selbstzahler','self_payer') RETURNING id::text`, fx.ID)
	e.exec(t, `UPDATE clients SET payer_id=$2, insurance_number='' WHERE id=$1`, fx.ClientID, selfPayer)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	office := fx.Tokens["office"]
	path := "/api/v1/clients/" + fx.ClientID + "/proof.pdf?month=2026-03"

	if text := e.pdfText(t, path, office); !strings.Contains(text, "Selbstzahler – § 45b SGB XI") {
		t.Errorf("a client without insurer and number is no Selbstzahler\n%s", text)
	}
	e.exec(t, `UPDATE clients SET insurance_number='A123456780' WHERE id=$1`, fx.ClientID)
	if text := e.pdfText(t, path, office); strings.Contains(text, "Selbstzahler") {
		t.Errorf("an insured client is named Selbstzahler\n%s", text)
	}
}

// Story: leistungsnachweis-vordruck: Verhinderungspflege im selben Monat
func TestProofNamesBothContractsOfAMonth(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	respite := e.scalar(t, `INSERT INTO service_types (tenant_id, code, name, category, price_cents)
		VALUES ($1,'VP','Verhinderungspflege','verhinderungspflege',3000) RETURNING id::text`, fx.ID)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	second := e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, 7), 60)
	e.exec(t, `UPDATE visits SET service_type_id=$1 WHERE id=$2`, respite, second)

	text := e.pdfText(t, "/api/v1/clients/"+fx.ClientID+"/proof.pdf?month=2026-03", fx.Tokens["office"])
	for _, want := range []string{"Kasse – § 45b SGB XI, Verhinderungspflege § 39 SGB XI", "Einzelbetreuung", "Verhinderungspflege"} {
		if !strings.Contains(text, want) {
			t.Errorf("proof lacks %q\n%s", want, text)
		}
	}
}

// Story: leistungsnachweis-vordruck: Monatsunterschrift vermerkt
func TestProofNotesTheMonthSignature(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	e.exec(t, `UPDATE visits SET signature_data=''`)
	e.exec(t, `INSERT INTO care_proofs (tenant_id, client_id, month, signed_at, signature_data)
		VALUES ($1,$2,'2026-03-01','2026-04-01 10:00+02',$3)`, fx.ID, fx.ClientID, testSignature)

	text := e.pdfText(t, "/api/v1/clients/"+fx.ClientID+"/proof.pdf?month=2026-03", fx.Tokens["office"])
	if !strings.Contains(text, "Monatsunterschrift vom 01.04.2026") {
		t.Errorf("no note about the month signature\n%s", text)
	}
	if strings.Contains(text, "Alle Einsätze unterschrieben") {
		t.Error("unsigned visits pass as signed")
	}
}

// Story: leistungsnachweis-vordruck: Einsätze einzeln unterschrieben
func TestProofNotesVisitsSignedOneByOne(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, 7), 90)

	text := e.pdfText(t, "/api/v1/clients/"+fx.ClientID+"/proof.pdf?month=2026-03", fx.Tokens["office"])
	if !strings.Contains(text, "Alle Einsätze unterschrieben") {
		t.Errorf("no note about the signed visits\n%s", text)
	}
}

// Story: leistungsnachweis-vordruck: Anfahrt im Raster
func TestProofShowsTheAnfahrtPerBilledVisit(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.withAddon(t, fx, e.addFlatService(t, fx, "AP", 500))
	for i := 0; i < 3; i++ {
		e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, i*7), 60)
	}
	id := e.billedMarch(t, fx)
	office := fx.Tokens["office"]

	for name, path := range map[string]string{
		"invoice": "/api/v1/invoices/" + id + "/proof.pdf",
		"month":   "/api/v1/clients/" + fx.ClientID + "/proof.pdf?month=2026-03",
	} {
		text := strings.Join(strings.Fields(e.pdfText(t, path, office)), " ")
		if !strings.Contains(text, "Anfahrt 1 1 1 3") {
			t.Errorf("proof per %s lacks the Anfahrt row with three visits\n%s", name, text)
		}
	}
}

// Story: leistungsnachweis-vordruck: Anfahrt im Raster
func TestProofShowsTheAnfahrtOfVisitsNotYetBilled(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.withAddon(t, fx, e.addFlatService(t, fx, "AP", 500))
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)

	text := strings.Join(strings.Fields(e.pdfText(t, "/api/v1/clients/"+fx.ClientID+"/proof.pdf?month=2026-03", fx.Tokens["office"])), " ")
	if !strings.Contains(text, "Anfahrt 1 1 ") {
		t.Errorf("proof lacks the Anfahrt of the visit the invoice will bill\n%s", text)
	}
}

// Both carers of a double staffing travel, so the Anfahrt row counts two.
func TestProofCountsTwoAnfahrtenForADoubleStaffing(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.withAddon(t, fx, e.addFlatService(t, fx, "AP", 500))
	e.addPair(t, fx, fx.ClientID, time.Date(2026, 3, 10, 10, 0, 0, 0, time.UTC), 60)

	text := strings.Join(strings.Fields(e.pdfText(t, "/api/v1/clients/"+fx.ClientID+"/proof.pdf?month=2026-03", fx.Tokens["office"])), " ")
	if !strings.Contains(text, "Anfahrt 2 2") {
		t.Errorf("proof lacks two Anfahrten for the two carers\n%s", text)
	}
}

// Story: leistungsnachweis-vordruck: Ohne Anfahrtspauschale
func TestProofHasNoAnfahrtWithoutAddon(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.billedMarch(t, fx)

	text := e.pdfText(t, "/api/v1/invoices/"+id+"/proof.pdf", fx.Tokens["office"])
	if strings.Contains(text, "Anfahrt") {
		t.Errorf("proof mentions an Anfahrt without a fee\n%s", text)
	}
}
