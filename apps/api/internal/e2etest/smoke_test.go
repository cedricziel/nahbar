//go:build e2e

// Package e2etest walks the main business flows over HTTP against a running
// API whose database was seeded with SEED_DEMO=true:
//
//	E2E_BASE_URL=http://127.0.0.1:8080 go test -tags e2e ./internal/e2etest/
//
// It only runs against a throwaway API on a loopback address, as the verify
// skill and CI start one, because archived clients and cancelled invoices stay
// in the demo tenant (`go run ./cmd/seed -cleanup-e2e` removes them). Every
// record it creates is named "E2E …". Demo records are only read, with two
// additive exceptions: the field user gets one E2E visit (and the trips
// derived from it) on a past day without demo visits, and that visit's week
// is published only when nothing else in it is unpublished.
// The E2E employee gets a login, which is blocked again at the end.
package e2etest

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"
)

const e2ePrefix = "E2E"

// berlin is the timezone the API plans and checks visits in.
var berlin = mustLocation("Europe/Berlin")

func mustLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

const dateLayout = "2006-01-02"

func day(t time.Time) string { return t.Format(dateLayout) }

func mondayOf(d time.Time) time.Time {
	offset := (int(d.Weekday()) + 6) % 7
	return d.AddDate(0, 0, -offset)
}

func isoWeekday(d time.Time) int {
	if d.Weekday() == time.Sunday {
		return 7
	}
	return int(d.Weekday())
}

func monthBounds(d time.Time) (first, last time.Time) {
	first = time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, berlin)
	return first, first.AddDate(0, 1, -1)
}

func isE2E(m map[string]any) bool {
	name, _ := m["clientName"].(string)
	return strings.HasPrefix(name, e2ePrefix+" ")
}

type world struct {
	root               *testing.T
	office, pdl, field *session
	run                string
	today              time.Time

	serviceTypeID string
	client        map[string]any
	clientID      string
	employee      map[string]any
	employeeID    string

	// day holds the two planned E2E visits: the field user's and the E2E employee's.
	day                  time.Time
	fieldVisit, empVisit visit
}

type visit struct {
	id    string
	start time.Time
}

func TestSmokeWalk(t *testing.T) {
	base := baseURL(t)
	now := time.Now().In(berlin)
	w := &world{
		root:  t,
		run:   now.Format("20060102-150405-") + rand.Text()[:4],
		today: time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, berlin),
	}
	steps := []struct {
		name string
		fn   func(*testing.T, *world)
	}{
		{"login", func(t *testing.T, w *world) {
			w.office = login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
			w.pdl = login(t, base, envOr("E2E_PDL_EMAIL", "pdl@matthias.de"))
			w.field = login(t, base, envOr("E2E_FIELD_EMAIL", "feld@matthias.de"))
			if w.field.employeeID == "" {
				t.Fatal("field user is not linked to an employee")
			}
			w.office.must(t, http.StatusOK, "GET", "/api/v1/me", nil)
		}},
		{"create client and employee", createMasterData},
		{"plan and publish", planAndPublish},
		{"field check-in and check-out", fieldVisit},
		{"vacation request and approval", vacation},
		{"invoice", invoice},
		{"travel statement", travelStatement},
		{"employee login", employeeLogin},
		{"change log", changeLog},
		{"access log", accessLog},
		{"dunning list", func(t *testing.T, w *world) {
			w.office.must(t, http.StatusOK, "GET", "/api/v1/dunning", nil).items(t)
		}},
	}
	for _, step := range steps {
		if !t.Run(step.name, func(t *testing.T) { step.fn(t, w) }) {
			t.FailNow()
		}
	}
}

// changeLog reads back what the walk created: the client's history starts with
// its creation by the app, the tenant-wide log lists it, and field staff cannot
// read either.
func changeLog(t *testing.T, w *world) {
	history := w.pdl.must(t, http.StatusOK, "GET", "/api/v1/history/client/"+w.clientID, nil).object(t)
	versions, _ := history["versions"].([]any)
	if len(versions) == 0 || history["complete"] != true {
		t.Fatalf("client history = %v, want its versions from the creation on", history)
	}
	created := versions[len(versions)-1].(map[string]any)
	if created["op"] != "create" || created["channel"] != "app" || created["version"] != 1.0 {
		t.Errorf("first version of the client = %v, want a create through the app", created)
	}
	state := w.pdl.must(t, http.StatusOK, "GET", "/api/v1/history/client/"+w.clientID+"/1", nil).object(t)["state"].(map[string]any)
	if state["last_name"] != "Klient "+w.run {
		t.Errorf("state of version 1 = %v, want the client's name", state)
	}

	feed := w.office.must(t, http.StatusOK, "GET", "/api/v1/changes?entity=client&entityId="+w.clientID, nil).items(t)
	if len(feed) == 0 {
		t.Error("the change log does not list the client")
	}
	w.field.must(t, http.StatusForbidden, "GET", "/api/v1/changes", nil)
	w.field.must(t, http.StatusForbidden, "GET", "/api/v1/history/client/"+w.clientID, nil)
}

