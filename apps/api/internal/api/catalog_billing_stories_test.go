package api

import (
	"strings"
	"testing"
)

// auditEntry returns the newest audit row of an action on an entity as "userId before after".
func (e *itEnv) auditEntry(t *testing.T, tenantID, action, entity, entityID string) (userID, before, after string) {
	t.Helper()
	row := e.owner.QueryRow(t.Context(), `SELECT COALESCE(user_id::text,''), COALESCE(before::text,''), COALESCE(after::text,'')
		FROM audit_log WHERE tenant_id=$1 AND action=$2 AND entity=$3 AND entity_id=$4 ORDER BY seq DESC LIMIT 1`,
		tenantID, action, entity, entityID)
	if err := row.Scan(&userID, &before, &after); err != nil {
		t.Fatalf("no %s audit entry for %s %s: %v", action, entity, entityID, err)
	}
	return userID, before, after
}

// Story: mandanten-und-zugriff: Preisänderung nachvollziehen
func TestPriceChangeAuditNamesOldNewPriceAndUser(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "PUT", "/api/v1/service-types/"+fx.ServiceID, office, map[string]any{
		"code": "EB", "name": "Einzelbetreuung", "category": "einzelbetreuung", "unit": "hour", "priceCents": 3600, "active": true})

	user, before, after := e.auditEntry(t, fx.ID, "update", "service_type", fx.ServiceID)
	if want := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID); user != want {
		t.Fatalf("audit entry by %q, want the acting office user %s", user, want)
	}
	if !strings.Contains(before, `"priceCents": 3000`) || !strings.Contains(after, `"priceCents": 3600`) {
		t.Fatalf("audit entry holds before %s / after %s, want the old 3000 and the new 3600", before, after)
	}
}

// Story: mandanten-und-zugriff: Rechnung stornieren
func TestCancelInvoiceIsAuditedWithReasonAndUser(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
	e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/cancel", office, map[string]string{"reason": "falsche Leistungsart"})

	user, _, after := e.auditEntry(t, fx.ID, "cancel", "invoice", id)
	if want := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID); user != want {
		t.Fatalf("cancel logged for user %q, want %s", user, want)
	}
	if !strings.Contains(after, "falsche Leistungsart") {
		t.Fatalf("cancel audit entry %s does not carry the reason", after)
	}
}

// Story: leistungsplanung: Neue Leistungsart anlegen
func TestNewServiceTypeIsSelectableForPlanningAndBilling(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]

	created := e.expect(t, 201, "POST", "/api/v1/service-types", office, map[string]any{
		"code": "EZ", "name": "Einzelbetreuung Plus", "category": "einzelbetreuung", "unit": "hour", "priceCents": 3500, "active": true})
	id := created["id"].(string)

	listed := false
	for _, raw := range e.expect(t, 200, "GET", "/api/v1/service-types", office, nil)["items"].([]any) {
		if row := raw.(map[string]any); row["id"] == id {
			listed = row["priceCents"] == 3500.0
		}
	}
	if !listed {
		t.Fatal("the new service type is not listed with 35,00 €")
	}
	e.expect(t, 201, "POST", "/api/v1/assignments", office, map[string]any{
		"clientId": fx.ClientID, "employeeId": fx.EmployeeID, "serviceTypeId": id,
		"weekday": 1, "startTime": "09:00", "endTime": "10:00", "validFrom": "2030-01-01", "active": true})

	e.exec(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end,
			actual_start, actual_end, status, price_cents, signature_data)
		VALUES ($1,$2,$3,$4,$5,$5::timestamptz + interval '1 hour',$5,$5::timestamptz + interval '1 hour','completed',3500,$6)`,
		fx.ID, fx.ClientID, fx.EmployeeID, id, march, testSignature)
	inv := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))
	if inv["totalCents"] != 3500.0 {
		t.Fatalf("invoice %v, want 35,00 € for the new service type", inv)
	}
}

// Story: leistungsplanung: Rechnung nach Preisänderung
func TestInvoiceKeepsThePriceThatAppliedAtTheTime(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60) // booked at 30,00 €

	e.expect(t, 200, "PUT", "/api/v1/service-types/"+fx.ServiceID, office, map[string]any{
		"code": "EB", "name": "Einzelbetreuung", "category": "einzelbetreuung", "unit": "hour",
		"priceCents": 4000, "validFrom": "2026-04-01", "active": true})

	inv := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))
	lines := e.expect(t, 200, "GET", "/api/v1/invoices/"+inv["id"].(string), office, nil)["lines"].([]any)
	if inv["totalCents"] != 3000.0 || len(lines) != 1 || lines[0].(map[string]any)["unitPriceCents"] != 3000.0 {
		t.Fatalf("march invoice %v lines %v, want the price of 30,00 € valid at the time", inv["totalCents"], lines)
	}
}
