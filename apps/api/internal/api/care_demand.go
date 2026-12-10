package api

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/csvimport"
)

// Care demand of a client (openspec changes "betreuungsbedarf" and
// "planungsrhythmus-bedarf"): the rhythm as a pattern, and the minutes per
// visit.

const (
	minCareMinutes = 15
	maxCareMinutes = 600
	maxCareVisits  = 7
	maxCareWeeks   = 12
)

// The patterns of a care demand. Pattern "" is weekly and, like the plain
// pair of visits and intervalWeeks of older clients, stays out of the JSON.
const (
	careOnDemand = "on_demand"
)

// CareDemand is what a client needs; a missing part is null. A weekly rhythm
// is the pair of visits and intervalWeeks: "wöchentlich 2x" is (2, 1) and
// "14-tägig" is (1, 2), optionally with as many wish Weekdays as visits. A
// daily, monthly or on-demand rhythm sets Pattern and the fields of that
// pattern instead, with the meaning they have on a series. The service type is
// a catalog entry; its name and whether it is still active only appear in
// answers.
type CareDemand struct {
	Visits        *int `json:"visits"`
	IntervalWeeks *int `json:"intervalWeeks"`
	Minutes       *int `json:"minutes"`
	// Pattern is "daily", "monthly" or "on_demand"; empty is weekly.
	Pattern      string `json:"pattern,omitempty"`
	Weekdays     []int  `json:"weekdays,omitempty"`
	DailyKind    string `json:"dailyKind,omitempty"`
	IntervalDays *int   `json:"intervalDays,omitempty"`
	MonthOrdinal *int   `json:"monthOrdinal,omitempty"`
	Weekday      *int   `json:"weekday,omitempty"`
	SkipHolidays bool   `json:"skipHolidays,omitempty"`
	// Staff is the number of carers a visit needs, 1 or 2. A request that
	// leaves it out means 1.
	Staff             int     `json:"staff"`
	ServiceTypeID     *string `json:"serviceTypeId,omitempty"`
	ServiceTypeName   *string `json:"serviceTypeName,omitempty"`
	ServiceTypeActive *bool   `json:"serviceTypeActive,omitempty"`
}

var careDemandMessages = map[string]string{
	"careDemand.serviceTypeId": "Bitte eine aktive Leistung aus dem Katalog wählen",
	"careDemand.minutes":       "Die Dauer je Besuch muss zwischen 15 und 600 Minuten liegen",
	"careDemand.staff":         "Ein Besuch braucht eine oder zwei Betreuungskräfte",
	"careDemand.rhythm": "Zulässig sind „wöchentlich“ jede 1. bis 12. Woche mit 1 bis 7 Besuchen (und genau so vielen Wunschtagen oder keinem), " +
		"„täglich“, „monatlich“ oder „nach Bedarf“",
}

func (d *CareDemand) visits() *int {
	if d == nil {
		return nil
	}
	return d.Visits
}

func (d *CareDemand) intervalWeeks() *int {
	if d == nil {
		return nil
	}
	return d.IntervalWeeks
}

func (d *CareDemand) minutes() *int {
	if d == nil {
		return nil
	}
	return d.Minutes
}

// staff is the number of carers a visit needs, one unless the demand says two.
func (d *CareDemand) staff() int {
	if d == nil || d.Staff != 2 {
		return 1
	}
	return 2
}

func (d *CareDemand) serviceTypeID() *string {
	if d == nil {
		return nil
	}
	return d.ServiceTypeID
}

// kind is the pattern of the rhythm: "weekly" for visits and weeks, the named
// pattern otherwise, "" while no rhythm is recorded.
func (d *CareDemand) kind() string {
	switch {
	case d == nil:
		return ""
	case d.Pattern != "":
		return d.Pattern
	case d.Visits != nil || d.IntervalWeeks != nil:
		return patternWeekly
	}
	return ""
}

