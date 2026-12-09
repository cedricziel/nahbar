//go:build e2e

package e2etest

import (
	"net/http"
	"testing"
)

func TestStoriesAenderungsprotokollVorgaenge(t *testing.T) {
	// Story: aenderungsprotokoll: Rechnung gestellt
	t.Run("Rechnung gestellt", func(t *testing.T) {
		f := taktWorld(t, taktVisit{10, 0, 30})
		draft := f.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
			"clientId": f.clientID, "periodStart": day(f.day), "periodEnd": day(f.day),
		}).object(t)
		id := draft["id"].(string)
		f.office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+id+"/issue", map[string]any{"confirmUnsigned": true})
		t.Cleanup(func() {
			f.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/"+id+"/cancel", map[string]any{"reason": e2ePrefix + " cleanup"})
		})

		var event map[string]any
		for _, item := range f.office.must(t, http.StatusOK, "GET", "/api/v1/changes?entity=invoice&limit=100", nil).items(t) {
			if item["kind"] == "event" && item["action"] == "issue" && item["entityId"] == id {
				event = item
			}
		}
		if event == nil {
			t.Fatalf("the change log shows no \"issue\" event for invoice %s", id)
		}
		entities := map[string]bool{}
		for _, c := range event["changes"].([]any) {
			change := c.(map[string]any)
			if change["txId"] != event["txId"] {
				t.Fatalf("change %v is grouped under an event of another transaction %v", change, event["txId"])
			}
			entities[change["entity"].(string)] = true
		}
		if !entities["invoice"] || !entities["invoice_document"] || entities["invoice_line"] {
			t.Fatalf("the event holds changes to %v, want the invoice and its documents, but not the lines made with the draft", entities)
		}
	})
}
