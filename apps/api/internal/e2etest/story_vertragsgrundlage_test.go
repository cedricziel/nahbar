//go:build e2e

package e2etest

import (
	"crypto/rand"
	"net/http"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/pdf/pdftest"
)

// Story tests of the change vertragsgrundlage-auf-rechnung: the contract basis
// (§ 45b, Verhinderungspflege § 39 or Privat) on the Leistungsnachweis and on
// every invoice.

const vertragsgrundlagePending = "change vertragsgrundlage-auf-rechnung is specified, not built"

// vertragWorld is Frau Meier in the last month: an E2E client with a Pflegekasse
// whom Petra visits on two days, billed to the Kasse for one and privately for
// the other.
type vertragWorld struct {
	root      *testing.T // the test whose end cancels the invoices, not that of a subtest
	f         *feldFixture
	office    *session
	petra     *session
	payerID   string
	payerName string
}

func newVertragWorld(t *testing.T) *vertragWorld {
	t.Helper()
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	f := newFeldFixture(t, office, feldSpot{51.22, 6.78}, feldSpot{51.20, 6.75})
	f.inLastMonth()
	w := &vertragWorld{root: t, f: f, office: office, payerName: e2ePrefix + " AOK Vertrag " + strings.ToLower(rand.Text()[:6])}
	w.payerID = office.must(t, http.StatusCreated, "POST", "/api/v1/payers",
		map[string]any{"name": w.payerName, "type": "pflegekasse"}).object(t)["id"].(string)
	t.Cleanup(func() { office.send(t, "DELETE", "/api/v1/payers/"+w.payerID, nil, nil) })
	w.petra = f.login(t)
	return w
}

// bill puts the client on the Pflegekasse (Abtretung) or on private billing.
func (w *vertragWorld) bill(t *testing.T, mode string) {
	t.Helper()
	f := w.f
	body := map[string]any{
		"firstName": e2ePrefix, "lastName": "Feld " + f.run, "birthDate": "1940-01-01", "careLevel": 2,
		"street": "Teststraße 1", "zip": "40217", "city": "Düsseldorf", "lat": 51.22, "lng": 6.78,
		"billingMode": mode, "payerId": w.payerID, "insuranceNumber": "A123456780", "status": "active",
		"startDate": day(truncateLocalDay(time.Now()).AddDate(0, -3, 0)), "contacts": []any{},
	}
	if mode == "assignment" {
		body["assignmentSigned"], body["assignmentValidFrom"] = true, body["startDate"]
	}
	w.office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+f.clientID, body)
}

// serve has Petra do a one-hour visit of the given service on the given day.
func (w *vertragWorld) serve(t *testing.T, on time.Time, serviceTypeID string) {
	t.Helper()
	f := w.f
	f.day, f.serviceTypeID = on, serviceTypeID
	f.plan(t, 9)
	f.publish(t)
	v := f.visits[9]
	desk := feldSpot{51.22, 6.78}
	feldSend(t, w.petra, v, "checkin", "", feldBody(v.start, desk)).expectStatus(t, http.StatusOK)
	feldSend(t, w.petra, v, "checkout", "", feldBody(v.start.Add(time.Hour), desk)).expectStatus(t, http.StatusOK)
}

// invoice bills the visits of one day and issues the invoice.
func (w *vertragWorld) invoice(t *testing.T, on time.Time) string {
	t.Helper()
	id := w.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
		"clientId": w.f.clientID, "periodStart": day(on), "periodEnd": day(on),
	}).object(t)["id"].(string)
	w.office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+id+"/issue", map[string]any{"confirmUnsigned": true})
	w.root.Cleanup(func() {
		w.office.must(w.root, http.StatusCreated, "POST", "/api/v1/invoices/"+id+"/cancel", map[string]any{"reason": e2ePrefix + " cleanup"})
	})
	return id
}

// text is what the PDF at path shows, with the whitespace collapsed.
func (w *vertragWorld) text(t *testing.T, path string) string {
	t.Helper()
	return strings.Join(strings.Fields(pdftest.Text(w.office.must(t, http.StatusOK, "GET", path, nil).body)), " ")
}

// Story: leistungsnachweis-vordruck: Kasse und Privat im selben Monat
func TestStoryKasseUndPrivatImSelbenMonat(t *testing.T) {
	w := newVertragWorld(t)
	service := w.f.serviceTypeID
	last := lastMonthDay()
	earlier := last.AddDate(0, 0, -1)
	for isoWeekday(earlier) > 5 {
		earlier = earlier.AddDate(0, 0, -1)
	}

	w.bill(t, "assignment")
	w.serve(t, earlier, service)
	w.invoice(t, earlier)
	w.bill(t, "private")
	w.serve(t, last, service)
	w.invoice(t, last)

	text := w.text(t, "/api/v1/clients/"+w.f.clientID+"/proof.pdf?month="+last.Format("2006-01"))
	if want := w.payerName + " – § 45b SGB XI, Privat"; !strings.Contains(text, want) {
		t.Errorf("the Leistungsnachweis of the month lacks %q:\n%s", want, text)
	}
}

