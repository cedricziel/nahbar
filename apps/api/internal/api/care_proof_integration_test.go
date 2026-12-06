package api

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"
)

// careMonth is the first day of last month, so its visits lie in the past.
func careMonth() time.Time {
	n := time.Now()
	return time.Date(n.Year(), n.Month()-1, 1, 0, 0, 0, 0, time.Local)
}

func monthKey(m time.Time) string { return m.Format("2006-01") }

// addUnsignedVisit is a completed visit nobody signed, on the given day of the month.
func (e *itEnv) addUnsignedVisit(t *testing.T, fx tenantFx, clientID string, month time.Time, day int) string {
	t.Helper()
	id := e.addVisit(t, fx, clientID, "completed", month.AddDate(0, 0, day-1).Add(9*time.Hour), 60)
	e.exec(t, `UPDATE visits SET signature_data='' WHERE id=$1`, id)
	return id
}

func signBody() map[string]any { return map[string]any{"signatureData": testSignature} }

func (e *itEnv) careProof(t *testing.T, token, clientID string, month time.Time) map[string]any {
	t.Helper()
	return e.expect(t, 200, "GET", "/api/v1/clients/"+clientID+"/care-proof?month="+monthKey(month), token, nil)
}

func TestClientSignsACompletedVisit(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	client := fx.Tokens["client"]
	month := careMonth()
	visit := e.addUnsignedVisit(t, fx, fx.ClientID, month, 3)

	signed := e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/client-signature", client, signBody())
	if signed["signed"] != true || signed["signatureSource"] != "client_app" || signed["signedAt"] == nil {
		t.Fatalf("the client's view of the signed visit: %v", signed)
	}
	if _, leaked := signed["signatureData"]; leaked {
		t.Fatalf("the client's view carries the signature image: %v", signed)
	}
	if got := e.scalar(t, `SELECT (signature_data = $2 AND signature_source = 'client_app' AND signed_at IS NOT NULL)::text
		FROM visits WHERE id=$1`, visit, testSignature); got != "true" {
		t.Fatalf("the visit does not hold the signature with its time and source")
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity_id=$2 AND action='client_sign'`,
		fx.ID, visit); got != "1" {
		t.Fatalf("%s audit entries for the signature, want 1", got)
	}

	// Signing again must not replace the first signature.
	refused := e.expect(t, 409, "POST", "/api/v1/visits/"+visit+"/client-signature", client, signBody())
	if refused["reason"] != "already_signed" {
		t.Fatalf("second signature: %v", refused)
	}
}

func TestClientSignatureLeavesTheCheckoutSignatureAlone(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", careMonth().Add(9*time.Hour), 60)
	e.exec(t, `UPDATE visits SET signature_data='checkout-image' WHERE id=$1`, visit)

	e.expect(t, 409, "POST", "/api/v1/visits/"+visit+"/client-signature", fx.Tokens["client"], signBody())
	if got := e.scalar(t, `SELECT signature_data FROM visits WHERE id=$1`, visit); got != "checkout-image" {
		t.Fatalf("signature = %q, want the one from check-out", got)
	}
}

func TestClientSignsOnlyItsOwnCompletedVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	client := fx.Tokens["client"]
	month := careMonth()
	other := e.addClient(t, fx)
	foreign := e.addUnsignedVisit(t, fx, other, month, 4)
	planned := e.addVisit(t, fx, fx.ClientID, "planned", time.Now().Add(48*time.Hour), 60)
	e.exec(t, `UPDATE visits SET published_at=now() WHERE id=$1`, planned)
	own := e.addUnsignedVisit(t, fx, fx.ClientID, month, 5)

	e.expect(t, 403, "POST", "/api/v1/visits/"+foreign+"/client-signature", client, signBody())
	refused := e.expect(t, 409, "POST", "/api/v1/visits/"+planned+"/client-signature", client, signBody())
	if refused["reason"] != "not_completed" || refused["message"] == nil {
		t.Fatalf("planned visit: %v", refused)
	}
	e.expect(t, 400, "POST", "/api/v1/visits/"+own+"/client-signature", client, map[string]any{"signatureData": "  "})
	for _, role := range []string{"office", "pdl", "teamlead", "field"} {
		e.expect(t, 403, "POST", "/api/v1/visits/"+own+"/client-signature", fx.Tokens[role], signBody())
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE tenant_id=$1 AND signed_at IS NOT NULL`, fx.ID); got != "0" {
		t.Fatalf("%s visits were signed by a refused request", got)
	}
}

