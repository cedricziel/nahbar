package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"matthias/api/internal/pdf/pdftest"
)

// letter fetches a dunning letter and returns the response with its body text.
func (e *itEnv) letter(token, invoiceID string, level any) (*httptest.ResponseRecorder, string) {
	rec := e.raw(http.MethodGet, fmt.Sprintf("/api/v1/invoices/%s/dunning/%v/pdf", invoiceID, level), token)
	return rec, pdftest.Text(rec.Body.Bytes())
}

// Story: mahnwesen: Schreiben der ersten Mahnung abrufen
func TestDunningLetterPerLevel(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.exec(t, `UPDATE tenants SET street='Hauptstr. 1', zip='40213', city='Düsseldorf' WHERE id=$1`, fx.ID)
	id := e.overdueInvoice(t, fx, "issued", 128000, 20)
	number := e.scalar(t, `SELECT number FROM invoices WHERE id=$1`, id)

	cases := []struct{ title, fee, open string }{
		{"Zahlungserinnerung", "", "1.280,00"},
		{"1. Mahnung", "5,00", "1.285,00"},
		{"2. Mahnung", "15,00", "1.295,00"},
	}
	for level, want := range cases {
		e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": level})
		rec, body := e.letter(office, id, level+1)
		if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/pdf" {
			t.Fatalf("level %d: %d %s", level+1, rec.Code, rec.Header().Get("Content-Type"))
		}
		if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "Mahnung_"+number+"_Stufe"+strconv.Itoa(level+1)+".pdf") {
			t.Errorf("level %d: Content-Disposition %q", level+1, cd)
		}
		wants := []string{want.title, fx.Slug, "Hauptstr. 1", number, "1.280,00", want.open}
		if want.fee != "" {
			wants = append(wants, want.fee)
		}
		for _, text := range wants {
			if !strings.Contains(body, text) {
				t.Errorf("level %d: letter is missing %q", level+1, text)
			}
		}
	}
}

// Story: mahnwesen: Gebühr nach dem Versand geändert
func TestDunningLetterKeepsTheFeeThatWasCharged(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 10000, 20)
	e.expect(t, 200, "PUT", "/api/v1/dunning/fees", office, map[string]any{"feeCents": []int{250, 500, 1000}})
	e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 0})
	e.expect(t, 200, "PUT", "/api/v1/dunning/fees", office, map[string]any{"feeCents": []int{900, 500, 1000}})

	_, body := e.letter(office, id, 1)
	if !strings.Contains(body, "2,50") || !strings.Contains(body, "102,50") || strings.Contains(body, "9,00") {
		t.Fatalf("letter must show the fee charged at the time, not the current setting")
	}
}

// Story: mahnwesen: Stufe noch nicht erfasst
func TestDunningLetterRequiresRecordedLevel(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 10000, 20)
	e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 0})

	for level, want := range map[any]int{2: 404, 3: 404, 0: 400, 4: 400, "x": 400} {
		if rec, _ := e.letter(office, id, level); rec.Code != want {
			t.Errorf("level %v: status %d, want %d", level, rec.Code, want)
		}
	}
	if rec, _ := e.letter(office, "not-a-uuid", 1); rec.Code != 400 {
		t.Errorf("bad invoice id: status %d", rec.Code)
	}
}

func TestDunningLetterRolesAndTenants(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	id := e.overdueInvoice(t, a, "issued", 10000, 20)
	e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", a.Tokens["office"], map[string]any{"fromLevel": 0})

	for role, want := range map[string]int{"office": 200, "pdl": 200, "teamlead": 403, "field": 403, "client": 403} {
		if rec, _ := e.letter(a.Tokens[role], id, 1); rec.Code != want {
			t.Errorf("%s: status %d, want %d", role, rec.Code, want)
		}
	}
	if rec, _ := e.letter(b.Tokens["office"], id, 1); rec.Code != 404 {
		t.Errorf("foreign tenant: status %d, want 404", rec.Code)
	}
}

// Story: mahnwesen: Schreiben an eine Pflegekasse
func TestDunningLetterToPublicPayerIsAReminderWithoutFees(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.invoiceForPayer(t, fx, "pflegekasse")
	for level, title := range []string{"Zahlungserinnerung", "2. Zahlungserinnerung", "3. Zahlungserinnerung"} {
		e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": level})
		rec, body := e.letter(office, id, level+1)
		if rec.Code != 200 || !strings.Contains(body, title) {
			t.Fatalf("level %d: %d, missing %q", level+1, rec.Code, title)
		}
		for _, banned := range []string{"Mahnung", "Mahngebühr"} {
			if strings.Contains(body, banned) {
				t.Errorf("level %d: letter to a public payer mentions %q", level+1, banned)
			}
		}
	}
}
