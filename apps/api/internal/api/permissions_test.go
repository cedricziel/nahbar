package api

import (
	"slices"
	"testing"
)

// legacyRoute is one row of the router as it stood with requireRoles: who the
// router let through (nil: every authenticated role) and the permission that
// replaces that list ("" for routes the router never restricted).
type legacyRoute struct {
	Method, Pattern string
	Roles           []string
	Permission      string
}

var (
	officeOnly        = []string{"office"}
	officePDL         = []string{"office", "pdl"}
	officePDLClient   = []string{"office", "pdl", "client"}
	officePDLTeamlead = []string{"office", "pdl", "teamlead"}
	staffRolesBefore  = []string{"office", "pdl", "teamlead", "field"}
	legacyRoles       = []string{"office", "pdl", "teamlead", "field", "client"}
)

// legacyRoutes is the route table of server.go before permissions replaced
// requireRoles. The paths are relative to /api/v1 except /mcp.
var legacyRoutes = []legacyRoute{
	{"POST", "/mcp", nil, ""},
	{"GET", "/me", nil, ""},
	{"GET", "/notices", nil, ""},
	{"POST", "/notices/{id}/read", nil, ""},
	{"POST", "/auth/password", nil, ""},
	{"GET", "/assistant/capabilities", nil, ""},
	{"POST", "/assistant/chat", nil, ""},
	{"POST", "/assistant/confirm", nil, ""},

	{"GET", "/users", officePDLTeamlead, "zugaenge.verwalten"},
	{"POST", "/users", officePDLTeamlead, "zugaenge.verwalten"},
	{"POST", "/users/{id}/block", officePDLTeamlead, "zugaenge.verwalten"},
	{"POST", "/users/{id}/unblock", officePDLTeamlead, "zugaenge.verwalten"},
	{"PUT", "/users/{id}/role", officePDLTeamlead, "zugaenge.verwalten"},
	{"PUT", "/users/{id}/roles", officePDLTeamlead, "zugaenge.verwalten"},
	{"POST", "/users/{id}/password-reset", officePDLTeamlead, "zugaenge.verwalten"},
	{"POST", "/users/{id}/invitation", officePDLTeamlead, "zugaenge.verwalten"},
	{"GET", "/users/{id}/devices", officePDLTeamlead, "zugaenge.verwalten"},
	{"POST", "/users/{id}/devices/{deviceId}/approve", officePDLTeamlead, "zugaenge.verwalten"},
	{"POST", "/users/{id}/devices/{deviceId}/reject", officePDLTeamlead, "zugaenge.verwalten"},
	{"DELETE", "/users/{id}/devices/{deviceId}", officePDLTeamlead, "zugaenge.verwalten"},
	{"GET", "/device-requests", officePDLTeamlead, "zugaenge.verwalten"},
	// The router lets teamlead through; tenantWideAccess turns the team scope away.
	{"GET", "/api-keys", officePDLTeamlead, "zugaenge.verwalten"},
	{"POST", "/api-keys", officePDLTeamlead, "zugaenge.verwalten"},
	{"DELETE", "/api-keys/{id}", officePDLTeamlead, "zugaenge.verwalten"},
	{"GET", "/oauth/grants", nil, ""},
	{"DELETE", "/oauth/grants/{id}", nil, ""},

	{"GET", "/changes", officePDL, "aenderungen.lesen"},
	{"GET", "/access", officePDL, "aenderungen.lesen"},
	{"GET", "/history/{entity}/{id}", officePDL, "aenderungen.lesen"},
	{"GET", "/history/{entity}/{id}/{version}", officePDL, "aenderungen.lesen"},

	{"GET", "/dashboard", staffRolesBefore, "uebersicht.lesen"},

	{"GET", "/clients", nil, ""},
	{"POST", "/clients", officePDL, "klienten.bearbeiten"},
	{"POST", "/postcodes/lookup", officePDL, "klienten.bearbeiten"},
	{"POST", "/import/clients/preview", officePDL, "klienten.bearbeiten"},
	{"POST", "/import/clients", officePDL, "klienten.bearbeiten"},
	{"POST", "/import/payers/preview", officePDL, "kataloge.bearbeiten"},
	{"POST", "/import/payers", officePDL, "kataloge.bearbeiten"},
	{"GET", "/import/presets", nil, ""},
	{"POST", "/import/presets", nil, ""},
	{"DELETE", "/import/presets/{id}", nil, ""},
	{"GET", "/clients/{id}", nil, ""},
	{"PUT", "/clients/{id}", officePDL, "klienten.bearbeiten"},
	{"GET", "/clients/{id}/care-levels", []string{"office", "pdl", "teamlead", "client"}, "klienten.lesen"},
	{"POST", "/clients/{id}/care-levels", officePDL, "klienten.bearbeiten"},
	{"PUT", "/clients/{id}/care-levels/{entryId}", officePDL, "klienten.bearbeiten"},
	{"DELETE", "/clients/{id}/care-levels/{entryId}", officePDL, "klienten.bearbeiten"},
	{"PUT", "/clients/{id}/assignment-defaults", officePDL, "klienten.bearbeiten"},
	{"GET", "/clients/{id}/proof.pdf", officePDLClient, "leistungsnachweise.lesen"},
	{"GET", "/clients/{id}/budget-account", []string{"office", "pdl", "teamlead", "client"}, "klienten.lesen"},
	{"GET", "/clients/{id}/contract-end", officePDL, "klienten.bearbeiten"},
	{"GET", "/clients/{id}/documents", officePDL, "kundendokumente.lesen"},
	{"POST", "/clients/{id}/documents", officePDL, "kundendokumente.hochladen"},
	{"GET", "/clients/{id}/documents/{documentId}", officePDL, "kundendokumente.lesen"},
	{"GET", "/clients/{id}/photo", nil, ""},
	{"PUT", "/clients/{id}/photo", officePDL, "kundendokumente.hochladen"},
	{"DELETE", "/clients/{id}/photo", officePDL, "kundendokumente.hochladen"},
	{"GET", "/clients/{id}/export", officePDL, "datenschutz.verwalten"},
	{"GET", "/clients/{id}/erasure", officePDL, "datenschutz.verwalten"},
	{"POST", "/clients/{id}/erasure", officePDL, "datenschutz.verwalten"},

	{"GET", "/employees", nil, ""},
	{"POST", "/employees", officePDL, "mitarbeitende.bearbeiten"},
	{"POST", "/import/employees/preview", officePDL, "mitarbeitende.bearbeiten"},
	{"POST", "/import/employees", officePDL, "mitarbeitende.bearbeiten"},
	{"GET", "/employees/{id}", nil, ""},
	{"PUT", "/employees/{id}", officePDL, "mitarbeitende.bearbeiten"},
	{"POST", "/employees/{id}/contract-decision", officePDL, "mitarbeitende.bearbeiten"},
	{"GET", "/contract-decisions/open", officePDL, "mitarbeitende.bearbeiten"},
	{"GET", "/employees/{id}/documents", officePDL, "personalakte.lesen"},
	{"POST", "/employees/{id}/documents", officeOnly, "personalakte.bearbeiten"},
	{"GET", "/employees/{id}/documents/{documentId}", officePDL, "personalakte.lesen"},
	{"PUT", "/employees/{id}/documents/{documentId}", officeOnly, "personalakte.bearbeiten"},
	{"DELETE", "/employees/{id}/documents/{documentId}", officeOnly, "personalakte.bearbeiten"},
	{"GET", "/employees/personnel-sheets.csv", officeOnly, "personalbogen.exportieren"},
	{"GET", "/employees/{id}/personnel-sheet.pdf", officeOnly, "personalbogen.exportieren"},
	{"GET", "/employees/{id}/wages", officePDLTeamlead, "verguetung.lesen"},
	{"POST", "/employees/{id}/wages", officeOnly, "verguetung.bearbeiten"},
	{"DELETE", "/employees/{id}/wages/{wageId}", officeOnly, "verguetung.bearbeiten"},
	{"GET", "/employees/{id}/export", officePDL, "datenschutz.verwalten"},
	{"GET", "/employees/{id}/erasure", officePDL, "datenschutz.verwalten"},
	{"POST", "/employees/{id}/erasure", officePDL, "datenschutz.verwalten"},

	{"GET", "/service-types", nil, ""},
	{"POST", "/service-types", officePDL, "kataloge.bearbeiten"},
	{"PUT", "/service-types/{id}", officePDL, "kataloge.bearbeiten"},
	{"DELETE", "/service-types/{id}", officePDL, "kataloge.bearbeiten"},
	{"GET", "/payers", nil, ""},
	{"GET", "/payers/{id}", []string{"office", "pdl", "teamlead", "client"}, "klienten.lesen"},
	{"POST", "/payers", officePDL, "kataloge.bearbeiten"},
	{"PUT", "/payers/{id}", officePDL, "kataloge.bearbeiten"},
	{"DELETE", "/payers/{id}", officePDL, "kataloge.bearbeiten"},
	{"GET", "/tenant", nil, ""},
	{"PUT", "/tenant", officeOnly, "mandant.verwalten"},
	{"PUT", "/tenant/retention", officeOnly, "mandant.verwalten"},
	{"GET", "/tenant/client-numbers", officeOnly, "mandant.verwalten"},
	{"PUT", "/tenant/client-numbers", officeOnly, "mandant.verwalten"},
	{"PUT", "/tenant/profile", officeOnly, "mandant.verwalten"},
	{"PUT", "/tenant/device-approval", officeOnly, "mandant.verwalten"},
	{"PUT", "/tenant/full-time-hours", officeOnly, "mandant.verwalten"},
	{"PUT", "/tenant/vacation-carryover-cutoff", officeOnly, "mandant.verwalten"},
	{"GET", "/tenant/document-intervals", officeOnly, "mandant.verwalten"},
	{"PUT", "/tenant/document-intervals", officeOnly, "mandant.verwalten"},
	{"GET", "/modules", nil, ""},
	{"PUT", "/modules/{key}", officeOnly, "module.verwalten"},
	{"GET", "/permissions", nil, ""},
	// The handler admits zugaenge.verwalten or rollen.verwalten.
	{"GET", "/roles", nil, ""},
	{"POST", "/roles", officeOnly, "rollen.verwalten"},
	{"PUT", "/roles/{key}", officeOnly, "rollen.verwalten"},
	{"DELETE", "/roles/{key}", officeOnly, "rollen.verwalten"},

	{"GET", "/webhooks", officeOnly, "webhooks.verwalten"},
	{"POST", "/webhooks", officeOnly, "webhooks.verwalten"},
	{"GET", "/webhooks/event-types", officeOnly, "webhooks.verwalten"},
	{"GET", "/webhooks/{id}", officeOnly, "webhooks.verwalten"},
	{"PATCH", "/webhooks/{id}", officeOnly, "webhooks.verwalten"},
	{"DELETE", "/webhooks/{id}", officeOnly, "webhooks.verwalten"},
	{"POST", "/webhooks/{id}/rotate-secret", officeOnly, "webhooks.verwalten"},
	{"POST", "/webhooks/{id}/test", officeOnly, "webhooks.verwalten"},
	{"GET", "/webhooks/{id}/deliveries", officeOnly, "webhooks.verwalten"},
	{"POST", "/webhooks/{id}/deliveries/{deliveryId}/retry", officeOnly, "webhooks.verwalten"},

	{"GET", "/chat/rooms", staffRolesBefore, "chat.nutzen"},
	{"POST", "/chat/rooms", officePDLTeamlead, "chatraeume.verwalten"},
	{"PATCH", "/chat/rooms/{id}", officePDLTeamlead, "chatraeume.verwalten"},
	{"POST", "/chat/rooms/{id}/takeover", officePDLTeamlead, "chatraeume.verwalten"},
	{"POST", "/chat/rooms/{id}/archive", officePDLTeamlead, "chatraeume.verwalten"},
	{"PUT", "/chat/rooms/{id}/mute", staffRolesBefore, "chat.nutzen"},
	{"GET", "/chat/rooms/{id}/members", staffRolesBefore, "chat.nutzen"},
	{"GET", "/chat/rooms/{id}/messages", staffRolesBefore, "chat.nutzen"},
	{"POST", "/chat/rooms/{id}/messages", staffRolesBefore, "chat.nutzen"},
	{"GET", "/chat/rooms/{id}/messages/{messageId}/replies", staffRolesBefore, "chat.nutzen"},
	{"POST", "/chat/rooms/{id}/messages/{messageId}/replies", staffRolesBefore, "chat.nutzen"},
	{"POST", "/chat/rooms/{id}/messages/{messageId}/reactions", staffRolesBefore, "chat.nutzen"},
	{"DELETE", "/chat/rooms/{id}/messages/{messageId}", officePDL, "chatnachrichten.loeschen"},
	{"POST", "/chat/rooms/{id}/read", staffRolesBefore, "chat.nutzen"},
	{"GET", "/chat/counters", staffRolesBefore, "chat.nutzen"},
	{"GET", "/chat/candidates", officePDLTeamlead, "chatraeume.verwalten"},

	{"GET", "/schedule", officePDLTeamlead, "dienstplan.lesen"},
	{"GET", "/assignments", officePDLTeamlead, "dienstplan.lesen"},
	{"POST", "/assignments", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"POST", "/import/assignments/preview", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"POST", "/import/assignments", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"PUT", "/assignments/{id}", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"DELETE", "/assignments/{id}", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"POST", "/assignments/{id}/split", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"POST", "/assignments/{id}/second-employee", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"DELETE", "/assignments/{id}/staffing-pair", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"POST", "/schedule/publish", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"GET", "/clients/{id}/absences", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"POST", "/clients/{id}/absences", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"PUT", "/clients/{id}/absences/{absenceId}", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"DELETE", "/clients/{id}/absences/{absenceId}", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"PUT", "/clients/{id}/care-demand", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"POST", "/clients/{id}/care-demand/slots", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"PUT", "/clients/{id}/care-demand/slots/{slotId}", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"DELETE", "/clients/{id}/care-demand/slots/{slotId}", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"GET", "/clients/{id}/care-demand/candidates", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"POST", "/clients/{id}/care-demand/series", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"GET", "/care-demand/open", officePDLTeamlead, "dienstplan.lesen"},
	{"GET", "/utilization", officePDLTeamlead, "dienstplan.lesen"},
	{"GET", "/utilization/two-weeks", officePDLTeamlead, "dienstplan.lesen"},
	{"GET", "/utilization/board", officePDLTeamlead, "dienstplan.lesen"},
	{"POST", "/utilization/board/suggestions", officePDLTeamlead, "dienstplan.bearbeiten"},
	{"GET", "/utilization/{id}", officePDLTeamlead, "dienstplan.lesen"},

	{"GET", "/holidays", nil, ""},

	{"GET", "/absences", nil, ""},
	{"POST", "/absences", nil, ""},
	{"GET", "/absences/balance", nil, ""},
	{"GET", "/absences/{id}/affected-visits", nil, ""},
	{"POST", "/absences/{id}/cancel", nil, ""},
	{"POST", "/absences/{id}/approve", officePDLTeamlead, "abwesenheiten.freigeben"},
	{"POST", "/absences/{id}/reject", officePDLTeamlead, "abwesenheiten.freigeben"},

	{"GET", "/invoices", officePDLClient, "rechnungen.lesen"},
	{"POST", "/invoices/generate", officePDL, "rechnungen.erstellen"},
	{"GET", "/invoices/billable", officePDL, "rechnungen.erstellen"},
	{"GET", "/invoices/billing-run", officePDL, "rechnungen.erstellen"},
	{"POST", "/invoices/billing-run", officePDL, "rechnungen.ausstellen"},
	{"GET", "/invoices/billing-run/bundle", officePDL, "rechnungen.erstellen"},
	{"GET", "/invoices/billing-run/proofs.pdf", officePDL, "rechnungen.erstellen"},
	{"GET", "/invoices/export", officePDL, "buchhaltung.exportieren"},
	{"GET", "/invoices/export/settings", officePDL, "buchhaltung.exportieren"},
	{"PUT", "/invoices/export/settings", officeOnly, "buchhaltung.einstellen"},
	{"GET", "/invoices/{id}", officePDLClient, "rechnungen.lesen"},
	{"GET", "/invoices/{id}/pdf", officePDLClient, "rechnungen.lesen"},
	{"GET", "/invoices/{id}/proof.pdf", officePDLClient, "rechnungen.lesen"},
	{"POST", "/invoices/{id}/issue", officePDL, "rechnungen.ausstellen"},
	{"POST", "/invoices/{id}/pay", officePDL, "zahlungen.erfassen"},
	{"GET", "/clients/{id}/carryovers", officePDL, "zahlungen.erfassen"},
	{"GET", "/clients/{id}/addon-prices", officePDLClient, "rechnungen.lesen"},
	{"POST", "/clients/{id}/addon-prices", officeOnly, "kundenpreise.festlegen"},
	{"PUT", "/clients/{id}/addon-prices/{priceId}", officeOnly, "kundenpreise.festlegen"},
	{"DELETE", "/clients/{id}/addon-prices/{priceId}", officeOnly, "kundenpreise.festlegen"},
	{"POST", "/invoices/{id}/payments", officePDL, "zahlungen.erfassen"},
	{"DELETE", "/invoices/{id}/payments/{paymentId}", officePDL, "zahlungen.erfassen"},
	{"PUT", "/invoices/{id}/due-date", officePDL, "zahlungen.erfassen"},
	{"PUT", "/invoices/{id}/dunning-block", officePDL, "mahnungen.erstellen"},
	{"DELETE", "/invoices/{id}/dunning-block", officePDL, "mahnungen.erstellen"},
	{"POST", "/invoices/{id}/cancel", officePDL, "rechnungen.stornieren"},

	{"GET", "/dunning", officePDL, "mahnungen.lesen"},
	{"PUT", "/dunning/fees", officeOnly, "mahnwesen.einstellen"},
	{"GET", "/invoices/{id}/dunning", officePDL, "mahnungen.lesen"},
	{"POST", "/invoices/{id}/dunning", officePDL, "mahnungen.erstellen"},
	{"GET", "/invoices/{id}/dunning/{level}/pdf", officePDL, "mahnungen.lesen"},

	{"GET", "/visits", nil, ""},
	{"GET", "/visits/{id}", nil, ""},
	{"POST", "/visits/{id}/substitute", officePDLTeamlead, "einsaetze.umplanen"},
	{"GET", "/visits/{id}/substitute-suggestions", officePDLTeamlead, "einsaetze.umplanen"},
	{"POST", "/visits/{id}/client-informed", officePDLTeamlead, "einsaetze.umplanen"},
	{"PUT", "/visits/{id}/hint", officePDLTeamlead, "einsaetze.hinweisen"},
	{"PUT", "/visits/{id}/reschedule", officePDLTeamlead, "einsaetze.umplanen"},
	{"POST", "/visits/{id}/resolve-unplanned", officePDLTeamlead, "einsaetze.umplanen"},
	{"POST", "/visits/{id}/second-employee", officePDLTeamlead, "einsaetze.umplanen"},
	{"POST", "/visits", officePDL, "einsaetze.korrigieren"},
	{"POST", "/visits/{id}/cancel", officePDL, "einsaetze.korrigieren"},
	{"PUT", "/visits/{id}/actual-times", officePDL, "einsaetze.korrigieren"},
	{"POST", "/visits/{id}/checkin", nil, ""},
	{"GET", "/work-days", legacyRoles, "einsaetze.lesen"},
	{"POST", "/work-days/start", staffRolesBefore, "einsaetze.durchfuehren"},
	{"POST", "/work-days/{id}/end", staffRolesBefore, "einsaetze.durchfuehren"},
	{"PUT", "/work-days/{id}", officePDLTeamlead, "arbeitszeit.korrigieren"},
	{"POST", "/visits/{id}/checkout", nil, ""},
	{"PUT", "/visits/{id}/notes", staffRolesBefore, "einsaetze.durchfuehren"},
	{"GET", "/visits/{id}/attachments", staffRolesBefore, "anhaenge.lesen"},
	{"POST", "/visits/{id}/attachments", staffRolesBefore, "anhaenge.hochladen"},
	{"GET", "/visits/{id}/attachments/{attachmentId}", staffRolesBefore, "anhaenge.lesen"},
	{"POST", "/visits/{id}/client-signature", officePDLClient, "leistungsnachweise.lesen"},
	{"GET", "/clients/{id}/care-proof", nil, ""},
	{"POST", "/clients/{id}/care-proof/signature", officePDLClient, "leistungsnachweise.lesen"},
	{"PUT", "/clients/{id}/care-proof/paper", officePDLTeamlead, "leistungen.freigeben"},
	{"DELETE", "/clients/{id}/care-proof/paper", officePDLTeamlead, "leistungen.freigeben"},
	{"GET", "/care-proofs", officePDLTeamlead, "leistungen.freigeben"},
	{"GET", "/care-proofs/overview", officePDLTeamlead, "leistungen.freigeben"},
	{"POST", "/care-proofs/release", officePDLTeamlead, "leistungen.freigeben"},
	{"GET", "/visit-review", officePDLTeamlead, "leistungen.freigeben"},
	{"POST", "/visit-review/release", officePDLTeamlead, "leistungen.freigeben"},
	{"POST", "/visits/{id}/review", officePDLTeamlead, "leistungen.freigeben"},
	{"PUT", "/visits/{id}/review-times", officePDLTeamlead, "leistungen.freigeben"},

	{"GET", "/mileage-rates", nil, ""},
	{"POST", "/mileage-rates", officePDL, "kilometersaetze.festlegen"},
	{"GET", "/settings/client-choices/{kind}", []string{"office", "pdl", "teamlead", "client"}, "klienten.lesen"},
	{"PUT", "/settings/client-choices/{kind}", officePDL, "kataloge.bearbeiten"},
	{"GET", "/budget-rates", officePDL, "kataloge.bearbeiten"},
	{"POST", "/budget-rates", officePDL, "kataloge.bearbeiten"},
	{"POST", "/clients/{id}/budget-adjustments", officePDL, "klienten.bearbeiten"},
	{"DELETE", "/clients/{id}/budget-adjustments/{adjustmentId}", officePDL, "klienten.bearbeiten"},

	{"GET", "/trips", nil, ""},
	{"POST", "/trips/{id}/correct", officePDLTeamlead, "fahrten.korrigieren"},
	{"POST", "/trips/{id}/discard", officePDLTeamlead, "fahrten.korrigieren"},
	{"GET", "/trips/{id}/corrections", nil, ""},
	{"GET", "/travel-statements", nil, ""},
	{"POST", "/travel-statements/generate", officePDL, "fahrtkostenabrechnungen.erstellen"},
	{"POST", "/travel-statements/{id}/submit", nil, ""},
	{"POST", "/travel-statements/{id}/sign", nil, ""},
	{"POST", "/travel-statements/{id}/approve", officePDLTeamlead, "fahrtkostenabrechnungen.freigeben"},
	{"POST", "/travel-statements/{id}/reject", officePDLTeamlead, "fahrtkostenabrechnungen.freigeben"},
	{"GET", "/travel-statements/{id}/export.csv", nil, ""},
	{"GET", "/travel-statements/{id}/export.pdf", nil, ""},
	{"GET", "/travel-statements/export.csv", officePDL, "fahrtkostenabrechnungen.exportieren"},
}

