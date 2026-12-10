//go:build e2e

package e2etest

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Story tests of the change lohnexport-nach-unterschrift: the payroll export
// holds only travel statements the employee has signed.

// approvedStatements drives n E2E employees to a client, generates and
// approves their travel statements of that month, and returns the month, the
// employees and the API path of each statement.
func approvedStatements(t *testing.T, office *session, n int) (string, []*feldFixture, []string) {
	t.Helper()
	tenant := office.must(t, http.StatusOK, "GET", "/api/v1/tenant", nil).object(t)
	lat, _ := tenant["officeLat"].(float64)
	lng, _ := tenant["officeLng"].(float64)
	clientAt := feldSpot{lat + 0.01, lng}
	home := feldSpot{lat + 0.25, lng + 0.05}

	var month string
	var people []*feldFixture
	var paths []string
	for range n {
		f := newFeldFixtureIn(t, office, clientAt, home, e2ePrefix)
		f.plan(t, 9)
		v := f.visits[9]
		office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v.id+"/checkin", feldBody(v.start, clientAt))
		office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v.id+"/checkout", feldBody(v.start.Add(time.Hour), clientAt))
		month = f.day.Format("2006-01")
		id := office.must(t, http.StatusCreated, "POST", "/api/v1/travel-statements/generate",
			map[string]any{"employeeId": f.employeeID, "month": month}).object(t)["id"].(string)
		office.must(t, http.StatusOK, "POST", "/api/v1/travel-statements/"+id+"/submit", nil)
		office.must(t, http.StatusOK, "POST", "/api/v1/travel-statements/"+id+"/approve", nil)
		people = append(people, f)
		paths = append(paths, "/api/v1/travel-statements/"+id)
	}
	return month, people, paths
}

// payrollExport downloads the payroll export of the month: the signing date
// of each employee row by E2E run id, and the number of approved statements
// the export reports as unsigned.
func payrollExport(t *testing.T, office *session, month string, people ...*feldFixture) (map[string]string, int) {
	t.Helper()
	res := office.must(t, http.StatusOK, "GET", "/api/v1/travel-statements/export.csv?month="+month, nil)
	unsigned, err := strconv.Atoi(res.header.Get("X-Unsigned-Statements"))
	if err != nil {
		t.Fatalf("X-Unsigned-Statements = %q, want a number", res.header.Get("X-Unsigned-Statements"))
	}
	rows := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(strings.TrimPrefix(string(res.body), "\ufeff")), "\n")[1:] {
		cols := strings.Split(strings.TrimSpace(line), ";")
		if len(cols) != 8 {
			t.Fatalf("payroll row %q has %d columns, want 8", line, len(cols))
		}
		for _, f := range people {
			if strings.HasPrefix(line, e2ePrefix+" Feld "+f.run) {
				rows[f.run] = cols[7]
			}
		}
	}
	return rows, unsigned
}

// Story: fahrtkosten-unterschrift: Nach der Unterschrift im Export
func TestStoryNachDerUnterschriftImExport(t *testing.T) {
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	month, people, paths := approvedStatements(t, office, 1)
	peter := people[0]

	rows, openBefore := payrollExport(t, office, month, peter)
	if _, ok := rows[peter.run]; ok {
		t.Fatalf("the export holds Peter's statement before he signed: %v", rows)
	}
	if openBefore < 1 {
		t.Fatalf("the export reports %d statements without signature, want at least Peter's", openBefore)
	}

	peter.login(t).must(t, http.StatusOK, "POST", paths[0]+"/sign", map[string]any{"signature": proofSignature})

	rows, openAfter := payrollExport(t, office, month, peter)
	if got, ok := rows[peter.run]; !ok || got != localToday().Format("02.01.2006") {
		t.Errorf("Peter's signing date = %q (in export: %v), want today", got, ok)
	}
	if openAfter != openBefore-1 {
		t.Errorf("statements without signature: %d before, %d after, want one less", openBefore, openAfter)
	}
}
