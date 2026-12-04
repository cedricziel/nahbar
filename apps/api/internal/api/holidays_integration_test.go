package api

import (
	"testing"
	"time"
)

func TestHolidaysListsNRWHolidaysOfAYear(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)

	for _, role := range []string{"office", "pdl", "teamlead", "field"} {
		out := e.expect(t, 200, "GET", "/api/v1/holidays?year=2027", fx.Tokens[role], nil)
		items := out["items"].([]any)
		if len(items) != 11 || out["year"] != 2027.0 {
			t.Fatalf("%s: %d holidays for %v, want 11 for 2027", role, len(items), out["year"])
		}
		first := items[0].(map[string]any)
		if first["date"] != "2027-01-01" || first["name"] != "Neujahr" {
			t.Fatalf("%s: holidays are not sorted by date, first is %v", role, first)
		}
		if items[1].(map[string]any)["date"] != "2027-03-26" {
			t.Fatalf("%s: Karfreitag 2027 expected second, got %v", role, items[1])
		}
	}

	if out := e.expect(t, 200, "GET", "/api/v1/holidays", fx.Tokens["office"], nil); out["year"] != float64(time.Now().Year()) {
		t.Fatalf("year defaults to the current one, got %v", out["year"])
	}
	e.expect(t, 400, "GET", "/api/v1/holidays?year=27", fx.Tokens["office"], nil)
	e.expect(t, 401, "GET", "/api/v1/holidays?year=2027", "", nil)
	e.expect(t, 403, "GET", "/api/v1/holidays?year=2027", fx.Tokens["client"], nil)
}
