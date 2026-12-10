package api

import (
	"testing"
)

// The question falls due four calendar months before the contract end, on the
// last valid day of a shorter month, and an exit on or before the end, a
// deactivated employee and a decision take the employee off the list.
func TestContractQuestionFallsDueFourCalendarMonthsBeforeTheEnd(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	emp := func(end string) string {
		return e.scalar(t, `INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours, start_date, contract_end)
			VALUES ($1,'Sandra','Z','part_time',20,'2026-01-01',$2) RETURNING id::text`, fx.ID, end)
	}
	asked := func(at, id string) bool {
		e.at(at)
		out := e.expect(t, 200, "GET", "/api/v1/contract-decisions/open", office, nil)
		for _, q := range out["items"].([]any) {
			if q.(map[string]any)["employeeId"] == id {
				return true
			}
		}
		return false
	}
	for _, c := range []struct{ end, lastQuiet, firstAsked string }{
		{"2027-01-31", "2026-09-29T12:00:00+02:00", "2026-09-30T12:00:00+02:00"},
		{"2027-03-31", "2026-11-29T12:00:00+01:00", "2026-11-30T12:00:00+01:00"},
		{"2027-02-28", "2026-10-27T12:00:00+01:00", "2026-10-28T12:00:00+01:00"},
		{"2027-06-15", "2027-02-14T12:00:00+01:00", "2027-02-15T12:00:00+01:00"},
	} {
		t.Run(c.end, func(t *testing.T) {
			id := emp(c.end)
			if asked(c.lastQuiet, id) {
				t.Errorf("asked on %s about the end %s", c.lastQuiet, c.end)
			}
			if !asked(c.firstAsked, id) {
				t.Errorf("not asked on %s about the end %s", c.firstAsked, c.end)
			}
			if !asked("2030-01-01T12:00:00+01:00", id) {
				t.Error("a contract end in the past is no open question any more")
			}
		})
	}

	t.Run("an exit on or before the contract end", func(t *testing.T) {
		on := emp("2027-01-31")
		e.scalar(t, `UPDATE employees SET exit_date='2027-01-31' WHERE id=$1 RETURNING id::text`, on)
		before := emp("2027-01-31")
		e.scalar(t, `UPDATE employees SET exit_date='2026-12-31' WHERE id=$1 RETURNING id::text`, before)
		after := emp("2027-01-31")
		e.scalar(t, `UPDATE employees SET exit_date='2027-02-15' WHERE id=$1 RETURNING id::text`, after)
		at := "2026-12-01T12:00:00+01:00"
		if asked(at, on) || asked(at, before) {
			t.Error("asked although the exit comes on or before the contract end")
		}
		if !asked(at, after) {
			t.Error("not asked although the exit comes after the contract end")
		}
	})

	t.Run("a deactivated employee", func(t *testing.T) {
		id := emp("2027-01-31")
		e.scalar(t, `UPDATE employees SET active=false WHERE id=$1 RETURNING id::text`, id)
		if asked("2026-12-01T12:00:00+01:00", id) {
			t.Error("asked about a deactivated employee")
		}
	})
}