func TestSystemRolesGrantExactlyTheLegacyRoutes(t *testing.T) {
	for _, route := range legacyRoutes {
		if route.Roles == nil {
			if route.Permission != "" {
				t.Errorf("%s %s was open to every role but needs %q", route.Method, route.Pattern, route.Permission)
			}
			continue
		}
		if _, ok := permissionByKey[route.Permission]; !ok {
			t.Errorf("%s %s: unknown permission %q", route.Method, route.Pattern, route.Permission)
			continue
		}
		for _, legacy := range legacyRoles {
			role := systemRoleByLegacy[legacy]
			got := effectiveGrants(role.Key).has(route.Permission)
			if want := slices.Contains(route.Roles, legacy); got != want {
				t.Errorf("%s %s: role %s (was %s) granted=%v, want %v", route.Method, route.Pattern, role.Key, legacy, got, want)
			}
		}
	}
}

func TestSystemRolesMapTheLegacyRoles(t *testing.T) {
	want := map[string]string{"office": "buero", "pdl": "pdl", "teamlead": "teamleitung", "field": "betreuungskraft", "client": "kunde"}
	for legacy, key := range want {
		if got := systemRoleByLegacy[legacy].Key; got != key {
			t.Errorf("legacy role %s maps to %q, want %q", legacy, got, key)
		}
	}
	if len(systemRoleByLegacy) != len(want) {
		t.Errorf("got %d legacy role mappings, want %d", len(systemRoleByLegacy), len(want))
	}
}

