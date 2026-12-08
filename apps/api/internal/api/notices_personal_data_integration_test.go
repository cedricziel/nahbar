package api

import (
	"bytes"
	"testing"
	"time"
)

// addNotice delivers a notice about the visit to the login of the employee.
func (e *itEnv) addNotice(t *testing.T, fx tenantFx, employeeID, visit, text string) {
	t.Helper()
	e.exec(t, `INSERT INTO notices (tenant_id, user_id, kind, text, visit_id)
		SELECT $1, id, 'visit_cancelled', $4, NULLIF($3,'')::uuid FROM users WHERE tenant_id=$1 AND employee_id=$2`,
		fx.ID, employeeID, visit, text)
}

func (e *itEnv) noticeCount(t *testing.T, fx tenantFx, text string) string {
	t.Helper()
	return e.scalar(t, `SELECT count(*)::text FROM notices WHERE tenant_id=$1 AND text=$2`, fx.ID, text)
}

// Story: hinweise: Kundin wird gelöscht
func TestErasingAClientDeletesTheNoticesThatNameIt(t *testing.T) {
	for _, withEvidence := range []bool{false, true} {
		e := newEnv(t)
		fx := e.newTenant(t)
		visit := e.addVisit(t, fx, fx.ClientID, "cancelled", time.Now().AddDate(0, -2, 0), 60)
		if withEvidence {
			done := e.addVisit(t, fx, fx.ClientID, "completed", time.Now().AddDate(0, -2, 1), 60)
			e.addIssuedInvoice(t, fx, fx.ClientID, done, time.Now().AddDate(0, -1, 0), 3000)
		}
		e.addNotice(t, fx, fx.EmployeeID, visit, "Karl Kunde hat den Einsatz abgesagt")
		e.addNotice(t, fx, fx.EmployeeID, "", "Eine Mitteilung ohne Kunden")

		e.expect(t, 200, "POST", "/api/v1/clients/"+fx.ClientID+"/erasure", fx.Tokens["pdl"], map[string]string{"confirmName": "Karl Kunde"})

		if got := e.noticeCount(t, fx, "Karl Kunde hat den Einsatz abgesagt"); got != "0" {
			t.Errorf("evidence=%v: %s notices still name the erased client", withEvidence, got)
		}
		if got := e.noticeCount(t, fx, "Eine Mitteilung ohne Kunden"); got != "1" {
			t.Errorf("evidence=%v: a notice about nobody was deleted", withEvidence)
		}
	}
}

// Story: hinweise: Mitarbeiterin wird gelöscht
func TestErasingAnEmployeeDeletesTheNoticesOfTheirLogins(t *testing.T) {
	for _, withEvidence := range []bool{false, true} {
		e := newEnv(t)
		fx := e.newTenant(t)
		if withEvidence {
			e.addVisit(t, fx, fx.ClientID, "completed", time.Now().AddDate(0, -2, 0), 60)
		}
		e.addNotice(t, fx, fx.EmployeeID, "", "Einsatz bei Karl Kunde abgesagt")
		e.addNotice(t, fx, fx.EmployeeID, "", "Neuer Einsatz bei Karl Kunde")

		out := e.expect(t, 200, "POST", "/api/v1/employees/"+fx.EmployeeID+"/erasure", fx.Tokens["pdl"], map[string]string{"confirmName": "Erika Muster"})
		plan, _ := out["plan"].(map[string]any)

		wantMode := "delete"
		if withEvidence {
			wantMode = "archive"
		}
		if plan["mode"] != wantMode {
			t.Fatalf("evidence=%v: erasure mode %v, want %s", withEvidence, plan["mode"], wantMode)
		}
		for _, text := range []string{"Einsatz bei Karl Kunde abgesagt", "Neuer Einsatz bei Karl Kunde"} {
			if got := e.noticeCount(t, fx, text); got != "0" {
				t.Errorf("evidence=%v: %s notices of the erased employee's logins remain", withEvidence, got)
			}
		}
	}
}

// Story: hinweise: Datenauskunft nennt die Hinweise
func TestExportsCarryTheNoticesButNotTheReasonsOfOthers(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.addVisit(t, fx, fx.ClientID, "planned", time.Now().AddDate(0, 0, 3), 60)
	e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/cancel", fx.Tokens["office"],
		cancelBody("client", "Chemotherapie", time.Time{}))
	e.addNotice(t, fx, fx.EmployeeID, visit, "Karl Kunde hat den Einsatz abgesagt")

	rec := e.getRaw(t, "/api/v1/employees/"+fx.EmployeeID+"/export", fx.Tokens["office"])
	if rec.Code != 200 {
		t.Fatalf("export: status %d: %s", rec.Code, rec.Body.Bytes())
	}
	files := unzip(t, rec.Body.Bytes())
	if !bytes.Contains(files["hinweise.json"], []byte("Karl Kunde hat den Einsatz abgesagt")) {
		t.Errorf("employee export lacks the notice: %v", keys(files))
	}
	if bytes.Contains(bytes.Join(values(files), nil), []byte("Chemotherapie")) {
		t.Error("employee export reveals the reason of a client's cancellation")
	}
}
