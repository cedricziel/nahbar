package api

import (
	"reflect"
	"testing"
)

func feeSettings(list map[string]any) []any { return list["feeCents"].([]any) }

// Story: mahnwesen: Gebühr ändern
func TestDunningFeesEditedByOfficeApplyToNextEscalation(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 10000, 20)

	e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 0})

	out := e.expect(t, 200, "PUT", "/api/v1/dunning/fees", office, map[string]any{"feeCents": []int{250, 750, 1500}})
	if !reflect.DeepEqual(feeSettings(out), []any{250.0, 750.0, 1500.0}) {
		t.Fatalf("saved fees: %v", out)
	}
	list := e.expect(t, 200, "GET", "/api/v1/dunning", office, nil)
	if !reflect.DeepEqual(feeSettings(list), []any{250.0, 750.0, 1500.0}) {
		t.Fatalf("list must report the saved fees: %v", list)
	}
	if item := dunningItem(list, id); item["nextFeeCents"] != 750.0 || item["feesCents"] != 0.0 {
		t.Fatalf("a changed fee must not rewrite earlier levels: %v", item)
	}

	entry := e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 1})
	if entry["feeCents"] != 750.0 {
		t.Fatalf("next escalation must use the new fee: %v", entry)
	}
}

// Story: mahnwesen: Ungültiger Betrag
func TestDunningFeesRejectInvalidValues(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	for name, body := range map[string]any{
		"negative":   map[string]any{"feeCents": []int{0, -1, 1000}},
		"too few":    map[string]any{"feeCents": []int{0, 500}},
		"too many":   map[string]any{"feeCents": []int{0, 500, 1000, 1500}},
		"too large":  map[string]any{"feeCents": []int{0, 500, 100001}},
		"missing":    map[string]any{},
		"not a list": map[string]any{"feeCents": 500},
	} {
		t.Run(name, func(t *testing.T) { e.expect(t, 400, "PUT", "/api/v1/dunning/fees", office, body) })
	}
	list := e.expect(t, 200, "GET", "/api/v1/dunning", office, nil)
	if !reflect.DeepEqual(feeSettings(list), []any{0.0, 500.0, 1000.0}) {
		t.Fatalf("rejected input must leave the defaults: %v", list)
	}
}

// Story: mahnwesen: Andere Rolle
func TestDunningFeesAreOfficeOnly(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	body := map[string]any{"feeCents": []int{100, 200, 300}}
	for _, role := range []string{"pdl", "teamlead", "field", "client"} {
		e.expect(t, 403, "PUT", "/api/v1/dunning/fees", fx.Tokens[role], body)
	}
}

func TestDunningFeesAreTenantScoped(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	e.expect(t, 200, "PUT", "/api/v1/dunning/fees", a.Tokens["office"], map[string]any{"feeCents": []int{100, 200, 300}})
	list := e.expect(t, 200, "GET", "/api/v1/dunning", b.Tokens["office"], nil)
	if !reflect.DeepEqual(feeSettings(list), []any{0.0, 500.0, 1000.0}) {
		t.Fatalf("tenant B sees tenant A's fees: %v", list)
	}
}
