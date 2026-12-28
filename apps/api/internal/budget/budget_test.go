package budget

import (
	"reflect"
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

var legal = Schedule{{day("2017-01-01"), 12500}, {day("2025-01-01"), 13100}}
var respite = Schedule{{day("2017-01-01"), 161200}, {day("2025-01-01"), 168500}, {day("2025-07-01"), 353900}}

func input(start string) Input {
	return Input{
		Start: day(start), CareLevel: 3,
		Entlastung: legal, Verhinderung: respite,
		EntlastungUsed: map[YM]int{}, VerhinderungUsed: map[YM]int{},
	}
}

func TestSavingsWithinTheYear(t *testing.T) {
	in := input("2026-01-01")
	in.EntlastungUsed[Of(day("2026-04-10"))] = 40000
	a := Compute(in, 2026, day("2026-04-30"))
	apr := a.Months[3]
	if apr.AccruedCents != 13100 || apr.BilledCents != 40000 || apr.UncoveredCents != 0 || apr.AvailableCents != 12400 {
		t.Fatalf("april = %+v", apr)
	}
	if a.AccruedCents != 52400 || a.AvailableCents != 12400 {
		t.Fatalf("summary = %+v", a)
	}
}

func TestAccrualStartsWithTheStartMonthAndEndsWithTheContract(t *testing.T) {
	in := input("2026-03-15")
	end := day("2026-10-31")
	in.End = &end
	a := Compute(in, 2026, day("2027-01-05"))
	if a.AccruedCents != 8*13100 {
		t.Fatalf("accrued = %d, want %d", a.AccruedCents, 8*13100)
	}
	if a.Months[1].AccruedCents != 0 || a.Months[2].AccruedCents != 13100 || a.Months[10].AccruedCents != 0 {
		t.Fatalf("months = %+v", a.Months)
	}
}

func TestRateChangeAtTheYearBoundary(t *testing.T) {
	in := input("2024-12-01")
	a := Compute(in, 2025, day("2025-01-31"))
	if a.CarryOverCents != 12500 || a.Months[0].AccruedCents != 13100 {
		t.Fatalf("carry = %d, jan = %+v", a.CarryOverCents, a.Months[0])
	}
}

func TestYearEndRemainderBecomesTheCarryOver(t *testing.T) {
	in := input("2025-01-01")
	in.EntlastungUsed[Of(day("2025-11-01"))] = 127200
	a := Compute(in, 2026, day("2026-01-10"))
	if a.CarryOverCents != 30000 || a.CarryOverExpiresOn != "2026-06-30" {
		t.Fatalf("carry = %d expires %s", a.CarryOverCents, a.CarryOverExpiresOn)
	}
	if a.AvailableCents != 30000+13100 || a.CarryOverRemainingCents != 30000 {
		t.Fatalf("summary = %+v", a)
	}
}

func TestOldestMoneyIsUsedFirst(t *testing.T) {
	in := input("2025-01-01")
	in.EntlastungUsed[Of(day("2025-11-01"))] = 127200 // leaves 300,00 € for 2026
	in.EntlastungUsed[Of(day("2026-02-01"))] = 20000
	a := Compute(in, 2026, day("2026-02-28"))
	feb := a.Months[1]
	if feb.FromCarryOverCents != 20000 || a.CarryOverRemainingCents != 10000 {
		t.Fatalf("feb = %+v, remaining = %d", feb, a.CarryOverRemainingCents)
	}
	if feb.AvailableCents != 10000+2*13100 {
		t.Fatalf("available = %d", feb.AvailableCents)
	}
}

func TestCarryOverIsAvailableThroughJune(t *testing.T) {
	quarterly := []Accrual{{ValidFrom: day("2027-01-01"), Period: Quarterly}}
	for _, tc := range []struct {
		name       string
		year       int
		accruals   []Accrual
		june, july int
	}{
		{"monthly year", 2026, nil, 20000 + 6*13100, 7 * 13100},
		{"quarterly year", 2027, quarterly, 20000 + 3*13100, 13100},
	} {
		in := input("2025-01-01")
		in.Accruals = tc.accruals
		in.SetCarryOver(tc.year, 20000)
		first := YM(tc.year * 12)
		if a := Compute(in, tc.year, (first + 5).first()); a.AvailableCents != tc.june || a.CarryOverRemainingCents != 20000 {
			t.Errorf("%s: June available = %d, want %d", tc.name, a.AvailableCents, tc.june)
		}
		if a := Compute(in, tc.year, (first + 6).first()); a.AvailableCents != tc.july || a.CarryOverLapsedCents != 20000 {
			t.Errorf("%s: July available = %d, want %d", tc.name, a.AvailableCents, tc.july)
		}
	}
}

func TestCarryOverLapsesAfterTheThirtiethOfJune(t *testing.T) {
	in := input("2025-01-01")
	in.EntlastungUsed[Of(day("2025-11-01"))] = 127200
	in.EntlastungUsed[Of(day("2026-03-01"))] = 10000
	in.EntlastungUsed[Of(day("2026-07-01"))] = 7*13100 + 5000

	june := Compute(in, 2026, day("2026-06-30"))
	if june.CarryOverRemainingCents != 20000 || june.CarryOverLapsedCents != 0 {
		t.Fatalf("june = %+v", june)
	}
	july := Compute(in, 2026, day("2026-07-01"))
	if july.CarryOverRemainingCents != 0 || july.CarryOverLapsedCents != 20000 || july.CarryOverUsedCents != 10000 {
		t.Fatalf("july = %+v", july)
	}
	if got := july.Months[6]; got.FromCarryOverCents != 0 || got.UncoveredCents != 5000 || got.AvailableCents != 0 {
		t.Fatalf("july row = %+v", got)
	}
}

func TestUncoveredUseIsNotTakenFromLaterMonths(t *testing.T) {
	in := input("2026-01-01")
	in.EntlastungUsed[Of(day("2026-01-01"))] = 20000
	a := Compute(in, 2026, day("2026-02-28"))
	if a.Months[0].UncoveredCents != 6900 || a.Months[1].AvailableCents != 13100 || a.UncoveredCents != 6900 {
		t.Fatalf("months = %+v", a.Months[:2])
	}
}

func TestClientOverrideReplacesTheRate(t *testing.T) {
	in := input("2026-01-01")
	own := 16000
	in.MonthlyOverride = &own
	a := Compute(in, 2026, day("2026-02-01"))
	if a.MonthlyRateCents != 16000 || a.AccruedCents != 32000 {
		t.Fatalf("summary = %+v", a)
	}
}

func TestVerhinderungspflegeUsesTheYearlyAmountInForceAtYearEnd(t *testing.T) {
	in := input("2025-01-01")
	in.VerhinderungUsed[Of(day("2025-03-01"))] = 100000
	in.VerhinderungUsed[Of(day("2026-05-01"))] = 100000
	a := Compute(in, 2025, day("2025-12-31"))
	if a.Verhinderung.YearlyCents != 353900 || a.Verhinderung.AvailableCents != 253900 {
		t.Fatalf("2025 = %+v", a.Verhinderung)
	}
	if a.AccruedCents != 12*13100 || a.BilledCents != 0 {
		t.Fatalf("entlastung touched: %+v", a)
	}
	b := Compute(in, 2026, day("2026-06-01"))
	if b.Verhinderung.AvailableCents != 253900 {
		t.Fatalf("2026 = %+v (no carry-over expected)", b.Verhinderung)
	}
}

func TestVerhinderungspflegeNeedsCareLevelTwo(t *testing.T) {
	in := input("2026-01-01")
	in.CareLevel = 1
	in.VerhinderungUsed[Of(day("2026-02-01"))] = 1000
	a := Compute(in, 2026, day("2026-03-01"))
	if a.Verhinderung.YearlyCents != 0 || a.Verhinderung.UncoveredCents != 1000 {
		t.Fatalf("vp = %+v", a.Verhinderung)
	}
}

func TestUncoveredCountsBothKindsAcrossYears(t *testing.T) {
	in := input("2026-01-01")
	in.EntlastungUsed[Of(day("2026-01-01"))] = 14100
	in.VerhinderungUsed[Of(day("2027-01-01"))] = 353900 + 500
	if got := Uncovered(in); got != 1500 {
		t.Fatalf("uncovered = %d", got)
	}
}

func TestScheduleAt(t *testing.T) {
	if legal.At(day("2016-12-31")) != 0 || legal.At(day("2024-12-31")) != 12500 || legal.At(day("2025-01-01")) != 13100 {
		t.Fatal("schedule lookup")
	}
}

func TestFixedCarryOverReplacesTheComputedOne(t *testing.T) {
	in := input("2026-03-01")
	in.CarryOver = map[int]int{2026: 30000}
	a := Compute(in, 2026, day("2026-04-10"))
	if a.CarryOverCents != 30000 || a.AvailableCents != 30000+2*13100 {
		t.Fatalf("account = %+v", a)
	}
	in = input("2025-01-01")
	in.CarryOver = map[int]int{2026: 5000}
	if a := Compute(in, 2026, day("2026-01-10")); a.CarryOverCents != 5000 {
		t.Fatalf("a fixed carry-over must win over the computed one: %d", a.CarryOverCents)
	}
}

func TestExternalUseIsSpentLikeBilledUse(t *testing.T) {
	in := input("2026-01-01")
	in.EntlastungExternal = map[YM]int{Of(day("2026-04-01")): 10000}
	in.VerhinderungExternal = map[YM]int{Of(day("2026-05-01")): 50000}
	a := Compute(in, 2026, day("2026-04-30"))
	apr := a.Months[3]
	if apr.ExternalCents != 10000 || apr.BilledCents != 0 || apr.AvailableCents != 4*13100-10000 {
		t.Fatalf("april = %+v", apr)
	}
	if a.ExternalCents != 10000 || a.AvailableCents != 4*13100-10000 {
		t.Fatalf("summary = %+v", a)
	}
	if v := a.Verhinderung; v.ExternalCents != 50000 || v.AvailableCents != 353900-50000 {
		t.Fatalf("verhinderung = %+v", v)
	}
}

var levelOneEnd = day("2028-06-30")

var reform = []Accrual{{day("2017-01-01"), Monthly, nil}, {day("2027-01-01"), Quarterly, &levelOneEnd}}

// reformed is input under the accrual rules of the care reform.
func reformed(start string) Input {
	in := input(start)
	in.Accruals = reform
	return in
}

func (in Input) spend(month string, cents int) { in.EntlastungUsed[Of(day(month+"-01"))] += cents }

func TestTheMonthlyAmountsAddUpWithinTheQuarter(t *testing.T) {
	in := reformed("2027-01-01")
	for asOf, want := range map[string]int{
		"2027-01-20": 13100, "2027-02-20": 26200, "2027-03-31": 39300, "2027-04-01": 13100, "2027-05-01": 26200,
	} {
		a := Compute(in, 2027, day(asOf))
		if a.AvailableCents != want || a.Quarter.Cents != 39300 || a.Quarter.AvailableCents != want {
			t.Errorf("%s: available = %d, quarter = %+v, want %d", asOf, a.AvailableCents, *a.Quarter, want)
		}
	}
	in.spend("2027-01", 13200)
	if got := Uncovered(in); got != 100 {
		t.Fatalf("uncovered = %d, want 1,00 € beyond January's amount", got)
	}
}

func TestTheQuarterRestLapsesAtItsEnd(t *testing.T) {
	in := reformed("2027-01-01")
	in.spend("2027-02", 10000)
	in.spend("2027-04", 20000)
	a := Compute(in, 2027, day("2027-04-15"))
	if a.Months[2].AvailableCents != 29300 || a.Months[3].UncoveredCents != 6900 {
		t.Fatalf("march = %+v, april = %+v", a.Months[2], a.Months[3])
	}
	if a.AccruedCents != 4*13100 || a.AvailableCents != 0 {
		t.Fatalf("summary = %+v", a)
	}
	if q := a.Quarter; q.LapsedCents != 29300 || q.ExpiresOn != "2027-06-30" {
		t.Fatalf("quarter = %+v", q)
	}
}

func TestWhatLapsesFirstIsSpentFirst(t *testing.T) {
	in := reformed("2026-11-01")
	in.spend("2027-02", 30000)
	// February draws on the 262,00 € released since January, then on the rest of 2026.
	a := Compute(in, 2027, day("2027-02-20"))
	if a.CarryOverCents != 26200 || a.CarryOverUsedCents != 3800 || a.CarryOverRemainingCents != 22400 || a.Quarter.AvailableCents != 0 {
		t.Fatalf("february = %+v, quarter %+v", a, a.Quarter)
	}
	// From April on both lapse on 30 June, so the rest of 2026 goes first.
	in.spend("2027-04", 10000)
	a = Compute(in, 2027, day("2027-04-20"))
	if a.CarryOverRemainingCents != 12400 || a.Quarter.AvailableCents != 13100 || a.Quarter.LapsedCents != 13100 {
		t.Fatalf("april = %+v, quarter %+v", a, a.Quarter)
	}
	if a := Compute(in, 2027, day("2027-07-01")); a.AvailableCents != 13100 || a.CarryOverLapsedCents != 12400 {
		t.Fatalf("july = %+v", a)
	}
}

func TestTheRestOf2026NeedsNoMonthlyRelease(t *testing.T) {
	in := reformed("2026-11-01")
	in.spend("2027-01", 13100+26200)
	if got := Uncovered(in); got != 0 {
		t.Fatalf("uncovered = %d, want January and the whole rest of 2026 to cover it", got)
	}
	in.spend("2027-01", 100)
	if got := Uncovered(in); got != 100 {
		t.Fatalf("uncovered = %d", got)
	}
}

func TestNothingIsCarriedOutOfAQuarterlyYear(t *testing.T) {
	in := reformed("2027-01-01")
	in.SetCarryOver(2028, 5000)
	a := Compute(in, 2028, day("2028-02-01"))
	if a.CarryOverCents != 0 || a.AvailableCents != 26200 {
		t.Fatalf("2028 = %+v", a)
	}
	if in.CarriesInto(2028) || !in.CarriesInto(2027) {
		t.Fatal("a carry-over exists into 2027 and not into 2028")
	}
}

func TestOnlyContractMonthsCountTowardsTheQuarter(t *testing.T) {
	in := reformed("2027-02-15")
	end := day("2027-04-10")
	in.End = &end
	a := Compute(in, 2027, day("2027-02-20"))
	if a.Months[0].AvailableCents != 0 || a.Months[1].AvailableCents != 13100 || a.Months[2].AvailableCents != 26200 || a.Quarter.Cents != 26200 {
		t.Fatalf("first quarter = %+v, %+v", a.Months[:3], a.Quarter)
	}
	if a.Months[3].AvailableCents != 13100 || a.Months[6].AvailableCents != 0 {
		t.Fatalf("second quarter = %+v", a.Months[3:7])
	}
}

func TestAClientsOwnMonthlyAmountAddsUpWithinTheQuarter(t *testing.T) {
	in := reformed("2027-01-01")
	own := 5000
	in.MonthlyOverride = &own
	if a := Compute(in, 2027, day("2027-03-20")); a.AvailableCents != 15000 {
		t.Fatalf("available = %d", a.AvailableCents)
	}
}

func TestYearsBeforeTheReformIgnoreTheQuarterRule(t *testing.T) {
	old, in := input("2025-01-01"), reformed("2025-01-01")
	for _, i := range []Input{old, in} {
		i.spend("2025-11", 127200)
		i.spend("2026-02", 20000)
	}
	a, b := Compute(old, 2026, day("2026-07-10")), Compute(in, 2026, day("2026-07-10"))
	if !reflect.DeepEqual(a, b) || b.Quarter != nil {
		t.Fatalf("2026 changed:\n%+v\n%+v", a, b)
	}
}

func TestOpenUseCountsOnlyWhatBurdensTheCurrentQuarter(t *testing.T) {
	in := reformed("2027-01-01")
	open := map[YM]int{Of(day("2027-03-01")): 39300, Of(day("2027-04-01")): 10000}
	if got := OpenUse(in, open, day("2027-04-15")); got != 10000 {
		t.Fatalf("open use = %d, want only April's visits", got)
	}
	// The first quarter pays for March before the 262,00 € left from 2026 do.
	in = reformed("2026-11-01")
	if got := OpenUse(in, open, day("2027-04-15")); got != 10000 {
		t.Fatalf("open use = %d, want only April's visits", got)
	}
	open[Of(day("2027-03-01"))] = 45000
	if got := OpenUse(in, open, day("2027-04-15")); got != 15700 {
		t.Fatalf("open use = %d, want April's visits and the carry-over March takes", got)
	}
	if got := OpenUse(in, open, day("2026-12-15")); got != 55000 {
		t.Fatalf("open use in a monthly year = %d, want all", got)
	}
}

func TestOverdrawnMeasuresOpenVisitsAgainstTheirServiceMonth(t *testing.T) {
	jan, mar, apr := Of(day("2027-01-01")), Of(day("2027-03-01")), Of(day("2027-04-01"))
	for name, tc := range map[string]struct {
		start string
		open  map[YM]int
		asOf  string
		want  int
	}{
		"January beyond its release":   {"2027-01-01", map[YM]int{jan: 20000}, "2027-03-15", 6900},
		"the rest of 2026 pays":        {"2026-11-01", map[YM]int{jan: 20000}, "2027-03-15", 0},
		"March may use the quarter":    {"2027-01-01", map[YM]int{mar: 39300}, "2027-03-15", 0},
		"an earlier quarter is closed": {"2027-01-01", map[YM]int{jan: 20000, apr: 13100}, "2027-04-15", 0},
		"years to 2026 are unchanged":  {"2026-01-01", map[YM]int{Of(day("2026-01-01")): 20000}, "2026-03-15", 0},
	} {
		t.Run(name, func(t *testing.T) {
			if got := Overdrawn(reformed(tc.start), tc.open, day(tc.asOf)); got != tc.want {
				t.Fatalf("overdrawn = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestRatesByCareLevel(t *testing.T) {
	level := func(n int) *int { return &n }
	rates := LevelRates{
		{Rate: Rate{day("2025-07-01"), 353900}},
		{Rate: Rate{day("2027-01-01"), 110000}, CareLevel: level(2)},
		{Rate: Rate{day("2027-01-01"), 165000}, CareLevel: level(3)},
	}
	for lvl, want := range map[int]int{2: 110000, 3: 165000} {
		in := reformed("2026-01-01")
		in.CareLevel, in.Verhinderung = lvl, rates.For(lvl)
		if got := Compute(in, 2027, day("2027-01-01")).Verhinderung.YearlyCents; got != want {
			t.Errorf("level %d in 2027 = %d, want %d", lvl, got, want)
		}
		if got := Compute(in, 2026, day("2026-12-01")).Verhinderung.YearlyCents; got != 353900 {
			t.Errorf("level %d in 2026 = %d", lvl, got)
		}
	}
	own := append(rates, LevelRate{Rate: Rate{day("2027-01-01"), 200000}})
	if got := own.For(3).At(day("2027-12-31")); got != 200000 {
		t.Errorf("a later entry of the same date must win, got %d", got)
	}
}

func TestTheQuarterIsNotAvailableBeforeTheContractStarts(t *testing.T) {
	in := reformed("2027-02-15")
	for asOf, want := range map[string]int{"2027-01-20": 0, "2027-02-15": 13100} {
		a := Compute(in, 2027, day(asOf))
		if a.AvailableCents != want || a.Quarter.AvailableCents != want {
			t.Errorf("%s: available = %d, quarter = %+v, want %d", asOf, a.AvailableCents, *a.Quarter, want)
		}
	}
}

func TestPflegegradOneKeepsTheAmountOnlyWhenHeldBefore2027(t *testing.T) {
	since := func(s string) *time.Time { d := day(s); return &d }
	for name, tc := range map[string]struct {
		level int
		since *time.Time
		asOf  string
		want  int
	}{
		"held before 2027":            {1, since("2026-12-31"), "2027-02-10", 13100},
		"until June 2028":             {1, since("2026-09-01"), "2028-06-30", 13100},
		"not from July 2028":          {1, since("2026-09-01"), "2028-07-01", 0},
		"since the first day of 2027": {1, since("2027-01-01"), "2027-02-10", 0},
		"a later day in the past":     {1, since("2027-02-01"), "2026-12-10", 13100},
		"without a day":               {1, nil, "2028-06-30", 13100},
		"without a day, July 2028":    {1, nil, "2028-07-01", 0},
		"a higher level":              {2, since("2028-03-01"), "2028-07-01", 13100},
	} {
		t.Run(name, func(t *testing.T) {
			in := reformed("2026-01-01")
			in.CareLevel, in.CareLevelSince = tc.level, tc.since
			asOf := day(tc.asOf)
			a := Compute(in, asOf.Year(), asOf)
			if a.MonthlyRateCents != tc.want || a.Months[int(asOf.Month())-1].AccruedCents != tc.want {
				t.Fatalf("account = %+v, want %d a month", a, tc.want)
			}
		})
	}
}

func TestAnOwnAmountDoesNotRestorePflegegradOne(t *testing.T) {
	in, own, since := reformed("2027-01-01"), 20000, day("2027-02-01")
	in.CareLevel, in.CareLevelSince, in.MonthlyOverride = 1, &since, &own
	if a := Compute(in, 2027, day("2027-03-01")); a.AvailableCents != 0 || a.Quarter.Cents != 0 {
		t.Fatalf("account = %+v", a)
	}
}
