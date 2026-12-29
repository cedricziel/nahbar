package api

import (
	"fmt"
	"net/url"
	"slices"
	"testing"
)

func items(t *testing.T, out map[string]any) []map[string]any {
	t.Helper()
	raw, _ := out["items"].([]any)
	res := make([]map[string]any, 0, len(raw))
	for _, v := range raw {
		res = append(res, v.(map[string]any))
	}
	return res
}

func strs(v any) []string {
	var out []string
	for _, s := range v.([]any) {
		out = append(out, s.(string))
	}
	return out
}

func TestChangeFeedGroupsDataChangesUnderTheirEvent(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID, office, map[string]any{"insuranceNumber": "K987654321"})

	feed := items(t, e.expect(t, 200, "GET", "/api/v1/changes", office, nil))
	top := feed[0]
	if top["kind"] != "event" || top["action"] != "update" || top["entity"] != "client" || top["channel"] != "app" {
		t.Fatalf("newest entry is not the client update event: %v", top)
	}
	grouped := top["changes"].([]any)
	if len(grouped) != 1 {
		t.Fatalf("event carries %d data changes, want 1: %v", len(grouped), top)
	}
	change := grouped[0].(map[string]any)
	if change["entity"] != "client" || change["entityId"] != fx.ClientID || change["op"] != "update" ||
		!slices.Equal(strs(change["changedFields"]), []string{"insurance_number"}) {
		t.Fatalf("grouped change: %v", change)
	}
	for _, entry := range feed {
		if entry["kind"] == "change" && entry["txId"] == top["txId"] {
			t.Fatalf("the grouped change is listed a second time on its own: %v", entry)
		}
	}
}