func TestClientCannotSignInALockedMonth(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	visit := e.addUnsignedVisit(t, fx, fx.ClientID, month, 3)
	e.exec(t, `INSERT INTO care_proofs (tenant_id, client_id, month, locked_at) VALUES ($1,$2,$3,now())`,
		fx.ID, fx.ClientID, month.Format("2006-01-02"))

	refused := e.expect(t, 409, "POST", "/api/v1/visits/"+visit+"/client-signature", fx.Tokens["client"], signBody())
	if refused["reason"] != "locked" {
		t.Fatalf("signing in a locked month: %v", refused)
	}
}

func TestCareProofStatusFollowsTheSignatures(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	client, teamlead := fx.Tokens["client"], fx.Tokens["teamlead"]
	var visits []string
	for day := 1; day <= 4; day++ {
		visits = append(visits, e.addUnsignedVisit(t, fx, fx.ClientID, month, day))
	}
	// Three of four signed: still open.
	for _, id := range visits[:3] {
		e.expect(t, 200, "POST", "/api/v1/visits/"+id+"/client-signature", client, signBody())
	}
	open := e.careProof(t, teamlead, fx.ClientID, month)
	if open["status"] != "offen" || open["visitCount"] != 4.0 || len(open["unsignedVisits"].([]any)) != 1 {
		t.Fatalf("proof with one visit unsigned: %v", open)
	}

	e.expect(t, 200, "POST", "/api/v1/visits/"+visits[3]+"/client-signature", client, signBody())
	if got := e.careProof(t, teamlead, fx.ClientID, month); got["status"] != "freigegeben" {
		t.Fatalf("proof with every visit signed: %v", got)
	}

	// A further unsigned visit reopens it.
	e.addUnsignedVisit(t, fx, fx.ClientID, month, 9)
	if got := e.careProof(t, client, fx.ClientID, month); got["status"] != "offen" {
		t.Fatalf("proof after another visit: %v", got)
	}
}

func TestClientSignsTheMonth(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	client := fx.Tokens["client"]
	for day := 1; day <= 4; day++ {
		e.addUnsignedVisit(t, fx, fx.ClientID, month, day)
	}
	body := map[string]any{"month": monthKey(month), "signatureData": testSignature}

	signed := e.expect(t, 200, "POST", "/api/v1/clients/"+fx.ClientID+"/care-proof/signature", client, body)
	if signed["status"] != "freigegeben" || signed["signedAt"] == nil {
		t.Fatalf("proof after the monthly signature: %v", signed)
	}
	if _, leaked := signed["signatureData"]; leaked {
		t.Fatalf("the proof carries the signature image: %v", signed)
	}
	if got := e.careProof(t, fx.Tokens["office"], fx.ClientID, month); got["status"] != "freigegeben" {
		t.Fatalf("the office sees %v", got)
	}

	other := e.addClient(t, fx)
	e.addUnsignedVisit(t, fx, other, month, 5)
	e.expect(t, 403, "POST", "/api/v1/clients/"+other+"/care-proof/signature", client, body)
	e.expect(t, 403, "POST", "/api/v1/clients/"+fx.ClientID+"/care-proof/signature", fx.Tokens["teamlead"], body)
	e.expect(t, 400, "POST", "/api/v1/clients/"+fx.ClientID+"/care-proof/signature", client,
		map[string]any{"month": "November", "signatureData": testSignature})
	empty := e.expect(t, 409, "POST", "/api/v1/clients/"+fx.ClientID+"/care-proof/signature", client,
		map[string]any{"month": monthKey(month.AddDate(0, -1, 0)), "signatureData": testSignature})
	if empty["reason"] != "no_visits" {
		t.Fatalf("month without visits: %v", empty)
	}
}

func TestOnlyTheClientReadsItsOwnCareProof(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	other := e.addClient(t, fx)
	e.addUnsignedVisit(t, fx, other, month, 5)

	e.expect(t, 404, "GET", "/api/v1/clients/"+other+"/care-proof?month="+monthKey(month), fx.Tokens["client"], nil)
	e.expect(t, 403, "GET", "/api/v1/clients/"+other+"/care-proof?month="+monthKey(month), fx.Tokens["field"], nil)
	e.expect(t, 400, "GET", "/api/v1/clients/"+other+"/care-proof?month=Juni", fx.Tokens["office"], nil)
	e.expect(t, 200, "GET", "/api/v1/clients/"+other+"/care-proof", fx.Tokens["office"], nil)
	e.careProof(t, fx.Tokens["office"], other, month)
}

