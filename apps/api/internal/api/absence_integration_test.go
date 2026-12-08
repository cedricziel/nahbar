package api

import (
	"testing"

	"matthias/api/internal/zone"
)

type absenceBody = map[string]string

func vac(start, end string) absenceBody {
	return absenceBody{"type": "vacation", "startDate": start, "endDate": end}
}

func (e *itEnv) balance(t *testing.T, token, employeeID string, year int) map[string]any {
	t.Helper()
	return e.expect(t, 200, "GET", "/api/v1/absences/balance?employeeId="+employeeID+"&year="+itoa(year), token, nil)
}

// Story: urlaubsplanung: Urlaub über ein Wochenende
// Story: urlaubsplanung: Feiertag im Zeitraum
// Story: urlaubsplanung: Feiertage in späteren Jahren
// Story: urlaubsplanung: Antrag über den Jahreswechsel
func TestAbsenceCountsOnlyWorkingDays(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := fx.Tokens["field"]

	tests := []struct {
		name       string
		start, end string
		days       float64
	}{
		{"Friday to Monday spans a weekend", "2027-02-05", "2027-02-08", 2},
		{"Karfreitag and Ostermontag 2027", "2027-03-22", "2027-03-31", 6},
		{"Fronleichnam 2028", "2028-06-12", "2028-06-16", 4},
		{"Weihnachten 2028 (Mon+Tue)", "2028-12-25", "2028-12-29", 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := e.expect(t, 201, "POST", "/api/v1/absences", field, vac(tc.start, tc.end))
			if out["days"] != tc.days || out["status"] != "requested" {
				t.Fatalf("days=%v status=%v, want %v requested", out["days"], out["status"], tc.days)
			}
			e.expect(t, 200, "POST", "/api/v1/absences/"+out["id"].(string)+"/cancel", field, nil)
		})
	}

	// A range of weekend and holiday only has nothing to book.
	e.expect(t, 400, "POST", "/api/v1/absences", field, vac("2027-01-01", "2027-01-03"))
	// Requests may not straddle a year: the balance is kept per calendar year.
	if out := e.expect(t, 400, "POST", "/api/v1/absences", field, vac("2027-12-28", "2028-01-05")); !anyContains([]string{out["error"].(string)}, "calendar years") {
		t.Errorf("year-straddling request answered %v, want the hint to file one request per year", out["error"])
	}
}

// Story: mitarbeiterverwaltung: Resturlaub anzeigen
// Story: urlaubsplanung: Saldo anzeigen
func TestAbsenceBalanceIncludesCarryoverAndPending(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE employees SET vacation_days=28, vacation_carryover=3 WHERE id=$1`, fx.EmployeeID)
	office, field := fx.Tokens["office"], fx.Tokens["field"]

	b := e.balance(t, office, fx.EmployeeID, 2028)
	if b["entitlement"] != 28.0 || b["carryover"] != 3.0 || b["remaining"] != 31.0 || b["available"] != 31.0 {
		t.Fatalf("initial balance %v", b)
	}

	// 10 working days (Mon 3 Jul – Fri 14 Jul 2028), approved.
	approved := e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-07-03", "2028-07-14"))
	e.expect(t, 200, "POST", "/api/v1/absences/"+approved["id"].(string)+"/approve", office, nil)
	// 5 more days stay pending.
	e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-08-07", "2028-08-11"))

	b = e.balance(t, field, fx.EmployeeID, 2028)
	if b["approved"] != 10.0 || b["pending"] != 5.0 || b["remaining"] != 21.0 || b["available"] != 16.0 {
		t.Fatalf("balance after approve %v", b)
	}
	// Another year is untouched.
	if b := e.balance(t, field, fx.EmployeeID, 2029); b["approved"] != 0.0 || b["pending"] != 0.0 {
		t.Fatalf("2029 balance %v", b)
	}
}

// Story: urlaubsplanung: Offene Anträge reservieren Tage
func TestAbsencePendingRequestsReserveBalance(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE employees SET vacation_days=5, vacation_carryover=0 WHERE id=$1`, fx.EmployeeID)
	field := fx.Tokens["field"]

	e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-02-07", "2028-02-09")) // 3 days
	if b := e.balance(t, field, fx.EmployeeID, 2028); b["remaining"] != 5.0 || b["pending"] != 3.0 || b["available"] != 2.0 {
		t.Fatalf("balance with 3 pending days %v, want 5 remaining and 2 available", b)
	}
	// 3 more would exceed the 5 days once the pending request is counted.
	e.expect(t, 409, "POST", "/api/v1/absences", field, vac("2028-03-06", "2028-03-08"))
	e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-03-06", "2028-03-07")) // 2 days fit
}