// pollAccess reads the access log with query until done accepts the entries. The
// API writes entries within a second, so a read right after a request may miss it.
func pollAccess(t *testing.T, w *world, query string, done func([]map[string]any) bool) []map[string]any {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		items := w.office.must(t, http.StatusOK, "GET", "/api/v1/access?"+query, nil).items(t)
		if done(items) {
			return items
		}
		if time.Now().After(deadline) {
			t.Fatalf("access log for %q = %v", query, items)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// accessLog reads back who asked for the client: the history reads of the
// change-log step are entries with the person, the route pattern and the address,
// the refused read of the field user is one with status 403, and the history now
// names the viewers. Reading the access log is itself logged.
func accessLog(t *testing.T, w *world) {
	history := func(status float64) func([]map[string]any) bool {
		return func(items []map[string]any) bool {
			for _, item := range items {
				if item["route"] == "/api/v1/history/{entity}/{id}" && item["status"] == status {
					return true
				}
			}
			return false
		}
	}
	items := pollAccess(t, w, "entityId="+w.clientID, func(items []map[string]any) bool {
		return history(200)(items) && history(403)(items)
	})
	for _, item := range items {
		if item["userId"] == nil || item["clientIp"] == nil || item["requestId"] == nil {
			t.Errorf("entry %v lacks the person, the address or the request id", item)
		}
	}
	view := w.pdl.must(t, http.StatusOK, "GET", "/api/v1/history/client/"+w.clientID, nil).object(t)
	if viewers, _ := view["viewedBy"].([]any); len(viewers) == 0 {
		t.Errorf("history of the client names no viewers: %v", view["viewedBy"])
	}
	w.field.must(t, http.StatusForbidden, "GET", "/api/v1/access", nil)
	pollAccess(t, w, "route=/api/v1/access", func(items []map[string]any) bool { return len(items) > 0 })
}

// cleanup runs fn when the whole walk ends, not when the current step does.
func (w *world) cleanup(fn func(t *testing.T)) {
	w.root.Cleanup(func() { fn(w.root) })
}

func createMasterData(t *testing.T, w *world) {
	for _, st := range w.office.must(t, http.StatusOK, "GET", "/api/v1/service-types", nil).items(t) {
		if active, _ := st["active"].(bool); active {
			w.serviceTypeID = st["id"].(string)
			break
		}
	}
	if w.serviceTypeID == "" {
		t.Fatal("tenant has no active service type")
	}

	w.client = map[string]any{
		"firstName": e2ePrefix, "lastName": "Klient " + w.run, "birthDate": "1940-01-01", "careLevel": 2,
		"street": "Teststraße 1", "zip": "40217", "city": "Düsseldorf", "lat": 51.22, "lng": 6.78,
		"billingMode": "private", "status": "active", "startDate": day(w.today.AddDate(0, -3, 0)),
		"notes": "Automatischer End-to-End-Test, darf gelöscht werden", "contacts": []any{},
	}
	w.clientID = w.office.must(t, http.StatusCreated, "POST", "/api/v1/clients", w.client).object(t)["id"].(string)
	w.cleanup(func(t *testing.T) {
		w.client["status"] = "ended"
		w.client["endDate"] = day(w.today)
		w.office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+w.clientID, w.client)
	})

	w.employee = map[string]any{
		"firstName": e2ePrefix, "lastName": "Mitarbeiter " + w.run, "email": "e2e-" + w.run + "@example.invalid",
		"employmentType": "full_time", "weeklyHours": 40, "vacationDays": 30, "qualifications": []any{},
		"team": e2ePrefix, "location": "Düsseldorf", "homeAddress": "Testweg 2, 40217 Düsseldorf",
		"homeLat": 51.20, "homeLng": 6.75, "startDate": day(w.today.AddDate(0, -3, 0)), "active": true,
	}
	w.employeeID = w.office.must(t, http.StatusCreated, "POST", "/api/v1/employees", w.employee).object(t)["id"].(string)
	w.cleanup(func(t *testing.T) {
		w.employee["active"] = false
		w.office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+w.employeeID, w.employee)
	})
}