func TestPaperNoteMarksTheMonthSigned(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	teamlead := fx.Tokens["teamlead"]
	e.addUnsignedVisit(t, fx, fx.ClientID, month, 3)
	path := "/api/v1/clients/" + fx.ClientID + "/care-proof/paper?month=" + monthKey(month)

	e.expect(t, 403, "PUT", path, fx.Tokens["field"], nil)
	e.expect(t, 403, "PUT", path, fx.Tokens["client"], nil)
	if got := e.careProof(t, teamlead, fx.ClientID, month); got["status"] != "offen" {
		t.Fatalf("a refused note changed the proof: %v", got)
	}

	noted := e.expect(t, 200, "PUT", path, teamlead, nil)
	if noted["status"] != "freigegeben" || noted["paperAt"] == nil {
		t.Fatalf("proof after the paper note: %v", noted)
	}
	got := e.scalar(t, `SELECT (after->>'clientId') || '|' || (after->>'month') || '|' || user_id::text
		FROM audit_log WHERE tenant_id=$1 AND action='paper_signature' AND entity='care_proof'`, fx.ID)
	teamleadID := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='teamlead'`, fx.ID)
	if want := fx.ClientID + "|" + monthKey(month) + "|" + teamleadID; got != want {
		t.Fatalf("audit entry = %q, want %q", got, want)
	}

	withdrawn := e.expect(t, 200, "DELETE", path, teamlead, nil)
	if withdrawn["status"] != "offen" || withdrawn["paperAt"] != nil {
		t.Fatalf("proof after withdrawing the note: %v", withdrawn)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1
		AND action='paper_signature_withdrawn' AND entity='care_proof'`, fx.ID); got != "1" {
		t.Fatalf("%s audit entries for the withdrawal, want 1", got)
	}
}

func TestPaperNoteStaysWithinTheTeam(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	otherTeam := e.addEmployee(t, fx.ID, "Team B")
	foreign := e.addClient(t, fx)
	id := e.addUnsignedVisit(t, fx, foreign, month, 3)
	e.exec(t, `UPDATE visits SET employee_id=$2 WHERE id=$1`, id, otherTeam)
	path := "/api/v1/clients/" + foreign + "/care-proof/paper?month=" + monthKey(month)

	e.expect(t, 404, "PUT", path, fx.Tokens["teamlead"], nil)
	e.expect(t, 200, "PUT", path, fx.Tokens["office"], nil)
}

func TestPaperNoteCannotChangeALockedMonth(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	e.addUnsignedVisit(t, fx, fx.ClientID, month, 3)
	e.exec(t, `INSERT INTO care_proofs (tenant_id, client_id, month, locked_at, paper_at) VALUES ($1,$2,$3,now(),now())`,
		fx.ID, fx.ClientID, month.Format("2006-01-02"))
	path := "/api/v1/clients/" + fx.ClientID + "/care-proof/paper?month=" + monthKey(month)

	if got := e.expect(t, 409, "DELETE", path, fx.Tokens["office"], nil); got["reason"] != "locked" {
		t.Fatalf("withdrawing in a locked month: %v", got)
	}
	if got := e.careProof(t, fx.Tokens["office"], fx.ClientID, month); got["status"] != "gesperrt" {
		t.Fatalf("locked proof: %v", got)
	}
}

func clientNames(items []any) []string {
	var out []string
	for _, item := range items {
		out = append(out, item.(map[string]any)["clientId"].(string))
	}
	slices.Sort(out)
	return out
}

func TestMissingSignaturesOverview(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	teamlead := fx.Tokens["teamlead"]

	meier := fx.ClientID
	e.addUnsignedVisit(t, fx, meier, month, 3)
	e.addUnsignedVisit(t, fx, meier, month, 10)
	signed := e.addClient(t, fx)
	e.addVisit(t, fx, signed, "completed", month.Add(9*time.Hour), 60)
	paper := e.addClient(t, fx)
	e.addUnsignedVisit(t, fx, paper, month, 4)
	e.expect(t, 200, "PUT", "/api/v1/clients/"+paper+"/care-proof/paper?month="+monthKey(month), teamlead, nil)
	foreign := e.addClient(t, fx)
	id := e.addUnsignedVisit(t, fx, foreign, month, 5)
	e.exec(t, `UPDATE visits SET employee_id=$2 WHERE id=$1`, id, e.addEmployee(t, fx.ID, "Team B"))

	list := e.expect(t, 200, "GET", "/api/v1/care-proofs?month="+monthKey(month), teamlead, nil)
	items := list["items"].([]any)
	if got := clientNames(items); !slices.Equal(got, []string{meier}) {
		t.Fatalf("missing signatures for the team lead: %v, want only %s", got, meier)
	}
	entry := items[0].(map[string]any)
	if entry["status"] != "offen" || len(entry["unsignedVisits"].([]any)) != 2 {
		t.Fatalf("entry of the client with two unsigned visits: %v", entry)
	}
	first := entry["unsignedVisits"].([]any)[0].(map[string]any)
	if got, _ := time.Parse(time.RFC3339, first["plannedStart"].(string)); got.Day() != 3 {
		t.Fatalf("first unsigned visit is on day %d, want the 3rd", got.Day())
	}

	all := e.expect(t, 200, "GET", "/api/v1/care-proofs?month="+monthKey(month), fx.Tokens["office"], nil)
	if got := clientNames(all["items"].([]any)); !slices.Equal(got, clientNames([]any{
		map[string]any{"clientId": meier}, map[string]any{"clientId": foreign}})) {
		t.Fatalf("missing signatures for the office: %v", got)
	}

	for _, role := range []string{"client", "field"} {
		e.expect(t, 403, "GET", "/api/v1/care-proofs?month="+monthKey(month), fx.Tokens[role], nil)
	}
	e.expect(t, 400, "GET", "/api/v1/care-proofs", teamlead, nil)
}

