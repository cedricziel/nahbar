package api

import "testing"

// setCareLevel stores Herr Schulz's Pflegegrad and its first day through the
// API and returns the client; an empty day clears it.
func (e *itEnv) setCareLevel(t *testing.T, fx tenantFx, level int, since string) map[string]any {
	t.Helper()
	return e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"],
		map[string]any{"careLevel": level, "careLevelSince": since})
}

// availableOn is the Entlastungsbetrag of the client on the day.
func (e *itEnv) availableOn(t *testing.T, fx tenantFx, day string) float64 {
	t.Helper()
	e.at(day + "T10:00:00Z")
	year := map[string]int{"2027": 2027, "2028": 2028}[day[:4]]
	return e.budgetAccount(t, fx, fx.ClientID, year)["availableCents"].(float64)
}

func (e *itEnv) wantAvailable(t *testing.T, fx tenantFx, want map[string]float64) {
	t.Helper()
	for day, cents := range want {
		if got := e.availableOn(t, fx, day); got != cents {
			t.Errorf("%s: available = %v, want %v", day, got, cents)
		}
	}
}

// Story: budgetkonto: Pflegegrad 1 schon vor 2027
func TestPflegegradOneFromBefore2027FollowsTheQuarterRule(t *testing.T) {
	e := newEnv(t)
	fx := e.quarterClient2027(t)
	if got := e.setCareLevel(t, fx, 1, "2026-09-01")["careLevelSince"]; got != "2026-09-01T00:00:00Z" {
		t.Fatalf("careLevelSince = %v", got)
	}
	e.wantAvailable(t, fx, map[string]float64{"2027-02-10": 26200, "2027-03-10": 39300, "2027-04-10": 13100})
}

// Story: budgetkonto: Bestandsschutz endet am 30.06.2028
func TestPflegegradOneLosesTheAmountInJuly2028(t *testing.T) {
	e := newEnv(t)
	fx := e.quarterClient2027(t)
	e.setCareLevel(t, fx, 1, "2026-09-01")
	e.wantAvailable(t, fx, map[string]float64{"2028-06-30": 39300, "2028-07-01": 0})
}

// Story: budgetkonto: Höherstufung während des Bestandsschutzes
func TestAHigherPflegegradKeepsTheAmountAfterJune2028(t *testing.T) {
	e := newEnv(t)
	fx := e.quarterClient2027(t)
	e.setCareLevel(t, fx, 1, "2026-09-01")
	e.setCareLevel(t, fx, 2, "2028-03-01")
	e.wantAvailable(t, fx, map[string]float64{"2028-07-01": 13100})
}

// Story: budgetkonto: Pflegegrad 1 neu ab 2027
func TestPflegegradOneFrom2027OnGetsNothing(t *testing.T) {
	e := newEnv(t)
	fx := e.quarterClient2027(t)
	e.setCareLevel(t, fx, 1, "2027-02-01")
	e.wantAvailable(t, fx, map[string]float64{"2027-02-10": 0, "2027-04-10": 0})
	client := e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], nil)
	if client["reliefEntitlementCents"] != 0.0 {
		t.Fatalf("reliefEntitlementCents = %v", client["reliefEntitlementCents"])
	}
}

// Story: budgetkonto: Ende ohne Datum
func TestPflegegradOneWithoutADayAlsoEndsInJune2028(t *testing.T) {
	e := newEnv(t)
	fx := e.quarterClient2027(t)
	e.setCareLevel(t, fx, 1, "2027-02-01")
	if got := e.setCareLevel(t, fx, 1, "")["careLevelSince"]; got != nil {
		t.Fatalf("careLevelSince = %v, want it cleared", got)
	}
	e.wantAvailable(t, fx, map[string]float64{"2027-02-10": 26200, "2028-06-30": 39300, "2028-07-01": 0})
}

func TestCareLevelSinceIsKeptWhenNotSentAndMustBeADay(t *testing.T) {
	e := newEnv(t)
	fx := e.quarterClient2027(t)
	e.setCareLevel(t, fx, 1, "2026-09-01")
	path := "/api/v1/clients/" + fx.ClientID
	kept := e.expect(t, 200, "PUT", path, fx.Tokens["office"], map[string]any{"notes": "neu"})
	if kept["careLevelSince"] != "2026-09-01T00:00:00Z" {
		t.Fatalf("careLevelSince = %v", kept["careLevelSince"])
	}
	refused := e.expect(t, 422, "PUT", path, fx.Tokens["office"], map[string]any{"careLevelSince": "gestern"})
	if fields, _ := refused["fields"].(map[string]any); fields["careLevelSince"] == nil {
		t.Fatalf("refused = %v, want the field named", refused)
	}
}
