//go:build security

package securitytest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// foreignBody builds a valid request body for route r from tenant B's own
// object, so a missing tenant check would make the request succeed.
func foreignBody(r route, b *tenantFx) any {
	obj := b.objects[r.Kind]
	pick := func(keys ...string) map[string]any {
		out := map[string]any{}
		for _, k := range keys {
			if v, ok := obj[k]; ok && v != nil {
				if s, isString := v.(string); isString && len(s) > 10 && strings.Contains(k, "Date") {
					v = s[:10]
				}
				out[k] = v
			}
		}
		return out
	}
	switch r.Method + " " + r.Pattern {
	case "PUT /api/v1/clients/{id}":
		body := pick("firstName", "lastName", "birthDate", "careLevel", "street", "zip", "city", "lat", "lng",
			"phone", "email", "payerId", "billingMode", "assignmentSigned", "budgetCents",
			"verhinderungBudgetCents", "status", "startDate", "endDate", "notes", "contacts")
		body["notes"] = "overwritten by another tenant"
		return body
	case "PUT /api/v1/employees/{id}":
		body := pick("firstName", "lastName", "email", "phone", "employmentType", "weeklyHours", "vacationDays",
			"vacationCarryover", "qualifications", "team", "location", "homeAddress", "homeLat", "homeLng",
			"startDate", "active")
		body["lastName"] = "Overwritten"
		return body
	case "PUT /api/v1/service-types/{id}":
		body := pick("code", "name", "category", "unit", "priceCents", "active")
		body["priceCents"] = 1
		return body
	case "PUT /api/v1/payers/{id}":
		body := pick("name", "type", "ikNumber", "email", "phone", "street", "zip", "city", "active")
		body["name"] = "Overwritten"
		return body
	case "POST /api/v1/clients/{id}/erasure", "POST /api/v1/employees/{id}/erasure":
		// The right confirmation, so only the tenant check stands in the way.
		return map[string]any{"confirmName": fmt.Sprint(obj["firstName"], " ", obj["lastName"])}
	case "POST /api/v1/privacy/chat/messages/{messageId}/delete":
		return map[string]any{"reason": "security probe"}
	case "PATCH /api/v1/chat/rooms/{id}":
		return map[string]any{"name": "Overwritten by another tenant"}
	case "PUT /api/v1/chat/rooms/{id}/mute":
		return map[string]any{"muted": true}
	case "POST /api/v1/chat/rooms/{id}/messages":
		return map[string]any{"id": "0b6f2a4e-6d1f-4b0a-9a52-2f7a9c3e1d10", "text": "security probe"}
	case "POST /api/v1/chat/rooms/{id}/messages/{messageId}/replies":
		return map[string]any{"id": "0b6f2a4e-6d1f-4b0a-9a52-2f7a9c3e1d11", "text": "security probe"}
	case "POST /api/v1/chat/rooms/{id}/messages/{messageId}/reactions":
		return map[string]any{"emoji": "👍"}
	case "POST /api/v1/chat/rooms/{id}/read":
		return map[string]any{"messageId": "0b6f2a4e-6d1f-4b0a-9a52-2f7a9c3e1d10"}
	case "PUT /api/v1/users/{id}/role":
		return map[string]any{"role": roleKeys(obj)[0]}
	case "PUT /api/v1/users/{id}/roles":
		return map[string]any{"roles": roleKeys(obj)}
	case "PUT /api/v1/assignments/{id}":
		body := pick("clientId", "employeeId", "serviceTypeId", "weekday", "startTime", "endTime", "validFrom", "active", "notes")
		body["notes"] = "overwritten by another tenant"
		return body
	case "POST /api/v1/visits/{id}/second-employee", "POST /api/v1/assignments/{id}/second-employee":
		return map[string]any{"employeeId": b.ids["employee"][len(b.ids["employee"])-1]}
	case "POST /api/v1/visits/{id}/substitute":
		return map[string]any{"employeeId": b.ids["employee"][len(b.ids["employee"])-1]}
	case "POST /api/v1/visits/{id}/cancel":
		return map[string]any{"status": "cancelled", "cancelledBy": "client", "reason": "security probe"}
	case "PUT /api/v1/visits/{id}/actual-times":
		end := time.Now().Add(-time.Hour)
		return map[string]any{"actualStart": end.Add(-time.Hour), "actualEnd": end, "reason": "security probe"}
	case "POST /api/v1/trips/{id}/correct":
		return map[string]any{"distanceKm": 999, "reason": "security probe"}
	case "POST /api/v1/invoices/{id}/dunning":
		return map[string]any{"fromLevel": 0, "note": "security probe"}
	case "POST /api/v1/invoices/{id}/cancel", "POST /api/v1/absences/{id}/reject",
		"POST /api/v1/travel-statements/{id}/reject", "POST /api/v1/trips/{id}/discard":
		return map[string]any{"reason": "security probe"}
	}
	if r.Method == "GET" || r.Method == "DELETE" {
		return nil
	}
	return map[string]any{}
}

