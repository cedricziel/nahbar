package api

import (
	"strings"
	"testing"
	"time"
)

// openspec change "abtretung-bei-unterschrift": the assignments a service
// proof carries, taken from the client's declarations.

func signMonthBody(month time.Time) map[string]any {
	return map[string]any{"month": monthKey(month), "signatureData": testSignature}
}

type proofTextFx struct {
	tenantFx
	month time.Time
	path  string // of the client
}

// proofText is a tenant called "T.i.G. Tag in Gemeinschaft GmbH" whose client
// has an unsigned visit in the month.
func (e *itEnv) proofText(t *testing.T) proofTextFx {
	t.Helper()
	fx := proofTextFx{tenantFx: e.newTenant(t), month: careMonth()}
	fx.path = "/api/v1/clients/" + fx.ClientID
	e.exec(t, `UPDATE tenants SET name='T.i.G. Tag in Gemeinschaft GmbH' WHERE id=$1`, fx.ID)
	e.addUnsignedVisit(t, fx.tenantFx, fx.ClientID, fx.month, 3)
	return fx
}

// assigned names the paragraphs whose assignment the proof of the month prints.
func (e *itEnv) assigned(t *testing.T, fx proofTextFx) string {
	t.Helper()
	text := strings.Join(strings.Fields(e.pdfText(t, fx.path+"/proof.pdf?month="+monthKey(fx.month), fx.Tokens["office"])), " ")
	var found []string
	for _, paragraph := range []string{"§ 45b", "§ 39", "§ 45a"} {
		want := "Ich beauftrage die Pflegekasse, die mir zustehenden Leistungen nach " + paragraph +
			" SGB XI für den o. g. Zeitraum an die T.i.G. Tag in Gemeinschaft GmbH zu zahlen."
		if n := strings.Count(text, want); n > 0 {
			found = append(found, strings.Repeat("!", n-1)+paragraph)
		}
	}
	if n := strings.Count(text, "Ich beauftrage"); n != len(found) {
		t.Fatalf("%d assignments, %d as worded\n%s", n, len(found), text)
	}
	return strings.Join(found, ", ")
}

func (e *itEnv) wantAssigned(t *testing.T, fx proofTextFx, what, want string) {
	t.Helper()
	if got := e.assigned(t, fx); got != want {
		t.Errorf("%s: proof assigns %q, want %q", what, got, want)
	}
}

// Story: abtretung-bei-unterschrift: Text aus den Stammdaten
// Story: abtretung-bei-unterschrift: Keine Erklärung hinterlegt
// Story: abtretung-bei-unterschrift: Kein Text bei Privatrechnung
// Story: budgetkaskade: Genutzte Budgets festhalten
func TestProofCarriesTheAssignmentOfEachUsedBudget(t *testing.T) {
	e := newEnv(t)
	fx := e.proofText(t)
	office := fx.Tokens["office"]
	e.wantAssigned(t, fx, "only § 45b declared", "§ 45b")

	e.declareAssignment(t, fx.ClientID, budgetVerhinderung, "2020-01-01", nil)
	e.declareAssignment(t, fx.ClientID, budgetUmwandlung, "2020-01-01", nil)
	e.wantAssigned(t, fx, "declared but not used", "§ 45b")

	out := e.expect(t, 200, "PUT", fx.path, office, map[string]any{"verhinderungInUse": true})
	if out["verhinderungInUse"] != true || out["umwandlungInUse"] != false {
		t.Fatalf("budgets in use: %v, %v", out["verhinderungInUse"], out["umwandlungInUse"])
	}
	e.wantAssigned(t, fx, "§ 39 in use", "§ 45b, § 39")

	// A save from an app that does not know the fields keeps them.
	e.expect(t, 200, "PUT", fx.path, office, map[string]any{"reliefInUse": false, "umwandlungInUse": true})
	e.wantAssigned(t, fx, "§ 45b not in use", "§ 39, § 45a")

	e.exec(t, `UPDATE clients SET billing_mode='private' WHERE id=$1`, fx.ClientID)
	e.wantAssigned(t, fx, "billed privately", "")
	e.exec(t, `UPDATE clients SET billing_mode='assignment' WHERE id=$1`, fx.ClientID)
	e.exec(t, `DELETE FROM assignment_declarations WHERE client_id=$1`, fx.ClientID)
	e.wantAssigned(t, fx, "no declaration", "")
}

