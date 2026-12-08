package api

import (
	"bytes"
	"testing"
	"time"
)

// The reason of an absence is a health datum: it must leave the database with
// the client, in the table, the change history and the audit log alike.

// leaksOfAbsences counts what still holds an absence of the tenant: rows, its
// history and the data copies of its audit entries.
func (e *itEnv) leaksOfAbsences(t *testing.T, fx tenantFx) map[string]string {
	t.Helper()
	return map[string]string{
		"rows":    e.scalar(t, `SELECT count(*)::text FROM client_absences WHERE tenant_id=$1`, fx.ID),
		"history": e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='client_absence'`, fx.ID),
		"audit": e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity='client_absence'
			AND (before IS NOT NULL OR after IS NOT NULL)`, fx.ID),
	}
}

func (e *itEnv) captureAbsences(t *testing.T, a absenceFixture) {
	t.Helper()
	office := a.fx.Tokens["office"]
	lifted := e.expect(t, 201, "POST", "/api/v1/clients/"+a.client+"/absences", office,
		map[string]any{"startDate": inDays(2), "endDate": inDays(5), "reason": "krankenhaus"})["absence"].(map[string]any)["id"].(string)
	e.expect(t, 200, "DELETE", a.path(lifted), office, nil)
	e.expect(t, 201, "POST", "/api/v1/clients/"+a.client+"/absences", office,
		map[string]any{"startDate": inDays(10), "endDate": inDays(12), "reason": "reha"})
}

// Story: kundenabwesenheiten: Kunde wird gelöscht oder archiviert
func TestErasingAClientDeletesItsAbsencesAndWhatRecordedThem(t *testing.T) {
	for _, withEvidence := range []bool{false, true} {
		e := newEnv(t)
		a := e.absenceFixture(t)
		fx := a.fx
		e.captureAbsences(t, a)
		if got := e.leaksOfAbsences(t, fx); got["history"] == "0" || got["audit"] == "0" {
			t.Fatalf("setup: %v, want the absences recorded", got)
		}
		if withEvidence {
			visit := e.addVisit(t, fx, a.client, "completed", time.Now().AddDate(0, -2, 0), 60)
			e.addIssuedInvoice(t, fx, a.client, visit, time.Now().AddDate(0, -1, 0), 3000)
		}

		e.expect(t, 200, "POST", "/api/v1/clients/"+a.client+"/erasure", fx.Tokens["pdl"], map[string]string{"confirmName": "Karl Kunde"})

		for what, n := range e.leaksOfAbsences(t, fx) {
			if n != "0" {
				t.Errorf("evidence=%v: %s of the absences remain: %s", withEvidence, what, n)
			}
		}
	}
}

// Story: kundenabwesenheiten: Datenauskunft nennt die Abwesenheiten
func TestTheClientExportListsTheAbsencesAndTheirAudit(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	e.captureAbsences(t, a)

	rec := e.getRaw(t, "/api/v1/clients/"+a.client+"/export", a.fx.Tokens["pdl"])
	if rec.Code != 200 {
		t.Fatalf("export: status %d: %s", rec.Code, rec.Body.Bytes())
	}
	files := unzip(t, rec.Body.Bytes())

	if !bytes.Contains(files["abwesenheiten.json"], []byte("reha")) {
		t.Errorf("abwesenheiten.json lacks the absence: %s", files["abwesenheiten.json"])
	}
	if !bytes.Contains(files["protokoll.json"], []byte("krankenhaus")) {
		t.Error("protokoll.json lacks the audit entries of the absences, also the lifted one")
	}
}
