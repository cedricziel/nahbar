//go:build e2e

package e2etest

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestStoriesBenutzerverwaltung(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))

	// Story: benutzerverwaltung: Passwort mit Einladungslink festlegen
	t.Run("Passwort mit Einladungslink festlegen", func(t *testing.T) {
		acc := inviteStoryAccount(t, office, "betreuungskraft")
		password := acc.activate(t, base)
		acc.signIn(t, base, password, http.StatusOK)
	})

	// Story: benutzerverwaltung: Ablaufzeitpunkt des Einladungslinks
	t.Run("Ablaufzeitpunkt des Einladungslinks", func(t *testing.T) {
		acc := inviteStoryAccount(t, office, "betreuungskraft")
		expires, err := time.Parse(time.RFC3339, acc.linkExpires)
		if err != nil {
			t.Fatalf("link expiresAt %q: %v", acc.linkExpires, err)
		}
		if left := time.Until(expires); left < 71*time.Hour || left > 72*time.Hour+time.Minute {
			t.Fatalf("link expires in %s, want 72 hours", left)
		}
	})

	// Story: benutzerverwaltung: Link zweimal verwenden
	t.Run("Link zweimal verwenden", func(t *testing.T) {
		acc := inviteStoryAccount(t, office, "betreuungskraft")
		first := acc.activate(t, base)
		second := storyPassword()
		anonymous(base).must(t, http.StatusBadRequest, "POST", "/api/v1/auth/set-password",
			map[string]string{"token": acc.link, "password": second})
		acc.signIn(t, base, first, http.StatusOK)
		acc.signIn(t, base, second, http.StatusUnauthorized)
	})

	// Story: benutzerverwaltung: Büro sieht das Passwort nie
	t.Run("Büro sieht das Passwort nie", func(t *testing.T) {
		acc := inviteStoryAccount(t, office, "betreuungskraft")
		if got := acc.hasPassword(t, office); got {
			t.Fatal("login has a password before its owner set one")
		}
		password := acc.activate(t, base)
		if got := acc.hasPassword(t, office); !got {
			t.Fatal("login has no password after its owner set one")
		}
		for _, path := range []string{"/api/v1/users", "/api/v1/changes?entity=user&entityId=" + acc.id} {
			body := string(office.must(t, http.StatusOK, "GET", path, nil).body)
			for _, secret := range []string{password, acc.link, "password_hash", "passwordHash"} {
				if strings.Contains(body, secret) {
					t.Fatalf("GET %s leaks %q", path, secret)
				}
			}
		}
	})

	// Story: benutzerverwaltung: Zugang sperren
	t.Run("Zugang sperren", func(t *testing.T) {
		acc := inviteStoryAccount(t, office, "betreuungskraft")
		password := acc.activate(t, base)
		session := acc.signIn(t, base, password, http.StatusOK)
		session.must(t, http.StatusOK, "GET", "/api/v1/me", nil)

		office.must(t, http.StatusOK, "POST", "/api/v1/users/"+acc.id+"/block", nil)
		session.must(t, http.StatusUnauthorized, "GET", "/api/v1/me", nil)
		acc.signIn(t, base, password, http.StatusUnauthorized)
	})

	// Story: benutzerverwaltung: Sperren beendet Sitzungen auf allen Geräten
	t.Run("Sperren beendet Sitzungen auf allen Geräten", func(t *testing.T) {
		acc := inviteStoryAccount(t, office, "betreuungskraft")
		password := acc.activate(t, base)
		phone := acc.signIn(t, base, password, http.StatusOK)
		tablet := acc.signIn(t, base, password, http.StatusOK)

		office.must(t, http.StatusOK, "POST", "/api/v1/users/"+acc.id+"/block", nil)
		phone.must(t, http.StatusUnauthorized, "GET", "/api/v1/me", nil)
		tablet.must(t, http.StatusUnauthorized, "GET", "/api/v1/me", nil)
	})

	// Story: benutzerverwaltung: Sperren erhält erfasste Daten
	t.Run("Sperren erhält erfasste Daten", func(t *testing.T) {
		acc := inviteStoryAccount(t, office, "betreuungskraft")
		visitDay := localToday().AddDate(0, 0, -5)
		planStoryVisit(t, office, acc.employeeID, visitDay)
		visitsPath := fmt.Sprintf("/api/v1/visits?employeeId=%s&date=%s", acc.employeeID, day(visitDay))
		before := office.must(t, http.StatusOK, "GET", visitsPath, nil).items(t)
		if len(before) != 1 {
			t.Fatalf("visits before the exit: %v, want the planned one", before)
		}

		office.must(t, http.StatusOK, "POST", "/api/v1/users/"+acc.id+"/block", nil)
		acc.employee["exitDate"] = day(localToday().AddDate(0, 0, -1))
		office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+acc.employeeID, acc.employee)

		after := office.must(t, http.StatusOK, "GET", visitsPath, nil).items(t)
		if len(after) != 1 || after[0]["id"] != before[0]["id"] {
			t.Fatalf("visits after the exit: %v, want %v unchanged", after, before)
		}
		kept := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+acc.employeeID, nil).object(t)
		if kept["lastName"] != acc.employee["lastName"] {
			t.Fatalf("employee after the exit: %v", kept)
		}
	})

	// Story: benutzerverwaltung: Teamleitung verwaltet Zugang ihres Teams
	t.Run("Teamleitung verwaltet Zugang ihres Teams", func(t *testing.T) {
		nicole := storyTeamLead(t, base, office)
		petra := inviteStoryAccount(t, office, "betreuungskraft")
		petra.activate(t, base)
		nicole.must(t, http.StatusOK, "POST", "/api/v1/users/"+petra.id+"/block", nil)
		nicole.must(t, http.StatusOK, "POST", "/api/v1/users/"+petra.id+"/unblock", nil)
		link := nicole.must(t, http.StatusOK, "POST", "/api/v1/users/"+petra.id+"/password-reset", nil).object(t)
		if link["token"] == nil {
			t.Fatalf("no new link for Petra: %v", link)
		}

		otherTeam := inviteStoryAccountIn(t, office, e2ePrefix+" Andere", "betreuungskraft")
		higher := inviteStoryAccount(t, office, "pdl")
		officeID := office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)["id"].(string)
		for _, id := range []string{otherTeam.id, higher.id, officeID} {
			for _, action := range []string{"/block", "/unblock", "/password-reset"} {
				nicole.must(t, http.StatusForbidden, "POST", "/api/v1/users/"+id+action, nil)
			}
		}
	})
}

