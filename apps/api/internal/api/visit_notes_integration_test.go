package api

import (
	"strings"
	"testing"
)

func TestVisitNotesAreRefusedByTheStateOfTheVisit(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := fx.Tokens["field"]
	locked := e.lockedMonth(t)

	visitIn := func(status string) string {
		id := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")
		e.exec(t, `UPDATE visits SET status=$2 WHERE id=$1`, id, status)
		return id
	}
	invoiced := visitIn("completed")
	e.invoice(t, fx, invoiced)
	reviewed := visitIn("completed")
	e.exec(t, `UPDATE visits SET reviewed_at=now() WHERE id=$1`, reviewed)

	cases := []struct {
		name, visit, token, reason string
		status                     int
	}{
		{"before the start", visitIn("planned"), field, "not_started", 409},
		{"cancelled", visitIn("cancelled"), field, "cancelled", 409},
		{"missed", visitIn("missed"), field, "missed", 409},
		{"reviewed", reviewed, field, "reviewed", 409},
		{"invoiced", invoiced, field, "invoiced", 409},
		{"month released", locked.planned, locked.Tokens["field"], "locked", 409},
		{"running", visitIn("in_progress"), field, "", 200},
		{"office", visitIn("in_progress"), fx.Tokens["office"], "", 403},
		{"team lead", visitIn("in_progress"), fx.Tokens["teamlead"], "", 403},
		{"client", visitIn("in_progress"), fx.Tokens["client"], "", 403},
	}
	for _, tc := range cases {
		out := e.expect(t, tc.status, "PUT", "/api/v1/visits/"+tc.visit+"/notes", tc.token, map[string]string{"notes": "Arztfahrt"})
		if tc.reason != "" && (out["reason"] != tc.reason || out["message"] == nil) {
			t.Errorf("%s: %v, want reason %q with a German message", tc.name, out, tc.reason)
		}
		want := ""
		if tc.status == 200 {
			want = "Arztfahrt"
		}
		if got := e.scalar(t, `SELECT notes FROM visits WHERE id=$1`, tc.visit); got != want {
			t.Errorf("%s: the visit carries %q afterwards, want %q", tc.name, got, want)
		}
	}
}

func TestAnotherCarersVisitTakesNoNotes(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")
	e.exec(t, `UPDATE visits SET status='in_progress', employee_id=$2 WHERE id=$1`, visit, e.addEmployee(t, fx.ID, "Team A"))

	e.expect(t, 403, "PUT", "/api/v1/visits/"+visit+"/notes", fx.Tokens["field"], map[string]string{"notes": "Arztfahrt"})
}

func TestVisitNotesKeepAuthorAndTimeUntilCleared(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := fx.Tokens["field"]
	visit := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")
	e.exec(t, `UPDATE visits SET status='in_progress' WHERE id=$1`, visit)
	path := "/api/v1/visits/" + visit + "/notes"
	author := `SELECT COALESCE(notes_by::text, '') || '|' || (notes_at IS NOT NULL)::text FROM visits WHERE id=$1`

	e.expect(t, 200, "PUT", path, field, map[string]string{"notes": "  Einkauf erledigt "})
	if got := e.scalar(t, `SELECT notes FROM visits WHERE id=$1`, visit); got != "Einkauf erledigt" {
		t.Fatalf("notes = %q, want the text without surrounding blanks", got)
	}
	if got := e.scalar(t, author, visit); !strings.HasSuffix(got, "|true") || strings.HasPrefix(got, "|") {
		t.Fatalf("author and time after saving: %q", got)
	}

	e.expect(t, 200, "PUT", path, field, map[string]string{"notes": ""})
	if got := e.scalar(t, author, visit); got != "|false" {
		t.Fatalf("author and time after clearing: %q, want none", got)
	}
}
