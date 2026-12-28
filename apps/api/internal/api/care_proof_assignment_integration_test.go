package api

import (
	"strings"
	"testing"
	"time"
)

// openspec change "abtretung-bei-unterschrift": the assignments a client
// chooses with the signature under the month, and their preselection.

func assignments(entlastung, verhinderung bool) map[string]any {
	return map[string]any{"entlastung": entlastung, "verhinderung": verhinderung}
}

func signMonthBody(month time.Time, choice any) map[string]any {
	body := map[string]any{"month": monthKey(month), "signatureData": testSignature}
	if choice != nil {
		body["assignments"] = choice
	}
	return body
}

func wantAssignments(t *testing.T, what string, got any, entlastung, verhinderung bool) {
	t.Helper()
	m, ok := got.(map[string]any)
	if !ok || m["entlastung"] != entlastung || m["verhinderung"] != verhinderung {
		t.Fatalf("%s = %v, want entlastung %v, verhinderung %v", what, got, entlastung, verhinderung)
	}
}

// Story: abtretung-bei-unterschrift: Vorauswahl aus der Abtretungserklärung
func TestAssignmentPreselectionFollowsTheDeclaration(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	day := func(offset int) string { return month.AddDate(0, 0, offset).Format(dayLayout) }
	nextMonth := month.AddDate(0, 1, 0).Format(dayLayout)

	for name, c := range map[string]struct {
		signed      bool
		from, until any
		want        bool
	}{
		"no declaration":                      {false, nil, nil, false},
		"signed without dates":                {true, nil, nil, true},
		"ended the day before the month":      {true, nil, day(-1), false},
		"ends on the first day of the month":  {true, nil, day(0), true},
		"starts within the month":             {true, day(9), nil, true},
		"starts on the first of the next one": {true, nextMonth, nil, false},
	} {
		e.exec(t, `UPDATE clients SET assignment_signed=$2, assignment_valid_from=$3::text::date, assignment_valid_until=$4::text::date WHERE id=$1`,
			fx.ClientID, c.signed, c.from, c.until)
		wantAssignments(t, name, e.careProof(t, fx.Tokens["client"], fx.ClientID, month)["assignmentDefaults"], c.want, false)
	}
}

