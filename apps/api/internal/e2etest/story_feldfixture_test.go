//go:build e2e

package e2etest

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

// feldSpot is a point on the map for the E2E client and the E2E employee's home.
type feldSpot struct{ lat, lng float64 }

// feldVisit is one planned one-hour visit of the E2E employee.
type feldVisit struct {
	id    string
	start time.Time
}

// feldFixture is an E2E client and an E2E employee with planned visits on a
// past weekday, shared by the field-app and travel stories. Everything it
// creates is named "E2E " and ended again when the test finishes.
type feldFixture struct {
	office        *session
	run           string
	serviceTypeID string
	clientID      string
	clientName    string
	employeeID    string
	team          string
	homeLabel     string
	day           time.Time
	visits        map[int]feldVisit
}

func newFeldFixture(t *testing.T, office *session, clientAt, homeAt feldSpot) *feldFixture {
	t.Helper()
	return newFeldFixtureIn(t, office, clientAt, homeAt, e2ePrefix)
}

// newFeldFixtureIn puts the E2E employee into the given team. A story that
// releases a whole month needs a team of its own, because a release covers
// every visit of the team and the shared E2E team holds the visits of all runs.
func newFeldFixtureIn(t *testing.T, office *session, clientAt, homeAt feldSpot, team string) *feldFixture {
	t.Helper()
	now := time.Now().In(time.Local)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	f := &feldFixture{office: office, run: strings.ToLower(rand.Text()[:8]), team: team, homeLabel: "Testweg 2, 40217 Düsseldorf"}

	for _, st := range office.must(t, http.StatusOK, "GET", "/api/v1/service-types", nil).items(t) {
		if active, _ := st["active"].(bool); active {
			f.serviceTypeID = st["id"].(string)
			break
		}
	}
	if f.serviceTypeID == "" {
		t.Fatal("tenant has no active service type")
	}

	client := map[string]any{
		"firstName": e2ePrefix, "lastName": "Feld " + f.run, "birthDate": "1940-01-01", "careLevel": 2,
		"street": "Teststraße 1", "zip": "40217", "city": "Düsseldorf", "lat": clientAt.lat, "lng": clientAt.lng,
		"billingMode": "private", "status": "active", "startDate": day(today.AddDate(0, -3, 0)),
		"notes": "Automatischer End-to-End-Test, darf gelöscht werden", "contacts": []any{},
	}
	f.clientID = office.must(t, http.StatusCreated, "POST", "/api/v1/clients", client).object(t)["id"].(string)
	f.clientName = e2ePrefix + " Feld " + f.run
	t.Cleanup(func() {
		client["status"] = "ended"
		client["endDate"] = day(today)
		office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+f.clientID, client)
	})

	employee := map[string]any{
		"firstName": e2ePrefix, "lastName": "Feld " + f.run, "email": "e2e-feld-" + f.run + "@example.invalid",
		"employmentType": "full_time", "weeklyHours": 40, "vacationDays": 30, "qualifications": []any{},
		"team": team, "location": "Düsseldorf", "homeAddress": f.homeLabel,
		"homeLat": homeAt.lat, "homeLng": homeAt.lng, "startDate": day(today.AddDate(0, -3, 0)), "active": true,
	}
	f.employeeID = office.must(t, http.StatusCreated, "POST", "/api/v1/employees", employee).object(t)["id"].(string)
	t.Cleanup(func() {
		employee["active"] = false
		office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+f.employeeID, employee)
	})

	for back := 1; back <= 13 && f.day.IsZero(); back++ {
		if d := today.AddDate(0, 0, -back); isoWeekday(d) <= 5 {
			f.day = d
		}
	}
	return f
}

// inLastMonth moves the fixture to the last weekday of the previous month, see
// lastMonthDay.
func (f *feldFixture) inLastMonth() {
	f.day = lastMonthDay()
}

