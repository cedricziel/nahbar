package api

import "testing"

// Story: chat: Keine Frist eingestellt
func TestChatRetentionIsSetByWhoeverSetsTheRetentionPeriods(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/tenant/retention/chat"
	if got := e.expect(t, 200, "GET", "/api/v1/tenant", office, nil); got["chatRetentionMonths"] != nil {
		t.Errorf("a new tenant keeps messages for %v months, want indefinitely", got["chatRetentionMonths"])
	}
	for _, months := range []any{0, -1, 361} {
		e.expect(t, 422, "PUT", path, office, map[string]any{"months": months})
	}
	e.expect(t, 400, "PUT", path, office, map[string]any{})
	e.expect(t, 403, "PUT", path, fx.Tokens["pdl"], map[string]any{"months": 12})

	if got := e.expect(t, 200, "PUT", path, office, map[string]any{"months": 12}); got["chatRetentionMonths"] != float64(12) {
		t.Errorf("saved %v", got["chatRetentionMonths"])
	}
	// The other periods keep theirs, and the form for them leaves this one.
	e.expect(t, 200, "PUT", "/api/v1/tenant/retention", office, map[string]int{"careRecordRetentionYears": 3, "billingRecordRetentionYears": 8})
	if got := e.expect(t, 200, "GET", "/api/v1/tenant", office, nil); got["chatRetentionMonths"] != float64(12) {
		t.Errorf("after saving the other periods: %v", got["chatRetentionMonths"])
	}
	if got := e.expect(t, 200, "PUT", path, office, map[string]any{"months": nil}); got["chatRetentionMonths"] != nil {
		t.Errorf("indefinitely again: %v", got["chatRetentionMonths"])
	}
	// The setting stays with the module off.
	e.expect(t, 200, "PUT", "/api/v1/modules/chat", office, map[string]any{"enabled": false})
	e.expect(t, 200, "PUT", path, office, map[string]any{"months": 6})
}