// planAndPublish plans one visit for the field user and one for the E2E
// employee on a weekday of the previous month, then publishes that week. The
// invoice step bills that month, which needs no release: the monthly release
// applies from the month the tenant was created in, and the instance is seeded
// after its migration. A demo tenant that is older than that month needs the
// release for the month before the current one, and this walk does not do it.
func planAndPublish(t *testing.T, w *world) {
	lastMonthEnd := time.Date(w.today.Year(), w.today.Month(), 0, 0, 0, 0, 0, berlin)
	for back := 0; back < 28; back++ {
		d := lastMonthEnd.AddDate(0, 0, -back)
		if isoWeekday(d) > 5 || !w.dayIsFree(t, d) {
			continue
		}
		if !w.plan(t, w.field.employeeID, d, 7, 19) {
			continue
		}
		if !w.plan(t, w.employeeID, d, 9, 10) {
			t.Fatalf("could not plan the E2E employee on %s", day(d))
		}
		w.day = d
		w.fieldVisit, w.empVisit = w.visitOf(t, w.field.employeeID, d), w.visitOf(t, w.employeeID, d)
		break
	}
	if w.day.IsZero() {
		t.Fatal("no past weekday without demo visits of the field user and unpublished demo visits in its week")
	}

	res := w.office.must(t, http.StatusOK, "POST", "/api/v1/schedule/publish",
		map[string]string{"weekStart": day(w.day)}).object(t)
	if n, _ := res["published"].(float64); n < 2 {
		t.Fatalf("published %v visits, want at least the two E2E visits", res["published"])
	}
	found := false
	for _, v := range w.field.must(t, http.StatusOK, "GET", "/api/v1/visits?date="+day(w.day), nil).items(t) {
		found = found || v["id"] == w.fieldVisit.id
	}
	if !found {
		t.Fatal("field user does not see the published E2E visit")
	}
}

// dayIsFree reports whether the field user has only E2E visits on d and the
// week of d has no unpublished demo visit, so publishing it touches nothing else.
func (w *world) dayIsFree(t *testing.T, d time.Time) bool {
	t.Helper()
	path := fmt.Sprintf("/api/v1/visits?employeeId=%s&date=%s", w.field.employeeID, day(d))
	for _, v := range w.office.must(t, http.StatusOK, "GET", path, nil).items(t) {
		if !isE2E(v) {
			return false
		}
	}
	monday := mondayOf(d)
	path = fmt.Sprintf("/api/v1/visits?from=%s&to=%s&limit=%d", day(monday), day(monday.AddDate(0, 0, 6)), weekLimit)
	visits := w.office.must(t, http.StatusOK, "GET", path, nil).items(t)
	// The list has no total; a full page may hide drafts beyond it, and
	// publishing the week would publish them too.
	if len(visits) >= weekLimit {
		return false
	}
	for _, v := range visits {
		if v["publishState"] != "published" && !isE2E(v) {
			return false
		}
	}
	return true
}

// weekLimit is the page size for a week's visits in the publish guard.
const weekLimit = 2000

// plan creates a one-day assignment in the first free hour between from and
// to. It returns false when every hour conflicts.
func (w *world) plan(t *testing.T, employeeID string, d time.Time, from, to int) bool {
	t.Helper()
	for hour := from; hour < to; hour++ {
		res := w.office.send(t, "POST", "/api/v1/assignments", map[string]any{
			"clientId": w.clientID, "employeeId": employeeID, "serviceTypeId": w.serviceTypeID,
			"weekday": isoWeekday(d), "startTime": fmt.Sprintf("%02d:00", hour), "endTime": fmt.Sprintf("%02d:00", hour+1),
			"validFrom": day(d), "validTo": day(d), "active": true, "notes": e2ePrefix + " " + w.run,
		}, nil)
		if res.status == http.StatusConflict {
			t.Logf("plan %s %02d:00: %s", day(d), hour, res.body)
			continue
		}
		if res.status != http.StatusCreated {
			t.Fatalf("create assignment: status %d: %s", res.status, res.body)
		}
		id := res.object(t)["id"].(string)
		w.cleanup(func(t *testing.T) { w.office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+id, nil) })
		return true
	}
	return false
}

