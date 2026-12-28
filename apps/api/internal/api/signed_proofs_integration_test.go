package api

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// proofMonthFx is a month in which twelve clients had visits and ten of them
// signed it digitally. The clients' last names count down from Z, so their
// order in the PDF is not the one they were created in.
func (e *itEnv) proofMonthFx(t *testing.T) (fx tenantFx, signed, unsigned []string) {
	t.Helper()
	fx = e.newTenant(t)
	march := time.Date(2026, 3, 3, 9, 0, 0, 0, time.Local)
	for i := range 12 {
		id := e.addClient(t, fx)
		name := fmt.Sprintf("%cmann", 'Z'-i)
		e.exec(t, `UPDATE clients SET last_name=$2 WHERE id=$1`, id, name)
		if i%3 == 0 {
			e.exec(t, `UPDATE clients SET billing_mode='private', payer_id=NULL WHERE id=$1`, id)
		}
		e.addVisit(t, fx, id, "completed", march.AddDate(0, 0, i), 60)
		switch i {
		case 4: // signed on paper only
			e.exec(t, `INSERT INTO care_proofs (tenant_id, client_id, month, paper_at) VALUES ($1,$2,'2026-03-01',now())`, fx.ID, id)
			unsigned = append(unsigned, name)
		case 7:
			unsigned = append(unsigned, name)
		default:
			e.exec(t, `INSERT INTO care_proofs (tenant_id, client_id, month, signed_at, signature_data)
				VALUES ($1,$2,'2026-03-01',now(),$3)`, fx.ID, id, testSignature)
			signed = append([]string{name}, signed...)
		}
	}
	return fx, signed, unsigned
}

const signedProofsPath = "/api/v1/invoices/billing-run/proofs.pdf?month="

// Story: monatsabrechnung: Sammel-PDF im Abrechnungslauf
// Story: monatsabrechnung: Vor dem Ausstellen der Rechnungen
func TestSignedProofsOfAMonthAsOnePDF(t *testing.T) {
	e := newEnv(t)
	fx, signed, unsigned := e.proofMonthFx(t)
	office := fx.Tokens["office"]
	if n := e.scalar(t, `SELECT count(*)::text FROM invoices WHERE tenant_id=$1`, fx.ID); n != "0" {
		t.Fatalf("the tenant has %s invoices, want none", n)
	}

	preview := e.expect(t, 200, "GET", "/api/v1/invoices/billing-run?month=2026-03", office, nil)
	if got := preview["proofs"].(map[string]any); got["signed"] != 10.0 || got["unsigned"] != 2.0 {
		t.Fatalf("proofs of the month = %v, want 10 signed and 2 without a digital signature", got)
	}

	text := e.pdfText(t, signedProofsPath+"2026-03", office)
	if len(signed) != 10 {
		t.Fatalf("fixture signed %d months, want 10", len(signed))
	}
	at := -1
	for _, name := range signed {
		next := strings.Index(text, name)
		if next <= at {
			t.Fatalf("%s stands at %d after a name at %d, want every signed client once in alphabetical order", name, next, at)
		}
		at = next
	}
	for _, name := range unsigned {
		if strings.Contains(text, name) {
			t.Errorf("the PDF holds the proof of %s, who did not sign digitally", name)
		}
	}
	for _, other := range []string{"Rechnungsbetrag", "Sammelabrechnung"} {
		if strings.Contains(text, other) {
			t.Errorf("the PDF contains %q, want service proofs only", other)
		}
	}
}

// Each proof in the combined PDF is the one the client's own download gives.
func TestSignedProofsMatchTheSingleProof(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 3, 3, 9, 0, 0, 0, time.Local), 60)
	e.exec(t, `INSERT INTO care_proofs (tenant_id, client_id, month, signed_at, signature_data)
		VALUES ($1,$2,'2026-03-01',now(),$3)`, fx.ID, fx.ClientID, testSignature)

	single := e.pdfText(t, "/api/v1/clients/"+fx.ClientID+"/proof.pdf?month=2026-03", fx.Tokens["office"])
	combined := e.pdfText(t, signedProofsPath+"2026-03", fx.Tokens["office"])

	if strings.TrimSpace(single) == "" || strings.TrimSpace(single) != strings.TrimSpace(combined) {
		t.Fatalf("combined PDF differs from the single proof:\n%s\n---\n%s", combined, single)
	}
}

func TestSignedProofsRefusals(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.newTenant(t)
	march := time.Date(2026, 3, 3, 9, 0, 0, 0, time.Local)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	e.addVisit(t, other, other.ClientID, "completed", march, 60)
	e.exec(t, `INSERT INTO care_proofs (tenant_id, client_id, month, signed_at, signature_data)
		VALUES ($1,$2,'2026-03-01',now(),$3)`, other.ID, other.ClientID, testSignature)

	out := e.expect(t, 404, "GET", signedProofsPath+"2026-03", fx.Tokens["office"], nil)
	if message, _ := out["message"].(string); !strings.Contains(message, "unterschriebenen Leistungsnachweis") {
		t.Fatalf("refusal = %v, want a German message", out)
	}
	e.expect(t, 400, "GET", signedProofsPath+"März", fx.Tokens["office"], nil)
	for _, role := range []string{"client", "field", "teamlead"} {
		e.expect(t, 403, "GET", signedProofsPath+"2026-03", fx.Tokens[role], nil)
	}
}

func TestSignedProofsDownloadIsLogged(t *testing.T) {
	e := newEnv(t)
	fx, _, _ := e.proofMonthFx(t)
	e.pdfText(t, signedProofsPath+"2026-03", fx.Tokens["office"])

	rows := e.accessRows(t, `tenant_id=$1 AND route=$2`, fx.ID, "/api/v1/invoices/billing-run/proofs.pdf")
	if len(rows) != 1 || rows[0].Status != 200 || rows[0].UserID == "" {
		t.Fatalf("access log = %+v, want the download with the person", rows)
	}
}
