package api

import (
	"strings"
	"testing"
	"time"
)

// Story: mitarbeiterverwaltung: Einsatz ohne Pflichtqualifikation
func TestSubstituteWithoutQualificationIsWarnedButAssigned(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	day := time.Now().AddDate(0, 0, 14)
	start := time.Date(day.Year(), day.Month(), day.Day(), 9, 0, 0, 0, time.Local)
	// The replaced employee holds Demenz (valid) and Erste Hilfe (expired before the visit).
	e.exec(t, `UPDATE employees SET qualifications=$2::jsonb WHERE id=$1`, fx.EmployeeID,
		`[{"name":"Demenz","validUntil":"`+day.AddDate(1, 0, 0).Format("2006-01-02")+`"},{"name":"Erste Hilfe","validUntil":"`+day.AddDate(0, 0, -1).Format("2006-01-02")+`"}]`)
	visit := func(hour int) string {
		return e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
			VALUES ($1,$2,$3,$4,$5,$5::timestamptz + interval '1 hour','planned',3000) RETURNING id::text`,
			fx.ID, fx.ClientID, fx.EmployeeID, fx.ServiceID, start.Add(time.Duration(hour)*time.Hour))
	}
	assigned := func(id string) string { return e.scalar(t, `SELECT employee_id::text FROM visits WHERE id=$1`, id) }

	t.Run("a substitute lacking the valid qualification is warned and still assigned", func(t *testing.T) {
		substitute := e.addEmployee(t, fx.ID, "Team A")
		id := visit(0)
		out := e.expect(t, 200, "POST", "/api/v1/visits/"+id+"/substitute", office, map[string]string{"employeeId": substitute})
		warnings := stringsOf(t, out, "warnings")
		if len(warnings) != 1 || !strings.Contains(warnings[0], "fehlt Qualifikation: Demenz") || strings.Contains(warnings[0], "Erste Hilfe") {
			t.Fatalf("warnings = %v, want only the missing Demenz, not the expired Erste Hilfe", warnings)
		}
		if got := assigned(id); got != substitute {
			t.Fatalf("visit with %s, want the substitute %s", got, substitute)
		}
	})

	t.Run("a substitute holding the qualification stays silent", func(t *testing.T) {
		substitute := e.addEmployee(t, fx.ID, "Team A")
		e.exec(t, `UPDATE employees SET qualifications='[{"name":"Demenz"}]'::jsonb WHERE id=$1`, substitute)
		id := visit(2)
		out := e.expect(t, 200, "POST", "/api/v1/visits/"+id+"/substitute", office, map[string]string{"employeeId": substitute})
		if w := stringsOf(t, out, "warnings"); len(w) != 0 {
			t.Fatalf("warnings = %v, want none", w)
		}
		if got := assigned(id); got != substitute {
			t.Fatalf("visit with %s, want the substitute %s", got, substitute)
		}
	})
}
