// Package budget computes a client's yearly budget account: the
// Entlastungsbetrag (§ 45b SGB XI) accrues monthly, its unused remainder
// carries over until 30 June of the following year, and Verhinderungspflege
// is counted against its yearly amount (§ 42a SGB XI). The account is derived
// from rates and billed amounts on every call and never stored.
package budget

import (
	"fmt"
	"sort"
	"time"
)

// YM is a calendar month as year*12 + month-1, so months compare and add as ints.
type YM int

func Of(t time.Time) YM { return YM(t.Year()*12 + int(t.Month()) - 1) }

func (m YM) Year() int         { return int(m) / 12 }
func (m YM) Month() time.Month { return time.Month(int(m)%12 + 1) }
func (m YM) String() string    { return fmt.Sprintf("%04d-%02d", m.Year(), int(m.Month())) }
func (m YM) first() time.Time  { return time.Date(m.Year(), m.Month(), 1, 0, 0, 0, 0, time.UTC) }

// Rate is an amount in cents that applies from ValidFrom on.
type Rate struct {
	ValidFrom time.Time
	Cents     int
}

// Schedule holds rates; the latest one valid on a day applies.
type Schedule []Rate

func (s Schedule) At(day time.Time) int {
	cents, from := 0, time.Time{}
	for _, r := range s {
		if !r.ValidFrom.After(day) && !r.ValidFrom.Before(from) {
			cents, from = r.Cents, r.ValidFrom
		}
	}
	return cents
}

// Sorted returns the schedule ordered by ValidFrom.
func (s Schedule) Sorted() Schedule {
	out := append(Schedule(nil), s...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].ValidFrom.Before(out[j].ValidFrom) })
	return out
}

type Input struct {
	Start time.Time
	End   *time.Time
	// MonthlyOverride and YearlyOverride replace the scheduled amounts for this client.
	MonthlyOverride  *int
	YearlyOverride   *int
	CareLevel        int
	Entlastung       Schedule
	Verhinderung     Schedule
	EntlastungUsed   map[YM]int
	VerhinderungUsed map[YM]int
	// EntlastungExternal and VerhinderungExternal are amounts used at other
	// providers; they are spent like billed amounts.
	EntlastungExternal   map[YM]int
	VerhinderungExternal map[YM]int
	// CarryOver fixes the carry-over into a year, replacing the computed one.
	CarryOver map[int]int
}

type MonthRow struct {
	Month              string `json:"month"`
	AccruedCents       int    `json:"accruedCents"`
	BilledCents        int    `json:"billedCents"`
	ExternalCents      int    `json:"externalCents"`
	FromCarryOverCents int    `json:"fromCarryOverCents"`
	UncoveredCents     int    `json:"uncoveredCents"`
	AvailableCents     int    `json:"availableCents"`
}

type Verhinderung struct {
	YearlyCents    int `json:"yearlyCents"`
	BilledCents    int `json:"billedCents"`
	ExternalCents  int `json:"externalCents"`
	UncoveredCents int `json:"uncoveredCents"`
	AvailableCents int `json:"availableCents"`
}

// Account is one calendar year. Summary figures are as of the cut-off month:
// the as-of month in the current year, December for past years, January for
// future years. Billed and uncovered amounts cover the whole year.
type Account struct {
	Year                    int          `json:"year"`
	MonthlyRateCents        int          `json:"monthlyRateCents"`
	CarryOverCents          int          `json:"carryOverCents"`
	CarryOverUsedCents      int          `json:"carryOverUsedCents"`
	CarryOverRemainingCents int          `json:"carryOverRemainingCents"`
	CarryOverLapsedCents    int          `json:"carryOverLapsedCents"`
	CarryOverExpiresOn      string       `json:"carryOverExpiresOn"`
	AccruedCents            int          `json:"accruedCents"`
	BilledCents             int          `json:"billedCents"`
	ExternalCents           int          `json:"externalCents"`
	UncoveredCents          int          `json:"uncoveredCents"`
	AvailableCents          int          `json:"availableCents"`
	Months                  []MonthRow   `json:"months"`
	Verhinderung            Verhinderung `json:"verhinderung"`
}

func (in Input) monthlyRate(m YM) int {
	if in.End != nil && m > Of(*in.End) || m < Of(in.Start) {
		return 0
	}
	if in.MonthlyOverride != nil {
		return *in.MonthlyOverride
	}
	return in.Entlastung.At(m.first())
}

func (in Input) yearlyRespite(year int) int {
	if in.CareLevel < 2 {
		return 0
	}
	if in.YearlyOverride != nil {
		return *in.YearlyOverride
	}
	return in.Verhinderung.At(time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC))
}

