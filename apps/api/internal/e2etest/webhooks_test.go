//go:build e2e

package e2etest

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestWebhookTestEventReachesAReceiver checks the delivery worker of the
// running server end to end: a test event is queued, sent signed to a local
// receiver and logged as succeeded. It needs a server that accepts local
// targets (WEBHOOK_ALLOW_PRIVATE_TARGETS=true) and skips otherwise.
func TestWebhookTestEventReachesAReceiver(t *testing.T) {
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))

	var mu sync.Mutex
	var got []http.Header
	var bodies []string
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		got, bodies = append(got, r.Header.Clone()), append(bodies, string(body))
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	defer receiver.Close()

	res := office.send(t, "POST", "/api/v1/webhooks", map[string]any{
		"url": receiver.URL, "eventTypes": []string{"invoice.issued"}}, nil)
	if res.status == http.StatusUnprocessableEntity {
		t.Skip("the server refuses local webhook targets (WEBHOOK_ALLOW_PRIVATE_TARGETS is off)")
	}
	if res.status != http.StatusCreated {
		t.Fatalf("create webhook: status %d: %s", res.status, res.body)
	}
	hook := res.object(t)
	id, secret := hook["id"].(string), hook["secret"].(string)
	defer office.send(t, "DELETE", "/api/v1/webhooks/"+id, nil, nil)

	office.must(t, http.StatusAccepted, "POST", "/api/v1/webhooks/"+id+"/test", nil)
	deadline := time.Now().Add(30 * time.Second)
	for {
		items := office.must(t, http.StatusOK, "GET", "/api/v1/webhooks/"+id+"/deliveries", nil).items(t)
		if len(items) == 1 && items[0]["status"] == "succeeded" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("test event not delivered within 30s: %v", items)
		}
		time.Sleep(500 * time.Millisecond)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(got) != 1 {
		t.Fatalf("receiver got %d requests, want 1", len(got))
	}
	key, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_"))
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(got[0].Get("webhook-id") + "." + got[0].Get("webhook-timestamp") + "." + bodies[0]))
	if want := "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil)); got[0].Get("webhook-signature") != want {
		t.Errorf("signature %q, want %q", got[0].Get("webhook-signature"), want)
	}
}
