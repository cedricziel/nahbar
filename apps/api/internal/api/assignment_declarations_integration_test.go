package api

import "testing"

func (e *itEnv) declarationsOf(t *testing.T, token, clientID string) []any {
	t.Helper()
	return e.expect(t, 200, "GET", "/api/v1/clients/"+clientID+"/assignment-declarations", token, nil)["items"].([]any)
}

// Story: abtretung-bei-unterschrift: Widerruf in den Stammdaten
func TestAWithdrawnDeclarationStaysValidUntilItsLastDay(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	base := "/api/v1/clients/" + fx.ClientID + "/assignment-declarations"
	e.exec(t, `DELETE FROM assignment_declarations WHERE client_id=$1`, fx.ClientID)

	created := e.expect(t, 201, "POST", base, office, map[string]any{"budget": "entlastung", "validFrom": "2026-01-01"})
	if created["source"] != "paper" || created["documentId"] != nil || created["validUntil"] != nil {
		t.Fatalf("new declaration: %v", created)
	}
	id := created["id"].(string)
	path := base + "/" + id + "/withdrawal"
	e.expect(t, 422, "POST", path, office, map[string]any{})
	e.expect(t, 422, "POST", path, office, map[string]any{"validUntil": "2025-12-31"})
	if out := e.expect(t, 200, "POST", path, office, map[string]any{"validUntil": "2026-03-31"}); out["validUntil"] != "2026-03-31" {
		t.Fatalf("withdrawn declaration: %v", out)
	}

	covers := func(from, until string) string {
		return e.scalar(t, `SELECT assignment_covers($1,'entlastung',$2::text::date,$3::text::date)::text`, fx.ClientID, from, until)
	}
	if got := covers("2026-03-01", "2026-03-31"); got != "true" {
		t.Errorf("March covered = %s, want true", got)
	}
	if got := covers("2026-04-01", "2026-04-30"); got != "false" {
		t.Errorf("April covered = %s, want false", got)
	}
	if user, before, after := e.auditEntry(t, fx.ID, "withdraw", "assignment_declaration", id); user == "" || before == after {
		t.Errorf("audit of the withdrawal: user %q, before %s, after %s", user, before, after)
	}
}

// Story: abtretung-bei-unterschrift: Überschneidende Erklärungen
func TestDeclarationsOfOneBudgetDoNotOverlap(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	base := "/api/v1/clients/" + fx.ClientID + "/assignment-declarations"
	e.declareAssignment(t, fx.ClientID, budgetEntlastung, "2026-01-01", "2026-03-31")
	add := func(want int, budget, from string) {
		t.Helper()
		e.expect(t, want, "POST", base, office, map[string]any{"budget": budget, "validFrom": from})
	}

	add(409, "entlastung", "2026-03-31")
	add(201, "verhinderung", "2026-01-01")
	add(201, "umwandlung", "2026-01-01")
	add(201, "entlastung", "2026-04-01")
	add(422, "pflegegeld", "2026-01-01")
	add(422, "entlastung", "")

	if got := e.scalar(t, `SELECT assignment_covers($1,'entlastung','2026-03-15','2026-04-15')::text`, fx.ClientID); got != "true" {
		t.Errorf("two consecutive declarations cover the period = %s, want true", got)
	}
	var budgets []string
	for _, d := range e.declarationsOf(t, office, fx.ClientID) {
		budgets = append(budgets, d.(map[string]any)["budget"].(string))
	}
	if len(budgets) != 4 || budgets[0] != "entlastung" || budgets[1] != "entlastung" || budgets[2] != "verhinderung" || budgets[3] != "umwandlung" {
		t.Errorf("budgets listed: %v", budgets)
	}
}