func TestBueroHoldsEveryPermissionAtTheWidestScope(t *testing.T) {
	g := effectiveGrants("buero")
	for _, p := range permissions {
		if g.scope(p.Key) != ScopeAll {
			t.Errorf("buero holds %s at %v", p.Key, g.scope(p.Key))
		}
	}
}

func TestManagementSystemRoleGrants(t *testing.T) {
	adminOnly := []string{"module.verwalten", "rollen.verwalten", "webhooks.verwalten"}
	executiveOnly := []string{
		"mandant.verwalten", "kilometersaetze.festlegen", "buchhaltung.einstellen",
		"mahnwesen.einstellen", "datenschutz.verwalten", "kundenpreise.festlegen",
	}
	notForVerwaltung := append(slices.Clone(executiveOnly), "chatnachrichten.loeschen")
	for _, role := range []string{"verwaltung", "geschaeftsfuehrung"} {
		t.Run(role, func(t *testing.T) {
			grants := effectiveGrants(role)
			for _, p := range permissions {
				want := ScopeAll
				if slices.Contains(adminOnly, p.Key) || (role == "verwaltung" && slices.Contains(notForVerwaltung, p.Key)) {
					want = ScopeNone
				}
				if got := grants.scope(p.Key); got != want {
					t.Errorf("%s: scope %d, want %d", p.Key, got, want)
				}
			}
		})
	}
}

