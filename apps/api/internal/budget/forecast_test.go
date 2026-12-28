package budget

import (
	"testing"
	"time"
)

// dated lists one amount on each of the days.
func dated(cents int, days ...string) []Dated {
	out := make([]Dated, len(days))
	for i, d := range days {
		out[i] = Dated{Day: day(d), Cents: cents}
	}
	return out
}

// tuesdays lists the Tuesdays from first to last, as ISO dates.
func tuesdays(first, last string) []string {
	var out []string
	for d := day(first); !d.After(day(last)); d = d.AddDate(0, 0, 7) {
		out = append(out, d.Format("2006-01-02"))
	}
	return out
}

// oneHundredAMonth accrues 100,00 € a month from January 2026, of which
// billed cents are used by 1 October.
func oneHundredAMonth(billed int) Input {
	in := input("2026-01-01")
	in.MonthlyOverride = new(int)
	*in.MonthlyOverride = 10000
	in.EntlastungUsed[Of(day("2026-03-10"))] = billed
	return in
}

func TestPredictPlanReachesYearEnd(t *testing.T) {
	// 1.200,00 € for the year, 600,00 € used: 600,00 € are left on 1 October.
	in := oneHundredAMonth(60000)
	planned := dated(4500, tuesdays("2026-10-06", "2026-12-29")[:12]...)
	f := Predict(in, 2026, nil, planned)
	if f.PlannedCents != 54000 || f.RestCents != 6000 || f.ExhaustedOn != "" {
		t.Fatalf("forecast = %+v", f)
	}
	if f.UsedCents != 60000 || f.EntitlementCents != 120000 {
		t.Fatalf("used and entitlement = %+v", f)
	}
}

func TestPredictNamesTheVisitThatExhaustsTheBudget(t *testing.T) {
	// 300,00 € are left on 1 October; 13 Tuesdays of 45,00 € follow.
	in := oneHundredAMonth(90000)
	f := Predict(in, 2026, nil, dated(4500, tuesdays("2026-10-06", "2026-12-29")...))
	if f.RestCents != -28500 || f.ExhaustedOn != "2026-11-17" {
		t.Fatalf("forecast = %+v, want -285,00 € and 17 November, the seventh visit", f)
	}
}

func TestPredictExactlyUsedUpIsNotExhausted(t *testing.T) {
	in := oneHundredAMonth(90000)
	f := Predict(in, 2026, nil, dated(10000, "2026-10-06", "2026-11-03", "2026-12-01"))
	if f.RestCents != 0 || f.ExhaustedOn != "" {
		t.Fatalf("forecast = %+v", f)
	}
}

func TestPredictCountsDeliveredVisitsAsUse(t *testing.T) {
	in := oneHundredAMonth(60000)
	f := Predict(in, 2026, dated(4500, "2026-11-03", "2026-11-10", "2026-11-17"), nil)
	if f.DeliveredCents != 13500 || f.UsedCents != 60000 || f.RestCents != 120000-60000-13500 {
		t.Fatalf("forecast = %+v", f)
	}
}

func TestPredictDoesNotMutateTheInput(t *testing.T) {
	in := oneHundredAMonth(60000)
	Predict(in, 2026, dated(100, "2026-11-03"), dated(100, "2026-12-01"))
	if got := in.EntlastungUsed[Of(day("2026-11-03"))] + in.EntlastungUsed[Of(day("2026-12-01"))]; got != 0 {
		t.Fatalf("the account input changed: %v", in.EntlastungUsed)
	}
}

func TestPredictLetsTheCarryOverLapseAfterJune(t *testing.T) {
	// 2025 leaves 1.200,00 € that lapse on 30 June 2026; nothing is used before July.
	in := input("2025-01-01")
	in.MonthlyOverride = new(int)
	*in.MonthlyOverride = 10000
	f := Predict(in, 2026, nil, dated(150000, "2026-09-01"))
	if f.EntitlementCents != 120000 || f.RestCents != -30000 || f.ExhaustedOn != "2026-09-01" {
		t.Fatalf("lapsed carry-over counts: %+v", f)
	}
	// Used before July it counts in full.
	f = Predict(in, 2026, nil, dated(150000, "2026-02-03"))
	if f.EntitlementCents != 240000 || f.RestCents != 90000 {
		t.Fatalf("carry-over used in time is lost: %+v", f)
	}
}

func TestPredictWithoutContractMonthsAccruesNothing(t *testing.T) {
	in := oneHundredAMonth(0)
	end := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	in.End = &end
	if f := Predict(in, 2026, nil, nil); f.EntitlementCents != 110000 {
		t.Fatalf("forecast = %+v", f)
	}
}

func TestPredictKeepsTheQuartersApart(t *testing.T) {
	in := reformed("2027-01-01")
	// March overdraws its quarter although the year as a whole would hold it.
	f := Predict(in, 2027, dated(20000, "2027-01-12"), dated(10000, "2027-02-09", "2027-03-09", "2027-04-13"))
	if f.RestCents != -700 || f.ExhaustedOn != "2027-03-09" || f.EntitlementCents != 4*39300 {
		t.Fatalf("forecast = %+v", f)
	}
	f = Predict(in, 2027, nil, dated(10000, "2027-02-09", "2027-11-09"))
	if f.RestCents != 29300 || f.ExhaustedOn != "" {
		t.Fatalf("forecast = %+v, want the rest of the last quarter", f)
	}
}

func TestPredictLeavesAReleasedOverrunOfAPastQuarterAside(t *testing.T) {
	in := reformed("2027-01-01")
	in.spend("2027-02", 50000)
	f := Predict(in, 2027, nil, dated(10000, "2027-05-04"))
	if f.RestCents != 39300 || f.ExhaustedOn != "" {
		t.Fatalf("forecast = %+v", f)
	}
}

func TestPredictNamesTheDeliveredVisitThatOverdrawsAQuarter(t *testing.T) {
	delivered := dated(20000, "2027-01-12", "2027-01-26")
	for name, planned := range map[string][]Dated{
		"nothing planned":            nil,
		"planned in a later quarter": dated(10000, "2027-04-06"),
	} {
		t.Run(name, func(t *testing.T) {
			f := Predict(reformed("2027-01-01"), 2027, delivered, planned)
			if f.RestCents != -700 || f.ExhaustedOn != "2027-01-26" || f.DeliveredCents != 40000 {
				t.Fatalf("forecast = %+v", f)
			}
		})
	}
}