func TestDeclarationsAreOnlyReachableForTheClientAndTheirTenant(t *testing.T) {
	e := newEnv(t)
	fx, foreign := e.newTenant(t), e.newTenant(t)
	other := e.addClient(t, fx)
	base := "/api/v1/clients/" + fx.ClientID + "/assignment-declarations"

	if got := e.declarationsOf(t, fx.Tokens["client"], fx.ClientID); len(got) != 1 {
		t.Errorf("own declarations: %v", got)
	}
	e.expect(t, 404, "GET", "/api/v1/clients/"+other+"/assignment-declarations", fx.Tokens["client"], nil)
	e.expect(t, 404, "GET", base, foreign.Tokens["office"], nil)
	e.expect(t, 404, "POST", base, foreign.Tokens["office"], map[string]any{"budget": "verhinderung", "validFrom": "2026-01-01"})

	id := e.declarationsOf(t, fx.Tokens["office"], fx.ClientID)[0].(map[string]any)["id"].(string)
	body := map[string]any{"validUntil": "2026-03-31"}
	e.expect(t, 404, "POST", base+"/"+id+"/withdrawal", foreign.Tokens["office"], body)
	e.expect(t, 404, "POST", "/api/v1/clients/"+other+"/assignment-declarations/"+id+"/withdrawal", fx.Tokens["office"], body)
}

// Story: abtretung-bei-unterschrift: Papiererklärung hochladen
func TestAnUploadedAssignmentBelongsToItsDeclaration(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.declarationsOf(t, office, fx.ClientID)[0].(map[string]any)["id"].(string)
	base := "/api/v1/clients/" + fx.ClientID + "/documents"

	if status, out, _ := e.postFile(t, base+"?kind=vollmacht&declarationId="+id, office, "", "a.pdf", pdfBytes); status != 422 {
		t.Errorf("other document kind: %d %v", status, out)
	}
	elsewhere := "/api/v1/clients/" + e.addClient(t, fx) + "/documents"
	if status, out, _ := e.postFile(t, elsewhere+"?kind=abtretung&declarationId="+id, office, "", "a.pdf", pdfBytes); status != 404 {
		t.Errorf("declaration of another client: %d %v", status, out)
	}
	status, doc, _ := e.postFile(t, base+"?kind=abtretung&declarationId="+id, office, "", "a.pdf", pdfBytes)
	if status != 201 {
		t.Fatalf("upload: %d %v", status, doc)
	}
	if got := e.declarationsOf(t, office, fx.ClientID)[0].(map[string]any)["documentId"]; got != doc["id"] {
		t.Errorf("document of the declaration = %v, want %v", got, doc["id"])
	}
}

// Story: abtretung-bei-unterschrift: Abtretung im Kundenformular
func TestTheClientFormRecordsTheReliefDeclaration(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/clients/" + fx.ClientID
	relief := func() map[string]any {
		t.Helper()
		items := e.declarationsOf(t, office, fx.ClientID)
		if len(items) != 1 {
			t.Fatalf("declarations: %v", items)
		}
		return items[0].(map[string]any)
	}

	// Taken over without a start, it stays editable without one.
	e.expect(t, 200, "PUT", path, office, map[string]any{"notes": "x"})
	id := relief()["id"]
	e.expect(t, 200, "PUT", path, office, map[string]any{"assignmentValidFrom": "2026-02-01"})
	if got := relief(); got["id"] != id || got["validFrom"] != "2026-02-01" {
		t.Errorf("corrected start: %v", got)
	}
	e.expect(t, 422, "PUT", path, office, map[string]any{"assignmentValidFrom": nil})

	e.exec(t, `DELETE FROM assignment_declarations WHERE client_id=$1`, fx.ClientID)
	out := e.expect(t, 422, "PUT", path, office, map[string]any{"assignmentSigned": true, "assignmentValidFrom": nil})
	if out["fields"].(map[string]any)["assignmentValidFrom"] != "required" {
		t.Errorf("declaration without a start: %v", out)
	}
	e.expect(t, 200, "PUT", path, office, map[string]any{"assignmentSigned": true, "assignmentValidFrom": "2026-05-01"})
	if got := relief(); got["validFrom"] != "2026-05-01" || got["source"] != "paper" {
		t.Errorf("recorded declaration: %v", got)
	}
}