// orNil reports a demand with no part recorded as nil. Staff counts as
// recorded once it is two.
func (d CareDemand) orNil() *CareDemand {
	d.Staff = d.staff()
	if d.Pattern == patternWeekly {
		d.Pattern = ""
	}
	if d.Visits == nil && d.IntervalWeeks == nil && d.Minutes == nil && d.Staff == 1 && d.ServiceTypeID == nil && d.Pattern == "" {
		return nil
	}
	return &d
}

// clone copies the demand so that decoding a request cannot write through
// into the stored one.
func (d *CareDemand) clone() *CareDemand {
	if d == nil {
		return nil
	}
	return CareDemand{
		Visits: copyInt(d.Visits), IntervalWeeks: copyInt(d.IntervalWeeks), Minutes: copyInt(d.Minutes), Staff: d.Staff,
		ServiceTypeID: copyString(d.ServiceTypeID), Pattern: d.Pattern, Weekdays: slices.Clone(d.Weekdays),
		DailyKind: d.DailyKind, IntervalDays: copyInt(d.IntervalDays), MonthOrdinal: copyInt(d.MonthOrdinal),
		Weekday: copyInt(d.Weekday), SkipHolidays: d.SkipHolidays,
	}.orNil()
}

func copyString(v *string) *string {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

func copyInt(v *int) *int {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

// validate rejects a duration outside 15 to 600 minutes, a rhythm that is no
// valid pattern (see validRhythm) and a number of carers other than 1 or 2 (0
// means the default 1).
func (d *CareDemand) validate(errs fieldErrors) {
	if d == nil {
		return
	}
	if d.Staff < 0 || d.Staff > 2 {
		errs.add("careDemand.staff", "invalid")
	}
	if m := d.Minutes; m != nil && (*m < minCareMinutes || *m > maxCareMinutes) {
		errs.add("careDemand.minutes", "out_of_range")
	}
	if !d.validRhythm() {
		errs.add("careDemand.rhythm", "invalid")
	}
}

// validRhythm accepts no rhythm at all, "wöchentlich" every 1st to 12th week
// with 1 to 7 visits and no or exactly that many distinct wish days, a daily
// pattern, a monthly one on the 1st to 4th or last weekday, or "nach Bedarf".
// A pattern carries only its own fields.
func (d *CareDemand) validRhythm() bool {
	if d.Pattern == patternWeekly {
		d.Pattern = ""
	}
	if d.Pattern != "" && d.Visits != nil || d.Pattern != "" && d.IntervalWeeks != nil || d.Pattern != "" && len(d.Weekdays) > 0 {
		return false
	}
	hasDaily := d.DailyKind != "" || d.IntervalDays != nil
	hasMonthly := d.MonthOrdinal != nil || d.Weekday != nil
	switch d.Pattern {
	case "":
		if hasDaily || hasMonthly {
			return false
		}
		v, w := d.Visits, d.IntervalWeeks
		switch {
		case v == nil && w == nil:
			return len(d.Weekdays) == 0 && !d.SkipHolidays
		case v == nil || w == nil, *v < 1 || *v > maxCareVisits, *w < 1 || *w > maxCareWeeks:
			return false
		}
		if len(d.Weekdays) == 0 {
			return true
		}
		return len(d.Weekdays) == *v && !slices.ContainsFunc(d.Weekdays, func(day int) bool { return day < 1 || day > 7 }) &&
			len(slices.Compact(slices.Sorted(slices.Values(d.Weekdays)))) == len(d.Weekdays)
	case patternDaily:
		if hasMonthly {
			return false
		}
		switch d.DailyKind {
		case dailyEveryN:
			return d.IntervalDays != nil && *d.IntervalDays >= 1 && *d.IntervalDays <= 31
		case dailyWorkdays:
			return d.IntervalDays == nil
		case dailySundaysHolidays, dailyWeekendHolidays:
			return d.IntervalDays == nil && !d.SkipHolidays
		}
		return false
	case patternMonthly:
		return !hasDaily && d.MonthOrdinal != nil && slices.Contains([]int{1, 2, 3, 4, -1}, *d.MonthOrdinal) &&
			d.Weekday != nil && *d.Weekday >= 1 && *d.Weekday <= 7
	case careOnDemand:
		return !hasDaily && !hasMonthly && !d.SkipHolidays
	}
	return false
}

// patternColumns are the care_ columns of the pattern beyond visits and weeks,
// in the order patternArgs fills them.
const careDemandPatternColumns = `care_pattern, care_weekdays, care_daily_kind, care_interval_days, care_month_ordinal, care_weekday, care_skip_holidays`

// patternArgs are the values of careDemandPatternColumns. A demand without a
// rhythm has no pattern; the weekly one is stored as "weekly".
func (d *CareDemand) patternArgs() []any {
	if d == nil || d.kind() == "" {
		return []any{nil, nil, nil, nil, nil, nil, false}
	}
	var weekdays any
	if len(d.Weekdays) > 0 {
		days := make([]int16, len(d.Weekdays))
		for i, day := range slices.Sorted(slices.Values(d.Weekdays)) {
			days[i] = int16(day)
		}
		weekdays = days
	}
	return []any{d.kind(), weekdays, nilIfEmpty(d.DailyKind), d.IntervalDays, d.MonthOrdinal, d.Weekday, d.SkipHolidays}
}

// careDemandRead are the pattern values of a client row, as scanned.
type careDemandRead struct {
	pattern, dailyKind *string
	weekdays           []int16
	intervalDays       *int
	monthOrdinal       *int
	weekday            *int
	skipHolidays       bool
}

func (r *careDemandRead) targets() []any {
	return []any{&r.pattern, &r.weekdays, &r.dailyKind, &r.intervalDays, &r.monthOrdinal, &r.weekday, &r.skipHolidays}
}

// apply copies the scanned pattern into the demand.
func (r careDemandRead) apply(d *CareDemand) {
	if r.pattern != nil {
		d.Pattern = *r.pattern
	}
	if r.dailyKind != nil {
		d.DailyKind = *r.dailyKind
	}
	for _, day := range r.weekdays {
		d.Weekdays = append(d.Weekdays, int(day))
	}
	d.IntervalDays, d.MonthOrdinal, d.Weekday, d.SkipHolidays = r.intervalDays, r.monthOrdinal, r.weekday, r.skipHolidays
}

// checkServiceType accepts a service type that is an active entry of the
// tenant's catalog, or the one already stored, which may have been
// deactivated since. Anything else is a field error.
func (s *Server) checkServiceType(r *http.Request, d *CareDemand, stored *CareDemand, errs fieldErrors) error {
	id := d.serviceTypeID()
	if id == nil {
		return nil
	}
	if kept := stored.serviceTypeID(); kept != nil && *kept == *id {
		return nil
	}
	if !mustUUID(*id) {
		errs.add("careDemand.serviceTypeId", "invalid")
		return nil
	}
	var active bool
	err := s.q(r).QueryRow(r.Context(), `SELECT active FROM service_types WHERE tenant_id=$1 AND id=$2`,
		claimsFrom(r.Context()).TenantID, *id).Scan(&active)
	switch {
	case errors.Is(err, pgx.ErrNoRows), err == nil && !active:
		errs.add("careDemand.serviceTypeId", "invalid")
		return nil
	}
	return err
}

// putCareDemand replaces the care demand of a client, the one client field a
// team lead may change without the right to edit the rest.
func (s *Server) putCareDemand(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	if !s.lockRow(w, r, "clients", id, "client") {
		return
	}
	current, err := s.loadClient(r, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load client")
		return
	}
	if current.ArchivedAt != nil {
		fail(w, http.StatusConflict, "an archived client is read-only")
		return
	}
	var demand CareDemand
	if err := decode(r, &demand); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	errs := fieldErrors{}
	demand.validate(errs)
	if err := s.checkServiceType(r, &demand, current.CareDemand, errs); err != nil {
		fail(w, http.StatusInternalServerError, "could not check service type")
		return
	}
	if len(errs) > 0 {
		failClientValidation(w, errs)
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `
		UPDATE clients SET care_visits=$3, care_interval_weeks=$4, care_minutes=$5, care_staff=$6, care_service_type_id=$7,
			(`+careDemandPatternColumns+`) = ($8::text, $9::smallint[], $10::text, $11::smallint, $12::smallint, $13::smallint, $14::boolean)
		WHERE tenant_id=$1 AND id=$2`,
		append([]any{c.TenantID, id, demand.Visits, demand.IntervalWeeks, demand.Minutes, demand.staff(), demand.ServiceTypeID}, demand.patternArgs()...)...); err != nil {
		fail(w, http.StatusInternalServerError, "could not update care demand")
		return
	}
	s.audit(r, "update_care_demand", "client", id, map[string]any{"careDemand": current.CareDemand}, map[string]any{"careDemand": demand.orNil()})
	updated, err := s.loadClient(r, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load client")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"careDemand": updated.CareDemand})
}

// careDemand reads the rhythm and duration cells of an import row. A cell that
// cannot be read is a row error and leaves its part of the demand empty; an
// empty cell leaves the part empty without a complaint.
func (p *importPlan) careDemand(row importRow, rhythm, minutes string) *CareDemand {
	var demand CareDemand
	if rhythm = strings.TrimSpace(rhythm); rhythm != "" {
		if visits, weeks, err := csvimport.CareRhythm(rhythm); err != nil {
			p.addIssue(row.Number, p.kind.column(p.mapping, "careRhythm"), err.Error())
		} else {
			demand.Visits, demand.IntervalWeeks = &visits, &weeks
		}
	}
	if minutes = strings.TrimSpace(minutes); minutes != "" {
		if value, err := csvimport.CareMinutes(minutes); err != nil {
			p.addIssue(row.Number, p.kind.column(p.mapping, "careMinutes"), err.Error())
		} else {
			demand.Minutes = &value
		}
	}
	return demand.orNil()
}

var weekdayAbbreviations = []string{"Mo", "Di", "Mi", "Do", "Fr", "Sa", "So"}

// careRhythmLabel is the rhythm as the client page words it: „wöchentlich 2x
// (Mo, Do)“, „14-tägig“, „jede 3. Woche 1x“, „werktags“, „jeden 3. Tag“,
// „monatlich am 1. Mo“, „nach Bedarf“, with „, ohne Feiertage“ when set.
func careRhythmLabel(d *CareDemand) string {
	var label string
	switch d.kind() {
	case patternWeekly:
		if d.Visits == nil || d.IntervalWeeks == nil {
			return ""
		}
		switch {
		case *d.IntervalWeeks == 2 && *d.Visits == 1:
			label = "14-tägig"
		case *d.IntervalWeeks == 1:
			label = "wöchentlich " + itoa(*d.Visits) + "x"
		default:
			label = "jede " + itoa(*d.IntervalWeeks) + ". Woche " + itoa(*d.Visits) + "x"
		}
		if len(d.Weekdays) > 0 {
			days := slices.Sorted(slices.Values(d.Weekdays))
			names := make([]string, len(days))
			for i, day := range days {
				names[i] = weekdayAbbreviations[day-1]
			}
			label += " (" + strings.Join(names, ", ") + ")"
		}
	case patternDaily:
		switch d.DailyKind {
		case dailyEveryN:
			if d.IntervalDays != nil && *d.IntervalDays > 1 {
				label = "jeden " + itoa(*d.IntervalDays) + ". Tag"
			} else {
				label = "täglich"
			}
		case dailyWorkdays:
			label = "werktags"
		case dailySundaysHolidays:
			label = "sonn- und feiertags"
		default:
			label = "Sa, So und feiertags"
		}
	case patternMonthly:
		if d.MonthOrdinal == nil || d.Weekday == nil {
			return ""
		}
		position := itoa(*d.MonthOrdinal) + "."
		if *d.MonthOrdinal == -1 {
			position = "letzten"
		}
		label = "monatlich am " + position + " " + weekdayAbbreviations[*d.Weekday-1]
	case careOnDemand:
		return "nach Bedarf"
	default:
		return ""
	}
	if d.SkipHolidays {
		label += ", ohne Feiertage"
	}
	return label
}

func careMinutesLabel(d *CareDemand) string {
	if d == nil || d.Minutes == nil {
		return ""
	}
	return itoa(*d.Minutes)
}
