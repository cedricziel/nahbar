package api

import (
	"reflect"
	"strings"
	"testing"
)

// putDemand saves a care demand of the client and returns the status and answer.
func putDemand(t *testing.T, e *itEnv, fx tenantFx, body map[string]any) (int, map[string]any) {
	t.Helper()
	return e.call(t, "PUT", "/api/v1/clients/"+fx.ClientID+"/care-demand", fx.Tokens["office"], body)
}

func storedCareDemand(t *testing.T, e *itEnv, fx tenantFx) map[string]any {
	t.Helper()
	page := e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], nil)
	demand, _ := page["careDemand"].(map[string]any)
	return demand
}

// Story: betreuungsbedarf: Unzulässiger Rhythmus
func TestCareDemandRefusesAnInvalidRhythm(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID+"/care-demand", fx.Tokens["office"],
		map[string]any{"visits": 2, "intervalWeeks": 1, "minutes": 90})
	kept := storedCareDemand(t, e, fx)

	for name, body := range map[string]map[string]any{
		"8 visits":                       {"visits": 8, "intervalWeeks": 1, "minutes": 90},
		"every 13th week":                {"visits": 1, "intervalWeeks": 13, "minutes": 90},
		"no visits":                      {"visits": 0, "intervalWeeks": 1, "minutes": 90},
		"visits without weeks":           {"visits": 1, "minutes": 90},
		"weeks without visits":           {"intervalWeeks": 1, "minutes": 90},
		"2 visits with three wish days":  {"visits": 2, "intervalWeeks": 1, "weekdays": []int{1, 3, 4}, "minutes": 90},
		"2 visits with one wish day":     {"visits": 2, "intervalWeeks": 1, "weekdays": []int{1}, "minutes": 90},
		"wish days twice":                {"visits": 2, "intervalWeeks": 1, "weekdays": []int{1, 1}, "minutes": 90},
		"wish day 8":                     {"visits": 1, "intervalWeeks": 1, "weekdays": []int{8}, "minutes": 90},
		"unknown pattern":                {"pattern": "yearly", "minutes": 90},
		"daily without kind":             {"pattern": "daily", "minutes": 90},
		"every Nth day without N":        {"pattern": "daily", "dailyKind": "every_n", "minutes": 90},
		"every 32nd day":                 {"pattern": "daily", "dailyKind": "every_n", "intervalDays": 32, "minutes": 90},
		"holidays pattern skipping them": {"pattern": "daily", "dailyKind": "sundays_holidays", "skipHolidays": true, "minutes": 90},
		"monthly without position":       {"pattern": "monthly", "weekday": 1, "minutes": 90},
		"monthly without weekday":        {"pattern": "monthly", "monthOrdinal": 1, "minutes": 90},
		"on demand with visits":          {"pattern": "on_demand", "visits": 1, "intervalWeeks": 1, "minutes": 90},
		"daily with visits":              {"pattern": "daily", "dailyKind": "workdays", "visits": 1, "intervalWeeks": 1, "minutes": 90},
	} {
		status, out := putDemand(t, e, fx, body)
		fields, _ := out["fields"].(map[string]any)
		messages, _ := out["messages"].(map[string]any)
		if status != 422 || fields["careDemand.rhythm"] == nil {
			t.Errorf("%s: status %d, answer %v, want 422 naming careDemand.rhythm", name, status, out)
			continue
		}
		if msg, _ := messages["careDemand.rhythm"].(string); !strings.Contains(msg, "Zulässig sind") || !strings.Contains(msg, "nach Bedarf") {
			t.Errorf("%s: message %q, want the allowed rhythms named", name, msg)
		}
	}
	if got := storedCareDemand(t, e, fx); !reflect.DeepEqual(got, kept) {
		t.Errorf("care demand after the refusals = %v, want %v", got, kept)
	}

	// Every Nth week with more than one visit is allowed now.
	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID+"/care-demand", fx.Tokens["office"],
		map[string]any{"visits": 2, "intervalWeeks": 2, "minutes": 90})
}

// Story: betreuungsbedarf: Täglicher Bedarf mit Wunschtagen
func TestCareDemandKeepsPatternsAndWishDays(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.scalar(t, `INSERT INTO clients (tenant_id, first_name, last_name, birth_date)
		VALUES ($1, 'Frau', 'Meier', '1940-02-01') RETURNING id::text`, fx.ID)

	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID+"/care-demand", fx.Tokens["office"],
		map[string]any{"pattern": "daily", "dailyKind": "workdays", "skipHolidays": true, "minutes": 30})
	e.expect(t, 200, "PUT", "/api/v1/clients/"+other+"/care-demand", fx.Tokens["office"],
		map[string]any{"visits": 2, "intervalWeeks": 1, "weekdays": []int{4, 1}})

	werner := storedCareDemand(t, e, fx)
	if werner["pattern"] != "daily" || werner["dailyKind"] != "workdays" || werner["skipHolidays"] != true ||
		werner["minutes"] != float64(30) || werner["visits"] != nil {
		t.Errorf("daily demand = %v, want workdays, skipping holidays, 30 minutes", werner)
	}
	page := e.expect(t, 200, "GET", "/api/v1/clients/"+other, fx.Tokens["office"], nil)
	meier, _ := page["careDemand"].(map[string]any)
	if meier["visits"] != float64(2) || meier["intervalWeeks"] != float64(1) || !reflect.DeepEqual(meier["weekdays"], []any{1.0, 4.0}) {
		t.Errorf("weekly demand with wish days = %v, want 2 visits, every week, Mo and Do in order", meier)
	}

	history := e.scalar(t, `SELECT after ->> 'care_pattern' || '/' || (after ->> 'care_skip_holidays') FROM entity_changes
		WHERE entity='client_care_slot' AND after ->> 'client_id' = $1 ORDER BY version DESC LIMIT 1`, fx.ClientID)
	if history != "daily/true" {
		t.Errorf("newest history version = %q, want the pattern and the holiday option in it", history)
	}

	// Setting a weekly demand again clears the daily fields.
	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID+"/care-demand", fx.Tokens["office"],
		map[string]any{"visits": 1, "intervalWeeks": 2, "minutes": 60})
	if got := storedCareDemand(t, e, fx); got["dailyKind"] != nil || got["skipHolidays"] != nil || got["pattern"] != nil || got["visits"] != float64(1) {
		t.Errorf("weekly demand after the daily one = %v, want none of the daily fields", got)
	}
}

