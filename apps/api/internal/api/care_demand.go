package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/csvimport"
)

// Care demand of a client (openspec change "betreuungsbedarf"): the rhythm as
// visits per interval of one or two weeks, and the minutes per visit.

const (
	minCareMinutes = 15
	maxCareMinutes = 600
	maxCareVisits  = 7
)

// CareDemand is what a client needs; a missing part is null. The rhythm is
// the pair of visits and intervalWeeks: "wöchentlich 2x" is (2, 1) and
// "14-tägig" is (1, 2). The service type is a catalog entry; its name and
// whether it is still active only appear in answers.
type CareDemand struct {
	Visits        *int `json:"visits"`
	IntervalWeeks *int `json:"intervalWeeks"`
	Minutes       *int `json:"minutes"`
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
	"careDemand.rhythm":        "Zulässig sind „wöchentlich“ mit 1 bis 7 Besuchen oder „14-tägig“ mit einem Besuch",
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

// orNil reports a demand with no part recorded as nil. Staff counts as
// recorded once it is two.
func (d CareDemand) orNil() *CareDemand {
	d.Staff = d.staff()
	if d.Visits == nil && d.IntervalWeeks == nil && d.Minutes == nil && d.Staff == 1 && d.ServiceTypeID == nil {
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
		ServiceTypeID: copyString(d.ServiceTypeID),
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

// validate rejects a duration outside 15 to 600 minutes, a rhythm other
// than weekly with 1 to 7 visits or every second week with one visit, and a
// number of carers other than 1 or 2 (0 means the default 1).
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
	v, w := d.Visits, d.IntervalWeeks
	switch {
	case v == nil && w == nil:
	case v == nil || w == nil:
		errs.add("careDemand.rhythm", "invalid")
	case *w != 1 && *w != 2, *v < 1 || *v > maxCareVisits, *w == 2 && *v != 1:
		errs.add("careDemand.rhythm", "invalid")
	}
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
		UPDATE clients SET care_visits=$3, care_interval_weeks=$4, care_minutes=$5, care_staff=$6, care_service_type_id=$7
		WHERE tenant_id=$1 AND id=$2`, c.TenantID, id, demand.Visits, demand.IntervalWeeks, demand.Minutes, demand.staff(), demand.ServiceTypeID); err != nil {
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

// careRhythmLabel is the rhythm as the client page words it.
func careRhythmLabel(d *CareDemand) string {
	switch {
	case d == nil || d.Visits == nil || d.IntervalWeeks == nil:
		return ""
	case *d.IntervalWeeks == 2:
		return "14-tägig"
	default:
		return "wöchentlich " + itoa(*d.Visits) + "x"
	}
}

func careMinutesLabel(d *CareDemand) string {
	if d == nil || d.Minutes == nil {
		return ""
	}
	return itoa(*d.Minutes)
}