// visitOf returns the E2E client's visit with employeeID on d.
func (w *world) visitOf(t *testing.T, employeeID string, d time.Time) visit {
	t.Helper()
	path := fmt.Sprintf("/api/v1/visits?clientId=%s&employeeId=%s&date=%s", w.clientID, employeeID, day(d))
	items := w.office.must(t, http.StatusOK, "GET", path, nil).items(t)
	if len(items) != 1 {
		t.Fatalf("want one E2E visit of %s on %s, got %d", employeeID, day(d), len(items))
	}
	start, err := time.Parse(time.RFC3339, items[0]["plannedStart"].(string))
	if err != nil {
		t.Fatal(err)
	}
	return visit{id: items[0]["id"].(string), start: start}
}

// position is a check-in or check-out body recorded at the given time.
func position(at time.Time) map[string]any {
	return map[string]any{"lat": 51.22, "lng": 6.78, "accuracy": 12, "timestamp": at.Format(time.RFC3339)}
}

// fieldVisit checks the field user in and out the way the offline queue
// syncs: with the recorded time and an Idempotency-Key, sent twice.
func fieldVisit(t *testing.T, w *world) {
	sync := func(action string, recorded time.Time, wantStatus string) {
		t.Helper()
		key := "e2e-" + w.run + "-" + action
		body := position(recorded)
		path := "/api/v1/visits/" + w.fieldVisit.id + "/" + action
		first := w.field.send(t, "POST", path, body, map[string]string{"Idempotency-Key": key})
		if first.status != http.StatusOK || first.object(t)["status"] != wantStatus {
			t.Fatalf("%s: status %d: %s", action, first.status, first.body)
		}
		replay := w.field.send(t, "POST", path, body, map[string]string{"Idempotency-Key": key})
		if replay.status != http.StatusOK || replay.header.Get("Idempotent-Replayed") != "true" ||
			!reflect.DeepEqual(replay.object(t), first.object(t)) {
			t.Fatalf("%s replay: status %d, replayed %q: %s", action, replay.status, replay.header.Get("Idempotent-Replayed"), replay.body)
		}
	}
	sync("checkin", w.fieldVisit.start.Add(2*time.Minute), "in_progress")
	sync("checkout", w.fieldVisit.start.Add(58*time.Minute), "completed")

	misuse := w.field.send(t, "POST", "/api/v1/visits/"+w.empVisit.id+"/checkin", map[string]any{},
		map[string]string{"Idempotency-Key": "e2e-" + w.run + "-checkin"})
	if misuse.status != http.StatusUnprocessableEntity {
		t.Fatalf("reusing a key on another visit: status %d, want 422: %s", misuse.status, misuse.body)
	}

	// The E2E employee has no login; the office records the visit for them.
	path := "/api/v1/visits/" + w.empVisit.id
	w.office.must(t, http.StatusOK, "POST", path+"/checkin", position(w.empVisit.start))
	w.office.must(t, http.StatusOK, "POST", path+"/checkout", position(w.empVisit.start.Add(time.Hour)))
}

func vacation(t *testing.T, w *world) {
	start := mondayOf(w.today.AddDate(0, 0, 14)).AddDate(0, 0, 1)
	if start.Year() != start.AddDate(0, 0, 2).Year() {
		start = start.AddDate(0, 0, 7)
	}
	absence := w.office.must(t, http.StatusCreated, "POST", "/api/v1/absences", map[string]any{
		"employeeId": w.employeeID, "type": "vacation", "startDate": day(start), "endDate": day(start.AddDate(0, 0, 2)),
		"note": e2ePrefix + " " + w.run,
	}).object(t)
	absenceID := absence["id"].(string)
	w.cleanup(func(t *testing.T) {
		w.office.must(t, http.StatusOK, "POST", "/api/v1/absences/"+absenceID+"/cancel", map[string]any{})
	})
	if absence["status"] != "requested" {
		t.Fatalf("new absence has status %v, want requested", absence["status"])
	}
	approved := w.pdl.must(t, http.StatusOK, "POST", "/api/v1/absences/"+absenceID+"/approve", map[string]any{}).object(t)
	if approved["status"] != "approved" {
		t.Fatalf("approved absence has status %v", approved["status"])
	}
	w.office.must(t, http.StatusOK, "GET",
		fmt.Sprintf("/api/v1/absences/balance?employeeId=%s&year=%d", w.employeeID, start.Year()), nil)
}

