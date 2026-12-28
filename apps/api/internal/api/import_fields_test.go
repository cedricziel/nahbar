package api

import "testing"

func TestSuggestMappingKnowsGermanHeaderVariants(t *testing.T) {
	cases := []struct {
		kind    string
		columns []string
		want    map[string]string
	}{
		{"clients", []string{"Straße / Hausnummer", "Telefon Kunde", "Eintritt"},
			map[string]string{"street": "Straße / Hausnummer", "phone": "Telefon Kunde", "startDate": "Eintritt"}},
		{"clients", []string{"Str.", "Tel."}, map[string]string{"street": "Str.", "phone": "Tel."}},
		{"clients", []string{"Hausnr.", "Mobil"}, map[string]string{"street": "Hausnr.", "phone": "Mobil"}},
		{"clients", []string{"Besuchsrhythmus", "Dauer je Besuch (Minuten)"},
			map[string]string{"careRhythm": "Besuchsrhythmus", "careMinutes": "Dauer je Besuch (Minuten)"}},
		{"clients", []string{"Turnus", "Besuchsdauer"}, map[string]string{"careRhythm": "Turnus", "careMinutes": "Besuchsdauer"}},
		{"clients", []string{"Häufigkeit", "Minuten je Besuch"}, map[string]string{"careRhythm": "Häufigkeit", "careMinutes": "Minuten je Besuch"}},
		{"clients", []string{"Rhythmus", "Dauer"}, map[string]string{"careRhythm": "Rhythmus", "careMinutes": "Dauer"}},
		{"employees", []string{"Urlaubstage (5-Tage-Woche)", "Stunden/Woche", "Eintritt", "Tel."},
			map[string]string{"vacationDays": "Urlaubstage (5-Tage-Woche)", "weeklyHours": "Stunden/Woche",
				"startDate": "Eintritt", "phone": "Tel."}},
		{"employees", []string{"Befristet bis", "Gesamtlohn €/Std.", "Lohn gültig ab"},
			map[string]string{"contractEnd": "Befristet bis", "hourlyWage": "Gesamtlohn €/Std.", "wageValidFrom": "Lohn gültig ab"}},
		{"employees", []string{"Vertragsende", "Lohn €/Std.", "Gehalt", "Lohn ab"},
			map[string]string{"contractEnd": "Vertragsende", "hourlyWage": "Lohn €/Std.", "monthlySalary": "Gehalt", "wageValidFrom": "Lohn ab"}},
		{"employees", []string{"Grundlohn €/Std.", "Zulage §45b €/Std.", "Gesamtlohn €/Std."},
			map[string]string{"hourlyWage": "Grundlohn €/Std.", "allowance45b": "Zulage §45b €/Std."}},
		{"employees", []string{"Grundlohn", "Zulage 45b"}, map[string]string{"hourlyWage": "Grundlohn", "allowance45b": "Zulage 45b"}},
		{"employees", []string{"Stundenlohn €", "Zulage § 45b €/Std."}, map[string]string{"hourlyWage": "Stundenlohn €", "allowance45b": "Zulage § 45b €/Std."}},
		{"employees", []string{"Gesamtlohn €/Std.", "Zulage § 45b"}, map[string]string{"hourlyWage": "Gesamtlohn €/Std.", "allowance45b": "Zulage § 45b"}},
		{"clients", []string{"Entlastungsbetrag genutzt", "Entlastungsbetrag (€/Monat)"},
			map[string]string{"reliefInUse": "Entlastungsbetrag genutzt", "reliefAmount": "Entlastungsbetrag (€/Monat)"}},
		{"clients", []string{"Pflegegrad", "Pflegegrad seit", "Restbudget § 45b"},
			map[string]string{"careLevel": "Pflegegrad", "careLevelSince": "Pflegegrad seit", "reliefRest2026": "Restbudget § 45b"}},
		{"clients", []string{"Leistungsart"}, map[string]string{"careServiceType": "Leistungsart"}},
		{"clients", []string{"Leistung"}, map[string]string{"careServiceType": "Leistung"}},
		{"clients", []string{"Betreuungsart"}, map[string]string{"careServiceType": "Betreuungsart"}},
		{"clients", []string{"Art der Betreuung", "Dauer"}, map[string]string{"careServiceType": "Art der Betreuung", "careMinutes": "Dauer"}},
		{"assignments", []string{"Leistung"}, map[string]string{"serviceType": "Leistung"}},
		{"clients", []string{"45b genutzt", "Betrag 45b"}, map[string]string{"reliefInUse": "45b genutzt", "reliefAmount": "Betrag 45b"}},
	}
	for _, c := range cases {
		got := importKindByKey(c.kind).suggestMapping(c.columns)
		if len(got) != len(c.want) {
			t.Fatalf("%s %v: suggested %v, want %v", c.kind, c.columns, got, c.want)
		}
		for field, column := range c.want {
			if got[field] != column {
				t.Fatalf("%s %v: suggested %v, want %v", c.kind, c.columns, got, c.want)
			}
		}
	}
}

func TestSuggestMappingLeavesComputedAndRelativeAddressColumnsAlone(t *testing.T) {
	columns := []string{"Alter (08.12.2026)", "Rechnerische Monatsstunden", "Rechnerischer Monatsbruttolohn €",
		"Straße Angehöriger", "Ort Angehöriger"}
	for _, key := range importKindOrder {
		if got := importKindByKey(key).suggestMapping(columns); len(got) != 0 {
			t.Fatalf("%s suggests %v for computed or relative address columns", key, got)
		}
	}
}

// Story: lohn-und-befristung: Matthias' Mitarbeiterliste mit Lohn und Befristung
// Story: lohn-und-befristung: Nur Gesamtlohn in der Liste
func TestSuggestMappingSplitsTheBaseWageFromTheTotal(t *testing.T) {
	employees := importKindByKey("employees")
	workbook := employees.suggestMapping([]string{"Befristet bis", "Grundlohn €/Std.", "Zulage §45b €/Std.", "Gesamtlohn €/Std.",
		"Rechnerischer Monatsbruttolohn €"})
	want := map[string]string{"contractEnd": "Befristet bis", "hourlyWage": "Grundlohn €/Std.", "allowance45b": "Zulage §45b €/Std."}
	if len(workbook) != len(want) {
		t.Fatalf("the workbook suggests %v, want %v", workbook, want)
	}
	for field, column := range want {
		if workbook[field] != column {
			t.Errorf("the workbook suggests %v, want %v", workbook, want)
		}
	}
	if got := employees.suggestMapping([]string{"Gesamtlohn €/Std."}); got["hourlyWage"] != "Gesamtlohn €/Std." || len(got) != 1 {
		t.Errorf("a list with only the total suggests %v, want it as the base wage", got)
	}
}
