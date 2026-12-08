package api

import (
	"testing"

	"github.com/jackc/pgx/v5"
)

// Story: feldapp: Anhang vor dem Einsatzstart
// Story: feldapp: Zugriff auf Anhänge
func TestAttachmentUploadRespectsVisitState(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := fx.Tokens["field"]
	other := e.addEmployee(t, fx.ID, "Team A")

	visitIn := func(status string) string {
		visit := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")
		e.exec(t, `UPDATE visits SET status=$2 WHERE id=$1`, visit, status)
		return visit
	}
	invoiced := visitIn("completed")
	e.invoice(t, fx, invoiced)
	reassigned := visitIn("planned")
	e.exec(t, `UPDATE visits SET employee_id=$2, original_employee_id=$3 WHERE id=$1`, reassigned, other, fx.EmployeeID)
	foreign := visitIn("in_progress")
	e.exec(t, `UPDATE visits SET employee_id=$2 WHERE id=$1`, foreign, other)
	draft := visitIn("in_progress")
	e.exec(t, `UPDATE visits SET published_at=NULL WHERE id=$1`, draft)

	cases := []struct {
		name, visit string
		status      int
		reason      string
	}{
		{"completed visit", visitIn("completed"), 201, ""},
		{"running visit", visitIn("in_progress"), 201, ""},
		{"not started", visitIn("planned"), 409, "not_started"},
		{"cancelled", visitIn("cancelled"), 409, "cancelled"},
		{"invoiced", invoiced, 409, "invoiced"},
		{"reassigned", reassigned, 409, "reassigned"},
		{"colleague's visit", foreign, 403, ""},
		{"unpublished", draft, 404, ""},
	}
	for _, tc := range cases {
		status, out, _ := e.upload(t, tc.visit, field, "k-"+tc.name, "a.jpg", jpegBytes)
		if status != tc.status || (tc.reason != "" && out["reason"] != tc.reason) {
			t.Errorf("%s: got %d %v, want %d reason %q", tc.name, status, out, tc.status, tc.reason)
		}
	}
	e.expect(t, 403, "GET", "/api/v1/visits/"+foreign+"/attachments", field, nil)
	e.expect(t, 404, "GET", "/api/v1/visits/"+draft+"/attachments", field, nil)
	if status, _, _ := e.upload(t, "not-a-uuid", field, "", "a.jpg", jpegBytes); status != 400 {
		t.Errorf("invalid visit id: %d", status)
	}
}

// Story: feldapp: Anhang nicht zulässig
func TestAttachmentUploadValidatesTheFile(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.startedVisit(t, fx)
	field := fx.Tokens["field"]

	cases := []struct {
		name string
		data []byte
		want int
	}{
		{"missing file", nil, 400},
		{"empty file", []byte{}, 400},
		{"html disguised as a photo", htmlBytes, 415},
		{"too large", append(append([]byte{}, jpegBytes...), make([]byte, maxAttachmentBytes)...), 413},
	}
	for _, tc := range cases {
		if status, out, _ := e.upload(t, visit, field, "", "x.jpg", tc.data); status != tc.want {
			t.Errorf("%s: got %d %v, want %d", tc.name, status, out, tc.want)
		}
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM visit_attachments WHERE visit_id=$1`, visit); got != "0" {
		t.Fatalf("rejected files were stored: %s", got)
	}
}

// Story: feldapp: Anhang nicht zulässig
func TestAttachmentsPerVisitAreLimited(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.startedVisit(t, fx)
	for i := 0; i < maxAttachmentsPerVisit; i++ {
		e.exec(t, `INSERT INTO visit_attachments (tenant_id, visit_id, kind, content_type, filename, size_bytes, data)
			VALUES ($1,$2,'photo','image/jpeg','x.jpg',1,'\x01')`, fx.ID, visit)
	}
	status, out, _ := e.upload(t, visit, fx.Tokens["field"], "", "one-more.jpg", jpegBytes)
	if status != 409 || out["reason"] != "limit" {
		t.Fatalf("over the limit: %d %v", status, out)
	}
}

// Story: feldapp: Zugriff auf Anhänge
func TestAttachmentAccessFollowsRoleAndTenant(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	ownVisit := e.scalar(t, `SELECT id::text FROM visits WHERE tenant_id=$1 AND employee_id=$2`, fx.ID, fx.EmployeeID)
	teamBVisit := e.scalar(t, `SELECT id::text FROM visits WHERE tenant_id=$1 AND employee_id=$2`, fx.ID, fx.teamBEmployee)
	e.exec(t, `UPDATE visits SET status='in_progress' WHERE tenant_id=$1`, fx.ID)
	_, att, _ := e.upload(t, teamBVisit, fx.Tokens["office"], "office-1", "b.jpg", jpegBytes)
	id := att["id"].(string)

	if rec := e.download(t, teamBVisit, id, fx.Tokens["pdl"]); rec.Code != 200 {
		t.Errorf("pdl download: %d", rec.Code)
	}
	if rec := e.download(t, teamBVisit, id, fx.Tokens["teamlead"]); rec.Code != 404 {
		t.Errorf("team lead of another team: %d", rec.Code)
	}
	if rec := e.download(t, ownVisit, id, fx.Tokens["office"]); rec.Code != 404 {
		t.Errorf("attachment under a different visit: %d", rec.Code)
	}
	e.expect(t, 404, "GET", "/api/v1/visits/"+teamBVisit+"/attachments", fx.Tokens["teamlead"], nil)
	if status, _, _ := e.upload(t, teamBVisit, fx.Tokens["teamlead"], "", "b.jpg", jpegBytes); status != 404 {
		t.Errorf("team lead uploading to another team: %d", status)
	}
	if status, _, _ := e.upload(t, ownVisit, fx.Tokens["teamlead"], "", "a.jpg", jpegBytes); status != 201 {
		t.Errorf("team lead uploading to own team: %d", status)
	}
	e.expect(t, 403, "GET", "/api/v1/visits/"+ownVisit+"/attachments", fx.Tokens["client"], nil)
	if status, _, _ := e.upload(t, ownVisit, fx.Tokens["client"], "", "a.jpg", jpegBytes); status != 403 {
		t.Errorf("client uploading: %d", status)
	}

	stranger := e.newTenant(t)
	e.expect(t, 404, "GET", "/api/v1/visits/"+teamBVisit+"/attachments", stranger.Tokens["office"], nil)
	if rec := e.download(t, teamBVisit, id, stranger.Tokens["office"]); rec.Code != 404 {
		t.Errorf("other tenant: %d", rec.Code)
	}
}

// Story: feldapp: Anhänge unveränderbar
func TestAttachmentsAreImmutableForTheApplication(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.startedVisit(t, fx)
	e.upload(t, visit, fx.Tokens["field"], "k", "a.jpg", jpegBytes)

	e.inTenant(t, fx.ID, func(tx pgx.Tx) {
		for _, sql := range []string{
			`UPDATE visit_attachments SET filename='x'`,
			`DELETE FROM visit_attachments`,
		} {
			if _, err := tx.Exec(t.Context(), sql); err == nil {
				t.Errorf("%q must be denied to the application role", sql)
			}
		}
	})
	e.inTenant(t, e.newTenant(t).ID, func(tx pgx.Tx) {
		var n int
		if err := tx.QueryRow(t.Context(), `SELECT count(*) FROM visit_attachments`).Scan(&n); err != nil || n != 0 {
			t.Errorf("another tenant sees %d attachments (%v)", n, err)
		}
	})
}
