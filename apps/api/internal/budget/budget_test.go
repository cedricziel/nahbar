package budget

import (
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