// Story: abtretung-bei-unterschrift: Erklärung gilt nur einen Teil des Monats
func TestADeclarationCountsWhenValidOnOneDayOfTheMonth(t *testing.T) {
	e := newEnv(t)
	fx := e.proofText(t)
	day := func(offset int) string { return fx.month.AddDate(0, 0, offset).Format(dayLayout) }

	for name, c := range map[string]struct {
		from, until any
		want        string
	}{
		"ended the day before the month":      {"2020-01-01", day(-1), ""},
		"ends on the first day of the month":  {nil, day(0), "§ 45b"},
		"starts within the month":             {day(9), nil, "§ 45b"},
		"starts on the first of the next one": {fx.month.AddDate(0, 1, 0).Format(dayLayout), nil, ""},
	} {
		e.declareAssignment(t, fx.ClientID, budgetEntlastung, c.from, c.until)
		e.wantAssigned(t, fx, name, c.want)
	}
}

// Story: abtretung-bei-unterschrift: Unterschriebener Monat behält seinen Text
func TestTheMonthSignatureFixesTheAssignments(t *testing.T) {
	e := newEnv(t)
	fx := e.proofText(t)
	sign := fx.path + "/care-proof/signature"

	e.expect(t, 200, "POST", sign, fx.Tokens["client"], signMonthBody(fx.month))
	e.exec(t, `DELETE FROM assignment_declarations WHERE client_id=$1`, fx.ClientID)
	e.wantAssigned(t, fx, "declaration gone after the signature", "§ 45b")

	e.expect(t, 200, "POST", sign, fx.Tokens["client"], signMonthBody(fx.month))
	e.wantAssigned(t, fx, "signed again", "")
	e.declareAssignment(t, fx.ClientID, budgetEntlastung, nil, nil)
	e.wantAssigned(t, fx, "declared after the signature", "")
}

// Story: abtretung-bei-unterschrift: Freigabe hält den Text fest
func TestTheReleaseFixesTheAssignmentsOfAMonthSignedOtherwise(t *testing.T) {
	e := newEnv(t)
	fx := e.proofText(t)
	signed := e.addClient(t, fx.tenantFx)
	e.addUnsignedVisit(t, fx.tenantFx, signed, fx.month, 4)
	e.exec(t, `INSERT INTO care_proofs (tenant_id, client_id, month, signed_at, assignment_lines) VALUES ($1,$2,$3::date,now(),'{Alt}')`,
		fx.ID, signed, fx.month.Format(dayLayout))
	e.exec(t, `UPDATE visits SET reviewed_at=now() WHERE tenant_id=$1`, fx.ID)
	e.expect(t, 200, "PUT", fx.path+"/care-proof/paper?month="+monthKey(fx.month), fx.Tokens["office"], nil)

	out := e.expect(t, 200, "POST", "/api/v1/care-proofs/release", fx.Tokens["office"], map[string]any{"month": monthKey(fx.month)})
	if out["lockedCount"] != 2.0 {
		t.Fatalf("release: %v", out)
	}
	e.exec(t, `DELETE FROM assignment_declarations WHERE client_id=$1`, fx.ClientID)
	e.wantAssigned(t, fx, "declaration gone after the release", "§ 45b")
	if got := e.scalar(t, `SELECT assignment_lines::text FROM care_proofs WHERE client_id=$1`, signed); got != "{Alt}" {
		t.Errorf("the release changed the lines fixed with the signature: %s", got)
	}
}

// Story: abtretung-bei-unterschrift: Ältere App schickt noch eine Auswahl
func TestAChoiceFromAnOlderAppIsIgnored(t *testing.T) {
	e := newEnv(t)
	fx := e.proofText(t)
	body := signMonthBody(fx.month)
	body["assignments"] = map[string]any{"entlastung": false, "verhinderung": true}

	signed := e.expect(t, 200, "POST", fx.path+"/care-proof/signature", fx.Tokens["client"], body)
	if _, asks := signed["assignmentDefaults"]; asks || signed["status"] != "freigegeben" {
		t.Fatalf("signed proof: %v", signed)
	}
	e.wantAssigned(t, fx, "choice against the declaration", "§ 45b")
}
