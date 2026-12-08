package api

import (
	"strings"
	"testing"
)

// Story: feldapp: Unvollständige Position
func TestCheckInRejectsIncompletePositions(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := fx.Tokens["field"]
	visit := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")

	for name, body := range map[string]map[string]any{
		"latitude only":             {"lat": 51.2},
		"longitude only":            {"lng": 6.7},
		"accuracy without position": {"accuracy": 12.0},
		"latitude out of range":     {"lat": 91.0, "lng": 6.7},
		"longitude out of range":    {"lat": 51.2, "lng": 181.0},
		"negative accuracy":         {"lat": 51.2, "lng": 6.7, "accuracy": -1.0},
	} {
		t.Run(name, func(t *testing.T) {
			e.expect(t, 400, "POST", "/api/v1/visits/"+visit+"/checkin", field, body)
		})
	}
	if got := e.scalar(t, `SELECT status||' '||(start_lat IS NULL)::text FROM visits WHERE id=$1`, visit); got != "planned true" {
		t.Fatalf("a refused check-in changed the visit: %s", got)
	}
}

// Story: fahrtkosten: Position bei Einsatzbeginn
func TestCheckInStoresPositionAccuracyAndTime(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")

	e.checkIn(t, fx, visit, syncDay+"T06:03:00Z", map[string]any{"lat": 51.2277, "lng": 6.7735, "accuracy": 12.5})

	got := e.scalar(t, `SELECT start_lat::text||' '||start_lng::text||' '||start_accuracy::text||' '||to_char(actual_start AT TIME ZONE 'UTC','HH24:MI')
		FROM visits WHERE id=$1`, visit)
	if got != "51.2277 6.7735 12.5 06:03" {
		t.Fatalf("stored start position %q, want latitude, longitude, accuracy and time of the check-in", got)
	}
}

// Story: feldapp: Unterschrift erfassen
func TestCheckOutStoresTheSignatureWithTheVisit(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := fx.Tokens["field"]
	visit := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")
	e.checkIn(t, fx, visit, syncDay+"T06:00:00Z", nil)

	e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/checkout", field,
		map[string]any{"timestamp": syncDay + "T07:00:00Z", "signatureData": testSignature})

	if got := e.scalar(t, `SELECT signature_data FROM visits WHERE id=$1`, visit); got != testSignature {
		t.Fatalf("stored signature %q, want the PNG the device sent", got)
	}
	shown := e.expect(t, 200, "GET", "/api/v1/visits/"+visit, field, nil)
	if shown["signatureSource"] != "carer_device" || !strings.HasPrefix(shown["signatureData"].(string), "data:image/png;base64,") {
		t.Fatalf("visit %v does not carry its signature from the carer's device", shown)
	}
	if shown["signedAt"] == nil {
		t.Fatal("the visit has no signing time")
	}
}