// service creates an E2E service of the category and has it removed again.
func (w *vertragWorld) service(t *testing.T, name, category string, extra map[string]any) string {
	t.Helper()
	body := map[string]any{
		"code": "VG" + strings.ToUpper(rand.Text()[:5]), "name": e2ePrefix + " " + name + " " + w.f.run, "category": category, "unit": "hour",
		"priceCents": 3000, "billingUnit": "minutes", "validFrom": "2000-01-01", "active": true,
	}
	for k, v := range extra {
		body[k] = v
	}
	id := w.office.must(t, http.StatusCreated, "POST", "/api/v1/service-types", body).object(t)["id"].(string)
	t.Cleanup(func() {
		body["active"] = false
		w.office.must(t, http.StatusOK, "PUT", "/api/v1/service-types/"+id, body)
	})
	return id
}

// billed has Petra do one visit of the service on the last month's last
// workday and bills it to the Kasse (mode "assignment") or to the client
// ("private"). It returns the invoice.
func (w *vertragWorld) billed(t *testing.T, mode, serviceTypeID string) string {
	t.Helper()
	on := lastMonthDay()
	w.bill(t, mode)
	w.serve(t, on, serviceTypeID)
	return w.invoice(t, on)
}

// Story: vertragsgrundlage-rechnung: Kassenrechnung nach § 45b
func TestStoryKassenrechnungNach45b(t *testing.T) {
	w := newVertragWorld(t)
	flat := w.service(t, "Anfahrtspauschale", "begleitung", map[string]any{"unit": "Einsatz", "priceCents": 500, "billingUnit": "per_visit"})
	care := w.service(t, "Unterstützung im Alltag", "begleitung", map[string]any{"addonServiceTypeId": flat})
	id := w.billed(t, "assignment", care)

	text := w.text(t, "/api/v1/invoices/"+id+"/pdf")
	for _, want := range []string{"Vertragsgrundlage: § 45b SGB XI", "Abrechnung aufgrund Abtretungserklärung", "Anfahrtspauschale"} {
		if !strings.Contains(text, want) {
			t.Errorf("the Kassenrechnung lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Abrechnung nach § 45b") {
		t.Errorf("the Kassenrechnung still carries the fixed § 45b sentence:\n%s", text)
	}
}

// Story: vertragsgrundlage-rechnung: Kassenrechnung über Verhinderungspflege
func TestStoryKassenrechnungVerhinderungspflege(t *testing.T) {
	w := newVertragWorld(t)
	id := w.billed(t, "assignment", w.service(t, "Verhinderungspflege", "verhinderungspflege", nil))

	text := w.text(t, "/api/v1/invoices/"+id+"/pdf")
	if !strings.Contains(text, "Vertragsgrundlage: Verhinderungspflege § 39 SGB XI") || strings.Contains(text, "§ 45b SGB XI") {
		t.Errorf("the Verhinderungspflege invoice names the wrong Vertragsgrundlage:\n%s", text)
	}
}

// Story: vertragsgrundlage-rechnung: Privatrechnung
func TestStoryPrivatrechnungVertragsgrundlage(t *testing.T) {
	w := newVertragWorld(t)
	id := w.billed(t, "private", w.f.serviceTypeID)

	text := w.text(t, "/api/v1/invoices/"+id+"/pdf")
	if !strings.Contains(text, "Vertragsgrundlage: Privat") || strings.Contains(text, "Abtretungserklärung") || strings.Contains(text, "§ 45b SGB XI") {
		t.Errorf("the private invoice names the wrong Vertragsgrundlage:\n%s", text)
	}
}

// Story: vertragsgrundlage-rechnung: Vertragsgrundlage im Rechnungsdetail
// The API half; the app half is in integration_test/vertragsgrundlage_test.dart.
func TestStoryRechnungsdetailLiefertContractBasis(t *testing.T) {
	w := newVertragWorld(t)
	id := w.billed(t, "assignment", w.f.serviceTypeID)

	detail := w.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+id, nil).object(t)
	if basis, _ := detail["contractBasis"].([]any); len(basis) != 1 || basis[0] != "§ 45b SGB XI" {
		t.Errorf("contractBasis = %v, want exactly [§ 45b SGB XI]", detail["contractBasis"])
	}
}
