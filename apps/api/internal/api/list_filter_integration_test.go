package api

import (
	"testing"
	"time"
)

const badFilterMessage = "Der Filterwert ist ungültig."

// expectBadFilter asserts the 400 and the German text each rejected filter
// value gets, so a list never answers a typo with an unfiltered result.
func (e *itEnv) expectBadFilter(t *testing.T, token, path string, queries []string) {
	t.Helper()
	for _, q := range queries {
		status, body := e.call(t, "GET", path+q, token, nil)
		if status != 400 {
			t.Errorf("GET %s%s = %d, want 400", path, q, status)
			continue
		}
		if body["message"] != badFilterMessage {
			t.Errorf("GET %s%s message = %v, want %q", path, q, body["message"], badFilterMessage)
		}
	}
}

func (e *itEnv) expectUnknownFilter(t *testing.T, token, path, query string) {
	t.Helper()
	status, body := e.call(t, "GET", path+query, token, nil)
	if status != 400 || body["message"] != "Dieser Filter wird nicht unterstützt." {
		t.Errorf("GET %s%s = %d %v, want 400 and the unknown-filter text", path, query, status, body["message"])
	}
}

func listIDs(t *testing.T, e *itEnv, path, token string) []string {
	t.Helper()
	var ids []string
	for _, it := range e.expect(t, 200, "GET", path, token, nil)["items"].([]any) {
		ids = append(ids, it.(map[string]any)["id"].(string))
	}
	return ids
}

func wantOnly(t *testing.T, got []string, want string, path string) {
	t.Helper()
	if len(got) != 1 || got[0] != want {
		t.Errorf("GET %s = %v, want only %s", path, got, want)
	}
}

// Story: dienstplanung: Einsatzliste mit ungültigem Filter
func TestVisitListRejectsBadFilters(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, field, client := fx.Tokens["office"], fx.Tokens["field"], fx.Tokens["client"]
	may := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2030, 5, 6, 8, 0, 0, 0, time.UTC), 60)
	june := e.addVisit(t, fx, fx.ClientID, "planned", time.Date(2030, 6, 6, 8, 0, 0, 0, time.UTC), 60)
	e.exec(t, `UPDATE visits SET published_at=now() WHERE tenant_id=$1`, fx.ID)

	bad := []string{
		"?employeeId=nicht-eine-uuid", "?employeeId=", "?clientId=42", "?clientId=",
		"?from=gestern", "?from=2030-13-40&to=2030-05-31", "?from=2030-05-01&to=bald", "?from=", "?to=",
		"?date=morgen", "?date=",
		"?limit=0", "?limit=-1", "?limit=abc", "?limit=2001", "?limit=",
		"?status=geplant", "?status=",
	}
	e.expectBadFilter(t, office, "/api/v1/visits", bad)
	// A carer's own scope must not turn a bad value into a silent no-op.
	e.expectBadFilter(t, field, "/api/v1/visits", []string{"?employeeId=nope", "?clientId=nope", "?limit=0"})
	e.expectBadFilter(t, client, "/api/v1/visits", []string{"?clientId=nope", "?from=gestern"})

	path := "/api/v1/visits?from=2030-05-01&to=2030-05-31"
	wantOnly(t, listIDs(t, e, path, office), may, path)
	path = "/api/v1/visits?status=planned&limit=2000&employeeId=" + fx.EmployeeID + "&clientId=" + fx.ClientID
	wantOnly(t, listIDs(t, e, path, office), june, path)
	if got := listIDs(t, e, "/api/v1/visits?status=all&limit=1", office); len(got) != 1 {
		t.Errorf("status=all&limit=1 returned %d visits, want 1", len(got))
	}
	e.expect(t, 200, "GET", "/api/v1/visits?employeeId=00000000-0000-0000-0000-000000000000", field, nil)
}

// Story: rechnungsstellung: Rechnungsliste mit ungültigem Filter
func TestInvoiceListRejectsBadFilters(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	invoice := func(number, start, end, status string) string {
		return e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, number, period_start, period_end, status, subtotal_cents, total_cents)
			VALUES ($1,$2,$3,$4,$5,$6,5000,5000) RETURNING id::text`, fx.ID, fx.ClientID, number, start, end, status)
	}
	may := invoice("R-1", "2030-05-01", "2030-05-31", "issued")
	invoice("R-2", "2030-06-01", "2030-06-30", "paid")

	bad := []string{
		"?month=2030-13", "?month=Mai", "?month=2030-5", "?month=", "?month=2030-05-01",
		"?clientId=nicht-eine-uuid", "?clientId=",
		"?status=overdue", "?status=",
	}
	e.expectBadFilter(t, office, "/api/v1/invoices", bad)
	e.expectBadFilter(t, fx.Tokens["client"], "/api/v1/invoices", []string{"?month=Mai", "?clientId=nope"})

	path := "/api/v1/invoices?month=2030-05"
	wantOnly(t, listIDs(t, e, path, office), may, path)
	path = "/api/v1/invoices?status=issued&clientId=" + fx.ClientID + "&month=2030-05"
	wantOnly(t, listIDs(t, e, path, office), may, path)
	if got := listIDs(t, e, "/api/v1/invoices?status=all", office); len(got) != 2 {
		t.Errorf("status=all returned %d invoices, want 2", len(got))
	}
}

// Story: urlaubsplanung: Antragsliste mit ungültigem Filter
func TestAbsenceListRejectsBadFilters(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	insert := func(kind, start, end, status string) string {
		return e.scalar(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
			VALUES ($1,$2,$3,$4,$5,3,$6) RETURNING id::text`, fx.ID, fx.EmployeeID, kind, start, end, status)
	}
	may := insert("vacation", "2030-05-06", "2030-05-08", "approved")
	insert("sick", "2030-06-03", "2030-06-05", "requested")

	bad := []string{
		"?month=2030-13", "?month=Mai", "?month=",
		"?employeeId=nicht-eine-uuid", "?employeeId=",
		"?status=offen", "?status=", "?type=urlaub", "?type=",
	}
	e.expectBadFilter(t, office, "/api/v1/absences", bad)
	e.expectBadFilter(t, fx.Tokens["field"], "/api/v1/absences", []string{"?employeeId=nope", "?month=Mai"})

	path := "/api/v1/absences?month=2030-05"
	wantOnly(t, listIDs(t, e, path, office), may, path)
	path = "/api/v1/absences?type=vacation&status=approved&employeeId=" + fx.EmployeeID
	wantOnly(t, listIDs(t, e, path, office), may, path)
	if got := listIDs(t, e, "/api/v1/absences?type=all&status=all", office); len(got) != 2 {
		t.Errorf("type=all&status=all returned %d absences, want 2", len(got))
	}
}