func TestCatalogIsConsistent(t *testing.T) {
	moduleKeys := map[string]bool{}
	for _, m := range modules {
		moduleKeys[m.Key] = true
	}
	for _, m := range modules {
		for _, req := range m.Requires {
			if !moduleKeys[req] {
				t.Errorf("module %s requires unknown module %s", m.Key, req)
			}
		}
	}
	seen := map[string]bool{}
	for _, p := range permissions {
		if seen[p.Key] {
			t.Errorf("permission %s listed twice", p.Key)
		}
		seen[p.Key] = true
		if !moduleKeys[p.Module] {
			t.Errorf("permission %s belongs to unknown module %s", p.Key, p.Module)
		}
	}
	for _, r := range systemRoles {
		if _, err := roleGrants(r); err != nil {
			t.Error(err)
		}
	}
}

func TestRoleGrantsRejectsInvalidGrants(t *testing.T) {
	for _, grant := range []string{"gibt.es.nicht", "einsaetze.lesen", "rollen.verwalten:alle", "zugaenge.verwalten:eigene", "dienstplan.lesen:eigene"} {
		if _, err := roleGrants(SystemRole{Key: "x", Grants: []string{grant}}); err == nil {
			t.Errorf("grant %q accepted", grant)
		}
	}
}

// Roles stored zugaenge.verwalten before it had scopes; they keep the whole tenant.
func TestGrantStoredBeforeItsScopesReachesEverything(t *testing.T) {
	if key, scope, err := parseGrant("zugaenge.verwalten"); err != nil || key != "zugaenge.verwalten" || scope != ScopeAll {
		t.Fatalf("parseGrant = %q, %v, %v; want zugaenge.verwalten, alle", key, scope, err)
	}
}