func TestMonthReleaseNamesWhatIsOpen(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	teamlead := fx.Tokens["teamlead"]
	open := e.addUnsignedVisit(t, fx, fx.ClientID, month, 12)
	body := map[string]any{"month": monthKey(month)}

	e.expect(t, 403, "POST", "/api/v1/care-proofs/release", fx.Tokens["field"], body)
	e.expect(t, 403, "POST", "/api/v1/care-proofs/release", fx.Tokens["client"], body)
	refused := e.expect(t, 409, "POST", "/api/v1/care-proofs/release", teamlead, body)
	if refused["reason"] != "month_open" {
		t.Fatalf("release with open items: %v", refused)
	}
	visits := refused["openVisits"].([]any)
	if len(visits) != 1 || visits[0].(map[string]any)["visitId"] != open ||
		visits[0].(map[string]any)["clientName"] != "Karl Kunde" {
		t.Fatalf("open visits = %v, want the visit on the 12th of Karl Kunde", visits)
	}
	if got := clientNames(refused["missingSignatures"].([]any)); !slices.Equal(got, []string{fx.ClientID}) {
		t.Fatalf("missing signatures = %v", refused["missingSignatures"])
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM care_proofs WHERE tenant_id=$1 AND locked_at IS NOT NULL`, fx.ID); n != "0" {
		t.Fatalf("%s proofs were locked by a refused release", n)
	}

	// Reviewed and signed: now it goes through, and a running visit would still stop it.
	e.exec(t, `UPDATE visits SET reviewed_at=now() WHERE id=$1`, open)
	e.expect(t, 200, "POST", "/api/v1/clients/"+fx.ClientID+"/care-proof/signature", fx.Tokens["client"],
		map[string]any{"month": monthKey(month), "signatureData": testSignature})
	running := e.addVisit(t, fx, fx.ClientID, "in_progress", month.AddDate(0, 0, 14).Add(9*time.Hour), 60)
	stopped := e.expect(t, 409, "POST", "/api/v1/care-proofs/release", teamlead, body)
	if got := stopped["openVisits"].([]any)[0].(map[string]any); got["visitId"] != running || got["reason"] != "not_completed" {
		t.Fatalf("open visits with a running one: %v", stopped["openVisits"])
	}
	e.exec(t, `UPDATE visits SET status='completed', reviewed_at=now() WHERE id=$1`, running)

	released := e.expect(t, 200, "POST", "/api/v1/care-proofs/release", teamlead, body)
	if released["lockedCount"] != 1.0 {
		t.Fatalf("release answer: %v", released)
	}
	if got := e.careProof(t, teamlead, fx.ClientID, month); got["status"] != "gesperrt" || got["lockedAt"] == nil {
		t.Fatalf("proof after the release: %v", got)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='release_month'`, fx.ID); got != "1" {
		t.Fatalf("%s audit entries for the release, want 1", got)
	}
}