func invoice(t *testing.T, w *world) {
	first, last := monthBounds(w.day)
	query := fmt.Sprintf("clientId=%s&periodStart=%s&periodEnd=%s", w.clientID, day(first), day(last))
	preview := w.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/billable?"+query, nil).object(t)
	if n, _ := preview["visitCount"].(float64); n != 2 {
		t.Fatalf("preview bills %v visits, want 2: %v", preview["visitCount"], preview)
	}
	draft := w.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
		"clientId": w.clientID, "periodStart": day(first), "periodEnd": day(last),
	}).object(t)
	invoiceID := draft["id"].(string)
	if draft["status"] != "draft" || draft["totalCents"] != preview["totalCents"] {
		t.Fatalf("draft %v does not match preview %v", draft, preview)
	}
	// Neither check-out in this walk carried a signature.
	if n, _ := preview["unsignedVisitCount"].(float64); n != 2 {
		t.Fatalf("preview counts %v unsigned visits, want 2: %v", preview["unsignedVisitCount"], preview)
	}
	refused := w.office.must(t, http.StatusConflict, "POST", "/api/v1/invoices/"+invoiceID+"/issue", map[string]any{}).object(t)
	if refused["reason"] != "unsigned_visits" {
		t.Fatalf("issuing unsigned visits: %v", refused)
	}
	issued := w.office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+invoiceID+"/issue",
		map[string]any{"confirmUnsigned": true}).object(t)
	w.cleanup(func(t *testing.T) {
		// Cancelling an issued invoice answers with the new credit note.
		w.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/"+invoiceID+"/cancel",
			map[string]any{"reason": e2ePrefix + " cleanup"})
	})
	if issued["status"] != "issued" || issued["number"] == "" {
		t.Fatalf("issued invoice: %v", issued)
	}
	w.office.mustDocument(t, "/api/v1/invoices/"+invoiceID+"/pdf", "application/pdf", "%PDF")
	w.office.mustDocument(t, "/api/v1/invoices/"+invoiceID+"/proof.pdf", "application/pdf", "%PDF")
	w.office.mustDocument(t, "/api/v1/clients/"+w.clientID+"/proof.pdf?month="+w.day.Format("2006-01"), "application/pdf", "%PDF")
}

func travelStatement(t *testing.T, w *world) {
	month := w.day.Format("2006-01")
	trips := w.office.must(t, http.StatusOK, "GET",
		fmt.Sprintf("/api/v1/trips?employeeId=%s&month=%s", w.employeeID, month), nil).items(t)
	if len(trips) == 0 {
		t.Fatal("the completed visit produced no trips")
	}
	statement := w.office.must(t, http.StatusCreated, "POST", "/api/v1/travel-statements/generate",
		map[string]any{"employeeId": w.employeeID, "month": month}).object(t)
	statementID := statement["id"].(string)
	path := "/api/v1/travel-statements/" + statementID
	w.office.must(t, http.StatusOK, "POST", path+"/submit", map[string]any{})
	approved := w.pdl.must(t, http.StatusOK, "POST", path+"/approve", map[string]any{}).object(t)
	if approved["status"] != "approved" {
		t.Fatalf("approved statement has status %v", approved["status"])
	}
	w.office.mustDocument(t, path+"/export.csv", "text/csv", "")
	w.office.mustDocument(t, path+"/export.pdf", "application/pdf", "%PDF")
	w.office.mustDocument(t, "/api/v1/travel-statements/export.csv?month="+month, "text/csv", "")
}

// employeeLogin invites the E2E employee, redeems the link, signs in and
// blocks the login again, which must end the session.
func employeeLogin(t *testing.T, w *world) {
	email := "e2e-login-" + strings.ToLower(w.run) + "@example.invalid"
	created := w.office.must(t, http.StatusCreated, "POST", "/api/v1/users", map[string]any{
		"email": email, "role": "field", "employeeId": w.employeeID,
	}).object(t)
	userID := created["user"].(map[string]any)["id"].(string)
	w.cleanup(func(t *testing.T) {
		if res := w.office.send(t, "POST", "/api/v1/users/"+userID+"/block", nil, nil); res.status != http.StatusOK {
			t.Errorf("block E2E login: status %d: %s", res.status, res.body)
		}
	})
	link := created["link"].(map[string]any)["token"].(string)
	password := "E2E-" + rand.Text()
	anon := &session{base: w.office.base}
	anon.must(t, http.StatusNoContent, "POST", "/api/v1/auth/set-password", map[string]string{"token": link, "password": password})

	employee := &session{base: w.office.base, email: email}
	res := employee.must(t, http.StatusOK, "POST", "/api/v1/auth/login", map[string]string{"email": email, "password": password})
	employee.token = res.object(t)["token"].(string)
	employee.must(t, http.StatusOK, "GET", "/api/v1/me", nil)

	w.office.must(t, http.StatusOK, "POST", "/api/v1/users/"+userID+"/block", nil)
	employee.must(t, http.StatusUnauthorized, "GET", "/api/v1/me", nil)
}
