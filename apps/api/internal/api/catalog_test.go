package api

import (
	"context"
	"testing"
	"time"
)

// mdAssign books a weekly assignment for a fresh client and employee so that
// visits referencing the service type exist.
func mdAssign(t *testing.T, e *mdEnv, serviceID string, weekday int, start, end string) {
	t.Helper()
	emp := e.do("POST", "/api/v1/employees", mdOffice, mdEmployeePayload()).want(t, 201)
	client := e.do("POST", "/api/v1/clients", mdOffice, mdClientPayload(e.fx.PayerID)).want(t, 201)
	mdAssignTo(t, e, client.Body["id"].(string), emp.Body["id"].(string), serviceID, weekday, start, end)
}

func mdAssignTo(t *testing.T, e *mdEnv, clientID, employeeID, serviceID string, weekday int, start, end string) {
	t.Helper()
	e.do("POST", "/api/v1/assignments", mdOffice, map[string]any{
		"clientId": clientID, "employeeId": employeeID, "serviceTypeId": serviceID,
		"weekday": weekday, "startTime": start, "endTime": end,
		"validFrom": truncateDay(time.Now()).AddDate(0, 0, -14).Format("2006-01-02"), "active": true,
	}).want(t, 201)
}

// Story: leistungsplanung: Doppelter Code
func TestServiceTypeCRUD(t *testing.T) {
	e := newMDEnv(t)
	code := mdUnique("T")
	created := e.do("POST", "/api/v1/service-types", mdOffice, mdServicePayload(code, 3500)).want(t, 201)
	id := created.Body["id"].(string)
	if created.Body["priceCents"].(float64) != 3500 || created.Body["code"] != code {
		t.Fatalf("created: %v", created.Body)
	}

	e.do("POST", "/api/v1/service-types", mdOffice, mdServicePayload(code, 3600)).want(t, 409).field(t, "code")
	e.do("POST", "/api/v1/service-types", mdField, mdServicePayload(mdUnique("F"), 3500)).want(t, 403)
	e.do("POST", "/api/v1/service-types", mdPDL, mdServicePayload(mdUnique("P"), 3500)).want(t, 201)

	bad := mdServicePayload("", -1)
	bad["category"] = "unbekannt"
	resp := e.do("POST", "/api/v1/service-types", mdOffice, bad).want(t, 422)
	for _, f := range []string{"code", "priceCents", "category"} {
		resp.field(t, f)
	}

	// Another tenant may reuse the code but cannot touch the record.
	e.do("POST", "/api/v1/service-types", mdOtherTeam, mdServicePayload(code, 4000)).want(t, 201)
	e.do("PUT", "/api/v1/service-types/"+id, mdOtherTeam, mdServicePayload(code, 1)).want(t, 404)
	e.do("DELETE", "/api/v1/service-types/"+id, mdOtherTeam, nil).want(t, 404)
	e.do("PUT", "/api/v1/service-types/"+id, mdField, mdServicePayload(code, 1)).want(t, 403)
	e.do("DELETE", "/api/v1/service-types/"+id, mdField, nil).want(t, 403)

	other := e.do("POST", "/api/v1/service-types", mdOffice, mdServicePayload(mdUnique("D"), 3000)).want(t, 201)
	e.do("PUT", "/api/v1/service-types/"+other.Body["id"].(string), mdOffice, mdServicePayload(code, 3000)).want(t, 409).field(t, "code")

	renamed := mdServicePayload(code, 3500)
	renamed["name"] = "Umbenannt"
	if got := e.do("PUT", "/api/v1/service-types/"+id, mdOffice, renamed).want(t, 200); got.Body["name"] != "Umbenannt" {
		t.Fatalf("rename: %v", got.Body)
	}
	e.do("PUT", "/api/v1/service-types/not-a-uuid", mdOffice, renamed).want(t, 404)

	if got := e.do("DELETE", "/api/v1/service-types/"+id, mdOffice, nil).want(t, 200); got.Body["result"] != "deleted" {
		t.Fatalf("delete: %v", got.Body)
	}
	for _, item := range e.do("GET", "/api/v1/service-types", mdOffice, nil).want(t, 200).Body["items"].([]any) {
		if item.(map[string]any)["id"] == id {
			t.Fatal("unreferenced service type was not deleted")
		}
	}
}

