package api

import "testing"

// A series of a carer who leaves before it starts keeps valid_to before valid_from
// (the exit day), so it never runs and must not cover the demand of its week.
//
// Story: doppelbesetzung: Zweite Kraft fehlt
func TestASeriesEndedBeforeItStartsDoesNotCoverTheDemand(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	client := demandClient(t, e, fx, "Austritt", map[string]any{"visits": 1, "intervalWeeks": 1, "minutes": 60})
	e.exec(t, `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time, valid_from, valid_to)
		VALUES ($1, $2, $3, $4, 2, '09:00', '10:00', '2027-01-05', '2027-01-04')`,
		fx.ID, client, fx.EmployeeID, fx.ServiceID)

	wantCoverage(t, openEntry(t, e, fx, "2027-01-04", client), 1, 0, 60, 0)
}
