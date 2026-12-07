package accessdelivery

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/accessdelivery/deliverytest"
)

func TestSMTPSenderHonorsTheResultOfTheRelay(t *testing.T) {
	for _, tc := range []struct {
		name       string
		dataStatus int
		wantError  bool
	}{
		{"accepted", 250, false},
		{"rejected", 554, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			relay := deliverytest.ListenSMTP(t, tc.dataStatus)
			sender := MultiSender{Email: SMTPConfig{Address: relay.Address, From: "login@nahbar.example"}}
			msg := Message{To: "petra@example.invalid", Link: "https://nahbar.example/passwort-festlegen?token=one"}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			err := sender.Send(ctx, Email, msg)
			if (err != nil) != tc.wantError {
				t.Fatalf("send error = %v, want error %t", err, tc.wantError)
			}
			select {
			case delivered := <-relay.Messages:
				if delivered.To != msg.To || delivered.From != sender.Email.From || !strings.Contains(delivered.Body, msg.Link) {
					t.Fatal("SMTP relay got the wrong sender, recipient or link")
				}
				mail, err := mail.ReadMessage(strings.NewReader(delivered.Body))
				if err != nil {
					t.Fatal(err)
				}
				from, err := mail.Header.AddressList("From")
				if err != nil || len(from) != 1 || from[0].Address != sender.Email.From {
					t.Fatal("SMTP message did not identify its sender")
				}
			default:
				t.Fatal("SMTP relay got no message")
			}
		})
	}
}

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