func TestServiceTypeDeactivatedWhenReferenced(t *testing.T) {
	e := newMDEnv(t)
	svc := e.do("POST", "/api/v1/service-types", mdOffice, mdServicePayload(mdUnique("R"), 3000)).want(t, 201)
	id := svc.Body["id"].(string)
	weekday := int(time.Now().Weekday())
	if weekday == 0 {
		weekday = 7
	}
	mdAssign(t, e, id, weekday, "08:00", "09:00")

	resp := e.do("DELETE", "/api/v1/service-types/"+id, mdOffice, nil).want(t, 200)
	if resp.Body["result"] != "deactivated" {
		t.Fatalf("referenced service type: %v", resp.Body)
	}
	var active bool
	if err := e.owner.QueryRow(context.Background(), `SELECT active FROM service_types WHERE id=$1`, id).Scan(&active); err != nil || active {
		t.Fatalf("active=%v err=%v", active, err)
	}
}

// Story: leistungsplanung: Preis erhöhen
func TestServiceTypePriceVersioningAndSnapshot(t *testing.T) {
	e := newMDEnv(t)
	code := mdUnique("V")
	svc := e.do("POST", "/api/v1/service-types", mdOffice, mdServicePayload(code, 3000)).want(t, 201)
	svcID := svc.Body["id"].(string)

	emp := e.do("POST", "/api/v1/employees", mdOffice, mdEmployeePayload()).want(t, 201)
	client := e.do("POST", "/api/v1/clients", mdOffice, mdClientPayload(e.fx.PayerID)).want(t, 201)
	assign := func(weekday int, start, end string) {
		mdAssignTo(t, e, client.Body["id"].(string), emp.Body["id"].(string), svcID, weekday, start, end)
	}

	today := truncateDay(time.Now())
	weekday := int(today.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	assign(weekday, "08:00", "10:00")

	// A price change effective in ten days leaves the current price untouched.
	changeDay := today.AddDate(0, 0, 10)
	raised := mdServicePayload(code, 3600)
	raised["validFrom"] = changeDay.Format("2006-01-02")
	updated := e.do("PUT", "/api/v1/service-types/"+svcID, mdOffice, raised).want(t, 200)
	if updated.Body["priceCents"].(float64) != 3000 || updated.Body["nextPriceCents"].(float64) != 3600 || updated.Body["nextValidFrom"] != changeDay.Format("2006-01-02") {
		t.Fatalf("future price: %v", updated.Body)
	}
	var versions int
	if err := e.owner.QueryRow(context.Background(), `SELECT count(*) FROM service_price_versions WHERE service_type_id=$1`, svcID).Scan(&versions); err != nil || versions != 2 {
		t.Fatalf("versions=%d err=%v", versions, err)
	}

	assertPrices := func(label string, expect func(day time.Time) int) {
		t.Helper()
		rows, err := e.owner.Query(context.Background(), `SELECT planned_start::date, price_cents FROM visits WHERE service_type_id=$1`, svcID)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		n := 0
		for rows.Next() {
			var day time.Time
			var price int
			if err := rows.Scan(&day, &price); err != nil {
				t.Fatal(err)
			}
			n++
			if want := expect(day); price != want {
				t.Fatalf("%s: visit on %s costs %d, want %d", label, day.Format("2006-01-02"), price, want)
			}
		}
		if n == 0 {
			t.Fatalf("%s: no visits", label)
		}
	}
	// Existing visits keep the price they were booked with.
	assertPrices("snapshot", func(time.Time) int { return 3000 })

	// New visits use the version valid on their own date.
	other := (weekday % 7) + 1
	assign(other, "11:00", "12:00")
	var sawOld, sawNew bool
	assertPrices("versioned", func(day time.Time) int {
		if int(day.Weekday()) != other%7 {
			return 3000
		}
		if day.Before(changeDay) {
			sawOld = true
			return 3000
		}
		sawNew = true
		return 3600
	})
	if !sawOld || !sawNew {
		t.Fatalf("expected visits on both sides of the price change (old=%v new=%v)", sawOld, sawNew)
	}

	asOf := e.do("GET", "/api/v1/service-types?asOf="+changeDay.Format("2006-01-02"), mdOffice, nil).want(t, 200)
	found := false
	for _, item := range asOf.Body["items"].([]any) {
		if row := item.(map[string]any); row["id"] == svcID {
			found = true
			if row["priceCents"].(float64) != 3600 {
				t.Fatalf("asOf price: %v", row)
			}
		}
	}
	if !found {
		t.Fatal("service type missing from asOf listing")
	}

	// Saving the same price again adds no version; the audit log holds old and new price.
	e.do("PUT", "/api/v1/service-types/"+svcID, mdOffice, raised).want(t, 200)
	if err := e.owner.QueryRow(context.Background(), `SELECT count(*) FROM service_price_versions WHERE service_type_id=$1`, svcID).Scan(&versions); err != nil || versions != 2 {
		t.Fatalf("versions after no-op=%d err=%v", versions, err)
	}
	var audits int
	if err := e.owner.QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE entity='service_type' AND entity_id=$1 AND action='update' AND before->>'priceCents'='3000' AND after->>'priceCents'='3600'`, svcID).Scan(&audits); err != nil || audits == 0 {
		t.Fatalf("price audit entries=%d err=%v", audits, err)
	}
}

func TestPayerCRUD(t *testing.T) {
	e := newMDEnv(t)
	payload := map[string]any{"name": mdUnique("Kasse"), "type": "pflegekasse", "ikNumber": "108018007", "email": "abrechnung@kasse.example", "phone": "0211 1", "street": "Hauptstr. 1", "zip": "40210", "city": "Düsseldorf", "active": true}
	created := e.do("POST", "/api/v1/payers", mdPDL, payload).want(t, 201)
	id := created.Body["id"].(string)
	if created.Body["ikNumber"] != "108018007" || created.Body["active"] != true {
		t.Fatalf("created: %v", created.Body)
	}

	e.do("POST", "/api/v1/payers", mdField, payload).want(t, 403)
	e.do("PUT", "/api/v1/payers/"+id, mdField, payload).want(t, 403)
	e.do("DELETE", "/api/v1/payers/"+id, mdField, nil).want(t, 403)

	bad := map[string]any{"name": "", "type": "nope", "ikNumber": "12", "email": "kaputt"}
	resp := e.do("POST", "/api/v1/payers", mdOffice, bad).want(t, 422)
	for _, f := range []string{"name", "type", "ikNumber", "email"} {
		resp.field(t, f)
	}

	payload["name"] = "Geändert"
	if got := e.do("PUT", "/api/v1/payers/"+id, mdOffice, payload).want(t, 200); got.Body["name"] != "Geändert" {
		t.Fatalf("update: %v", got.Body)
	}

	// Tenant isolation.
	e.do("PUT", "/api/v1/payers/"+id, mdOtherTeam, payload).want(t, 404)
	e.do("DELETE", "/api/v1/payers/"+id, mdOtherTeam, nil).want(t, 404)
	for _, item := range e.do("GET", "/api/v1/payers", mdOtherTeam, nil).want(t, 200).Body["items"].([]any) {
		if item.(map[string]any)["id"] == id {
			t.Fatal("payer leaked into another tenant")
		}
	}
	e.do("POST", "/api/v1/clients", mdOtherTeam, mdClientPayload(id)).want(t, 422).field(t, "payerId")

	// Referenced payers can only be deactivated, unreferenced ones are removed.
	client := e.do("POST", "/api/v1/clients", mdOffice, mdClientPayload(id)).want(t, 201)
	e.do("DELETE", "/api/v1/payers/"+id, mdOffice, nil).want(t, 409)
	payload["active"] = false
	e.do("PUT", "/api/v1/payers/"+id, mdOffice, payload).want(t, 200)
	e.do("POST", "/api/v1/clients", mdOffice, mdClientPayload(id)).want(t, 422).field(t, "payerId")
	if got := e.do("GET", "/api/v1/clients/"+client.Body["id"].(string), mdOffice, nil).want(t, 200); got.Body["payerId"] != id {
		t.Fatalf("client lost its payer: %v", got.Body)
	}

	free := e.do("POST", "/api/v1/payers", mdOffice, map[string]any{"name": mdUnique("Frei"), "type": "self_payer"}).want(t, 201)
	if got := e.do("DELETE", "/api/v1/payers/"+free.Body["id"].(string), mdOffice, nil).want(t, 200); got.Body["result"] != "deleted" {
		t.Fatalf("unreferenced payer: %v", got.Body)
	}
}

func TestServiceTypeCreatedPriceSurvivesBackdatedChange(t *testing.T) {
	e := newMDEnv(t)
	code := mdUnique("B")
	day := func(offset int) string { return truncateDay(time.Now()).AddDate(0, 0, offset).Format(dayLayout) }
	created := mdServicePayload(code, 3000)
	created["validFrom"] = day(-3)
	svcID := e.do("POST", "/api/v1/service-types", mdOffice, created).want(t, 201).Body["id"].(string)

	raised := mdServicePayload(code, 3600)
	raised["validFrom"] = day(-1)
	e.do("PUT", "/api/v1/service-types/"+svcID, mdOffice, raised).want(t, 200)

	// Before the oldest version, even before any date the API stamps itself, the original price applies.
	for _, asOf := range []string{day(-5), "1999-12-31"} {
		found := false
		for _, item := range e.do("GET", "/api/v1/service-types?asOf="+asOf, mdOffice, nil).want(t, 200).Body["items"].([]any) {
			if row := item.(map[string]any); row["id"] == svcID {
				found = true
				if row["priceCents"].(float64) != 3000 {
					t.Fatalf("price as of %s is %v, want 3000", asOf, row["priceCents"])
				}
			}
		}
		if !found {
			t.Fatalf("service type missing from the %s listing", asOf)
		}
	}
}