// snapshot reads every object list of tenant B as B's office user.
func snapshot(t *testing.T, b *tenantFx) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	for kind, path := range listsByKind {
		out[kind] = withoutVolatile(t, kind, b.office().get(t, path).body)
	}
	out["tenant"] = b.office().get(t, "/api/v1/tenant").body
	for _, id := range b.ids["chatMessage"] {
		room, _, _ := strings.Cut(id, "/")
		out["chat "+room] = b.office().get(t, chatMessagesPath(room)).body
	}
	return out
}

// volatileFields move on their own, so they stay out of the comparison: the
// rest of the object must still match.
var volatileFields = map[string][]string{
	"apiKey":     {"lastUsedAt"},
	"oauthGrant": {"lastUsedAt"},
}

func withoutVolatile(t *testing.T, kind string, raw []byte) []byte {
	t.Helper()
	fields := volatileFields[kind]
	if len(fields) == 0 {
		return raw
	}
	var list struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode %s list: %v", kind, err)
	}
	for _, item := range list.Items {
		for _, f := range fields {
			delete(item, f)
		}
	}
	out, err := json.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func assertUnchanged(t *testing.T, before map[string][]byte, b *tenantFx) {
	t.Helper()
	for kind, raw := range snapshot(t, b) {
		if !bytes.Equal(before[kind], raw) {
			t.Errorf("tenant B's %s changed during the cross-tenant probes", kind)
		}
	}
}

// eachDirection runs fn with tenant A probing tenant B and the other way round,
// so a resource family that only one demo tenant has data for is still covered.
func eachDirection(t *testing.T, fn func(t *testing.T, own, foreign *tenantFx)) {
	a, b := tenants(t)
	t.Run("A probes B", func(t *testing.T) { fn(t, a, b) })
	t.Run("B probes A", func(t *testing.T) { fn(t, b, a) })
}

func TestOtherTenantsObjectsAreUnreachableByID(t *testing.T) {
	eachDirection(t, func(t *testing.T, own, foreign *tenantFx) {
		before := snapshot(t, foreign)
		for _, r := range routes {
			if r.Kind == "" {
				continue
			}
			ids := foreign.ids[r.Kind]
			if len(ids) == 0 {
				t.Logf("skip %s %s: the probed tenant has no %s", r.Method, r.Pattern, r.Kind)
				continue
			}
			for _, role := range allRoles {
				s := own.users[role]
				if s == nil || slices.Contains(r.deniedRoles(), role) {
					continue
				}
				path := r.path(ids[0])
				res := s.do(t, r.Method, path, foreignBody(r, foreign))
				if is2xx(res.status) || res.status >= 500 {
					t.Errorf("%s %s as %s: status %d, want 4xx: %s", r.Method, path, role, res.status, res.body)
				}
				if r.Method == "GET" && !denied(res.status) {
					t.Errorf("%s %s as %s: status %d, want 404 or 403", r.Method, path, role, res.status)
				}
				if found := leaks(res.body, foreign); len(found) > 0 {
					t.Errorf("%s %s as %s reveals the other tenant's data: %v", r.Method, path, role, found)
				}
			}
		}
		assertUnchanged(t, before, foreign)
	})
}

