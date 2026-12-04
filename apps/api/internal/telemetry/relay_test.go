package telemetry

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func serveRelay(t *testing.T, rl *Relay, path, contentType, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := chi.NewRouter()
	r.Post("/telemetry/v1/{signal}", rl.ServeHTTP)
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestRelayForwardsWithCollectorHeaders(t *testing.T) {
	var gotPath, gotKey, gotType, gotBody string
	collector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotKey, gotType = r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer collector.Close()

	rec := serveRelay(t, NewRelay(collector.URL+"/otlp/", "Authorization=Bearer%20secret,bad"), "/telemetry/v1/logs", "application/json", `{"resourceLogs":[]}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	if gotPath != "/otlp/v1/logs" || gotKey != "Bearer secret" || gotType != "application/json" || gotBody != `{"resourceLogs":[]}` {
		t.Fatalf("collector got path=%q auth=%q type=%q body=%q", gotPath, gotKey, gotType, gotBody)
	}
}

func TestRelayDropsWithoutEndpoint(t *testing.T) {
	if rec := serveRelay(t, NewRelay("", ""), "/telemetry/v1/traces", "application/json", `{}`); rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
}

func TestRelayRejectsBadRequests(t *testing.T) {
	rl := NewRelay("", "")
	cases := []struct {
		name, path, contentType, body string
		want                          int
	}{
		{"unknown signal", "/telemetry/v1/profiles", "application/json", `{}`, http.StatusNotFound},
		{"content type", "/telemetry/v1/logs", "text/plain", `{}`, http.StatusUnsupportedMediaType},
		{"oversized", "/telemetry/v1/logs", "application/json", strings.Repeat("x", MaxRelayBody+1), http.StatusRequestEntityTooLarge},
	}
	for _, c := range cases {
		if rec := serveRelay(t, rl, c.path, c.contentType, c.body); rec.Code != c.want {
			t.Errorf("%s: status %d, want %d", c.name, rec.Code, c.want)
		}
	}
}

func TestRelayReportsUnreachableCollector(t *testing.T) {
	rec := serveRelay(t, NewRelay("http://127.0.0.1:1", ""), "/telemetry/v1/metrics", "application/json", `{}`)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status %d, want 502", rec.Code)
	}
}