// storyTeamLead signs in a new team lead of the E2E team, as Nicole.
func storyTeamLead(t *testing.T, base string, office *session) *session {
	t.Helper()
	acc := inviteStoryAccount(t, office, "teamleitung")
	return acc.signIn(t, base, acc.activate(t, base), http.StatusOK)
}

// storyAccount is a login the test created for an E2E employee.
type storyAccount struct {
	id, email, link, linkExpires string
	employeeID                   string
	employee                     map[string]any
}

// inviteStoryAccount creates an E2E employee with a login holding role and
// blocks the login again when the test ends.
func inviteStoryAccount(t *testing.T, office *session, roles ...string) storyAccount {
	t.Helper()
	return inviteStoryAccountIn(t, office, e2ePrefix, roles...)
}

// inviteStoryAccountIn is inviteStoryAccount for an employee of team.
func inviteStoryAccountIn(t *testing.T, office *session, team string, roles ...string) storyAccount {
	t.Helper()
	employeeID, employee := createStoryEmployeeIn(t, office, team)
	email := "e2e-story-" + strings.ToLower(rand.Text()[:10]) + "@example.invalid"
	created := office.must(t, http.StatusCreated, "POST", "/api/v1/users", map[string]any{
		"email": email, "roles": roles, "employeeId": employeeID,
	}).object(t)
	acc := storyAccount{
		id:    created["user"].(map[string]any)["id"].(string),
		email: email, employeeID: employeeID, employee: employee,
	}
	link := created["link"].(map[string]any)
	acc.link, acc.linkExpires = link["token"].(string), link["expiresAt"].(string)
	t.Cleanup(func() { office.must(t, http.StatusOK, "POST", "/api/v1/users/"+acc.id+"/block", nil) })
	return acc
}

