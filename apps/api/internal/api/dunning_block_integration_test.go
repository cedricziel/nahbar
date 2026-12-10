package api

import (
	"encoding/json"
	"strings"
	"testing"
)

const clarification = "Klärung mit der Pflegekasse"

func (e *itEnv) blockInvoice(t *testing.T, token, id string, until string) map[string]any {
	t.Helper()
	body := map[string]any{"reason": clarification}
	if until != "" {
		body["until"] = until
	}
	return e.expect(t, 200, "PUT", "/api/v1/invoices/"+id+"/dunning-block", token, body)
}

// Story: mahnsperre: Rechnung in Klärung mit der Pflegekasse
func TestDunningBlockIsSetAndShownOnTheInvoice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 26200, 20)
	until, _ := e.dayText(t, 30)

	e.blockInvoice(t, office, id, until)

	block, _ := e.expect(t, 200, "GET", "/api/v1/invoices/"+id, office, nil)["dunningBlock"].(map[string]any)
	if block["reason"] != clarification || block["until"] != until || block["active"] != true {
		t.Errorf("dunning block on the invoice: %v", block)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity_id=$2 AND action='dunning_block'`, fx.ID, id); got != "1" {
		t.Errorf("%s audit entries for setting the block, want 1", got)
	}

	cleared := e.expect(t, 200, "DELETE", "/api/v1/invoices/"+id+"/dunning-block", office, nil)
	if _, has := cleared["dunningBlock"]; has {
		t.Errorf("block still on the invoice after lifting it: %v", cleared["dunningBlock"])
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity_id=$2 AND action='dunning_unblock'`, fx.ID, id); got != "1" {
		t.Errorf("%s audit entries for lifting the block, want 1", got)
	}
}

func TestDunningBlockReasonStaysFromTheClient(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	id := e.overdueInvoice(t, fx, "issued", 26200, 20)
	e.blockInvoice(t, fx.Tokens["office"], id, "")

	raw, _ := json.Marshal(e.expect(t, 200, "GET", "/api/v1/invoices/"+id, fx.Tokens["client"], nil))
	if strings.Contains(string(raw), clarification) || strings.Contains(string(raw), "dunningBlock") {
		t.Errorf("the client sees the dunning block: %s", raw)
	}
}

// Story: mahnsperre: Sperre ohne Grund
func TestDunningBlockNeedsAReason(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 26200, 20)
	path := "/api/v1/invoices/" + id + "/dunning-block"

	out := e.expect(t, 422, "PUT", path, office, map[string]any{"reason": "  "})
	if fields, _ := out["fields"].(map[string]any); fields["reason"] != "required" {
		t.Errorf("fields %v, want reason required", out["fields"])
	}
	yesterday, _ := e.dayText(t, -1)
	out = e.expect(t, 422, "PUT", path, office, map[string]any{"reason": clarification, "until": yesterday})
	if fields, _ := out["fields"].(map[string]any); fields["until"] != "past" {
		t.Errorf("fields %v, want until past", out["fields"])
	}
	if _, has := e.expect(t, 200, "GET", "/api/v1/invoices/"+id, office, nil)["dunningBlock"]; has {
		t.Error("a refused request set a block")
	}
	draft := e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end, status)
		VALUES ($1,$2,'2026-04-01','2026-04-30','draft') RETURNING id::text`, fx.ID, fx.ClientID)
	e.expect(t, 409, "PUT", "/api/v1/invoices/"+draft+"/dunning-block", office, map[string]any{"reason": clarification})
}

// Story: mahnsperre: Sperre läuft ab
func TestDunningBlockEndsTheDayAfterItsEndDate(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 26200, 20)
	today, _ := e.dayText(t, 0)
	e.blockInvoice(t, office, id, today)

	if item := dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id); item["dunningBlock"] == nil {
		t.Fatalf("a block ending today is already lifted: %v", item)
	}
	e.exec(t, `UPDATE invoices SET dunning_block_until=CURRENT_DATE - 1 WHERE id=$1`, id)

	if item := dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id); item == nil || item["dunningBlock"] != nil {
		t.Fatalf("the expired block still shows in the dunning list: %v", item)
	}
	e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 0})
}

// Story: mahnsperre: Mahnung trotz Sperre
func TestBlockedInvoiceCannotBeDunned(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 26200, 20)
	until, german := e.dayText(t, 30)
	e.blockInvoice(t, office, id, until)

	out := e.expect(t, 409, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 0})
	msg, _ := out["error"].(string)
	if !strings.Contains(msg, "Für diese Rechnung besteht eine Mahnsperre bis "+german) || strings.Contains(msg, clarification) {
		t.Errorf("refusal %q", msg)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM dunning_entries WHERE invoice_id=$1`, id); got != "0" {
		t.Errorf("%s dunning entries after the refusal, want none", got)
	}
}

// Story: mahnsperre: Mahnliste ohne gesperrte Rechnungen
func TestDunningListFiltersBlockedInvoices(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 26200, 20)
	e.blockInvoice(t, office, id, "")

	for filter, want := range map[string]bool{"": true, "all": true, "yes": true, "no": false} {
		path := "/api/v1/dunning"
		if filter != "" {
			path += "?blocked=" + filter
		}
		item := dunningItem(e.expect(t, 200, "GET", path, office, nil), id)
		if (item != nil) != want {
			t.Errorf("blocked=%q lists the invoice: %v, want %v", filter, item != nil, want)
		}
		if item != nil {
			if block, _ := item["dunningBlock"].(map[string]any); block["active"] != true || block["reason"] != nil {
				t.Errorf("blocked=%q: block %v, want the flag without a reason", filter, item["dunningBlock"])
			}
		}
	}
	e.expect(t, 400, "GET", "/api/v1/dunning?blocked=maybe", office, nil)
}

// Story: mahnsperre: Assistent nennt keinen Grund
func TestAssistantNamesTheBlockButNotTheReason(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 26200, 20)
	e.blockInvoice(t, office, id, "")

	tool := e.mcpJSON(t, office, "list_open_invoices", nil)
	raw, _ := json.Marshal(tool)
	if !strings.Contains(string(raw), `"dunningBlocked":true`) || strings.Contains(string(raw), clarification) {
		t.Errorf("tool output %s", raw)
	}
	reply, _ := json.Marshal(e.chatRules(t, office, "Zeige offene Rechnungen"))
	if !strings.Contains(string(reply), "Gesperrt für die Mahnung") || strings.Contains(string(reply), clarification) {
		t.Errorf("assistant reply %s", reply)
	}
}