func truncateLocalDay(t time.Time) time.Time {
	t = t.In(time.Local)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// createAssignment posts an assignment on the fixture's day as the office sees
// that day: with the request clock on the morning after it. The API plans an
// assignment only 14 days back from the time it judges the request at, so the
// fixture day does not depend on today's date.
func (f *feldFixture) createAssignment(t *testing.T, body map[string]any) response {
	t.Helper()
	at := f.day.AddDate(0, 0, 1).Add(12 * time.Hour).Format(time.RFC3339)
	return f.office.send(t, "POST", "/api/v1/assignments", body, map[string]string{"X-Test-Now": at}).expectStatus(t, http.StatusCreated)
}

// plan creates one one-hour assignment per hour on the fixture's day and
// records the visits it materialises, keyed by hour.
func (f *feldFixture) plan(t *testing.T, hours ...int) {
	t.Helper()
	f.planFor(t, 60, hours...)
}

// planFor is plan with assignments of the given length in minutes.
func (f *feldFixture) planFor(t *testing.T, minutes int, hours ...int) {
	t.Helper()
	f.visits = map[int]feldVisit{}
	for _, hour := range hours {
		res := f.createAssignment(t, map[string]any{
			"clientId": f.clientID, "employeeId": f.employeeID, "serviceTypeId": f.serviceTypeID,
			"weekday": isoWeekday(f.day), "startTime": fmt.Sprintf("%02d:00", hour), "endTime": fmt.Sprintf("%02d:%02d", hour+minutes/60, minutes%60),
			"validFrom": day(f.day), "validTo": day(f.day), "active": true, "notes": e2ePrefix + " " + f.run,
		}).object(t)
		id := res["id"].(string)
		t.Cleanup(func() { f.office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+id, nil) })
	}
	path := fmt.Sprintf("/api/v1/visits?clientId=%s&employeeId=%s&date=%s", f.clientID, f.employeeID, day(f.day))
	items := f.office.must(t, http.StatusOK, "GET", path, nil).items(t)
	if len(items) != len(hours) {
		t.Fatalf("planned %d visits on %s, the list has %d", len(hours), day(f.day), len(items))
	}
	for _, item := range items {
		start, err := time.Parse(time.RFC3339, item["plannedStart"].(string))
		if err != nil {
			t.Fatal(err)
		}
		f.visits[start.In(time.Local).Hour()] = feldVisit{id: item["id"].(string), start: start}
	}
}

// publish publishes the week of the planned day. Past weeks hold no demo
// drafts; the guard refuses to publish anything that is not an E2E visit.
func (f *feldFixture) publish(t *testing.T) {
	t.Helper()
	monday := mondayOf(f.day)
	path := fmt.Sprintf("/api/v1/visits?from=%s&to=%s&limit=%d", day(monday), day(monday.AddDate(0, 0, 6)), weekLimit)
	visits := f.office.must(t, http.StatusOK, "GET", path, nil).items(t)
	if len(visits) >= weekLimit {
		t.Fatalf("the week of %s has too many visits to prove that publishing touches only E2E visits", day(f.day))
	}
	for _, v := range visits {
		if v["publishState"] != "published" && !isE2E(v) {
			t.Fatalf("the week of %s holds the unpublished demo visit %v", day(f.day), v["id"])
		}
	}
	f.office.must(t, http.StatusOK, "POST", "/api/v1/schedule/publish", map[string]string{"weekStart": day(monday)})
}

// login invites the E2E employee, redeems the link and signs in. The login is
// blocked again when the test finishes.
func (f *feldFixture) login(t *testing.T) *session {
	t.Helper()
	return f.loginAs(t, "field", map[string]any{"employeeId": f.employeeID})
}

// loginAs invites a login with the role, linked as given, redeems the link and
// signs in. The login is blocked again when the test finishes.
func (f *feldFixture) loginAs(t *testing.T, role string, link map[string]any) *session {
	t.Helper()
	email := "e2e-login-" + role + "-" + f.run + "-" + strings.ToLower(rand.Text()[:4]) + "@example.invalid"
	body := map[string]any{"email": email, "role": role}
	for k, v := range link {
		body[k] = v
	}
	created := f.office.must(t, http.StatusCreated, "POST", "/api/v1/users", body).object(t)
	userID := created["user"].(map[string]any)["id"].(string)
	t.Cleanup(func() { f.office.must(t, http.StatusOK, "POST", "/api/v1/users/"+userID+"/block", nil) })

	password := "E2E-" + rand.Text()
	anon := &session{base: f.office.base}
	anon.must(t, http.StatusNoContent, "POST", "/api/v1/auth/set-password",
		map[string]string{"token": created["link"].(map[string]any)["token"].(string), "password": password})
	user := &session{base: f.office.base, email: email}
	res := user.must(t, http.StatusOK, "POST", "/api/v1/auth/login", map[string]string{"email": email, "password": password})
	user.token = res.object(t)["token"].(string)
	return user
}

// feldBody is a check-in or check-out body recorded at the given time and place.
func feldBody(at time.Time, spot feldSpot) map[string]any {
	return map[string]any{"lat": spot.lat, "lng": spot.lng, "accuracy": 10, "timestamp": at.Format(time.RFC3339)}
}

// feldSend posts a check-in or check-out of v, with an Idempotency-Key when key is set.
func feldSend(t *testing.T, s *session, v feldVisit, action, key string, body map[string]any) response {
	t.Helper()
	var header map[string]string
	if key != "" {
		header = map[string]string{"Idempotency-Key": key}
	}
	return s.send(t, "POST", "/api/v1/visits/"+v.id+"/"+action, body, header)
}

// feldUpload sends file as the multipart part "file" of an attachment upload.
func feldUpload(t *testing.T, s *session, v feldVisit, filename string, data []byte, key string) response {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, filename))
	part, err := form.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest("POST", s.base+"/api/v1/visits/"+v.id+"/attachments", &body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("Idempotency-Key", key)
	res, err := httpClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response{status: res.StatusCode, header: res.Header, body: raw}
}
