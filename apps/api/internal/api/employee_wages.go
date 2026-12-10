package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// Wage is one entry of an employee's wage history. An amount is in cents.
// HourlyCents is the base wage; Allowance45bCents is the § 45b allowance on top
// of it, and TotalHourlyCents the sum of both. The total is derived, never stored.
type Wage struct {
	ID                string `json:"id,omitempty"`
	ValidFrom         string `json:"validFrom"`
	HourlyCents       *int   `json:"hourlyCents"`
	Allowance45bCents *int   `json:"allowance45bCents"`
	TotalHourlyCents  *int   `json:"totalHourlyCents"`
	MonthlyCents      *int   `json:"monthlyCents"`
}

// withTotal sets TotalHourlyCents from the base wage and the allowance.
func (w *Wage) withTotal() {
	w.TotalHourlyCents = nil
	if w.HourlyCents == nil {
		return
	}
	total := *w.HourlyCents
	if w.Allowance45bCents != nil {
		total += *w.Allowance45bCents
	}
	w.TotalHourlyCents = &total
}

type wageRequest struct {
	ValidFrom         string `json:"validFrom"`
	HourlyCents       *int   `json:"hourlyCents"`
	Allowance45bCents *int   `json:"allowance45bCents"`
	MonthlyCents      *int   `json:"monthlyCents"`
}

// allowanceNeedsHourlyMessage explains the refusal of an allowance without a base wage.
const allowanceNeedsHourlyMessage = "Die Zulage § 45b gilt nur zusammen mit einem Stundenlohn"

// positive turns an amount of zero or less into "none": 0,00 € counts as no amount.
func positive(v *int) *int {
	if v == nil || *v <= 0 {
		return nil
	}
	return v
}

// currentWages sets CurrentWage of the employees to the wage valid today, or
// to null for those without one. Callers without verguetung.lesen leave the
// employees untouched, so the key stays out of their answer.
func (s *Server) currentWages(r *http.Request, items []Employee) error {
	c := claimsFrom(r.Context())
	if !can(c, "verguetung.lesen") || len(items) == 0 {
		return nil
	}
	ids := make([]string, len(items))
	for i, e := range items {
		ids[i] = e.ID
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT DISTINCT ON (employee_id) employee_id::text, valid_from, hourly_cents, allowance_45b_cents, monthly_cents
		FROM employee_wages
		WHERE tenant_id=$1 AND employee_id = ANY($2::uuid[]) AND valid_from <= $3::date
		ORDER BY employee_id, valid_from DESC`, claimsFrom(r.Context()).TenantID, ids, today())
	if err != nil {
		return err
	}
	defer rows.Close()
	byEmployee := map[string]json.RawMessage{}
	for rows.Next() {
		var id string
		var from time.Time
		w := Wage{}
		if err := rows.Scan(&id, &from, &w.HourlyCents, &w.Allowance45bCents, &w.MonthlyCents); err != nil {
			return err
		}
		w.ValidFrom = from.Format(dayLayout)
		w.withTotal()
		raw, err := json.Marshal(w)
		if err != nil {
			return err
		}
		byEmployee[id] = raw
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range items {
		if !canReadWageOf(c, items[i].Team) {
			continue
		}
		items[i].CurrentWage = json.RawMessage("null")
		if raw, ok := byEmployee[items[i].ID]; ok {
			items[i].CurrentWage = raw
		}
	}
	return nil
}

func (s *Server) listWages(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "employee not found")
		return
	}
	var team string
	if err := s.q(r).QueryRow(r.Context(), `SELECT team FROM employees WHERE tenant_id=$1 AND id=$2`,
		claimsFrom(r.Context()).TenantID, id).Scan(&team); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(w, http.StatusNotFound, "employee not found")
			return
		}
		fail(w, http.StatusInternalServerError, "could not load wages")
		return
	}
	if !canReadWageOf(claimsFrom(r.Context()), team) {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT id::text, valid_from, hourly_cents, allowance_45b_cents, monthly_cents FROM employee_wages
		WHERE tenant_id=$1 AND employee_id=$2 ORDER BY valid_from DESC`, claimsFrom(r.Context()).TenantID, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load wages")
		return
	}
	defer rows.Close()
	items := []Wage{}
	for rows.Next() {
		var from time.Time
		var item Wage
		if err := rows.Scan(&item.ID, &from, &item.HourlyCents, &item.Allowance45bCents, &item.MonthlyCents); err != nil {
			fail(w, http.StatusInternalServerError, "could not read wages")
			return
		}
		item.ValidFrom = from.Format(dayLayout)
		item.withTotal()
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// saveWage creates the wage entry of a day or replaces the one that day has.
func (s *Server) saveWage(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	var req wageRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	hourly, monthly, allowance := positive(req.HourlyCents), positive(req.MonthlyCents), positive(req.Allowance45bCents)
	if allowance != nil && hourly == nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error": "validation failed", "fields": fieldErrors{"allowance45bCents": "needs_hourly"},
			"message": allowanceNeedsHourlyMessage,
		})
		return
	}
	if hourly == nil && monthly == nil {
		fail(w, http.StatusBadRequest, "a wage needs an hourly wage or a monthly salary")
		return
	}
	from, err := parseDate(req.ValidFrom)
	if err != nil {
		failValidation(w, fieldErrors{"validFrom": "invalid"})
		return
	}
	if !mustUUID(id) || !s.lockRow(w, r, "employees", id, "employee") {
		if !mustUUID(id) {
			fail(w, http.StatusNotFound, "employee not found")
		}
		return
	}
	var wageID string
	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO employee_wages (tenant_id, employee_id, valid_from, hourly_cents, allowance_45b_cents, monthly_cents)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (tenant_id, employee_id, valid_from)
		DO UPDATE SET hourly_cents=EXCLUDED.hourly_cents, allowance_45b_cents=EXCLUDED.allowance_45b_cents,
		              monthly_cents=EXCLUDED.monthly_cents
		RETURNING id::text`, c.TenantID, id, from, hourly, allowance, monthly).Scan(&wageID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not save the wage")
		return
	}
	// The amounts stay out of the audit entry: the change history holds them
	// and only callers with verguetung.lesen may read that.
	s.audit(r, "save", "employee_wage", wageID, nil, map[string]any{"employeeId": id})
	saved := Wage{ID: wageID, ValidFrom: from.Format(dayLayout), HourlyCents: hourly, Allowance45bCents: allowance, MonthlyCents: monthly}
	saved.withTotal()
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) deleteWage(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id, wageID := chi.URLParam(r, "id"), chi.URLParam(r, "wageId")
	if !mustUUID(id) || !mustUUID(wageID) {
		fail(w, http.StatusNotFound, "wage not found")
		return
	}
	tag, err := s.q(r).Exec(r.Context(), `DELETE FROM employee_wages WHERE tenant_id=$1 AND employee_id=$2 AND id=$3`, c.TenantID, id, wageID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not delete the wage")
		return
	}
	if tag.RowsAffected() == 0 {
		fail(w, http.StatusNotFound, "wage not found")
		return
	}
	s.audit(r, "delete", "employee_wage", wageID, nil, map[string]any{"employeeId": id})
	w.WriteHeader(http.StatusNoContent)
}
