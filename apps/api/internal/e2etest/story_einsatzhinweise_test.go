//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestStoriesEinsatzhinweise(t *testing.T) {
	w := newPlanWorld(t)

	// Story: einsatzhinweise: Kundenhinweis im Einsatz
	t.Run("Kundenhinweis im Einsatz", func(t *testing.T) {
		clientID := w.client(t)["id"].(string)
		client := "/api/v1/clients/" + clientID
		hint := strings.Repeat("ü", 500)
		w.office.must(t, http.StatusUnprocessableEntity, "PUT", client, map[string]string{"careHints": hint + "!"})
		w.office.must(t, http.StatusOK, "PUT", client, map[string]string{"careHints": hint})
		w.office.must(t, http.StatusOK, "PUT", client, map[string]string{"notes": "Büronotiz"})
		if got := w.office.must(t, http.StatusOK, "GET", client, nil).object(t)["careHints"]; got != hint {
			t.Fatalf("Kundenhinweis nach Teiländerung: %v", got)
		}

		id := w.plan(t, clientID, w.petra.employeeID, "04:00", "04:30")["id"].(string)
		path := "/api/v1/visits/" + id
		w.petra.must(t, http.StatusNotFound, "GET", path, nil)
		w.publish(t, w.nicole)
		visit := w.petra.must(t, http.StatusOK, "GET", path, nil).object(t)
		if visit["careHints"] != hint || visit["status"] != "planned" {
			t.Fatalf("Einsatz vor dem Start: Hinweis %v, Status %v", visit["careHints"], visit["status"])
		}
	})

	// Story: einsatzhinweise: Teamleitung hinterlegt Hinweis zum Einsatz
	t.Run("Teamleitung hinterlegt Hinweis zum Einsatz", func(t *testing.T) {
		id := w.plan(t, w.client(t)["id"].(string), w.petra.employeeID, "05:00", "05:30")["id"].(string)
		foreign := w.plan(t, w.client(t)["id"].(string), w.employee(t, "Fremdes Team"), "05:00", "05:30")["id"].(string)
		path := "/api/v1/visits/" + id + "/hint"
		hint := "Einkaufsfahrt beim nächsten Termin"
		body := map[string]string{"hint": hint}
		w.petra.must(t, http.StatusForbidden, "PUT", path, body)
		w.nicole.must(t, http.StatusForbidden, "PUT", "/api/v1/visits/"+foreign+"/hint", body)
		w.petra.must(t, http.StatusForbidden, "GET", "/api/v1/visits/"+foreign, nil)
		w.office.must(t, http.StatusUnprocessableEntity, "PUT", path, map[string]string{"hint": strings.Repeat("ü", 501)})
		w.nicole.must(t, http.StatusNoContent, "PUT", path, map[string]string{"hint": "Entwurf"})
		w.publish(t, w.nicole)
		if got := planFind(w.visits(t, w.petra), id); got["teamHint"] != "Entwurf" || got["publishState"] != "published" {
			t.Fatalf("Veröffentlichter Hinweis: %v", got)
		}
		w.nicole.must(t, http.StatusNoContent, "PUT", path, body)
		if got := planFind(w.visits(t, w.petra), id); got["teamHint"] != hint || got["publishState"] != "changed" {
			t.Fatalf("Geänderter Hinweis: %v", got)
		}
		w.nicole.must(t, http.StatusNoContent, "PUT", path, map[string]string{"hint": ""})
		if got := planFind(w.visits(t, w.petra), id); got["teamHint"] != nil {
			t.Fatalf("Entfernter Hinweis ist noch sichtbar: %v", got["teamHint"])
		}

		detail := w.office.must(t, http.StatusOK, "GET", "/api/v1/history/visit/"+id, nil).object(t)
		versions := detail["versions"].([]any)
		version := versions[0].(map[string]any)["version"]
		change := w.office.must(t, http.StatusOK, "GET", fmt.Sprintf("/api/v1/history/visit/%s/%v", id, version), nil).object(t)
		if change["previousState"].(map[string]any)["team_hint"] != hint || change["state"].(map[string]any)["team_hint"] != "" {
			t.Fatalf("Verlauf ohne entfernten Hinweis: %v", change)
		}
	})
}
