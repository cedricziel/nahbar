package api

import (
	"testing"
	"time"
)

func dateOn(s string) time.Time {
	d, err := time.ParseInLocation("2006-01-02", s, time.Local)
	if err != nil {
		panic(err)
	}
	return d
}

func dateOnPtr(s string) *time.Time { d := dateOn(s); return &d }

// Story: mitarbeiterverwaltung: Unterjähriger Eintritt
func TestProratedVacationEntitlement(t *testing.T) {
	tests := []struct {
		name   string
		annual float64
		year   int
		start  string
		exit   *time.Time
		want   float64
	}{
		{"entry on 1 July gives six twelfths", 30, 2027, "2027-07-01", nil, 15},
		{"entry on 1 January is the full year", 30, 2027, "2027-01-01", nil, 30},
		{"entry in an earlier year is the full year", 30, 2027, "2024-05-17", nil, 30},
		{"entry mid-month counts from the next month", 24, 2027, "2027-07-02", nil, 10},
		{"entry on 15 January counts eleven months", 28, 2027, "2027-01-15", nil, 26}, // 25.67 rounds up
		{"a part month alone does not count", 30, 2027, "2027-12-02", nil, 0},
		{"entry on 1 December counts one month", 24, 2027, "2027-12-01", nil, 2},
		{"entry in a later year gives nothing", 30, 2027, "2028-01-01", nil, 0},
		{"a fraction of half a day rounds up", 30, 2027, "2027-08-01", nil, 13}, // 5/12 * 30 = 12.5
		{"a fraction below half a day stays", 25, 2027, "2027-12-01", nil, 2.08},
		{"exit on 30 June is six twelfths", 30, 2027, "2024-01-01", dateOnPtr("2027-06-30"), 15},
		{"exit mid-month ends with the month before", 24, 2027, "2024-01-01", dateOnPtr("2027-06-29"), 10},
		{"exit on 31 December is the full year", 30, 2027, "2024-01-01", dateOnPtr("2027-12-31"), 30},
		{"exit in a later year changes nothing", 30, 2027, "2024-01-01", dateOnPtr("2028-03-31"), 30},
		{"exit in an earlier year gives nothing", 30, 2027, "2024-01-01", dateOnPtr("2026-12-31"), 0},
		{"entry and exit in one year count the months between", 30, 2027, "2027-03-01", dateOnPtr("2027-08-31"), 15},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := proratedVacation(tc.annual, tc.year, dateOn(tc.start), tc.exit); got != tc.want {
				t.Errorf("proratedVacation(%v, %d, %s, %v) = %v, want %v", tc.annual, tc.year, tc.start, tc.exit, got, tc.want)
			}
		})
	}
}

// Story: mitarbeiterverwaltung: Unterjähriger Eintritt
func TestVacationBalanceProratesTheEntitlementOnEntry(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, field := fx.Tokens["office"], fx.Tokens["field"]
	e.exec(t, `UPDATE employees SET vacation_days=30, vacation_carryover=0, start_date='2028-07-01' WHERE id=$1`, fx.EmployeeID)

	// The account, ...
	b := e.balance(t, office, fx.EmployeeID, 2028)
	if b["entitlement"] != 15.0 || b["remaining"] != 15.0 || b["available"] != 15.0 {
		t.Fatalf("2028 balance %v, want 15 days for entry on 1 July", b)
	}
	// ... the full year after the entry year ...
	if b := e.balance(t, office, fx.EmployeeID, 2029); b["entitlement"] != 30.0 {
		t.Fatalf("2029 balance %v, want the full 30 days", b)
	}
	// ... and the check of a request all use the prorated figure: 16 days
	// do not fit, 15 do.
	e.expect(t, 409, "POST", "/api/v1/absences", field, vac("2028-07-03", "2028-07-24"))
	e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-07-03", "2028-07-21"))
}

// Story: mitarbeiterverwaltung: Unterjähriger Eintritt
func TestEmployeeListShowsTheProratedEntitlement(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	year := time.Now().Year()
	e.exec(t, `UPDATE employees SET vacation_days=30, vacation_carryover=0, start_date=make_date($2,7,1) WHERE id=$1`, fx.EmployeeID, year)

	for _, raw := range e.expect(t, 200, "GET", "/api/v1/employees", fx.Tokens["office"], nil)["items"].([]any) {
		item := raw.(map[string]any)
		if item["id"] != fx.EmployeeID {
			continue
		}
		if item["vacationDays"] != 30.0 || item["vacationEntitlement"] != 15.0 || item["vacationRemaining"] != 15.0 {
			t.Fatalf("listed employee %v, want 30 contractual, 15 entitled and 15 remaining days", item)
		}
		return
	}
	t.Fatal("employee not listed")
}
