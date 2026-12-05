// Package webhooks delivers events to the systems of a tenant: a fixed event
// catalog, Standard Webhooks signing, an SSRF-safe HTTP client and a worker
// that sends due deliveries with retries.
package webhooks

import (
	"slices"
	"strings"
)

// TestEventType is sent by the test endpoint. It is not part of the catalog,
// because it is never produced by a change and cannot be subscribed to.
const TestEventType = "webhook.test"

// EventType is one subscribable event with its description for the tenant.
type EventType struct {
	Type        string `json:"type"`
	Description string `json:"description"`
}

// entities are the tables whose row changes become <entity>.created,
// .updated and .deleted events.
var entities = []struct{ name, label string }{
	{"absence", "Abwesenheit"},
	{"assignment", "Zuordnung"},
	{"client", "Kunde"},
	{"employee", "Mitarbeiter:in"},
	{"invoice", "Rechnung"},
	{"payer", "Kostenträger"},
	{"service_type", "Leistungsart"},
	{"visit", "Einsatz"},
}

// processes are the business operations with their own event type.
var processes = []EventType{
	{"absence.approved", "Eine Abwesenheit wurde genehmigt."},
	{"absence.cancelled", "Eine Abwesenheit wurde zurückgenommen."},
	{"absence.rejected", "Eine Abwesenheit wurde abgelehnt."},
	{"client.contract_ended", "Der Vertrag eines Kunden wurde beendet."},
	{"employee.exited", "Ein:e Mitarbeiter:in ist ausgeschieden."},
	{"invoice.cancelled", "Eine Rechnung wurde storniert."},
	{"invoice.dunned", "Zu einer Rechnung wurde eine Mahnung erstellt."},
	{"invoice.generated", "Eine Rechnung wurde erzeugt."},
	{"invoice.issued", "Eine Rechnung wurde ausgestellt."},
	{"invoice.paid", "Eine Rechnung wurde als bezahlt markiert."},
	{"schedule.published", "Ein Dienstplan wurde veröffentlicht."},
	{"visit.checked_in", "Ein Einsatz wurde begonnen (Check-in)."},
	{"visit.checked_out", "Ein Einsatz wurde beendet (Check-out)."},
	{"visit.rescheduled", "Ein Einsatz wurde verschoben."},
	{"visit.substituted", "Für einen Einsatz wurde eine Vertretung eingeteilt."},
}

var catalog = buildCatalog()

func buildCatalog() []EventType {
	out := slices.Clone(processes)
	for _, e := range entities {
		out = append(out,
			EventType{e.name + ".created", e.label + " wurde angelegt."},
			EventType{e.name + ".updated", e.label + " wurde geändert."},
			EventType{e.name + ".deleted", e.label + " wurde gelöscht."},
		)
	}
	slices.SortFunc(out, func(a, b EventType) int { return strings.Compare(a.Type, b.Type) })
	return out
}

// Catalog returns every subscribable event type, sorted by type.
func Catalog() []EventType { return slices.Clone(catalog) }

// IsEventType reports whether name is a subscribable event type.
func IsEventType(name string) bool {
	_, found := slices.BinarySearchFunc(catalog, name, func(e EventType, name string) int {
		return strings.Compare(e.Type, name)
	})
	return found
}
