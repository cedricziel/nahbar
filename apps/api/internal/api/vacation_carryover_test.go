package api

import "testing"

// carryoverFixture is an employee with 10 days a year and 5 days carried over,
// who started long before, in a tenant with the default cutoff of 31 March.
func carryoverFixture(t *testing.T) (*itEnv, tenantFx) {
	t.Helper()
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE employees SET vacation_days=10, vacation_carryover=5, start_date='2020-01-01' WHERE id=$1`, fx.EmployeeID)
	return e, fx
}

// Story: urlaubsplanung: Übertrag verfällt
func TestCarryoverIsUsedFirstAndLapsesAtTheCutoff(t *testing.T) {
	e, fx := carryoverFixture(t)
	office, field := fx.Tokens["office"], fx.Tokens["field"]
	e.at("2028-01-03T09:00:00Z")

	// 2 days in January come out of the carry-over, not of the entitlement.
	jan := e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-01-10", "2028-01-11"))
	e.expect(t, 200, "POST", "/api/v1/absences/"+jan["id"].(string)+"/approve", office, nil)

	// Before the cutoff the unused 3 days are marked as lapsing, separately.
	b := e.balance(t, office, fx.EmployeeID, 2028)
	if b["carryover"] != 5.0 || b["carryoverLapsing"] != 3.0 || b["carryoverLapsed"] != false ||
		b["carryoverExpires"] != "2028-03-31" || b["remaining"] != 13.0 {
		t.Fatalf("balance before the cutoff %v, want 3 of 5 carried days lapsing on 2028-03-31 and 13 remaining", b)
	}

	// An open request reserves carried days: 2 days in February leave 1 lapsing.
	e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-02-07", "2028-02-08"))
	if b := e.balance(t, office, fx.EmployeeID, 2028); b["carryoverLapsing"] != 1.0 || b["pending"] != 2.0 {
		t.Fatalf("balance with a pending request %v, want 1 lapsing day", b)
	}

	// After the cutoff the lapsing days are gone from the remaining days.
	e.at("2028-04-03T09:00:00Z")
	b = e.balance(t, office, fx.EmployeeID, 2028)
	if b["carryoverLapsed"] != true || b["carryoverLapsing"] != 1.0 || b["remaining"] != 12.0 || b["available"] != 10.0 {
		t.Fatalf("balance after the cutoff %v, want the lapsed day taken off: 12 remaining, 10 available", b)
	}
}

// Story: urlaubsplanung: Übertrag verfällt
func TestCarryoverCannotCoverDaysAfterTheCutoff(t *testing.T) {
	e, fx := carryoverFixture(t)
	field := fx.Tokens["field"]
	e.at("2028-01-03T09:00:00Z")

	// Before the cutoff the 5 carried days and the 10 entitled ones add up to 15.
	e.expect(t, 409, "POST", "/api/v1/absences", field, vac("2028-02-07", "2028-02-28")) // 16 days
	// Days after it can only come out of the entitlement.
	e.expect(t, 409, "POST", "/api/v1/absences", field, vac("2028-07-03", "2028-07-17")) // 11 days
	e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-07-03", "2028-07-14")) // 10 days
	// The carried days stay usable before the cutoff, whatever is booked after it.
	e.expect(t, 409, "POST", "/api/v1/absences", field, vac("2028-02-07", "2028-02-14")) // 6 days
	e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-02-07", "2028-02-11")) // 5 days
}

// Story: urlaubsplanung: Übertrag verfällt
func TestCarryoverCutoffIsSetPerTenant(t *testing.T) {
	e, fx := carryoverFixture(t)
	office := fx.Tokens["office"]
	e.at("2028-01-03T09:00:00Z")

	e.expect(t, 200, "PUT", "/api/v1/tenant/vacation-carryover-cutoff", office, map[string]any{"month": 6, "day": 30})
	if b := e.balance(t, office, fx.EmployeeID, 2028); b["carryoverExpires"] != "2028-06-30" || b["carryoverLapsing"] != 5.0 {
		t.Fatalf("balance with a cutoff of 30 June %v", b)
	}
	if out := e.expect(t, 200, "GET", "/api/v1/tenant", office, nil); out["vacationCarryoverCutoffMonth"] != 6.0 || out["vacationCarryoverCutoffDay"] != 30.0 {
		t.Fatalf("tenant %v does not show the cutoff", out)
	}

	for _, bad := range []map[string]any{{"month": 2, "day": 30}, {"month": 13, "day": 1}, {"month": 4, "day": 31}, {"month": 3, "day": 0}} {
		e.expect(t, 422, "PUT", "/api/v1/tenant/vacation-carryover-cutoff", office, bad)
	}
	e.expect(t, 403, "PUT", "/api/v1/tenant/vacation-carryover-cutoff", fx.Tokens["field"], map[string]any{"month": 3, "day": 31})
}

// Story: urlaubsplanung: Übertrag verfällt
func TestEmployeeListRemainingDaysLoseTheLapsedCarryover(t *testing.T) {
	e, fx := carryoverFixture(t)
	e.at("2028-04-03T09:00:00Z")

	for _, raw := range e.expect(t, 200, "GET", "/api/v1/employees", fx.Tokens["office"], nil)["items"].([]any) {
		item := raw.(map[string]any)
		if item["id"] != fx.EmployeeID {
			continue
		}
		if item["vacationRemaining"] != 10.0 || item["vacationCarryoverLapsing"] != 5.0 || item["vacationCarryoverLapsed"] != true {
			t.Fatalf("listed employee %v, want the 5 carried days lapsed and 10 remaining", item)
		}
		return
	}
	t.Fatal("employee not listed")
}