// A message of the other tenant is not there under a room of one's own either,
// and its id cannot be taken.
func TestOtherTenantsMessagesAreUnreachableThroughOwnRooms(t *testing.T) {
	eachDirection(t, func(t *testing.T, own, foreign *tenantFx) {
		if len(own.ids["chatMessage"]) == 0 || len(foreign.ids["chatMessage"]) == 0 {
			t.Fatal("the demo tenants have no chat messages")
		}
		before := snapshot(t, foreign)
		room, _, _ := strings.Cut(own.ids["chatMessage"][0], "/")
		_, message, _ := strings.Cut(foreign.ids["chatMessage"][0], "/")
		base := chatMessagesPath(room)
		for _, probe := range []struct {
			method, path string
			body         any
		}{
			{"GET", base + "/" + message + "/replies", nil},
			{"POST", base + "/" + message + "/reactions", map[string]any{"emoji": "👍"}},
			{"DELETE", base + "/" + message, nil},
			{"POST", base, map[string]any{"id": message, "text": "security probe"}},
		} {
			res := own.office().do(t, probe.method, probe.path, probe.body)
			if is2xx(res.status) || res.status >= 500 {
				t.Errorf("%s %s: status %d, want 4xx: %s", probe.method, probe.path, res.status, res.body)
			}
		}
		assertUnchanged(t, before, foreign)
	})
}

// TestListsNeverContainOtherTenantsData calls every list and report endpoint a
// role may use, also filtered by the other tenant's IDs, and scans the answer
// for them.
func TestListsNeverContainOtherTenantsData(t *testing.T) {
	eachDirection(t, func(t *testing.T, own, foreign *tenantFx) {
		filters := []string{""}
		for param, kind := range map[string]string{
			"clientId": "client", "employeeId": "employee", "payerId": "payer", "serviceTypeId": "serviceType",
		} {
			if len(foreign.ids[kind]) > 0 {
				filters = append(filters, param+"="+foreign.ids[kind][0])
			}
		}
		for _, r := range routes {
			if r.Method != "GET" || r.Kind != "" || r.Public {
				continue
			}
			if r.Pattern == "/api/v1/access" {
				continue // its entries hold the ids the caller asked for; see TestAccessLogShowsNothingOfOtherTenants
			}
			for _, role := range allRoles {
				s := own.users[role]
				if s == nil || slices.Contains(r.deniedRoles(), role) {
					continue
				}
				for _, filter := range filters {
					path := r.Pattern
					if filter != "" {
						path += "?" + filter
					}
					res := s.do(t, "GET", path, nil)
					if res.status >= 500 {
						t.Errorf("GET %s as %s: status %d", path, role, res.status)
					}
					if found := leaks(res.body, foreign); len(found) > 0 {
						t.Errorf("GET %s as %s reveals the other tenant's data: %v", path, role, found)
					}
				}
			}
		}
	})
}

// TestAccessLogShowsNothingOfOtherTenants opens a record of the other tenant, so
// its access log holds an entry by one of its users, and looks for entries by
// the other tenant's people in this tenant's access log. An entry of this tenant
// may name the other tenant's ids, because the probes of the other tests asked
// for them; what must never show up is anything the other tenant's people did.
func TestAccessLogShowsNothingOfOtherTenants(t *testing.T) {
	eachDirection(t, func(t *testing.T, own, foreign *tenantFx) {
		client := foreign.first(t, "client")
		foreign.office().get(t, "/api/v1/clients/"+client)
		foreignPeople := append(slices.Clone(foreign.ids["user"]), foreign.ids["apiKey"]...)
		for _, role := range []string{"office", "pdl"} {
			s := own.users[role]
			if s == nil {
				continue
			}
			for _, path := range []string{"/api/v1/access?limit=200", "/api/v1/access?entityId=" + client} {
				res := s.get(t, path)
				for _, item := range res.items(t) {
					for _, key := range []string{"userId", "apiKeyId"} {
						if id, _ := item[key].(string); id != "" && slices.Contains(foreignPeople, id) {
							t.Errorf("%s: GET %s shows an entry by the other tenant's %s %s", role, path, key, id)
						}
					}
				}
				if name := foreign.office().tenantName; name != "" && strings.Contains(string(res.body), name) {
					t.Errorf("%s: GET %s reveals the other tenant's name", role, path)
				}
			}
			history := s.do(t, "GET", "/api/v1/history/client/"+client, nil)
			if !denied(history.status) || strings.Contains(string(history.body), "viewedBy") {
				t.Errorf("%s reads the other tenant's history with its viewers: status %d", role, history.status)
			}
		}
	})
}

