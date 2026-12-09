package webhooks

import (
	"slices"
	"strings"
	"testing"
)

func TestCatalogHasEntityAndProcessTypes(t *testing.T) {
	for _, entity := range []string{"client", "employee", "payer", "service_type", "assignment", "visit", "absence", "invoice"} {
		for _, verb := range []string{"created", "updated", "deleted"} {
			if !IsEventType(entity + "." + verb) {
				t.Errorf("catalog lacks %s.%s", entity, verb)
			}
		}
	}
	for _, name := range []string{
		"visit.rescheduled", "visit.substituted", "visit.checked_in", "visit.checked_out",
		"schedule.published", "absence.approved", "absence.rejected", "absence.cancelled",
		"invoice.generated", "invoice.issued", "invoice.paid", "invoice.cancelled", "invoice.dunned",
		"client.contract_ended", "employee.exited",
	} {
		if !IsEventType(name) {
			t.Errorf("catalog lacks %s", name)
		}
	}
}

func TestCatalogExcludesInternalEntities(t *testing.T) {
	for _, e := range Catalog() {
		for _, internal := range []string{"user", "password", "api_key", "assistant", "trip", "travel", "setting", "tenant", "webhook"} {
			if strings.HasPrefix(e.Type, internal+".") || strings.HasPrefix(e.Type, internal+"_") {
				t.Errorf("catalog exposes internal type %s", e.Type)
			}
		}
	}
	if IsEventType(TestEventType) {
		t.Errorf("%s must not be subscribable", TestEventType)
	}
}

// Wages hold pay data that only verguetung.lesen may read, and a webhook
// carries the full row of a change to whoever receives it.
func TestCatalogHasNoWageEvents(t *testing.T) {
	for _, e := range Catalog() {
		if strings.Contains(e.Type, "wage") || strings.Contains(e.Type, "verguetung") {
			t.Errorf("catalog exposes the wage event %s", e.Type)
		}
	}
	for _, source := range changeSources.entity {
		if strings.Contains(source, "wage") {
			t.Errorf("a change of %q becomes a webhook event", source)
		}
	}
}

func TestCatalogIsDescribedSortedAndUnique(t *testing.T) {
	types := []string{}
	for _, e := range Catalog() {
		if strings.TrimSpace(e.Description) == "" {
			t.Errorf("%s has no description", e.Type)
		}
		types = append(types, e.Type)
	}
	sorted := slices.Clone(types)
	slices.Sort(sorted)
	if !slices.Equal(types, sorted) {
		t.Error("catalog is not sorted by type")
	}
	if len(slices.Compact(sorted)) != len(types) {
		t.Error("catalog has duplicate types")
	}
}

func TestCatalogCannotBeChangedByCallers(t *testing.T) {
	first := Catalog()
	first[0].Type = "tampered"
	if Catalog()[0].Type == "tampered" {
		t.Error("Catalog returns shared state")
	}
}
