package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"matthias/api/internal/accessdelivery"
	"matthias/api/internal/config"
)

const forgotPasswordPath = "/api/v1/auth/forgot-password"

func TestForgotPasswordMakesAccountStatesIndistinguishable(t *testing.T) {
	e := newEnvWith(t, func(c *config.Config) {
		c.PublicBaseURL = "https://nahbar.example"
	})
	fx := e.newTenant(t)
	sender := &recordingDeliverySender{}
	e.srv.delivery = sender

	known := "field@" + fx.Slug + ".test"
	blocked := "pdl@" + fx.Slug + ".test"
	e.exec(t, `UPDATE users SET active=false WHERE email=$1`, blocked)
	accepted := e.expect(t, http.StatusAccepted, "POST", forgotPasswordPath, "", map[string]string{
		"email": strings.ToUpper(known), "channel": "email",
	})
	unknown := e.expect(t, http.StatusAccepted, "POST", forgotPasswordPath, "", map[string]string{
		"email": "unknown@" + fx.Slug + ".test", "channel": "email",
	})
	denied := e.expect(t, http.StatusAccepted, "POST", forgotPasswordPath, "", map[string]string{
		"email": blocked, "channel": "email",
	})
	e.srv.passwordResets.jobs.Wait()

	if !reflect.DeepEqual(accepted, unknown) || !reflect.DeepEqual(accepted, denied) {
		t.Fatal("response varies with the account state")
	}
	if len(sender.messages) != 1 {
		t.Fatalf("got %d deliveries, want one for the active account", len(sender.messages))
	}
	msg := sender.messages[0]
	if msg.channel != accessdelivery.Email || msg.To != known {
		t.Fatal("reset delivery did not go to the saved email")
	}
	token := invitationToken(t, msg.Link)
	userID := e.userID(t, known)
	var audit map[string]string
	err := json.Unmarshal([]byte(e.auditAfter(t, fx.ID, "deliver_link", userID)), &audit)
	if err != nil || !reflect.DeepEqual(audit, map[string]string{"channel": "email", "result": "sent"}) {
		t.Fatal("reset audit did not contain just the channel and result")
	}
	if strings.Contains(fmt.Sprint(accepted), token) {
		t.Fatal("reset response exposes the token")
	}

	if e.login(t, known, testPassword) != http.StatusOK {
		t.Fatal("requesting the reset invalidated the old password")
	}
	e.expect(t, http.StatusOK, "GET", "/api/v1/me", fx.Tokens["field"], nil)
	e.expect(t, http.StatusNoContent, "POST", "/api/v1/auth/set-password", "",
		map[string]string{"token": token, "password": newPassword})
	e.expect(t, http.StatusUnauthorized, "GET", "/api/v1/me", fx.Tokens["field"], nil)
	if e.login(t, known, testPassword) != http.StatusUnauthorized || e.login(t, known, newPassword) != http.StatusOK {
		t.Fatal("the new password did not replace the old password")
	}
	e.expect(t, http.StatusBadRequest, "POST", "/api/v1/auth/set-password", "",
		map[string]string{"token": token, "password": testPassword})
}