func TestEffectiveGrantsTakeTheWidestScope(t *testing.T) {
	g := effectiveGrants("betreuungskraft", "teamleitung")
	if got := g.scope("einsaetze.lesen"); got != ScopeAll {
		t.Errorf("einsaetze.lesen = %v, want alle", got)
	}
	if got := g.scope("einsaetze.umplanen"); got != ScopeTeam {
		t.Errorf("einsaetze.umplanen = %v, want team", got)
	}
	if got := g.scope("fahrtkostenabrechnungen.einreichen"); got != ScopeTeam {
		t.Errorf("fahrtkostenabrechnungen.einreichen = %v, want team", got)
	}
	if got := g.scope("mitarbeitende.lesen"); got != ScopeAll {
		t.Errorf("mitarbeitende.lesen = %v, want alle", got)
	}
	if g.has("rechnungen.lesen") {
		t.Error("union grants rechnungen.lesen that neither role holds")
	}
	if got := effectiveGrants("kunde", "unbekannt"); len(got) != len(systemRoleGrantsMap["kunde"]) {
		t.Errorf("unknown role changed the grants: %v", got)
	}
}

// The personnel record is a health datum and bank data: only the office
// templates may change it, the PDL may read it, nobody else sees it.
func TestPersonnelPermissionsPerRoleTemplate(t *testing.T) {
	for _, tc := range []struct {
		role        string
		read, write bool
	}{
		{"buero", true, true},
		{"geschaeftsfuehrung", true, true},
		{"verwaltung", true, true},
		{"pdl", true, false},
		{"teamleitung", false, false},
		{"betreuungskraft", false, false},
		{"kunde", false, false},
	} {
		g := effectiveGrants(tc.role)
		if got := g.has("personalakte.lesen"); got != tc.read {
			t.Errorf("%s: personalakte.lesen = %v, want %v", tc.role, got, tc.read)
		}
		if got := g.has("personalakte.bearbeiten"); got != tc.write {
			t.Errorf("%s: personalakte.bearbeiten = %v, want %v", tc.role, got, tc.write)
		}
	}
	for _, key := range []string{"personalakte.lesen", "personalakte.bearbeiten"} {
		if permissionByKey[key].Module != "kern" {
			t.Errorf("%s belongs to module %q, want kern", key, permissionByKey[key].Module)
		}
	}
}

