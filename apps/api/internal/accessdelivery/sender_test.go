package accessdelivery

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSMSSenderPostsLinkToConfiguredGateway(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Errorf("missing gateway authorization")
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		body = r.Form.Get("text")
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	sender := MultiSender{SMS: HTTPConfig{Endpoint: server.URL, Token: "secret", From: "Nahbar"}}
	if err := sender.Send(context.Background(), SMS, Message{To: "+491701234", Link: "https://nahbar.example/set?token=one"}); err != nil {
		t.Fatalf("send SMS: %v", err)
	}
	if !strings.Contains(body, "https://nahbar.example/set?token=one") {
		t.Fatalf("message did not include link: %q", body)
	}
}

func TestSMSSenderReportsGatewayFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) }))
	defer server.Close()
	sender := MultiSender{SMS: HTTPConfig{Endpoint: server.URL}}
	if err := sender.Send(context.Background(), SMS, Message{To: "+491701234", Link: "https://example.test"}); err == nil {
		t.Fatal("expected gateway failure")
	}
}
