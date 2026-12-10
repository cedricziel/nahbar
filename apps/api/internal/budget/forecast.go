package budget

import (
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
type Forecast struct {
	// UsedCents is what the account already counts as billed or used elsewhere.
	UsedCents int `json:"usedCents"`
	// DeliveredCents is delivered but not yet billed, PlannedCents still to come.
	DeliveredCents int `json:"deliveredCents"`
	PlannedCents   int `json:"plannedCents"`
	// EntitlementCents is the accrual to 31 December plus the carry-over used by June.
	EntitlementCents int `json:"entitlementCents"`
	RestCents        int `json:"restCents"`
	// ExhaustedOn is the day of the planned visit that overdraws the year.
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

	planned = append([]Dated(nil), planned...)
	sort.SliceStable(planned, func(i, j int) bool { return planned[i].Day.Before(planned[j].Day) })
	for _, d := range planned {
		extra[Of(d.Day)] += d.Cents
		f.PlannedCents += d.Cents
		if f.ExhaustedOn == "" {
			if _, rest := in.yearPool(year, carry, extra); rest < 0 {
				f.ExhaustedOn = d.Day.Format("2006-01-02")
			}
		}
	}
	f.EntitlementCents, f.RestCents = in.yearPool(year, carry, extra)
	return f
}

// yearPool runs year as one pool with extra added to its use. The carry-over
// pays January to June first and lapses after June.
func (in Input) yearPool(year, carry int, extra map[YM]int) (entitlement, rest int) {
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
