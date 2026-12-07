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

func TestClientInvitationUsesSavedPhoneOnCreateAndResend(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	client := e.addClient(t, fx)
	const phone = "+491701234560"
	e.exec(t, `UPDATE clients SET phone=$1 WHERE id=$2`, phone, client)
	sender := &recordingDeliverySender{}
	e.srv.delivery = sender

	created := e.expect(t, http.StatusCreated, "POST", "/api/v1/users", fx.Tokens["office"], map[string]any{
		"email": "new-client@" + fx.Slug + ".test", "clientId": client, "role": "client",
	})
	userID := created["user"].(map[string]any)["id"].(string)
	resent := e.expect(t, http.StatusOK, "POST", "/api/v1/users/"+userID+"/invitation", fx.Tokens["office"], nil)
	for _, response := range []map[string]any{created, resent} {
		delivery, _ := response["delivery"].(map[string]any)
		if delivery["sms"] != "sent" {
			t.Fatalf("SMS delivery status = %v, want sent", delivery["sms"])
		}
	}
	var recipients []string
	for _, msg := range sender.messages {
		if msg.channel == accessdelivery.SMS {
			recipients = append(recipients, msg.To)
		}
	}
	if len(recipients) != 2 || recipients[0] != phone || recipients[1] != phone {
		t.Fatal("create and resend must both send SMS to the saved client phone")
	}
}

func TestCsvImportInvitationDelivery(t *testing.T) {
	testInvitationDelivery(t, true)
}

func TestResendingAnInvitationDeliversNewLink(t *testing.T) {
	e := newEnvWith(t, func(cfg *config.Config) {
		cfg.PublicBaseURL = "https://nahbar.example"
	})
	fx := e.newTenant(t)
	emp := e.addEmployee(t, fx.ID, "Team A")
	const phone = "+491701234567"
	e.exec(t, `UPDATE employees SET phone=$1 WHERE id=$2`, phone, emp)
	email := "petra@" + fx.Slug + ".test"
	created := e.expect(t, http.StatusCreated, "POST", "/api/v1/users", fx.Tokens["office"],
		map[string]any{"email": email, "employeeId": emp, "roles": []string{"betreuungskraft"}})
	id := created["user"].(map[string]any)["id"].(string)
	previous := created["link"].(map[string]any)["token"].(string)
	path := "/api/v1/users/" + id + "/invitation"

	for _, role := range []string{"teamlead", "pdl", "office"} {
		t.Run(role, func(t *testing.T) {
			sender := &recordingDeliverySender{}
			e.srv.delivery = sender
			out := e.expect(t, http.StatusOK, "POST", path, fx.Tokens[role], nil)
			delivery, _ := out["delivery"].(map[string]any)
			if out["token"] != nil || delivery["email"] != "sent" || delivery["sms"] != "sent" {
				t.Fatal("resend must report both deliveries without returning the token")
			}
			if len(sender.messages) != 2 {
				t.Fatalf("resend handed off %d messages, want 2", len(sender.messages))
			}
			destinations := map[accessdelivery.Channel]string{accessdelivery.Email: email, accessdelivery.SMS: phone}
			first, second := sender.messages[0], sender.messages[1]
			if first.channel == second.channel || first.To != destinations[first.channel] || second.To != destinations[second.channel] || first.Link != second.Link {
				t.Fatal("resend did not deliver the same link to both saved recipients")
			}
			next := invitationToken(t, first.Link)
			if next == previous {
				t.Fatal("resend did not issue a new link")
			}
			e.expect(t, http.StatusBadRequest, "POST", "/api/v1/auth/set-password", "",
				map[string]string{"token": previous, "password": testPassword})
			previous = next
		})
	}

	e.expect(t, http.StatusNoContent, "POST", "/api/v1/auth/set-password", "",
		map[string]string{"token": previous, "password": testPassword})
	sender := &recordingDeliverySender{}
	e.srv.delivery = sender
	e.expect(t, http.StatusConflict, "POST", path, fx.Tokens["teamlead"], nil)
	e.expect(t, http.StatusOK, "POST", "/api/v1/users/"+id+"/block", fx.Tokens["office"], nil)
	e.expect(t, http.StatusConflict, "POST", path, fx.Tokens["teamlead"], nil)
	if len(sender.messages) != 0 {
		t.Fatal("resend sent a message to a blocked login or one with a password")
	}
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