// Story: betreuungsbedarf: Betreuung nach Bedarf
func TestCareDemandOnDemandNeedsNoRhythmFields(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID+"/care-demand", fx.Tokens["office"],
		map[string]any{"pattern": "on_demand", "minutes": 60})
	got := storedCareDemand(t, e, fx)
	if got["pattern"] != "on_demand" || got["minutes"] != float64(60) || got["visits"] != nil || got["intervalWeeks"] != nil {
		t.Errorf("on-demand care demand = %v, want the pattern and 60 minutes only", got)
	}
}

// Story: betreuungsbedarf: Kunde ohne Bedarf
func TestCareDemandRhythmIsGoneWhenCleared(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID+"/care-demand", fx.Tokens["office"],
		map[string]any{"pattern": "monthly", "monthOrdinal": -1, "weekday": 5, "minutes": 60})
	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID+"/care-demand", fx.Tokens["office"], map[string]any{})
	if got := storedCareDemand(t, e, fx); got != nil {
		t.Errorf("care demand after clearing everything = %v, want none", got)
	}
}

func TestCareRhythmLabels(t *testing.T) {
	i := func(v int) *int { return &v }
	for want, d := range map[string]*CareDemand{
		"wöchentlich 2x":                 {Visits: i(2), IntervalWeeks: i(1)},
		"14-tägig":                       {Visits: i(1), IntervalWeeks: i(2)},
		"jede 3. Woche 1x":               {Visits: i(1), IntervalWeeks: i(3)},
		"wöchentlich 2x (Mo, Do)":        {Visits: i(2), IntervalWeeks: i(1), Weekdays: []int{4, 1}},
		"jede 2. Woche 2x":               {Visits: i(2), IntervalWeeks: i(2)},
		"täglich":                        {Pattern: "daily", DailyKind: "every_n", IntervalDays: i(1)},
		"jeden 3. Tag":                   {Pattern: "daily", DailyKind: "every_n", IntervalDays: i(3)},
		"werktags":                       {Pattern: "daily", DailyKind: "workdays"},
		"werktags, ohne Feiertage":       {Pattern: "daily", DailyKind: "workdays", SkipHolidays: true},
		"sonn- und feiertags":            {Pattern: "daily", DailyKind: "sundays_holidays"},
		"Sa, So und feiertags":           {Pattern: "daily", DailyKind: "weekend_holidays"},
		"monatlich am 1. Mo":             {Pattern: "monthly", MonthOrdinal: i(1), Weekday: i(1)},
		"monatlich am letzten Fr":        {Pattern: "monthly", MonthOrdinal: i(-1), Weekday: i(5)},
		"nach Bedarf":                    {Pattern: "on_demand"},
		"wöchentlich 1x, ohne Feiertage": {Visits: i(1), IntervalWeeks: i(1), SkipHolidays: true},
		"":                               {Minutes: i(60)},
	} {
		if got := careRhythmLabel(d); got != want {
			t.Errorf("label of %+v = %q, want %q", *d, got, want)
		}
	}
}

// Story: betreuungsbedarf: Import bildet auf das neue Muster ab
// Story: betreuungsbedarf: Import legt Einsatz 1 an
func TestCareDemandImportWritesTheWeeklyPattern(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	file := "Nachname;Vorname;Geburtsdatum;Besuchsrhythmus;Dauer je Besuch (Minuten)\n" +
		"Lange;Renate;01.02.1940;zweimal wöchentlich;90\n" +
		"Müller;Werner;01.02.1940;alle 14 Tage;180\n"
	e.expect(t, 200, "POST", "/api/v1/import/clients", office, importPayload("kunden.csv", file, nil, ""))

	got := func(last string) string {
		return e.scalar(t, `SELECT s.label || '/' || s.care_pattern || '/' || s.care_visits || '/' || s.care_interval_weeks || '/' || COALESCE(s.care_weekdays::text, '-')
			FROM client_care_slots s JOIN clients c ON c.tenant_id=s.tenant_id AND c.id=s.client_id
			WHERE c.tenant_id=$1 AND c.last_name=$2`, fx.ID, last)
	}
	if v := got("Lange"); v != "Einsatz 1/weekly/2/1/-" {
		t.Errorf("Renate Lange: slot/pattern/visits/weeks/weekdays = %s, want Einsatz 1/weekly/2/1/-", v)
	}
	if v := got("Müller"); v != "Einsatz 1/weekly/1/2/-" {
		t.Errorf("Werner Müller: slot/pattern/visits/weeks/weekdays = %s, want Einsatz 1/weekly/1/2/-", v)
	}
}