// activate sets the password through the invitation link and returns it.
func (a storyAccount) activate(t *testing.T, base string) string {
	t.Helper()
	password := storyPassword()
	anonymous(base).must(t, http.StatusNoContent, "POST", "/api/v1/auth/set-password",
		map[string]string{"token": a.link, "password": password})
	return password
}

// signIn logs the account in and expects the given status.
func (a storyAccount) signIn(t *testing.T, base, password string, want int) *session {
	t.Helper()
	s := &session{base: base, email: a.email}
	res := s.must(t, want, "POST", "/api/v1/auth/login", map[string]string{"email": a.email, "password": password})
	if want == http.StatusOK {
		s.token = res.object(t)["token"].(string)
	}
	return s
}

// hasPassword reads from the user list whether the login has a password.
func (a storyAccount) hasPassword(t *testing.T, office *session) bool {
	t.Helper()
	for _, u := range office.must(t, http.StatusOK, "GET", "/api/v1/users", nil).items(t) {
		if u["id"] == a.id {
			return u["hasPassword"] == true
		}
	}
	t.Fatalf("user %s missing in the user list", a.id)
	return false
}

func anonymous(base string) *session { return &session{base: base} }

func storyPassword() string { return "E2E-" + rand.Text() }

func localToday() time.Time {
	now := time.Now().In(time.Local)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
}

// createStoryEmployee creates an E2E employee in the E2E team, returns it as
// sent and deactivates it when the test ends.
func createStoryEmployee(t *testing.T, office *session) (string, map[string]any) {
	t.Helper()
	return createStoryEmployeeIn(t, office, e2ePrefix)
}

// createStoryEmployeeIn is createStoryEmployee for team.
func createStoryEmployeeIn(t *testing.T, office *session, team string) (string, map[string]any) {
	t.Helper()
	run := rand.Text()[:8]
	employee := map[string]any{
		"firstName": e2ePrefix, "lastName": "Story " + run, "email": "e2e-employee-" + strings.ToLower(run) + "@example.invalid",
		"employmentType": "full_time", "weeklyHours": 40, "vacationDays": 30, "qualifications": []any{},
		"team": team, "location": "Düsseldorf", "homeAddress": "Testweg 2, 40217 Düsseldorf",
		"homeLat": 51.20, "homeLng": 6.75, "startDate": day(localToday().AddDate(0, -3, 0)), "active": true,
	}
	id := office.must(t, http.StatusCreated, "POST", "/api/v1/employees", employee).object(t)["id"].(string)
	t.Cleanup(func() {
		employee["active"] = false
		office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, employee)
	})
	return id, employee
}

// planStoryVisit plans a one-day visit for the employee with a new E2E client
// and removes series and client when the test ends.
func planStoryVisit(t *testing.T, office *session, employeeID string, d time.Time) {
	t.Helper()
	var serviceTypeID string
	for _, st := range office.must(t, http.StatusOK, "GET", "/api/v1/service-types", nil).items(t) {
		if active, _ := st["active"].(bool); active {
			serviceTypeID = st["id"].(string)
			break
		}
	}
	if serviceTypeID == "" {
		t.Fatal("tenant has no active service type")
	}
	client := newStoryClient()
	client["startDate"] = day(localToday().AddDate(0, -3, 0))
	clientID := createStoryClient(t, office, client)["id"].(string)
	series := office.must(t, http.StatusCreated, "POST", "/api/v1/assignments", map[string]any{
		"clientId": clientID, "employeeId": employeeID, "serviceTypeId": serviceTypeID,
		"weekday": isoWeekday(d), "startTime": "10:00", "endTime": "11:00",
		"validFrom": day(d), "validTo": day(d), "active": true, "notes": e2ePrefix + " Story",
	}).object(t)["id"].(string)
	t.Cleanup(func() { office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+series, nil) })
}