func TestInvoiceNeedsTheMonthReleased(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE tenants SET proof_gate_from='2026-11-01' WHERE id=$1`, fx.ID)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", november, 60)
	e.addVisit(t, fx, fx.ClientID, "completed", november.AddDate(0, -1, 0), 60)
	draft := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office,
		map[string]string{"clientId": fx.ClientID, "periodStart": "2026-11-01", "periodEnd": "2026-11-30"})["id"].(string)
	before := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office,
		map[string]string{"clientId": fx.ClientID, "periodStart": "2026-10-01", "periodEnd": "2026-10-31"})["id"].(string)

	refused := e.expect(t, 409, "POST", "/api/v1/invoices/"+draft+"/issue", office, map[string]any{"confirmUnsigned": true})
	if refused["reason"] != "month_not_released" || !strings.Contains(refused["message"].(string), "November 2026") {
		t.Fatalf("issuing before the release: %v", refused)
	}
	if got := e.scalar(t, `SELECT status FROM invoices WHERE id=$1`, draft); got != "draft" {
		t.Fatalf("invoice status = %s, want draft", got)
	}
	e.expect(t, 200, "POST", "/api/v1/invoices/"+before+"/issue", office, map[string]any{})

	e.exec(t, `INSERT INTO care_proofs (tenant_id, client_id, month, locked_at) VALUES ($1,$2,'2026-11-01',now())`,
		fx.ID, fx.ClientID)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+draft+"/issue", office, map[string]any{})
}

func TestBillingRunLeavesUnreleasedMonthsAsDrafts(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE tenants SET proof_gate_from='2026-11-01' WHERE id=$1`, fx.ID)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", november, 60)

	preview := e.expect(t, 200, "GET", "/api/v1/invoices/billing-run?month=2026-11", office, nil)
	client := preview["groups"].([]any)[0].(map[string]any)["clients"].([]any)[0].(map[string]any)
	if got := reasonsOf(client); !slices.Equal(got, []string{"month_not_released"}) {
		t.Fatalf("blockers = %v, want the missing release", got)
	}
	if msg := client["blockers"].([]any)[0].(map[string]any)["message"].(string); !strings.Contains(msg, "Leistungen nicht zur Abrechnung freigegeben") {
		t.Fatalf("blocker message = %q", msg)
	}

	run := e.expect(t, 200, "POST", "/api/v1/invoices/billing-run", office,
		map[string]any{"month": "2026-11", "clientIds": []string{fx.ClientID}})
	result := run["items"].([]any)[0].(map[string]any)
	if result["outcome"] != "draft" || result["reason"] != "month_not_released" {
		t.Fatalf("run result = %v, want a draft held back by the release", result)
	}
}

func TestCareProofHistoryKeepsTheSignatureOut(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	e.addUnsignedVisit(t, fx, fx.ClientID, month, 3)
	e.expect(t, 200, "POST", "/api/v1/clients/"+fx.ClientID+"/care-proof/signature", fx.Tokens["client"],
		map[string]any{"month": monthKey(month), "signatureData": testSignature})

	id := e.scalar(t, `SELECT id::text FROM care_proofs WHERE tenant_id=$1`, fx.ID)
	changes := e.changes(t, fx.ID, "care_proof", id)
	if len(changes) == 0 {
		t.Fatal("the monthly signature left no change history")
	}
	for _, c := range changes {
		if _, ok := c.After["signature_data"]; ok {
			t.Fatalf("care proof history carries the signature image: %v", c.After)
		}
	}
}

// TestPaperNoteChangesWaitForARunningRelease holds the release lock of the
// month the way a running release does and checks that withdrawing the note
// waits for it, so a release never locks on a note that is gone a moment later.
func TestPaperNoteChangesWaitForARunningRelease(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	e.addUnsignedVisit(t, fx, fx.ClientID, month, 3)
	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID+"/care-proof/paper?month="+monthKey(month), fx.Tokens["office"], nil)

	ctx := context.Background()
	release, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = release.Rollback(ctx) }()
	if _, err := release.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, fx.ID+":release:"+monthKey(month)); err != nil {
		t.Fatal(err)
	}

	withdrawn := make(chan int, 1)
	go func() {
		status, _ := e.call(t, "DELETE", "/api/v1/clients/"+fx.ClientID+"/care-proof/paper?month="+monthKey(month), fx.Tokens["office"], nil)
		withdrawn <- status
	}()

	deadline := time.Now().Add(10 * time.Second)
	for e.scalar(t, `SELECT count(*)::text FROM pg_locks WHERE locktype='advisory' AND NOT granted`) == "0" {
		select {
		case status := <-withdrawn:
			t.Fatalf("the withdrawal answered %d while a release held the month", status)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("the withdrawal neither waited for the release nor finished")
		}
	}
	if err := release.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if status := <-withdrawn; status != 200 {
		t.Fatalf("withdrawal after the release finished: status %d, want 200", status)
	}
	if got := e.scalar(t, `SELECT (paper_at IS NULL)::text FROM care_proofs WHERE tenant_id=$1`, fx.ID); got != "true" {
		t.Fatal("the paper note is still there")
	}
}