func TestForgotPasswordSMSUsesTheSavedNumberAndExpiresOlderLinks(t *testing.T) {
	e := newEnvWith(t, func(c *config.Config) {
		c.PublicBaseURL = "https://nahbar.example"
	})
	fx := e.newTenant(t)
	suffix := fmt.Sprintf("%07d", rand.IntN(10_000_000))
	phone := "+49170" + suffix
	e.exec(t, `UPDATE employees SET phone=$1 WHERE id=$2`, "\t0170\u00a0"+suffix[:3]+"-"+suffix[3:]+"\r\n", fx.EmployeeID)
	sender := &recordingDeliverySender{}
	e.srv.delivery = sender

	e.expect(t, http.StatusAccepted, "POST", forgotPasswordPath, "", map[string]string{
		"email": "field@" + fx.Slug + ".test", "channel": "sms",
	})
	e.srv.passwordResets.jobs.Wait()
	e.expect(t, http.StatusAccepted, "POST", forgotPasswordPath, "", map[string]string{
		"phone": "\t0049 (170)\u2009" + suffix + "\n", "channel": "sms",
	})
	e.srv.passwordResets.jobs.Wait()
	if len(sender.messages) != 2 || sender.messages[0].channel != accessdelivery.SMS ||
		sender.messages[1].channel != accessdelivery.SMS || sender.messages[0].To != phone ||
		sender.messages[1].To != phone {
		t.Fatal("SMS requests did not both use the same saved number")
	}
	first := invitationToken(t, sender.messages[0].Link)
	second := invitationToken(t, sender.messages[1].Link)
	e.expect(t, http.StatusBadRequest, "POST", "/api/v1/auth/set-password", "",
		map[string]string{"token": first, "password": newPassword})
	e.expect(t, http.StatusNoContent, "POST", "/api/v1/auth/set-password", "",
		map[string]string{"token": second, "password": newPassword})
}

func TestForgotPasswordDoesNotSendToAnAmbiguousPhoneNumber(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.newTenant(t)
	e.exec(t, `UPDATE employees SET phone='0170 1234567' WHERE id IN ($1,$2)`, fx.EmployeeID, other.EmployeeID)
	sender := &recordingDeliverySender{}
	e.srv.delivery = sender
	e.expect(t, http.StatusAccepted, "POST", forgotPasswordPath, "", map[string]string{
		"phone": "+49 170 1234567", "channel": "sms",
	})
	e.srv.passwordResets.jobs.Wait()
	if len(sender.messages) != 0 {
		t.Fatal("a shared phone number received a reset link")
	}
}

func TestForgotPasswordValidatesAndLimitsRequests(t *testing.T) {
	e := newEnvWith(t, func(c *config.Config) { c.ClientIPHeader = "X-Real-IP" })
	sender := &recordingDeliverySender{}
	e.srv.delivery = sender
	call := func(ip string, data map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		payload, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, forgotPasswordPath, bytes.NewReader(payload))
		req.Header.Set("X-Real-IP", ip)
		rec := httptest.NewRecorder()
		e.handler.ServeHTTP(rec, req)
		return rec
	}

	for _, bad := range []map[string]string{
		{"channel": "email"},
		{"email": "x", "channel": "email"},
		{"email": "unknown@example.test", "channel": "pigeon"},
		{"phone": "0170 1234567", "channel": "email"},
		{"phone": "bad", "channel": "sms"},
		{"email": "unknown@example.test", "phone": "0170 1234567", "channel": "sms"},
	} {
		if got := call("198.51.100.1", bad); got.Code != http.StatusBadRequest {
			t.Fatalf("invalid input got %d, want 400", got.Code)
		}
	}
	for i := 0; i < 10; i++ {
		email := fmt.Sprintf("unknown-%d@example.test", i)
		if got := call("198.51.100.1", map[string]string{"email": email, "channel": "email"}); got.Code != http.StatusAccepted {
			t.Fatalf("request %d got %d, want 202", i+1, got.Code)
		}
	}
	rejected := call("198.51.100.1", map[string]string{"email": "other@example.test", "channel": "email"})
	if rejected.Code != http.StatusTooManyRequests || rejected.Header().Get("Retry-After") == "" {
		t.Fatal("IP limit must answer 429 with Retry-After")
	}

	for _, ip := range []string{"198.51.100.11", "198.51.100.12", "198.51.100.13"} {
		if got := call(ip, map[string]string{"email": "same@example.test", "channel": "email"}); got.Code != http.StatusAccepted {
			t.Fatalf("request for the same address got %d, want 202", got.Code)
		}
	}
	rejected = call("198.51.100.14", map[string]string{"email": " SAME@example.test ", "channel": "sms"})
	if rejected.Code != http.StatusTooManyRequests || rejected.Header().Get("Retry-After") == "" {
		t.Fatal("normalized address limit must apply across IPs and channels")
	}
}
