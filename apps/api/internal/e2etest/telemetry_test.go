//go:build e2e

package e2etest

import (
	"net/http"
	"testing"
)

// The app exports through the API before and after sign-in. Without a
// collector the API drops the batch; with one it forwards it. Both answer 200.
func TestTelemetryRelayAcceptsAppExports(t *testing.T) {
	anonymous := &session{base: baseURL(t)}
	logs := map[string]any{"resourceLogs": []any{map[string]any{
		"resource": map[string]any{"attributes": []any{map[string]any{
			"key": "service.name", "value": map[string]any{"stringValue": "e2e-relay-probe"},
		}}},
		"scopeLogs": []any{},
	}}}
	anonymous.must(t, http.StatusOK, "POST", "/api/v1/telemetry/v1/logs", logs)
	if res := anonymous.send(t, "POST", "/api/v1/telemetry/v1/profiles", logs, nil); res.status != http.StatusNotFound {
		t.Fatalf("unknown signal: status %d, want 404", res.status)
	}
}
