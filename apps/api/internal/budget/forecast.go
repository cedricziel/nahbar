package budget

import (
	"maps"
	"sort"
	"time"
)

// Dated is an amount in cents on a day.
type Dated struct {
	Day   time.Time
	Cents int
}

// Forecast is the outlook of one year's Entlastungsbetrag. The year is one
// pool: later months' accruals cover earlier use, as the yearly account is kept.
// In a quarterly year each quarter is its own pool.
type Forecast struct {
	// UsedCents is what the account already counts as billed or used elsewhere.
	UsedCents int `json:"usedCents"`
	// DeliveredCents is delivered but not yet billed, PlannedCents still to come.
	DeliveredCents int `json:"deliveredCents"`
	PlannedCents   int `json:"plannedCents"`
	// EntitlementCents is the accrual to 31 December plus the carry-over used by June.
	EntitlementCents int `json:"entitlementCents"`
	// RestCents is what is left on 31 December, negative when delivered and
	// planned visits overdraw the year or one of its quarters.
	RestCents int `json:"restCents"`
	// ExhaustedOn is the day of the planned visit that overdraws the year, or of
	// the first delivered or planned visit that overdraws its quarter.
	ExhaustedOn string `json:"exhaustedOn,omitempty"`
}

// Predict extends the account of year with the delivered but unbilled and the
// planned visits, which must lie in year.
func Predict(in Input, year int, delivered, planned []Dated) Forecast {
	carry := 0
	for y := in.Start.Year(); y < year; y++ {
		_, carry, _ = in.entlastungYear(y, carry)
	}
	carry = in.carryInto(year, carry)

	extra := map[YM]int{}
	f := Forecast{}
	for _, d := range delivered {
		extra[Of(d.Day)] += d.Cents
		f.DeliveredCents += d.Cents
	}
	for m := YM(year * 12); m < YM(year*12+12); m++ {
		f.UsedCents += in.EntlastungUsed[m] + in.EntlastungExternal[m]
	}
	f.EntitlementCents, f.RestCents = in.yearPool(year, carry, extra)

	planned = byDay(planned)
	for _, d := range planned {
		extra[Of(d.Day)] += d.Cents
		f.PlannedCents += d.Cents
		if f.ExhaustedOn == "" && !in.quarterly(year) {
			if _, rest := in.yearPool(year, carry, extra); rest < 0 {
				f.ExhaustedOn = d.Day.Format("2006-01-02")
			}
		}
	}
	if in.quarterly(year) {
		f.ExhaustedOn = in.quarterExhaustedOn(year, carry, byDay(append(delivered[:len(delivered):len(delivered)], planned...)))
	}
	f.EntitlementCents, f.RestCents = in.yearPool(year, carry, extra)
	return f
}

func byDay(visits []Dated) []Dated {
	out := append([]Dated(nil), visits...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Day.Before(out[j].Day) })
	return out
}

// quarterExhaustedOn is the day of the first of the visits, in order of day,
// that overdraws its quarter. Delivered visits count too: no later visit of
// another quarter would show their overrun.
func (in Input) quarterExhaustedOn(year, carry int, visits []Dated) string {
	extra := map[YM]int{}
	for _, d := range visits {
		extra[Of(d.Day)] += d.Cents
		if _, rest := in.quarterPools(year, carry, extra); rest < 0 {
			return d.Day.Format("2006-01-02")
		}
	}
	return ""
}

// yearPool runs year as one pool with extra added to its use. The carry-over
// pays January to June first and lapses after June.
func (in Input) yearPool(year, carry int, extra map[YM]int) (entitlement, rest int) {
	if in.quarterly(year) {
		return in.quarterPools(year, carry, extra)
	}
	for i := 0; i < 12; i++ {
		m := YM(year*12 + i)
		rate := in.monthlyRate(m)
		entitlement += rate
		rest += rate
		use := in.EntlastungUsed[m] + in.EntlastungExternal[m] + extra[m]
		if i < 6 {
			fromCarry := min(use, carry)
			carry -= fromCarry
			use -= fromCarry
			entitlement += fromCarry
		}
		rest -= use
	}
	return entitlement, rest
}

// quarterPools is yearPool for a quarterly year. The rest is that of the last
// quarter, or minus what extra lacks in any quarter; overruns already billed
// were released and do not count.
func (in Input) quarterPools(year, carry int, extra map[YM]int) (entitlement, rest int) {
	billed, _, _ := in.entlastungYear(year, carry)
	in.EntlastungUsed = maps.Clone(in.EntlastungUsed)
	for m, cents := range extra {
		in.EntlastungUsed[m] += cents
	}
	rows, _, _ := in.entlastungYear(year, carry)
	short := 0
	for i, row := range rows {
		entitlement += row.AccruedCents + row.FromCarryOverCents
		short += row.UncoveredCents - billed[i].UncoveredCents
	}
	if short > 0 {
		return entitlement, -short
	}
	return entitlement, rows[11].AvailableCents
}