// Story: abtretung-bei-unterschrift: Verwaltung setzt die Voreinstellung
func TestOfficeSetsTheAssignmentPreselection(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	office := fx.Tokens["office"]
	path := "/api/v1/clients/" + fx.ClientID + "/assignment-defaults"
	e.exec(t, `UPDATE clients SET assignment_signed=true WHERE id=$1`, fx.ClientID)

	for _, role := range []string{"client", "field", "teamlead"} {
		e.expect(t, 403, "PUT", path, fx.Tokens[role], assignments(false, true))
	}
	e.expect(t, 400, "PUT", path, office, map[string]any{})

	// Setting one leaves the other on what it follows.
	e.expect(t, 200, "PUT", path, office, map[string]any{"verhinderung": true})
	wantAssignments(t, "after setting Verhinderungspflege", e.careProof(t, office, fx.ClientID, month)["assignmentDefaults"], true, true)
	if got := e.scalar(t, `SELECT (assignment_default_entlastung IS NULL)::text FROM clients WHERE id=$1`, fx.ClientID); got != "true" {
		t.Fatal("setting Verhinderungspflege fixed the preselection for § 45b")
	}

	saved := e.expect(t, 200, "PUT", path, office, assignments(false, true))
	wantAssignments(t, "answer", saved, false, true)
	wantAssignments(t, "the client's preselection", e.careProof(t, fx.Tokens["client"], fx.ClientID, month)["assignmentDefaults"], false, true)
	if got := e.scalar(t, `SELECT assignment_signed::text FROM clients WHERE id=$1`, fx.ClientID); got != "true" {
		t.Fatal("the preselection changed the declaration billing relies on")
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity='client' AND entity_id=$2
		AND action='assignment_defaults'`, fx.ID, fx.ClientID); got != "2" {
		t.Fatalf("%s audit entries, want 2", got)
	}

	foreign := e.newTenant(t)
	e.expect(t, 404, "PUT", "/api/v1/clients/"+foreign.ClientID+"/assignment-defaults", office, assignments(true, true))
	e.exec(t, `UPDATE clients SET archived_at=now() WHERE id=$1`, fx.ClientID)
	e.expect(t, 409, "PUT", path, office, assignments(true, true))
}

// Story: abtretung-bei-unterschrift: Kundin ändert die Auswahl beim Unterschreiben
func TestTheChoiceIsStoredWithTheMonthSignature(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	client, office := fx.Tokens["client"], fx.Tokens["office"]
	e.addUnsignedVisit(t, fx, fx.ClientID, month, 3)
	path := "/api/v1/clients/" + fx.ClientID + "/care-proof/signature"

	e.expect(t, 400, "POST", path, client, signMonthBody(month, map[string]any{"entlastung": true}))
	if got := e.careProof(t, client, fx.ClientID, month); got["signedAt"] != nil || got["assignments"] != nil {
		t.Fatalf("half a choice was signed: %v", got)
	}

	signed := e.expect(t, 200, "POST", path, client, signMonthBody(month, assignments(false, true)))
	wantAssignments(t, "signed choice", signed["assignments"], false, true)

	// A later change of the preselection leaves the signed choice alone.
	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID+"/assignment-defaults", office, assignments(true, false))
	wantAssignments(t, "choice after a new preselection", e.careProof(t, office, fx.ClientID, month)["assignments"], false, true)

	id := e.scalar(t, `SELECT id::text FROM care_proofs WHERE tenant_id=$1`, fx.ID)
	changes := e.changes(t, fx.ID, "care_proof", id)
	if len(changes) == 0 || changes[0].After["assignment_entlastung"] != false || changes[0].After["assignment_verhinderung"] != true {
		t.Fatalf("change history lacks the choice: %v", changes)
	}
	if got := e.scalar(t, `SELECT (after->'assignments')::text FROM audit_log WHERE tenant_id=$1 AND action='sign_month'`, fx.ID); got != `{"entlastung": false, "verhinderung": true}` {
		t.Fatalf("audit entry of the signature holds %s", got)
	}

	e.exec(t, `UPDATE care_proofs SET locked_at=now() WHERE id=$1`, id)
	e.expect(t, 409, "POST", path, client, signMonthBody(month, assignments(true, true)))
	wantAssignments(t, "choice in a locked month", e.careProof(t, office, fx.ClientID, month)["assignments"], false, true)
}

// Story: abtretung-bei-unterschrift: Ältere App fragt nicht
func TestASignatureWithoutAChoiceMeansNotAsked(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	client := fx.Tokens["client"]
	e.exec(t, `UPDATE clients SET assignment_signed=true WHERE id=$1`, fx.ClientID)
	e.addUnsignedVisit(t, fx, fx.ClientID, month, 3)
	path := "/api/v1/clients/" + fx.ClientID + "/care-proof/signature"

	signed := e.expect(t, 200, "POST", path, client, signMonthBody(month, nil))
	if signed["status"] != "freigegeben" || signed["assignments"] != nil {
		t.Fatalf("signature without a choice: %v", signed)
	}
	if got := e.scalar(t, `SELECT num_nulls(assignment_entlastung, assignment_verhinderung)::text FROM care_proofs WHERE tenant_id=$1`, fx.ID); got != "2" {
		t.Fatalf("%s of 2 columns are empty: not asked must differ from no", got)
	}

	// The choice belongs to its signature: a new one without a choice drops it.
	e.expect(t, 200, "POST", path, client, signMonthBody(month, assignments(true, true)))
	again := e.expect(t, 200, "POST", path, client, signMonthBody(month, nil))
	if again["assignments"] != nil {
		t.Fatalf("a new signature kept the choice of the old one: %v", again)
	}
}

// Story: abtretung-bei-unterschrift: Gewählte Abtretung auf dem Nachweis
func TestProofPrintsTheAssignmentsChosenWithTheSignature(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	e.addUnsignedVisit(t, fx, fx.ClientID, month, 3)
	pdfPath := "/api/v1/clients/" + fx.ClientID + "/proof.pdf?month=" + monthKey(month)
	sign := "/api/v1/clients/" + fx.ClientID + "/care-proof/signature"
	e.exec(t, `UPDATE clients SET assignment_signed=true, assignment_default_verhinderung=true WHERE id=$1`, fx.ClientID)

	if text := e.pdfText(t, pdfPath, fx.Tokens["office"]); strings.Contains(text, "Abtretung") {
		t.Fatalf("an unsigned proof names an assignment\n%s", text)
	}
	e.expect(t, 200, "POST", sign, fx.Tokens["client"], signMonthBody(month, nil))
	if text := e.pdfText(t, pdfPath, fx.Tokens["office"]); strings.Contains(text, "Abtretung") {
		t.Fatalf("a proof signed without the question names an assignment\n%s", text)
	}
	e.expect(t, 200, "POST", sign, fx.Tokens["client"], signMonthBody(month, assignments(true, false)))
	text := e.pdfText(t, pdfPath, fx.Tokens["office"])
	if !strings.Contains(text, "Abtretung: Entlastungsbetrag (§ 45b SGB XI)") || strings.Contains(text, "(§ 39 SGB XI)") {
		t.Fatalf("the proof does not name exactly the chosen assignment\n%s", text)
	}
}

// Story: abtretung-bei-unterschrift: Hinweis bei herausgenommener Abtretung
func TestOfficeSeesAWithdrawnAssignmentThatIsStillBilledToThePayer(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	client, office := fx.Tokens["client"], fx.Tokens["office"]
	e.exec(t, `UPDATE clients SET assignment_signed=true, billing_mode='assignment' WHERE id=$1`, fx.ClientID)
	e.addUnsignedVisit(t, fx, fx.ClientID, month, 3)
	sign := "/api/v1/clients/" + fx.ClientID + "/care-proof/signature"
	withdrawn := func() []any {
		return e.expect(t, 200, "GET", "/api/v1/care-proofs?month="+monthKey(month), office, nil)["assignmentWithdrawn"].([]any)
	}

	e.expect(t, 200, "POST", sign, client, signMonthBody(month, nil))
	if got := withdrawn(); len(got) != 0 {
		t.Fatalf("a client who was not asked shows as withdrawn: %v", got)
	}
	e.expect(t, 200, "POST", sign, client, signMonthBody(month, assignments(false, false)))
	got := withdrawn()
	if len(got) != 1 || got[0].(map[string]any)["clientId"] != fx.ClientID {
		t.Fatalf("withdrawn assignments = %v, want the client", got)
	}
	if got := e.scalar(t, `SELECT billing_mode || '|' || assignment_signed FROM clients WHERE id=$1`, fx.ClientID); got != "assignment|true" {
		t.Fatalf("the choice changed the billing: %s", got)
	}

	e.exec(t, `UPDATE clients SET billing_mode='private' WHERE id=$1`, fx.ClientID)
	if got := withdrawn(); len(got) != 0 {
		t.Fatalf("a privately billed client shows as withdrawn: %v", got)
	}
}