// Story: fahrtkosten: Fahrtenliste mit ungültigem Filter
func TestTripListRejectsBadFilters(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	trip := func(date string) string {
		return e.scalar(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, to_label, distance_km)
			VALUES ($1,$2,$3,'Wohnort','Karl Kunde',5) RETURNING id::text`, fx.ID, fx.EmployeeID, date)
	}
	may := trip("2030-05-10")
	trip("2030-06-10")

	bad := []string{
		"?month=2030-13", "?month=Mai", "?month=",
		"?employeeId=nicht-eine-uuid", "?employeeId=",
		"?statementId=nicht-eine-uuid", "?statementId=",
		"?status=offen", "?status=",
	}
	e.expectBadFilter(t, office, "/api/v1/trips", bad)
	e.expectBadFilter(t, fx.Tokens["field"], "/api/v1/trips", []string{"?employeeId=nope", "?month=Mai"})

	path := "/api/v1/trips?month=2030-05"
	wantOnly(t, listIDs(t, e, path, office), may, path)
	path = "/api/v1/trips?status=complete&employeeId=" + fx.EmployeeID + "&month=2030-05"
	wantOnly(t, listIDs(t, e, path, office), may, path)
	if got := listIDs(t, e, "/api/v1/trips?status=all", office); len(got) != 2 {
		t.Errorf("status=all returned %d trips, want 2", len(got))
	}
	e.expect(t, 200, "GET", "/api/v1/trips?statementId=00000000-0000-0000-0000-000000000000", office, nil)
}

// The work-day list already rejected these; the test keeps it in line with
// the other lists.
func TestWorkDayListRejectsBadFilters(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	for _, q := range []string{"?employeeId=nicht-eine-uuid", "?employeeId=42", "?from=gestern", "?to=bald"} {
		if status, _ := e.call(t, "GET", "/api/v1/work-days"+q, office, nil); status != 400 {
			t.Errorf("GET /work-days%s = %d, want 400", q, status)
		}
	}
	e.expect(t, 200, "GET", "/api/v1/work-days?employeeId="+fx.EmployeeID, office, nil)
}

// Story: webhooks: Zustellprotokoll mit ungültigem Filter
func TestWebhookDeliveryListRejectsBadFilters(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.createWebhook(t, office, "https://erp.example.org/hook", "invoice.issued")["id"].(string)
	path := "/api/v1/webhooks/" + id + "/deliveries"
	for _, status := range []string{"failed", "succeeded"} {
		e.scalar(t, `INSERT INTO webhook_deliveries (tenant_id, subscription_id, source, event_type, status)
			VALUES ($1,$2,'test','invoice.issued',$3) RETURNING id::text`, fx.ID, id, status)
	}

	e.expectBadFilter(t, office, path, []string{
		"?limit=0", "?limit=-1", "?limit=abc", "?limit=201", "?limit=",
		"?status=kaputt", "?status=",
	})
	e.expectUnknownFilter(t, office, path, "?unbekannt=1")
	if got := listIDs(t, e, path+"?status=failed", office); len(got) != 1 {
		t.Errorf("status=failed returned %d deliveries, want 1", len(got))
	}
	if got := listIDs(t, e, path+"?limit=1", office); len(got) != 1 {
		t.Errorf("limit=1 returned %d deliveries, want 1", len(got))
	}
	if got := listIDs(t, e, path+"?limit=200", office); len(got) != 2 {
		t.Errorf("limit=200 returned %d deliveries, want 2", len(got))
	}
}

// Story: fahrtkosten: Abrechnungsliste mit ungültigem Filter
func TestTravelStatementListRejectsBadFilters(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	statement := func(start, end, status string) string {
		return e.scalar(t, `INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end, total_cents, status)
			VALUES ($1,$2,$3,$4,900,$5) RETURNING id::text`, fx.ID, fx.EmployeeID, start, end, status)
	}
	may := statement("2030-05-01", "2030-05-31", "submitted")
	statement("2030-06-01", "2030-06-30", "draft")

	e.expectBadFilter(t, office, "/api/v1/travel-statements", []string{
		"?month=2030-13", "?month=Mai", "?month=", "?status=offen", "?status=",
	})
	e.expectUnknownFilter(t, office, "/api/v1/travel-statements", "?unbekannt=1")
	path := "/api/v1/travel-statements?month=2030-05"
	wantOnly(t, listIDs(t, e, path, office), may, path)
	path = "/api/v1/travel-statements?status=submitted"
	wantOnly(t, listIDs(t, e, path, office), may, path)
	if got := listIDs(t, e, "/api/v1/travel-statements?status=all", office); len(got) != 2 {
		t.Errorf("status=all returned %d statements, want 2", len(got))
	}
}
