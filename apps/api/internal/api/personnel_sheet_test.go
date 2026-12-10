package api

import (
	"testing"
	"time"
)

func sheetOf(employmentType string, personnel *Personnel, wages ...Wage) personnelSheet {
	return personnelSheet{
		Employee: Employee{FirstName: "Petra", LastName: "Muster", EmploymentType: employmentType, WeeklyHours: 20, Personnel: personnel},
		Wages:    wages,
		AsOf:     time.Date(2027, 1, 15, 12, 0, 0, 0, time.UTC),
		FullTime: 40,
	}
}

func fieldOf(sections []sheetSection, label string) (string, bool) {
	for _, s := range sections {
		for _, f := range s.fields {
			if f.label == label {
				return f.value, true
			}
		}
	}
	return "", false
}

// Story: personalbogen-export: Minijob-Angaben im Personalbogen
func TestSheetAsksTheMinijobQuestionsOnlyOfAMinijob(t *testing.T) {
	p := &Personnel{OtherMinijob: true, PensionInsuranceWaiver: true}
	if v, ok := fieldOf(sheetOf("minijob", p).sections(false), "Weiterer Minijob"); !ok || v != "Ja" {
		t.Errorf("a minijob sheet shows %q (present %v), want Ja", v, ok)
	}
	if _, ok := fieldOf(sheetOf("part_time", p).sections(false), "Weiterer Minijob"); ok {
		t.Error("a part-time sheet asks about another minijob")
	}
	// The CSV has the same columns in every row, empty where the question does not apply.
	if v, ok := fieldOf(sheetOf("part_time", p).sections(true), "Weiterer Minijob"); !ok || v != "" {
		t.Errorf("the CSV column of a part-time employee holds %q (present %v), want it empty", v, ok)
	}
}

func TestSheetColumnsAreTheSameForEveryone(t *testing.T) {
	count := func(sh personnelSheet) (n int) {
		for _, s := range sh.sections(true) {
			n += len(s.fields)
		}
		return n
	}
	if a, b := count(sheetOf("minijob", &Personnel{})), count(sheetOf("full_time", nil)); a != b {
		t.Errorf("%d columns for a minijob, %d for full time", a, b)
	}
}

func TestSheetWageIsTheOneValidOnTheDayOfTheExport(t *testing.T) {
	hourly := func(c int) *int { return &c }
	old := Wage{ValidFrom: "2026-01-01", HourlyCents: hourly(1400)}
	raise := Wage{ValidFrom: "2027-01-01", HourlyCents: hourly(1450), Allowance45bCents: hourly(50)}
	later := Wage{ValidFrom: "2027-04-01", HourlyCents: hourly(1600)}
	for _, w := range []*Wage{&old, &raise, &later} {
		w.withTotal()
	}
	sh := sheetOf("part_time", nil, later, raise, old)
	if v, _ := fieldOf(sh.sections(false), "Gesamtstundenlohn"); v != "15,00 €/Std. seit 01.01.2027" {
		t.Errorf("total wage = %q", v)
	}
	if v, _ := fieldOf(sh.sections(true), "Zulage § 45b"); v != "0,50" {
		t.Errorf("CSV allowance = %q", v)
	}
	if v, _ := fieldOf(sheetOf("part_time", nil).sections(false), "Grundlohn"); v != "" {
		t.Errorf("without a wage the field holds %q", v)
	}
	if v, _ := fieldOf(sh.sections(false), "Anteil an der Vollzeit"); v != "50 %" {
		t.Errorf("share of full time = %q", v)
	}
}
