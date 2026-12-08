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
		{"employees", []string{"Urlaubstage (5-Tage-Woche)", "Stunden/Woche", "Eintritt", "Tel."},
			map[string]string{"vacationDays": "Urlaubstage (5-Tage-Woche)", "weeklyHours": "Stunden/Woche",
				"startDate": "Eintritt", "phone": "Tel."}},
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

func TestSuggestMappingLeavesComputedAndRelativeColumnsAlone(t *testing.T) {
	columns := []string{"Alter (08.12.2026)", "Rechnerische Monatsstunden", "Rechnerischer Monatsbruttolohn €",
		"Gesamtlohn €/Std.", "Telefon Angehöriger", "Straße Angehöriger", "Ort Angehöriger", "Monatsbrutto"}
	for _, key := range importKindOrder {
		if got := importKindByKey(key).suggestMapping(columns); len(got) != 0 {
			t.Fatalf("%s suggests %v for computed or relative columns", key, got)
		}
	}
}
