package api

import (
	"strings"
	"testing"
	"time"
)

const basicQualification = "Basisqualifikation (§ 53b oder vergleichbar)"

// Story: mitarbeiter-erfassung: Basisqualifikation entfernen
func TestBasicQualificationIsAnOrdinaryQualificationForTheSubstituteProposal(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	e.exec(t, `UPDATE employees SET qualifications=$2::jsonb WHERE id=$1`, fx.EmployeeID,
		`[{"name":"`+basicQualification+`"}]`)
	petra := e.addEmployee(t, fx.ID, "Team A")
	names := func() []string {
		var out []string
		for _, q := range e.expect(t, 200, "GET", "/api/v1/employees/"+petra, office, nil)["qualifications"].([]any) {
			out = append(out, q.(map[string]any)["name"].(string))
		}
		return out
	}

	// Ticked: Petra holds first aid and the basic qualification side by side.
	e.expect(t, 200, "PUT", "/api/v1/employees/"+petra, office, map[string]any{
		"qualifications": []map[string]string{{"name": "Erste Hilfe"}, {"name": basicQualification}}})
	if got := names(); len(got) != 2 || got[0] != "Erste Hilfe" || got[1] != basicQualification {
		t.Fatalf("qualifications after ticking = %v", got)
	}

	day := time.Now().AddDate(0, 0, 14)
	start := time.Date(day.Year(), day.Month(), day.Day(), 9, 0, 0, 0, time.Local)
	visit := func(hour int) string {
		return e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
			VALUES ($1,$2,$3,$4,$5,$5::timestamptz + interval '1 hour','planned',3000) RETURNING id::text`,
			fx.ID, fx.ClientID, fx.EmployeeID, fx.ServiceID, start.Add(time.Duration(hour)*time.Hour))
	}
	out := e.expect(t, 200, "POST", "/api/v1/visits/"+visit(0)+"/substitute", office, map[string]string{"employeeId": petra})
	if w := stringsOf(t, out, "warnings"); len(w) != 0 {
		t.Fatalf("a substitute with the basic qualification is warned: %v", w)
	}

	// Unticked: the proposal names it as missing, first aid stays.
	e.expect(t, 200, "PUT", "/api/v1/employees/"+petra, office, map[string]any{
		"qualifications": []map[string]string{{"name": "Erste Hilfe"}}})
	if got := names(); len(got) != 1 || got[0] != "Erste Hilfe" {
		t.Fatalf("qualifications after unticking = %v", got)
	}
	out = e.expect(t, 200, "POST", "/api/v1/visits/"+visit(2)+"/substitute", office, map[string]string{"employeeId": petra})
	if w := stringsOf(t, out, "warnings"); len(w) != 1 || !strings.Contains(w[0], "fehlt Qualifikation: "+basicQualification) {
		t.Fatalf("warnings = %v, want the missing basic qualification", w)
	}
}
