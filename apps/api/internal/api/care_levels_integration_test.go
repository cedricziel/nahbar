package api

import (
	"testing"
)

func careLevelsPath(client string) string { return "/api/v1/clients/" + client + "/care-levels" }

func (e *itEnv) careLevelsOf(t *testing.T, fx tenantFx) []map[string]any {
	t.Helper()
	list, _ := e.expect(t, 200, "GET", careLevelsPath(fx.ClientID), fx.Tokens["teamlead"], nil)["items"].([]any)
	out := make([]map[string]any, len(list))
	for i, item := range list {
		out[i] = item.(map[string]any)
	}
	return out
}

func (e *itEnv) levelOn(t *testing.T, fx tenantFx, day string) string {
	t.Helper()
	return e.scalar(t, `SELECT care_level::text FROM client_care_level_on($1, $2::date)`, fx.ClientID, day)
}

// Story: pflegegradverlauf: Höherstufung erfassen
func TestAHigherCareLevelStartsOnItsDay(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.setCareLevel(t, fx, 3, "2024-05-01")
	future := daysFromNow(40).Format(dayLayout)
	created := e.expect(t, 201, "POST", careLevelsPath(fx.ClientID), office, map[string]any{"careLevel": 4, "validFrom": future})
	if created["careLevel"] != 4.0 || created["validFrom"] != future {
		t.Fatalf("created = %v", created)
	}
	if before, from := e.levelOn(t, fx, daysFromNow(39).Format(dayLayout)), e.levelOn(t, fx, future); before != "3" || from != "4" {
		t.Errorf("level the day before = %s, from the day on = %s, want 3 and 4", before, from)
	}
	client := e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, office, nil)
	if client["careLevel"] != 3.0 || client["careLevelSince"] != "2024-05-01T00:00:00Z" {
		t.Errorf("today = %v since %v", client["careLevel"], client["careLevelSince"])
	}
	entries := e.careLevelsOf(t, fx)
	if len(entries) != 3 || entries[0]["careLevel"] != 4.0 || entries[1]["careLevel"] != 3.0 || entries[2]["validFrom"] != nil {
		t.Errorf("history = %v", entries)
	}
}

// Story: pflegegradverlauf: Zwei Einträge am selben Tag
func TestTwoCareLevelsCannotStartOnOneDay(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	body := map[string]any{"careLevel": 3, "validFrom": "2024-05-01"}
	e.expect(t, 201, "POST", careLevelsPath(fx.ClientID), office, body)
	want := "Ab dem 01.05.2024 ist bereits Pflegegrad 3 eingetragen."
	refused := e.expect(t, 422, "POST", careLevelsPath(fx.ClientID), office, map[string]any{"careLevel": 4, "validFrom": "2024-05-01"})
	if numberMessage(refused, "validFrom") != want {
		t.Errorf("refused = %v", refused)
	}
	unknown := e.expect(t, 422, "POST", careLevelsPath(fx.ClientID), office, map[string]any{"careLevel": 4})
	if numberMessage(unknown, "validFrom") == nil {
		t.Errorf("second entry without a day = %v", unknown)
	}
}

// Story: pflegegradverlauf: Falschen Eintrag berichtigen
func TestACorrectedCareLevelCountsAndIsLogged(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.expect(t, 201, "POST", careLevelsPath(fx.ClientID), office, map[string]any{"careLevel": 3, "validFrom": "2024-05-01"})["id"].(string)
	e.expect(t, 200, "PUT", careLevelsPath(fx.ClientID)+"/"+id, office, map[string]any{"careLevel": 4, "validFrom": "2024-06-01"})
	client := e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, office, nil)
	if client["careLevel"] != 4.0 || client["careLevelSince"] != "2024-06-01T00:00:00Z" {
		t.Errorf("today = %v since %v", client["careLevel"], client["careLevelSince"])
	}
	logged := e.scalar(t, `SELECT (before ->> 'care_level') || ' ' || (before ->> 'valid_from') || ' > ' || (after ->> 'care_level') || ' ' || (after ->> 'valid_from')
		FROM entity_changes WHERE entity='client_care_level' AND entity_id=$1 AND op='update'`, id)
	if logged != "3 2024-05-01 > 4 2024-06-01" {
		t.Errorf("change log = %q", logged)
	}
}

func TestTheClientFormCorrectsOrAddsACareLevel(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	for _, step := range []struct {
		name    string
		level   int
		since   string
		entries int
	}{
		{"later day and other level", 3, "2024-05-01", 2},
		{"same level, other day", 3, "2024-04-01", 2},
		{"other level, same day", 2, "2024-04-01", 2},
		{"other level, later day", 4, "2025-01-01", 3},
	} {
		got := e.setCareLevel(t, fx, step.level, step.since)
		if got["careLevel"] != float64(step.level) || got["careLevelSince"] != step.since+"T00:00:00Z" {
			t.Errorf("%s: %v since %v", step.name, got["careLevel"], got["careLevelSince"])
		}
		if n := len(e.careLevelsOf(t, fx)); n != step.entries {
			t.Errorf("%s: %d entries, want %d", step.name, n, step.entries)
		}
	}
	refused := e.expect(t, 422, "PUT", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], map[string]any{"careLevelSince": "2024-04-01"})
	if numberMessage(refused, "careLevelSince") == nil {
		t.Errorf("refused = %v", refused)
	}
}

func TestDeletingACareLevelKeepsTheLastOne(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	first := e.careLevelsOf(t, fx)[0]
	id := e.expect(t, 201, "POST", careLevelsPath(fx.ClientID), office, map[string]any{"careLevel": 5, "validFrom": "2024-05-01"})["id"].(string)
	e.expect(t, 204, "DELETE", careLevelsPath(fx.ClientID)+"/"+id, office, nil)
	client := e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, office, nil)
	if client["careLevel"] != first["careLevel"] {
		t.Errorf("care level = %v, want %v", client["careLevel"], first["careLevel"])
	}
	refused := e.expect(t, 409, "DELETE", careLevelsPath(fx.ClientID)+"/"+first["id"].(string), office, nil)
	if refused["reason"] != "last_care_level" || refused["message"] != "Der letzte Eintrag lässt sich nicht löschen, nur ändern." {
		t.Errorf("refusal = %v", refused)
	}
}

func TestInvoicesNameTheCareLevelOfTheirPeriod(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setCareLevel(t, fx, 3, "2024-05-01")
	e.setCareLevel(t, fx, 4, "2026-02-01")
	env := actionEnv{Ctx: t.Context(), Q: e.owner, Claims: &Caller{TenantID: fx.ID}}
	for day, want := range map[string]int{"2026-01-31": 3, "2026-02-28": 4} {
		insured, _, err := env.clientInsured(fx.ClientID, day)
		if err != nil || insured.CareLevel != want {
			t.Errorf("%s: care level %d (%v), want %d", day, insured.CareLevel, err, want)
		}
	}
}
