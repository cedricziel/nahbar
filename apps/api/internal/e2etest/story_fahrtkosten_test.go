//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestStoriesFahrtkosten(t *testing.T) {
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	tenant := office.must(t, http.StatusOK, "GET", "/api/v1/tenant", nil).object(t)
	officeLabel, _ := tenant["officeAddress"].(string)
	if officeLabel == "" {
		officeLabel = "Büro"
	}
	lat, _ := tenant["officeLat"].(float64)
	lng, _ := tenant["officeLng"].(float64)
	atOffice := feldSpot{lat, lng}
	farHome := feldSpot{lat + 0.25, lng + 0.05}

	// firstLeg checks in and out at the client's spot on the fixture's day and
	// returns the trip that arrives at the client.
	firstLeg := func(t *testing.T, f *feldFixture, clientAt feldSpot) map[string]any {
		t.Helper()
		f.plan(t, 9)
		v := f.visits[9]
		office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v.id+"/checkin", feldBody(v.start, clientAt))
		office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v.id+"/checkout", feldBody(v.start.Add(time.Hour), clientAt))
		path := fmt.Sprintf("/api/v1/trips?employeeId=%s&month=%s", f.employeeID, f.day.Format("2006-01"))
		for _, trip := range office.must(t, http.StatusOK, "GET", path, nil).items(t) {
			if trip["toLabel"] == f.clientName {
				return trip
			}
		}
		t.Fatalf("no trip arrives at %s", f.clientName)
		return nil
	}

	// Story: fahrtkosten: Büro liegt näher
	t.Run("Büro liegt näher", func(t *testing.T) {
		clientAt := feldSpot{atOffice.lat + 0.01, atOffice.lng}
		f := newFeldFixture(t, office, clientAt, farHome)
		wantShortLeg(t, firstLeg(t, f, clientAt), officeLabel)
	})

	// Story: fahrtkosten: Wohnort liegt näher
	t.Run("Wohnort liegt näher", func(t *testing.T) {
		clientAt := feldSpot{farHome.lat + 0.01, farHome.lng}
		f := newFeldFixture(t, office, clientAt, farHome)
		wantShortLeg(t, firstLeg(t, f, clientAt), f.homeLabel)
	})
}

// wantShortLeg fails unless trip is a short leg of a few kilometres that starts at from.
func wantShortLeg(t *testing.T, trip map[string]any, from string) {
	t.Helper()
	if km, _ := trip["distanceKm"].(float64); trip["fromLabel"] != from || km <= 0 || km > 5 {
		t.Fatalf("first trip = %v, want the short way from %q", trip, from)
	}
}
