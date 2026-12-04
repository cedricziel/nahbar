package telemetry

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

// MaxRelayBody caps one relayed export; the app batches far below this.
const MaxRelayBody = 1 << 20

const relayTimeout = 10 * time.Second

var relaySignals = map[string]bool{"traces": true, "logs": true, "metrics": true}

// Relay forwards OTLP/HTTP exports from the app to the collector, adding the
// collector credentials, so neither the browser nor the mobile app needs them
// and the web app's CSP can stay at connect-src 'self'. The route must carry
// a {signal} URL parameter.
type Relay struct {
	endpoint string // base URL without /v1/<signal>; empty drops exports
	headers  http.Header
	client   *http.Client
}

// NewRelayFromEnv reads OTEL_EXPORTER_OTLP_ENDPOINT and
// OTEL_EXPORTER_OTLP_HEADERS, the same variables the API's own exporters use.
func NewRelayFromEnv() *Relay {
	if !Enabled() {
		return NewRelay("", "")
	}
	return NewRelay(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"), os.Getenv("OTEL_EXPORTER_OTLP_HEADERS"))
}

// NewRelay takes headers in the OTEL_EXPORTER_OTLP_HEADERS format:
// comma-separated, URL-encoded key=value pairs.
func NewRelay(endpoint, headers string) *Relay {
	return &Relay{
		endpoint: strings.TrimRight(endpoint, "/"),
		headers:  parseHeaders(headers),
		client:   &http.Client{},
	}
}

func (rl *Relay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	signal := chi.URLParam(r, "signal")
	if !relaySignals[signal] {
		http.NotFound(w, r)
		return
	}
	contentType := r.Header.Get("Content-Type")
	if contentType != "application/json" && contentType != "application/x-protobuf" {
		http.Error(w, "unsupported content type", http.StatusUnsupportedMediaType)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxRelayBody))
	if err != nil {
		http.Error(w, "body too large", http.StatusRequestEntityTooLarge)
		return
	}
	if rl.endpoint == "" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// The app's request may be cancelled once it has sent its batch; the
	// export should still reach the collector.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), relayTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, rl.endpoint+"/v1/"+signal, bytes.NewReader(body))
	if err != nil {
		slog.Error("telemetry relay request", "error", err)
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	for k, v := range rl.headers {
		req.Header[k] = v
	}
	req.Header.Set("Content-Type", contentType)

	resp, err := rl.client.Do(req)
	if err != nil {
		slog.Warn("telemetry relay failed", "signal", signal, "error", err)
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, io.LimitReader(resp.Body, MaxRelayBody))
}

func parseHeaders(raw string) http.Header {
	h := http.Header{}
	for pair := range strings.SplitSeq(raw, ",") {
		k, v, ok := strings.Cut(pair, "=")
		if !ok {
			continue
		}
		k, errK := url.PathUnescape(strings.TrimSpace(k))
		v, errV := url.PathUnescape(strings.TrimSpace(v))
		if errK != nil || errV != nil || k == "" {
			continue
		}
		h.Set(k, v)
	}
	return h
}
