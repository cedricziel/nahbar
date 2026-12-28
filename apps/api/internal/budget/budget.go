// Package budget computes a client's yearly budget account: the
// Entlastungsbetrag (§ 45b SGB XI) accrues monthly and its unused remainder
// carries over until 30 June of the following year; in years with the
// quarterly rule it lapses at the end of each quarter instead.
// Verhinderungspflege is counted against its yearly amount. The account is
// derived from rates and billed amounts on every call and never stored.
package budget

import (
	"fmt"
	"maps"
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

// LevelRate is a rate for one care level, or for every level when CareLevel is nil.
type LevelRate struct {
	Rate
	CareLevel *int
}

// LevelRates holds the rates of one kind for all care levels.
type LevelRates []LevelRate

// For returns the rates that apply to a client of the care level.
func (l LevelRates) For(careLevel int) Schedule {
	var out Schedule
	for _, r := range l {
		if r.CareLevel == nil || *r.CareLevel == careLevel {
			out = append(out, r.Rate)
		}
	}
	return out
}

// Period is how long the monthly Entlastungsbetrag adds up before it lapses.
type Period string

const (
	Monthly   Period = "month"
	Quarterly Period = "quarter"
)

// Accrual is the period that applies to calendar years from ValidFrom, a 1 January, on.
type Accrual struct {
	ValidFrom time.Time
	Period    Period
	// LevelOneUntil is the last day Pflegegrad 1 gets the Entlastungsbetrag,
	// given it was held before ValidFrom; nil sets no limit.
	LevelOneUntil *time.Time
}

type Input struct {
	Start time.Time
	End   *time.Time
	// MonthlyOverride and YearlyOverride replace the scheduled amounts for this client.
	MonthlyOverride *int
	YearlyOverride  *int
	CareLevel       int
	// CareLevelSince is the first day of CareLevel; nil while not recorded.
	CareLevelSince *time.Time
	Entlastung     Schedule
	// Accruals are the accrual rules in order of ValidFrom; without one years are monthly.
	Accruals         []Accrual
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

// fromYear is the part of the month's use that the year's own amount paid.
func (r MonthRow) fromYear() int {
	return r.BilledCents + r.ExternalCents - r.FromCarryOverCents - r.UncoveredCents
}

// Quarter is the Entlastungsbetrag of the cut-off month's quarter: Cents is
// what all its contract months release, AvailableCents what is released up to
// the cut-off month and unused, without any carry-over. LapsedCents lapsed at
// the ends of the year's earlier quarters.
type Quarter struct {
	Cents          int    `json:"cents"`
	AvailableCents int    `json:"availableCents"`
	LapsedCents    int    `json:"lapsedCents"`
	ExpiresOn      string `json:"expiresOn"`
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
// future years. Billed and uncovered amounts cover the whole year. Quarter
// is set in a quarterly year.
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
	Quarter                 *Quarter     `json:"quarter,omitempty"`
	Verhinderung            Verhinderung `json:"verhinderung"`
}

func (in Input) monthlyRate(m YM) int {
	if in.End != nil && m > Of(*in.End) || m < Of(in.Start) || !in.entitled(m) {
		return 0
	}
	if in.MonthlyOverride != nil {
		return *in.MonthlyOverride
	}
	return in.Entlastung.At(m.first())
}

// entitled reports whether the care level gives the Entlastungsbetrag in m;
// only Pflegegrad 1 can lose it.
func (in Input) entitled(m YM) bool {
	for _, a := range in.Accruals {
		if in.CareLevel != 1 || a.LevelOneUntil == nil || a.ValidFrom.After(m.first()) {
			continue
		}
		if m.first().After(*a.LevelOneUntil) || in.CareLevelSince != nil && !in.CareLevelSince.Before(a.ValidFrom) {
			return false
		}
	}
	return true
}

func (in Input) quarterly(year int) bool {
	period := Monthly
	for _, a := range in.Accruals {
		if a.ValidFrom.Year() <= year {
			period = a.Period
		}
	}
	return period == Quarterly
}

// CarriesInto reports whether a remainder of the year before can carry over into year.
func (in Input) CarriesInto(year int) bool { return !in.quarterly(year - 1) }

func quarterStart(m YM) YM { return m - m%3 }

// quarterAmount is all that m's quarter accrues: the monthly amounts of its
// months within the contract.
func (in Input) quarterAmount(m YM) int {
	first := quarterStart(m)
	return in.monthlyRate(first) + in.monthlyRate(first+1) + in.monthlyRate(first+2)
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
// remainder of the previous year; it pays for January to June and lapses after
// June. What lapses first is spent first, on the same day the carry-over: only
// a first quarter that lapses in March goes before it. It returns the
// rows, the remainder carried into next year and the lapsed carry-over.
func (in Input) entlastungYear(year, carry int) ([]MonthRow, int, int) {
	return in.runYear(year, carry, false)
}

// runYear is entlastungYear; with pooled, a quarter's later months pay for its
// earlier ones, as the forecast sees it.
func (in Input) runYear(year, carry int, pooled bool) ([]MonthRow, int, int) {
	carry = in.carryInto(year, carry)
	quarterly := in.quarterly(year)
	rows := make([]MonthRow, 12)
	current, lapsed := 0, 0
	for i := range rows {
		m := YM(year*12 + i)
		row := MonthRow{Month: m.String(), AccruedCents: in.monthlyRate(m), BilledCents: in.EntlastungUsed[m],
			ExternalCents: in.EntlastungExternal[m]}
		if quarterly && m == quarterStart(m) {
			current = 0
		}
		if !pooled {
			current += row.AccruedCents
		} else if m == max(quarterStart(m), Of(in.Start)) {
			current = in.quarterAmount(m)
		}
		use := row.BilledCents + row.ExternalCents
		paid := 0
		if quarterly && i < 3 {
			paid = min(use, current)
		}
		if i < 6 {
			row.FromCarryOverCents = min(use-paid, carry)
			carry -= row.FromCarryOverCents
		}
		paid += min(use-paid-row.FromCarryOverCents, current-paid)
		current -= paid
		row.UncoveredCents = use - row.FromCarryOverCents - paid
		row.AvailableCents = carry + current
		if i == 5 {
			lapsed, carry = carry, 0
		}
		rows[i] = row
	}
	if quarterly {
		current = 0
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
	// Outside the contract the account still names the rate that would apply.
	if m := YM(year*12 + cutoff); a.MonthlyRateCents == 0 && in.MonthlyOverride == nil && in.entitled(m) {
		a.MonthlyRateCents = in.Entlastung.At(m.first())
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
	if in.quarterly(year) {
		a.Quarter = in.quarterOf(YM(year*12+cutoff), rows)
	}
	return a
}

// quarterOf sums up the quarter of the cut-off month m from the rows of its year.
func (in Input) quarterOf(m YM, rows []MonthRow) *Quarter {
	q := &Quarter{Cents: in.quarterAmount(m),
		ExpiresOn: (quarterStart(m) + 3).first().AddDate(0, 0, -1).Format("2006-01-02")}
	cutoff := int(m % 12)
	first := int(quarterStart(m) % 12)
	for _, row := range rows[:first] {
		q.LapsedCents += row.AccruedCents - row.fromYear()
	}
	for _, row := range rows[first : cutoff+1] {
		q.AvailableCents += row.AccruedCents - row.fromYear()
	}
	return q
}

// OpenUse is how much of the delivered but unbilled amounts per month burdens
// what is available on asOf. In a quarterly year visits of earlier quarters
// use the money of their own quarter, so only the carry-over they take counts.
func OpenUse(in Input, unbilled map[YM]int, asOf time.Time) int {
	before, current := in.closeQuarters(unbilled, asOf)
	open := 0
	for _, cents := range current {
		open += cents
	}
	return open + Compute(in, asOf.Year(), asOf).AvailableCents - Compute(before, asOf.Year(), asOf).AvailableCents
}

// Overdrawn is how much of the current quarter's unbilled amounts exceeds what
// was released up to their service month, which issuing their invoice would
// report. Money released later in the quarter does not pay for them. It is 0
// in a monthly year.
func Overdrawn(in Input, unbilled map[YM]int, asOf time.Time) int {
	if !in.quarterly(asOf.Year()) {
		return 0
	}
	before, current := in.closeQuarters(unbilled, asOf)
	return Uncovered(before.withUse(current)) - Uncovered(before)
}

// closeQuarters books the unbilled amounts of quarters before that of asOf as
// use and returns the others. Months of a monthly year all count as current.
func (in Input) closeQuarters(unbilled map[YM]int, asOf time.Time) (Input, map[YM]int) {
	if !in.quarterly(asOf.Year()) {
		return in, unbilled
	}
	closed, current := map[YM]int{}, map[YM]int{}
	for m, cents := range unbilled {
		if m < quarterStart(Of(asOf)) {
			closed[m] = cents
		} else {
			current[m] = cents
		}
	}
	return in.withUse(closed), current
}

// withUse is a copy of the input that has used extra on top.
func (in Input) withUse(extra map[YM]int) Input {
	in.EntlastungUsed = maps.Clone(in.EntlastungUsed)
	for m, cents := range extra {
		in.EntlastungUsed[m] += cents
	}
	return in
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

// carryInto is the carry-over into year: the fixed one if set, else computed;
// none after a quarterly year.
func (in Input) carryInto(year, computed int) int {
	if !in.CarriesInto(year) {
		return 0
	}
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