// entlastungYear runs one year of the Entlastungsbetrag. carry is the
// remainder of the previous year; it pays for January to June first and lapses
// after June. It returns the rows and the remainder carried into next year.
func (in Input) entlastungYear(year, carry int) ([]MonthRow, int, int) {
	carry = in.carryInto(year, carry)
	rows := make([]MonthRow, 12)
	current, lapsed := 0, 0
	for i := range rows {
		m := YM(year*12 + i)
		row := MonthRow{Month: m.String(), AccruedCents: in.monthlyRate(m), BilledCents: in.EntlastungUsed[m],
			ExternalCents: in.EntlastungExternal[m]}
		current += row.AccruedCents
		use := row.BilledCents + row.ExternalCents
		if i < 6 {
			row.FromCarryOverCents = min(use, carry)
			carry -= row.FromCarryOverCents
			use -= row.FromCarryOverCents
		}
		paid := min(use, current)
		current -= paid
		row.UncoveredCents = use - paid
		if i == 5 {
			lapsed, carry = carry, 0
		}
		row.AvailableCents = carry + current
		rows[i] = row
	}
	return rows, current, lapsed
}

func (in Input) verhinderungYear(year int) Verhinderung {
	v := Verhinderung{YearlyCents: in.yearlyRespite(year)}
	left := v.YearlyCents
	for i := 0; i < 12; i++ {
		m := YM(year*12 + i)
		billed, external := in.VerhinderungUsed[m], in.VerhinderungExternal[m]
		use := billed + external
		paid := min(use, left)
		left -= paid
		v.BilledCents += billed
		v.ExternalCents += external
		v.UncoveredCents += use - paid
	}
	v.AvailableCents = left
	return v
}

// Compute returns the account for year as of the given day.
func Compute(in Input, year int, asOf time.Time) Account {
	carry := 0
	for y := in.Start.Year(); y < year; y++ {
		_, carry, _ = in.entlastungYear(y, carry)
	}
	rows, _, lapsed := in.entlastungYear(year, carry)
	carry = in.carryInto(year, carry)

	cutoff := 11
	switch {
	case year == asOf.Year():
		cutoff = int(asOf.Month()) - 1
	case year > asOf.Year():
		cutoff = 0
	}
	a := Account{
		Year: year, MonthlyRateCents: in.monthlyRate(YM(year*12 + cutoff)),
		CarryOverCents: carry, CarryOverExpiresOn: fmt.Sprintf("%04d-06-30", year),
		Months: rows, Verhinderung: in.verhinderungYear(year),
		AvailableCents: rows[cutoff].AvailableCents,
	}
	if a.MonthlyRateCents == 0 && in.MonthlyOverride == nil {
		a.MonthlyRateCents = in.Entlastung.At(YM(year*12 + cutoff).first())
	}
	for i, row := range rows {
		a.BilledCents += row.BilledCents
		a.ExternalCents += row.ExternalCents
		a.UncoveredCents += row.UncoveredCents
		if i <= cutoff {
			a.AccruedCents += row.AccruedCents
			a.CarryOverUsedCents += row.FromCarryOverCents
		}
	}
	if cutoff >= 6 {
		a.CarryOverLapsedCents = lapsed
	} else {
		a.CarryOverRemainingCents = carry - a.CarryOverUsedCents
	}
	return a
}

// Uncovered is the total billed amount, of both kinds and in all years, that
// the account did not cover.
func Uncovered(in Input) int {
	last := Of(in.Start)
	for _, used := range in.usage() {
		for m := range used {
			last = max(last, m)
		}
	}
	total, carry := 0, 0
	for y := firstYear(in); y <= last.Year(); y++ {
		var rows []MonthRow
		rows, carry, _ = in.entlastungYear(y, carry)
		for _, row := range rows {
			total += row.UncoveredCents
		}
		total += in.verhinderungYear(y).UncoveredCents
	}
	return total
}

// firstYear is the earliest year with any billed amount, which may precede
// the start date when visits were billed before it.
func firstYear(in Input) int {
	first := in.Start.Year()
	for _, used := range in.usage() {
		for m := range used {
			first = min(first, m.Year())
		}
	}
	return first
}

// carryInto is the carry-over into year: the fixed one if set, else computed.
func (in Input) carryInto(year, computed int) int {
	if fixed, ok := in.CarryOver[year]; ok {
		return fixed
	}
	return computed
}

// SetCarryOver fixes the carry-over into year.
func (in *Input) SetCarryOver(year, cents int) {
	if in.CarryOver == nil {
		in.CarryOver = map[int]int{}
	}
	in.CarryOver[year] = cents
}

// AddExternal records an amount used at another provider in month m.
func (in *Input) AddExternal(respite bool, m YM, cents int) {
	external := &in.EntlastungExternal
	if respite {
		external = &in.VerhinderungExternal
	}
	if *external == nil {
		*external = map[YM]int{}
	}
	(*external)[m] += cents
}

// usage lists the monthly amounts that spend the account.
func (in Input) usage() []map[YM]int {
	return []map[YM]int{in.EntlastungUsed, in.VerhinderungUsed, in.EntlastungExternal, in.VerhinderungExternal}
}

// Used returns the billed amounts per month for Verhinderungspflege or the Entlastungsbetrag.
func (in *Input) Used(respite bool) map[YM]int {
	if respite {
		return in.VerhinderungUsed
	}
	return in.EntlastungUsed
}
