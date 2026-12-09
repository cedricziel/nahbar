package api

import "testing"

// Story: leistungsplanung: Plan-Ist-Vergleich
func TestClientShowsPlannedAndCompletedHoursWithHalfHours(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := func(startOffset string, plannedHours, actualHours float64) {
		e.exec(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end,
				actual_start, actual_end, status, price_cents, signature_data)
			VALUES ($1,$2,$3,$4, date_trunc('month', CURRENT_DATE) + $5::interval,
				date_trunc('month', CURRENT_DATE) + $5::interval + make_interval(secs => $6::float8 * 3600),
				date_trunc('month', CURRENT_DATE) + $5::interval,
				date_trunc('month', CURRENT_DATE) + $5::interval + make_interval(secs => $7::float8 * 3600),
				'completed',3000,$8)`,
			fx.ID, fx.ClientID, fx.EmployeeID, fx.ServiceID, startOffset, plannedHours, actualHours, testSignature)
	}
	visit("8 hours", 8, 7.5)
	visit("1 day 8 hours", 4, 3)

	client := e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], nil)
	if got := client["plannedHours"]; got != 12.0 {
		t.Errorf("plannedHours = %v, want 12", got)
	}
	if got := client["actualHours"]; got != 10.5 {
		t.Errorf("actualHours = %v, want 10.5 (half hours must not be rounded to whole hours)", got)
	}
}
