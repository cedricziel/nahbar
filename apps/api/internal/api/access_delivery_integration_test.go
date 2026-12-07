package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"matthias/api/internal/accessdelivery"
	"matthias/api/internal/config"
)

type recordedDelivery struct {
	channel accessdelivery.Channel
	accessdelivery.Message
}

type recordingDeliverySender struct {
	mu       sync.Mutex
	messages []recordedDelivery
	failures map[accessdelivery.Channel]bool
}

func (s *recordingDeliverySender) Send(_ context.Context, channel accessdelivery.Channel, msg accessdelivery.Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.messages = append(s.messages, recordedDelivery{channel, msg})
	if s.failures[channel] {
		return fmt.Errorf("could not send %s to %s", msg.Link, msg.To)
	}
	return nil
}

func TestCreateUserInvitationDelivery(t *testing.T) {
	testInvitationDelivery(t, false)
}

func TestCsvImportInvitationDelivery(t *testing.T) {
	testInvitationDelivery(t, true)
}

func testInvitationDelivery(t *testing.T, imported bool) {
	e := newEnvWith(t, func(cfg *config.Config) {
		cfg.PublicBaseURL = "https://nahbar.example"
	})
	fx := e.newTenant(t)
	for _, tc := range []struct {
		name, phone, emailResult, smsResult string
	}{
		{"both sent", "+491701234567", "sent", "sent"},
		{"partial failure", "+491701234567", "failed", "sent"},
		{"total failure", "+491701234567", "failed", "failed"},
		{"email only", "", "sent", "missing"},
		{"email failed without phone", "", "failed", "missing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			email := strings.ReplaceAll(tc.name, " ", "-") + "@" + fx.Slug + ".test"
			sender := &recordingDeliverySender{failures: map[accessdelivery.Channel]bool{
				accessdelivery.Email: tc.emailResult == "failed",
				accessdelivery.SMS:   tc.smsResult == "failed",
			}}
			e.srv.delivery = sender

			var result map[string]any
			var fallback string
			if imported {
				csv := "Nachname;Vorname;E-Mail;Telefon\nMuster;Petra;" + email + ";" + tc.phone + "\n"
				out := e.expect(t, http.StatusOK, "POST", "/api/v1/import/employees", fx.Tokens["office"],
					importPayload("team.csv", csv, map[string]string{
						"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail", "phone": "Telefon",
					}, ""))
				if out["imported"] != float64(1) || out["accounts"] != float64(1) {
					t.Fatalf("import did not create an employee and a login: %v", out)
				}
				result = out["invitationLinks"].([]any)[0].(map[string]any)
				fallback, _ = result["token"].(string)
			} else {
				emp := e.addEmployee(t, fx.ID, "Team A")
				e.exec(t, `UPDATE employees SET phone=$1,email='stammdaten@example.test' WHERE id=$2`, tc.phone, emp)
				result = e.expect(t, http.StatusCreated, "POST", "/api/v1/users", fx.Tokens["office"],
					map[string]any{"email": email, "employeeId": emp, "roles": []string{"betreuungskraft"}})
				if link, ok := result["link"].(map[string]any); ok {
					fallback, _ = link["token"].(string)
				}
			}

			delivery, _ := result["delivery"].(map[string]any)
			if delivery["email"] != tc.emailResult || delivery["sms"] != tc.smsResult {
				t.Fatalf("delivery = %v, want email %s and SMS %s", delivery, tc.emailResult, tc.smsResult)
			}
			wantMessages := 1
			if tc.phone != "" {
				wantMessages = 2
			}
			if len(sender.messages) != wantMessages {
				t.Fatalf("sent %d messages, want %d", len(sender.messages), wantMessages)
			}
			destinations := map[accessdelivery.Channel]string{accessdelivery.Email: email, accessdelivery.SMS: tc.phone}
			var receivedToken string
			for _, msg := range sender.messages {
				if want := destinations[msg.channel]; want == "" || msg.To != want {
					t.Fatalf("delivery used the wrong recipient for %s", msg.channel)
				}
				delete(destinations, msg.channel)
				token := invitationToken(t, msg.Link)
				if receivedToken != "" && receivedToken != token {
					t.Fatal("email and SMS did not receive the same invitation")
				}
				receivedToken = token
			}

			if tc.emailResult == "sent" || tc.smsResult == "sent" {
				if fallback != "" {
					t.Fatal("the response exposed a delivered link")
				}
			} else if fallback != receivedToken {
				t.Fatal("the response did not contain the undelivered link")
			}
			userID := e.scalar(t, `SELECT id::text FROM users WHERE email=$1`, email)
			audit := e.scalar(t, `SELECT after::text FROM audit_log
				WHERE entity='user' AND entity_id=$1 AND action='deliver_link'`, userID)
			wantAudit := fmt.Sprintf(`{"sms": "%s", "email": "%s"}`, tc.smsResult, tc.emailResult)
			if audit != wantAudit {
				t.Fatal("delivery audit must contain exactly the channel results")
			}
			if leaked := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE entity_id=$1
				AND (strpos(after::text, $2)>0 OR strpos(after::text, $3)>0
				OR ($4 <> '' AND strpos(after::text, $4)>0))`, userID, email, receivedToken, tc.phone); leaked != "0" {
				t.Fatal("audit exposed an address, phone number or token")
			}

			e.expect(t, http.StatusNoContent, "POST", "/api/v1/auth/set-password", "",
				map[string]string{"token": receivedToken, "password": testPassword})
		})
	}
}

func invitationToken(t *testing.T, link string) string {
	t.Helper()
	u, err := url.Parse(link)
	if err != nil || u.Host != "nahbar.example" || u.Path != "/passwort-festlegen" || u.Query().Get("token") == "" {
		t.Fatal("delivery did not include a usable password link")
	}
	return u.Query().Get("token")
}