func TestChangeFeedListsChangesWithoutAnEventOnTheirOwn(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE clients SET notes='von Hand' WHERE id=$1`, fx.ClientID)
	top := items(t, e.expect(t, 200, "GET", "/api/v1/changes", fx.Tokens["pdl"], nil))[0]
	if top["kind"] != "change" || top["channel"] != "system" || top["op"] != "update" || top["version"].(float64) != 2 {
		t.Fatalf("newest entry: %v", top)
	}
}

// Tool calls log their arguments and results, which can be large and repeat
// what the data changes already show; the feed names only the tool.
func TestChangeFeedHidesToolArgumentsAndResults(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	call := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{
		"name": "create_client", "arguments": map[string]any{"firstName": "Ina", "lastName": "Geheimnis", "careLevel": 2, "city": "Neuss"}}}
	e.expect(t, 200, "POST", "/mcp", fx.Tokens["office"], call)

	// The writing tool also leaves its default action tool.create_client, which
	// holds nothing but the tool name; the data changes hang under the call.
	var top map[string]any
	for _, entry := range items(t, e.expect(t, 200, "GET", "/api/v1/changes?channel=mcp", fx.Tokens["office"], nil)) {
		if entry["action"] == "assistant.tool" {
			top = entry
		}
	}
	if top == nil || top["action"] != "assistant.tool" || top["before"].(map[string]any)["tool"] != "create_client" ||
		len(top["before"].(map[string]any)) != 1 || top["after"] != nil {
		t.Fatalf("tool event exposes more than the tool name: %v", top)
	}
	var changed []string
	for _, change := range top["changes"].([]any) {
		changed = append(changed, change.(map[string]any)["entity"].(string))
	}
	slices.Sort(changed)
	if !slices.Equal(changed, []string{"client", "client_care_level"}) {
		t.Fatalf("the created client or its care level is missing under its event: %v", top)
	}
}

func TestChangeFeedFiltersAndPages(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	officeUser := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID)
	for i := 0; i < 5; i++ {
		e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID, office, map[string]any{"notes": fmt.Sprintf("Stand %d", i)})
	}
	e.exec(t, `UPDATE employees SET phone='0211' WHERE id=$1`, fx.EmployeeID)

	count := func(query string) int {
		return len(items(t, e.expect(t, 200, "GET", "/api/v1/changes?"+query, office, nil)))
	}
	if got := count("entity=employee"); got != 2 {
		t.Errorf("entity=employee: %d entries, want creation and update", got)
	}
	if got := count("entityId=" + fx.EmployeeID); got != 2 {
		t.Errorf("entityId of the employee: %d entries, want creation and update", got)
	}
	if got := count("channel=app&entity=client"); got != 5 {
		t.Errorf("channel=app: %d client entries, want the 5 requests", got)
	}
	if got := count("actorUserId=" + officeUser + "&entity=client"); got != 5 {
		t.Errorf("actorUserId: %d entries, want 5", got)
	}
	if got := count("op=create&entity=client"); got != 1 {
		t.Errorf("op=create: %d entries, want the creation", got)
	}
	if got := count("from=2999-01-01"); got != 0 {
		t.Errorf("from in the future: %d entries, want none", got)
	}
	if got := count("to=2000-01-01"); got != 0 {
		t.Errorf("to in the past: %d entries, want none", got)
	}
	if got := count("entity=client&from=2000-01-01&to=2999-12-31"); got != 6 {
		t.Errorf("date range: %d client entries, want 6", got)
	}

	var seen []float64
	cursor := ""
	for page := 0; page < 20; page++ {
		out := e.expect(t, 200, "GET", "/api/v1/changes?limit=3&entity=client"+cursor, office, nil)
		for _, entry := range items(t, out) {
			seen = append(seen, entry["seq"].(float64))
		}
		next, ok := out["nextCursor"].(string)
		if !ok {
			break
		}
		cursor = "&cursor=" + url.QueryEscape(next)
	}
	if len(seen) != 6 {
		t.Fatalf("paging through client entries returned %d, want 6: %v", len(seen), seen)
	}
	for i := 1; i < len(seen); i++ {
		if seen[i] >= seen[i-1] {
			t.Fatalf("entries are not strictly descending by seq: %v", seen)
		}
	}
}

func TestChangeFeedRejectsBadParameters(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	for _, query := range []string{"limit=0", "limit=201", "cursor=abc", "from=gestern", "entityId=nope", "actorUserId=nope", "op=rename", "channel=fax", "entity=Drop%20Table"} {
		if status, _ := e.call(t, "GET", "/api/v1/changes?"+query, fx.Tokens["office"], nil); status != 400 {
			t.Errorf("?%s: status %d, want 400", query, status)
		}
	}
}

func TestChangeFeedAndHistoryAreOfficeAndPDLOnly(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	paths := []string{"/api/v1/changes", "/api/v1/history/client/" + fx.ClientID, "/api/v1/history/client/" + fx.ClientID + "/1"}
	for _, role := range []string{"teamlead", "field", "client"} {
		for _, path := range paths {
			e.expect(t, 403, "GET", path, fx.Tokens[role], nil)
		}
	}
	for _, role := range []string{"office", "pdl"} {
		for _, path := range paths {
			e.expect(t, 200, "GET", path, fx.Tokens[role], nil)
		}
	}
	e.expect(t, 401, "GET", paths[0], "", nil)
}

func TestChangesNeverCrossTenants(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	e.expect(t, 200, "PUT", "/api/v1/clients/"+b.ClientID, b.Tokens["office"], map[string]any{"notes": "geheim"})

	feed := e.expect(t, 200, "GET", "/api/v1/changes?entityId="+b.ClientID, a.Tokens["office"], nil)
	if got := items(t, feed); len(got) != 0 {
		t.Fatalf("tenant A sees %d entries of tenant B's client", len(got))
	}
	for _, path := range []string{"/api/v1/history/client/" + b.ClientID, "/api/v1/history/client/" + b.ClientID + "/1"} {
		e.expect(t, 404, "GET", path, a.Tokens["office"], nil)
	}
}

func TestHistoryListsVersionsAndComparesThem(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := fx.ClientID
	e.expect(t, 200, "PUT", "/api/v1/clients/"+id, office, map[string]any{"notes": "zweite Fassung"})
	e.expect(t, 200, "PUT", "/api/v1/clients/"+id, office, map[string]any{"notes": "dritte Fassung", "careLevel": 4})

	list := e.expect(t, 200, "GET", "/api/v1/history/client/"+id, office, nil)
	versions := list["versions"].([]any)
	if len(versions) != 3 || list["complete"] != true {
		t.Fatalf("history: %v", list)
	}
	newest := versions[0].(map[string]any)
	if newest["version"].(float64) != 3 || newest["op"] != "update" || newest["channel"] != "app" ||
		newest["actorName"] != "office" || !slices.Equal(strs(newest["changedFields"]), []string{"care_level", "notes"}) {
		t.Fatalf("newest version: %v", newest)
	}
	if oldest := versions[2].(map[string]any); oldest["op"] != "create" || oldest["version"].(float64) != 1 {
		t.Fatalf("oldest version: %v", oldest)
	}

	v2 := e.expect(t, 200, "GET", "/api/v1/history/client/"+id+"/2", office, nil)
	if v2["state"].(map[string]any)["notes"] != "zweite Fassung" {
		t.Fatalf("state of version 2: %v", v2)
	}

	cmp := e.expect(t, 200, "GET", "/api/v1/history/client/"+id+"/1?compare=3", office, nil)
	if cmp["from"].(map[string]any)["version"].(float64) != 1 || cmp["to"].(map[string]any)["version"].(float64) != 3 {
		t.Fatalf("compare bounds: %v", cmp)
	}
	diff := map[string][2]any{}
	for _, d := range cmp["differences"].([]any) {
		d := d.(map[string]any)
		diff[d["field"].(string)] = [2]any{d["from"], d["to"]}
	}
	if len(diff) != 2 || diff["notes"] != [2]any{"", "dritte Fassung"} || diff["care_level"][1].(float64) != 4 {
		t.Fatalf("differences between version 1 and 3: %v", diff)
	}
}

func TestHistoryOfDeletedRecordEndsWithDeletion(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	payer := e.scalar(t, `INSERT INTO payers (tenant_id, name, type) VALUES ($1,'Weg','other') RETURNING id::text`, fx.ID)
	e.expect(t, 200, "DELETE", "/api/v1/payers/"+payer, fx.Tokens["office"], nil)

	list := e.expect(t, 200, "GET", "/api/v1/history/payer/"+payer, fx.Tokens["office"], nil)
	versions := list["versions"].([]any)
	if last := versions[0].(map[string]any); last["op"] != "delete" || last["version"].(float64) != 2 {
		t.Fatalf("history of the deleted payer: %v", list)
	}
	deleted := e.expect(t, 200, "GET", "/api/v1/history/payer/"+payer+"/2", fx.Tokens["office"], nil)
	if deleted["state"] != nil || deleted["previousState"].(map[string]any)["name"] != "Weg" {
		t.Fatalf("deleted version: %v", deleted)
	}
}

func TestHistoryAdmitsWhereItStarts(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	// A record from before capture began: its first entry is an update.
	e.exec(t, `DELETE FROM entity_changes WHERE entity_id=$1 AND version=1`, fx.ClientID)
	e.exec(t, `UPDATE clients SET notes='später' WHERE id=$1`, fx.ClientID)
	list := e.expect(t, 200, "GET", "/api/v1/history/client/"+fx.ClientID, fx.Tokens["office"], nil)
	if list["complete"] != false || list["since"] == nil {
		t.Fatalf("history without a creation must say where it starts: %v", list)
	}
}

func TestHistoryRejectsBadPaths(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 400, "GET", "/api/v1/history/client/not-a-uuid", office, nil)
	e.expect(t, 400, "GET", "/api/v1/history/Client%20x/"+fx.ClientID, office, nil)
	e.expect(t, 400, "GET", "/api/v1/history/client/"+fx.ClientID+"/zero", office, nil)
	e.expect(t, 400, "GET", "/api/v1/history/client/"+fx.ClientID+"/1?compare=x", office, nil)
	e.expect(t, 404, "GET", "/api/v1/history/client/"+fx.ClientID+"/9", office, nil)
	e.expect(t, 404, "GET", "/api/v1/history/client/"+fx.ClientID+"/1?compare=9", office, nil)
}

// A tool call writes two business events in one transaction: the event of the
// action and the one of the tool call. The data changes belong to the first of
// them, whatever order the database hands the rows out in.
func TestChangeFeedAttachesTransactionChangesToItsFirstEvent(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	call := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{
		"name": "request_absence", "arguments": map[string]any{"employeeId": fx.EmployeeID, "type": "other", "from": "2031-03-03", "to": "2031-03-04"}}}
	e.expect(t, 200, "POST", "/mcp", office, call)

	tx := e.scalar(t, `SELECT tx_id::text FROM audit_log WHERE tenant_id=$1 AND action='assistant.tool'`, fx.ID)
	first := e.scalar(t, `SELECT min(seq)::text FROM audit_log WHERE tenant_id=$1 AND tx_id=$2::xid8`, fx.ID, tx)
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND tx_id=$2::xid8`, fx.ID, tx); n != "2" {
		t.Fatalf("the tool call wrote %s events, want 2 for this test to mean anything", n)
	}

	for i := 0; i < 20; i++ {
		var owners, others int
		for _, entry := range items(t, e.expect(t, 200, "GET", "/api/v1/changes?channel=mcp", office, nil)) {
			if entry["kind"] != "event" || entry["txId"] != tx {
				continue
			}
			if got := len(entry["changes"].([]any)); got == 0 {
				if entry["changesTotal"].(float64) != 0 {
					t.Fatalf("event without changes reports a total: %v", entry)
				}
				others++
				continue
			}
			if fmt.Sprint(int64(entry["seq"].(float64))) != first {
				t.Fatalf("changes sit under seq %v, want the first event %s", entry["seq"], first)
			}
			owners++
		}
		if owners != 1 || others != 1 {
			t.Fatalf("read %d: %d events carry the changes and %d do not, want 1 and 1", i, owners, others)
		}
	}
}
