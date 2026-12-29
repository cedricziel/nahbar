//go:build e2e

package e2etest

import (
	"net/http"
	"testing"
	"time"
)

// The journey of the change einkaufsfahrten through the public API: Petra
// drives with her client twice, a resend adds nothing, she signs the month's
// statement, and a trip that arrives afterwards leaves it alone and goes into
// a supplement. It carries no "Story:" tag: every scenario it touches is
// tagged on the finer tests of shopping_trips_integration_test.go.
func TestJourneyEinkaufsfahrten(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	tenant := office.must(t, http.StatusOK, "GET", "/api/v1/tenant", nil).object(t)
	lat, _ := tenant["officeLat"].(float64)
	lng, _ := tenant["officeLng"].(float64)
	clientAt := feldSpot{lat + 0.01, lng}
	f := newFeldFixture(t, office, clientAt, feldSpot{lat + 0.02, lng})
	f.plan(t, 9)
	f.publish(t)
	petra, v := f.login(t), f.visits[9]
	month := f.day.Format("2006-01")
	path := "/api/v1/visits/" + v.id + "/shopping-trips"
	drive := func(key string, km float64, companyCar bool) map[string]any {
		t.Helper()
		return feldSend(t, petra, v, "shopping-trips", key+f.run, map[string]any{"distanceKm": km, "companyCar": companyCar}).
			expectStatus(t, http.StatusCreated).object(t)
	}

	if res := petra.send(t, "POST", path, map[string]any{"distanceKm": 5, "companyCar": false}, nil); res.status != http.StatusConflict {
		t.Fatalf("trip before the check-in: status %d: %s, want 409", res.status, res.body)
	}
	feldSend(t, petra, v, "checkin", "", feldBody(v.start, clientAt)).expectStatus(t, http.StatusOK)
	first, again := drive("a", 6.4, false), drive("a", 6.4, false)
	if first["id"] != again["id"] {
		t.Fatalf("the resend added a second trip: %v and %v", first["id"], again["id"])
	}
	if own := drive("b", 3.1, true); own["amountCents"] != 0.0 {
		t.Errorf("trip in a company car: amount %v, want 0", own["amountCents"])
	}
	feldSend(t, petra, v, "checkout", "", feldBody(v.start.Add(time.Hour), clientAt)).expectStatus(t, http.StatusOK)

	generate := func() map[string]any {
		t.Helper()
		return office.must(t, http.StatusCreated, "POST", "/api/v1/travel-statements/generate",
			map[string]any{"employeeId": f.employeeID, "month": month}).object(t)
	}
	id := generate()["id"].(string)
	office.must(t, http.StatusOK, "POST", "/api/v1/travel-statements/"+id+"/submit", nil)
	office.must(t, http.StatusOK, "POST", "/api/v1/travel-statements/"+id+"/approve", nil)
	signed := petra.must(t, http.StatusOK, "POST", "/api/v1/travel-statements/"+id+"/sign",
		map[string]any{"signature": proofSignature}).object(t)

	late := drive("c", 10, false)
	if late["statementId"] != nil && late["statementId"] != "" {
		t.Fatalf("the late trip joined the signed statement %v", late["statementId"])
	}
	supplement := generate()
	if supplement["supplement"] != true || supplement["totalKm"] != 10.0 || supplement["totalCents"] != late["amountCents"] {
		t.Errorf("supplement = %v, want only the late trip of 10 km", supplement)
	}
	after := statementOf(t, petra, id)
	for _, field := range []string{"totalKm", "totalCents", "status", "signedAt"} {
		if after[field] != signed[field] {
			t.Errorf("signed statement: %s changed from %v to %v", field, signed[field], after[field])
		}
	}
}