// TestWritesCannotReferenceOtherTenantsObjects hands tenant B's IDs to tenant
// A's create endpoints, which must not link A's records to B's objects.
func TestWritesCannotReferenceOtherTenantsObjects(t *testing.T) {
	a, b := tenants(t)
	office := a.office()
	before := snapshot(t, b)
	nextMonday := time.Now().AddDate(0, 0, 8-int(time.Now().Weekday())%7).Format("2006-01-02")
	ownService, ownEmployee, ownClient := a.first(t, "serviceType"), a.first(t, "employee"), a.first(t, "client")
	cases := []struct {
		name, method, path string
		body               map[string]any
	}{
		{"assignment for B's client", "POST", "/api/v1/assignments", map[string]any{
			"clientId": b.first(t, "client"), "employeeId": ownEmployee, "serviceTypeId": ownService,
			"weekday": 7, "startTime": "05:00", "endTime": "05:30", "validFrom": nextMonday, "active": true,
		}},
		{"assignment for B's employee", "POST", "/api/v1/assignments", map[string]any{
			"clientId": ownClient, "employeeId": b.first(t, "employee"), "serviceTypeId": ownService,
			"weekday": 7, "startTime": "05:00", "endTime": "05:30", "validFrom": nextMonday, "active": true,
		}},
		{"assignment with B's service type", "POST", "/api/v1/assignments", map[string]any{
			"clientId": ownClient, "employeeId": ownEmployee, "serviceTypeId": b.first(t, "serviceType"),
			"weekday": 7, "startTime": "05:00", "endTime": "05:30", "validFrom": nextMonday, "active": true,
		}},
		{"absence for B's employee", "POST", "/api/v1/absences", map[string]any{
			"employeeId": b.first(t, "employee"), "type": "vacation", "startDate": nextMonday, "endDate": nextMonday,
		}},
		{"invoice for B's client", "POST", "/api/v1/invoices/generate", map[string]any{
			"clientId": b.first(t, "client"), "periodStart": "2020-01-01", "periodEnd": "2020-01-31",
		}},
		{"travel statement for B's employee", "POST", "/api/v1/travel-statements/generate", map[string]any{
			"employeeId": b.first(t, "employee"), "month": "2020-01",
		}},
		{"client with B's payer", "POST", "/api/v1/clients", map[string]any{
			"firstName": "Security", "lastName": "Probe", "birthDate": "1940-01-01", "careLevel": 2,
			"street": "Teststraße 1", "zip": "40210", "city": "Düsseldorf", "payerId": b.first(t, "payer"),
			"billingMode": "assignment", "status": "active", "startDate": nextMonday,
		}},
		{"client with B's tenant ID", "POST", "/api/v1/clients", map[string]any{
			"tenantId": b.office().tenantID, "firstName": "Security", "lastName": "Probe", "birthDate": "1940-01-01",
			"careLevel": 2, "street": "Teststraße 1", "zip": "40210", "city": "Düsseldorf",
			"billingMode": "private", "status": "active", "startDate": nextMonday,
		}},
		{"invoice preview naming B's payer", "GET", "/api/v1/invoices/billable?clientId=" + ownClient +
			"&periodStart=2020-01-01&periodEnd=2020-01-31&payerId=" + b.first(t, "payer"), nil},
		{"login for B's employee", "POST", "/api/v1/users", map[string]any{
			"email": "security-probe@example.invalid", "role": "field", "employeeId": b.first(t, "employee"),
		}},
		{"login for B's client", "POST", "/api/v1/users", map[string]any{
			"email": "security-probe@example.invalid", "role": "client", "clientId": b.first(t, "client"),
		}},
		{"visit handed to B's employee", "POST", "/api/v1/visits/" + a.first(t, "visit") + "/substitute", map[string]any{
			"employeeId": b.first(t, "employee"),
		}},
	}
	for _, c := range cases {
		res := office.do(t, c.method, c.path, c.body)
		if is2xx(res.status) || res.status >= 500 {
			t.Errorf("%s: status %d, want 4xx: %s", c.name, res.status, res.body)
		}
	}
	assertUnchanged(t, before, b)
}
