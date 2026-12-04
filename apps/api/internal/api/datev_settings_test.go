package api

import (
	"maps"
	"testing"
)

func TestDATEVSettingsDefaultsAndValidation(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	got := e.expect(t, 200, "GET", "/api/v1/invoices/export/settings", fx.Tokens["pdl"], nil)
	if got["consultantNumber"] != 1001.0 || got["clientNumber"] != 1.0 ||
		got["revenueAccount"] != 8100.0 || got["debtorAccount"] != 10000.0 {
		t.Fatalf("unexpected defaults: %v", got)
	}
	valid := map[string]int{"consultantNumber": 1001, "clientNumber": 1, "revenueAccount": 4100, "debtorAccount": 10000}
	e.expect(t, 403, "PUT", "/api/v1/invoices/export/settings", fx.Tokens["pdl"], valid)
	for field, bad := range map[string]int{"consultantNumber": 1000, "clientNumber": 0, "revenueAccount": 999, "debtorAccount": 9999} {
		body := maps.Clone(valid)
		body[field] = bad
		e.expect(t, 400, "PUT", "/api/v1/invoices/export/settings", fx.Tokens["office"], body)
	}
}
