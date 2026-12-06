//go:build e2e

package e2etest

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestStoriesMonatsabrechnung(t *testing.T) {
	// Story: monatsabrechnung: Monat noch nicht freigegeben
	t.Run("Monat noch nicht freigegeben", func(t *testing.T) {
		w := newProofWorld(t, 0, 0)
		w.f.completedThisMonth(t)
		month := time.Now().In(time.Local).Format("2006-01")
		signed := w.meier.must(t, http.StatusOK, "POST", w.proofPath()+"/signature",
			map[string]any{"month": month, "signatureData": proofSignature}).object(t)
		if signed["status"] != "freigegeben" {
			t.Fatalf("service proof after Frau Meier signed = %v, want it released but not locked", signed)
		}

		var blockers []any
		preview := w.f.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/billing-run?month="+month, nil).object(t)
		for _, group := range preview["groups"].([]any) {
			for _, client := range group.(map[string]any)["clients"].([]any) {
				client := client.(map[string]any)
				if client["clientId"] == w.f.clientID {
					blockers, _ = client["blockers"].([]any)
				}
			}
		}
		found := false
		for _, b := range blockers {
			b := b.(map[string]any)
			found = found || b["reason"] == "month_not_released" &&
				strings.Contains(b["message"].(string), "Leistungen nicht zur Abrechnung freigegeben")
		}
		if !found {
			t.Fatalf("blockers of Frau Meier in the preview = %v, want the missing release", blockers)
		}

		run := w.f.office.must(t, http.StatusOK, "POST", "/api/v1/invoices/billing-run",
			map[string]any{"month": month, "clientIds": []string{w.f.clientID}}).object(t)
		items, _ := run["items"].([]any)
		if len(items) != 1 {
			t.Fatalf("billing run answer = %v, want one result", run)
		}
		if got := items[0].(map[string]any); got["outcome"] != "draft" || got["reason"] != "month_not_released" {
			t.Fatalf("billing run result = %v, want a draft held back by the missing release", got)
		}
	})
}