// Story: lohn-und-befristung: PDL sieht alle Löhne
// Story: lohn-und-befristung: Teamleitung sieht die Löhne ihres Teams
func TestWageReadingPerRoleTemplateAndItsScopes(t *testing.T) {
	for role, want := range map[string]Scope{
		"buero": ScopeAll, "geschaeftsfuehrung": ScopeAll, "verwaltung": ScopeAll,
		"pdl": ScopeAll, "teamleitung": ScopeTeam, "betreuungskraft": ScopeNone, "kunde": ScopeNone,
	} {
		if got := effectiveGrants(role).scope("verguetung.lesen"); got != want {
			t.Errorf("%s reads wages at scope %v, want %v", role, got, want)
		}
	}
	if !containsScope(permissionByKey["verguetung.lesen"].Scopes, ScopeTeam) || permissionByKey["verguetung.bearbeiten"].scoped() {
		t.Error("verguetung.lesen must offer the scope Eigene Teams and verguetung.bearbeiten none")
	}
	if _, _, err := parseGrant("verguetung.lesen:team"); err != nil {
		t.Errorf("verguetung.lesen:team refused: %v", err)
	}
	if _, _, err := parseGrant("verguetung.bearbeiten:team"); err == nil {
		t.Error("verguetung.bearbeiten:team accepted")
	}
	if _, scope, err := parseGrant("verguetung.lesen"); err != nil || scope != ScopeAll {
		t.Errorf("a stored verguetung.lesen reads as %v, %v; want alle", scope, err)
	}
}

func TestWageReadableOfAnEmployeeFollowsTheScope(t *testing.T) {
	for _, tc := range []struct {
		name  string
		grant Scope
		team  string
		of    string
		want  bool
	}{
		{"all reaches every team", ScopeAll, "A", "B", true},
		{"all reaches a team-less employee", ScopeAll, "", "", true},
		{"team reaches the own team", ScopeTeam, "A", "A", true},
		{"team stops at another team", ScopeTeam, "A", "B", false},
		{"team without a team reaches nobody", ScopeTeam, "", "", false},
		{"nothing reaches nobody", ScopeNone, "A", "A", false},
	} {
		c := &Caller{Team: tc.team, Grants: Grants{"verguetung.lesen": tc.grant}}
		if got := canReadWageOf(c, tc.of); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}