func TestAbsenceSickNote(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE employees SET vacation_days=5 WHERE id=$1`, fx.EmployeeID)
	sick := absenceBody{"type": "sick", "startDate": "2028-02-07", "endDate": "2028-02-11"}

	// Employee reports sick: recorded straight away, no approval step.
	own := e.expect(t, 201, "POST", "/api/v1/absences", fx.Tokens["field"], sick)
	if own["status"] != "approved" || own["days"] != 5.0 || own["type"] != "sick" {
		t.Fatalf("own sick note %v", own)
	}

	// Office records one for the employee; teamlead of the same team may as well.
	sick2 := absenceBody{"type": "sick", "startDate": "2028-02-14", "endDate": "2028-02-15", "employeeId": fx.EmployeeID}
	if out := e.expect(t, 201, "POST", "/api/v1/absences", fx.Tokens["office"], sick2); out["status"] != "approved" {
		t.Fatalf("office sick note %v", out)
	}
	sick3 := absenceBody{"type": "sick", "startDate": "2028-02-16", "endDate": "2028-02-16", "employeeId": fx.EmployeeID}
	e.expect(t, 201, "POST", "/api/v1/absences", fx.Tokens["teamlead"], sick3)

	// A teamlead cannot record one for another team's employee.
	other := e.addEmployee(t, fx.ID, "Team B")
	sick4 := absenceBody{"type": "sick", "startDate": "2028-02-16", "endDate": "2028-02-16", "employeeId": other}
	e.expect(t, 403, "POST", "/api/v1/absences", fx.Tokens["teamlead"], sick4)

	// Sick days never touch the vacation balance.
	if b := e.balance(t, fx.Tokens["office"], fx.EmployeeID, 2028); b["approved"] != 0.0 || b["remaining"] != 5.0 {
		t.Fatalf("balance %v", b)
	}
}

// Story: urlaubsplanung: Überschneidung mit vorhandener Abwesenheit
func TestAbsenceOverlapRejected(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := fx.Tokens["field"]

	first := e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-05-08", "2028-05-12"))
	e.expect(t, 409, "POST", "/api/v1/absences", field, vac("2028-05-12", "2028-05-16"))
	e.expect(t, 409, "POST", "/api/v1/absences", field, absenceBody{"type": "sick", "startDate": "2028-05-09", "endDate": "2028-05-09"})
	e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-05-15", "2028-05-16"))

	// A cancelled or rejected absence frees its days again.
	e.expect(t, 200, "POST", "/api/v1/absences/"+first["id"].(string)+"/cancel", field, nil)
	e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-05-08", "2028-05-12"))

	// Same for a rejected request.
	rejected := e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-06-05", "2028-06-09"))
	e.expect(t, 409, "POST", "/api/v1/absences", field, vac("2028-06-07", "2028-06-08"))
	e.expect(t, 200, "POST", "/api/v1/absences/"+rejected["id"].(string)+"/reject", fx.Tokens["office"], nil)
	e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-06-07", "2028-06-08"))
}

// Story: urlaubsplanung: Urlaub stornieren
func TestAbsenceCancelRestoresBalance(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, field := fx.Tokens["office"], fx.Tokens["field"]

	req := e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-07-03", "2028-07-07"))
	id := req["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/absences/"+id+"/approve", office, nil)
	// While the vacation stands, the employee cannot take over a visit of that week.
	colleague := e.addEmployee(t, fx.ID, "Team A")
	visit := e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
		VALUES ($1,$2,$3,$4,'2028-07-04 10:00'::timestamp AT TIME ZONE '`+zone.Name()+`','2028-07-04 11:00'::timestamp AT TIME ZONE '`+zone.Name()+`','planned',3000) RETURNING id::text`,
		fx.ID, fx.ClientID, colleague, fx.ServiceID)
	e.expect(t, 409, "POST", "/api/v1/visits/"+visit+"/substitute", office, map[string]string{"employeeId": fx.EmployeeID})
	if b := e.balance(t, office, fx.EmployeeID, 2028); b["approved"] != 5.0 || b["remaining"] != 25.0 {
		t.Fatalf("balance before cancel %v", b)
	}

	out := e.expect(t, 200, "POST", "/api/v1/absences/"+id+"/cancel", field, nil)
	if out["status"] != "cancelled" {
		t.Fatalf("status %v", out["status"])
	}
	if b := e.balance(t, office, fx.EmployeeID, 2028); b["approved"] != 0.0 || b["remaining"] != 30.0 || b["available"] != 30.0 {
		t.Fatalf("balance after cancel %v", b)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity_id=$2 AND action='cancel'`, fx.ID, id); got != "1" {
		t.Fatalf("cancel audit entries: %s", got)
	}
	e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/substitute", office, map[string]string{"employeeId": fx.EmployeeID})

	// Cancelling twice, or deciding a cancelled absence, is a conflict.
	e.expect(t, 409, "POST", "/api/v1/absences/"+id+"/cancel", field, nil)
	e.expect(t, 409, "POST", "/api/v1/absences/"+id+"/approve", office, nil)
}

func TestAbsenceCancelRules(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	otherSameTeam := e.addEmployee(t, fx.ID, "Team A")
	otherTeam := e.addEmployee(t, fx.ID, "Team B")
	insert := func(emp, status, start, end string) string {
		return e.scalar(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
			VALUES ($1,$2,'vacation',$3,$4,3,$5) RETURNING id::text`, fx.ID, emp, start, end, status)
	}
	path := func(id string) string { return "/api/v1/absences/" + id + "/cancel" }

	// Story: urlaubsplanung: Vergangener Urlaub
	t.Run("fully past absences stay", func(t *testing.T) {
		e.expect(t, 409, "POST", path(insert(fx.EmployeeID, "approved", "2020-03-02", "2020-03-04")), fx.Tokens["office"], nil)
	})
	t.Run("running absence can still be shortened by cancelling", func(t *testing.T) {
		id := insert(fx.EmployeeID, "approved", "2020-01-01", "2099-01-01")
		e.expect(t, 200, "POST", path(id), fx.Tokens["office"], nil)
	})
	t.Run("rejected stays rejected", func(t *testing.T) {
		e.expect(t, 409, "POST", path(insert(fx.EmployeeID, "rejected", "2030-03-04", "2030-03-06")), fx.Tokens["office"], nil)
	})
	t.Run("pending request can be withdrawn", func(t *testing.T) {
		e.expect(t, 200, "POST", path(insert(fx.EmployeeID, "requested", "2030-03-04", "2030-03-06")), fx.Tokens["field"], nil)
	})
	t.Run("field user cannot touch colleagues", func(t *testing.T) {
		e.expect(t, 403, "POST", path(insert(otherSameTeam, "approved", "2030-03-04", "2030-03-06")), fx.Tokens["field"], nil)
	})
	t.Run("teamlead is limited to the own team", func(t *testing.T) {
		e.expect(t, 403, "POST", path(insert(otherTeam, "approved", "2030-03-04", "2030-03-06")), fx.Tokens["teamlead"], nil)
		e.expect(t, 200, "POST", path(insert(otherSameTeam, "approved", "2030-04-01", "2030-04-03")), fx.Tokens["teamlead"], nil)
	})
	t.Run("pdl may cancel any employee", func(t *testing.T) {
		e.expect(t, 200, "POST", path(insert(otherTeam, "approved", "2030-03-04", "2030-03-06")), fx.Tokens["pdl"], nil)
	})
	t.Run("client role is not allowed", func(t *testing.T) {
		e.expect(t, 403, "POST", path(insert(fx.EmployeeID, "approved", "2030-05-06", "2030-05-08")), fx.Tokens["client"], nil)
	})
	t.Run("other tenant sees nothing", func(t *testing.T) {
		foreign := e.newTenant(t)
		id := e.scalar(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
			VALUES ($1,$2,'vacation','2030-05-06','2030-05-08',3,'approved') RETURNING id::text`, foreign.ID, foreign.EmployeeID)
		e.expect(t, 404, "POST", path(id), fx.Tokens["office"], nil)
	})
	t.Run("malformed id", func(t *testing.T) {
		e.expect(t, 400, "POST", path("nope"), fx.Tokens["office"], nil)
	})
}
