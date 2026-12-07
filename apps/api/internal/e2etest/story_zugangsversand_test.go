//go:build e2e

package e2etest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/accessdelivery/deliverytest"
	"matthias/api/internal/api"
	"matthias/api/internal/config"
	"matthias/api/internal/db"
)

const forgotPasswordPath = "/api/v1/auth/forgot-password"

func TestStoriesZugangsversand(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	// Story: zugangsversand: Petra hat E-Mail und Mobilnummer
	t.Run("Petra hat E-Mail und Mobilnummer", func(t *testing.T) {
		mailbox := deliverytest.ListenSMTP(t, 250)
		gateway, messages := storySMSGateway(t)
		base := startDeliveryStoryAPI(t, mailbox.Address, gateway)
		phone := storyPhone()
		petra, created := createInvitationStoryUser(t, base, phone)
		checkStoryInvitationDelivery(t, created, "sent", "sent", false)

		emailToken := storyEmailToken(t, mailbox, petra.email)
		if smsToken := storySMSToken(t, messages, phone); smsToken != emailToken {
			t.Fatal("email and SMS contained different invitation links")
		}
		petra.link = emailToken
		petra.signIn(t, base, petra.activate(t, base), http.StatusOK)
	})

	// Story: zugangsversand: Nur E-Mail hinterlegt
	t.Run("Nur E-Mail hinterlegt", func(t *testing.T) {
		mailbox := deliverytest.ListenSMTP(t, 250)
		gateway, messages := storySMSGateway(t)
		base := startDeliveryStoryAPI(t, mailbox.Address, gateway)
		petra, created := createInvitationStoryUser(t, base, "")
		checkStoryInvitationDelivery(t, created, "sent", "missing", false)

		petra.link = storyEmailToken(t, mailbox, petra.email)
		select {
		case <-messages:
			t.Fatal("SMS gateway was called for a login without a phone number")
		default:
		}
		petra.signIn(t, base, petra.activate(t, base), http.StatusOK)
	})

	// Story: zugangsversand: Kein Kanal erreichbar
	t.Run("Kein Kanal erreichbar", func(t *testing.T) {
		mailbox := deliverytest.ListenSMTP(t, 554)
		base := startDeliveryStoryAPI(t, mailbox.Address, "")
		petra, created := createInvitationStoryUser(t, base, "")
		checkStoryInvitationDelivery(t, created, "failed", "missing", true)

		petra.link, _ = created["link"].(map[string]any)["token"].(string)
		if petra.link == "" || petra.link != storyEmailToken(t, mailbox, petra.email) {
			t.Fatal("fallback did not return the same invitation link")
		}
		petra.signIn(t, base, petra.activate(t, base), http.StatusOK)
	})

	// Story: zugangsversand: Nicole sendet die Einladung erneut
	t.Run("Nicole sendet die Einladung erneut", func(t *testing.T) {
		nicole := storyTeamLead(t, base, office)
		petra := inviteStoryAccount(t, office, "betreuungskraft")
		again := nicole.must(t, http.StatusOK, "POST", "/api/v1/users/"+petra.id+"/invitation", nil).object(t)
		token, _ := again["token"].(string)
		if token == "" || token == petra.link {
			t.Fatalf("no new link: %v", again)
		}
		anonymous(base).must(t, http.StatusBadRequest, "POST", "/api/v1/auth/set-password",
			map[string]string{"token": petra.link, "password": storyPassword()})
		petra.link = token
		petra.signIn(t, base, petra.activate(t, base), http.StatusOK)
	})

	// Story: zugangsversand: Gesperrter Zugang
	t.Run("Gesperrter Zugang", func(t *testing.T) {
		nicole := storyTeamLead(t, base, office)
		petra := inviteStoryAccount(t, office, "betreuungskraft")
		office.must(t, http.StatusOK, "POST", "/api/v1/users/"+petra.id+"/block", nil)
		if out := nicole.must(t, http.StatusConflict, "POST", "/api/v1/users/"+petra.id+"/invitation", nil).object(t); out["token"] != nil {
			t.Fatalf("a blocked login got a link: %v", out)
		}
	})

	// Story: zugangsversand: Petra setzt ihr Passwort selbst zurück
	t.Run("Petra setzt ihr Passwort selbst zurück", func(t *testing.T) {
		base, messages := resetStoryAPI(t)
		petra, oldPassword := resetStoryAccount(t, base)
		prior := petra.signIn(t, base, oldPassword, http.StatusOK)
		anon := anonymous(base)
		anon.must(t, http.StatusAccepted, "POST", forgotPasswordPath,
			map[string]string{"email": petra.email, "channel": "sms"})
		token := storySMSToken(t, messages, petra.employee["phone"].(string))
		newPassword := storyPassword()
		anon.must(t, http.StatusNoContent, "POST", "/api/v1/auth/set-password",
			map[string]string{"token": token, "password": newPassword})
		petra.signIn(t, base, newPassword, http.StatusOK)
		prior.must(t, http.StatusUnauthorized, "GET", "/api/v1/me", nil)
	})

	// Story: zugangsversand: Unbekannte Adresse
	t.Run("Unbekannte Adresse", func(t *testing.T) {
		base, messages := resetStoryAPI(t)
		petra, _ := resetStoryAccount(t, base)
		anon := anonymous(base)
		known := anon.must(t, http.StatusAccepted, "POST", forgotPasswordPath,
			map[string]string{"email": petra.email, "channel": "sms"})
		storySMSToken(t, messages, petra.employee["phone"].(string))
		unknown := anon.must(t, http.StatusAccepted, "POST", forgotPasswordPath,
			map[string]string{"email": "unknown-" + petra.email, "channel": "sms"})
		if !bytes.Equal(known.body, unknown.body) {
			t.Fatal("known and unknown addresses got different answers")
		}
	})

	// Story: zugangsversand: Altes Passwort bleibt gültig
	t.Run("Altes Passwort bleibt gültig", func(t *testing.T) {
		base, messages := resetStoryAPI(t)
		petra, oldPassword := resetStoryAccount(t, base)
		anonymous(base).must(t, http.StatusAccepted, "POST", forgotPasswordPath,
			map[string]string{"email": petra.email, "channel": "sms"})
		storySMSToken(t, messages, petra.employee["phone"].(string))
		petra.signIn(t, base, oldPassword, http.StatusOK)
	})

	// Story: zugangsversand: Zu viele Anforderungen
	t.Run("Zu viele Anforderungen", func(t *testing.T) {
		base, _ := resetStoryAPI(t)
		anon := anonymous(base)
		for i := 0; i < 10; i++ {
			anon.must(t, http.StatusAccepted, "POST", forgotPasswordPath,
				map[string]string{"email": fmt.Sprintf("unknown-%d@example.invalid", i), "channel": "email"})
		}
		limited := anon.must(t, http.StatusTooManyRequests, "POST", forgotPasswordPath,
			map[string]string{"email": "other@example.invalid", "channel": "email"})
		if limited.header.Get("Retry-After") == "" {
			t.Fatal("missing Retry-After header")
		}
	})
}

func resetStoryAPI(t *testing.T) (string, <-chan url.Values) {
	t.Helper()
	gateway, messages := storySMSGateway(t)
	return startDeliveryStoryAPI(t, "", gateway), messages
}

func storySMSGateway(t *testing.T) (string, <-chan url.Values) {
	t.Helper()
	messages := make(chan url.Values, 8)
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		select {
		case messages <- r.PostForm:
			w.WriteHeader(http.StatusAccepted)
		default:
			w.WriteHeader(http.StatusTooManyRequests)
		}
	}))
	t.Cleanup(gateway.Close)
	return gateway.URL, messages
}

func startDeliveryStoryAPI(t *testing.T, smtpAddress, smsURL string) string {
	t.Helper()
	cfg := config.Load()
	if err := requireLocalDeliveryDatabase(cfg.DatabaseURL); err != nil {
		t.Fatal(err)
	}
	pool, err := db.Open(t.Context(), cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	cfg.PublicBaseURL = "https://nahbar.example"
	cfg.DeliveryEmailAddress = smtpAddress
	cfg.DeliveryEmailFrom = "login@nahbar.example"
	cfg.DeliveryEmailUser = ""
	cfg.DeliveryEmailPassword = ""
	cfg.DeliverySMSURL = smsURL
	cfg.DeliverySMSToken = ""
	cfg.ClientIPHeader = ""
	srv := api.New(cfg, pool)
	web := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		web.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Close(ctx); err != nil {
			t.Errorf("close story API: %v", err)
		}
	})
	return web.URL
}

func requireLocalDeliveryDatabase(databaseURL string) error {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return errors.New("invalid database configuration for delivery stories")
	}
	isLoopback := func(host string) bool {
		return strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()
	}
	if !isLoopback(cfg.ConnConfig.Host) {
		return errors.New("delivery stories need a local throwaway database")
	}
	for _, fallback := range cfg.ConnConfig.Fallbacks {
		if !isLoopback(fallback.Host) {
			return errors.New("delivery stories need a local throwaway database")
		}
	}
	return nil
}

func TestDeliveryStoryDatabaseGuard(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if err := requireLocalDeliveryDatabase(config.Load().DatabaseURL); err != nil {
		t.Fatalf("the default development database is local: %v", err)
	}
	for _, dsn := range []string{
		"postgres://localhost/nahbar?host=db.example.invalid",
		"postgres://localhost,db.example.invalid/nahbar",
	} {
		if err := requireLocalDeliveryDatabase(dsn); err == nil {
			t.Fatal("non-loopback database host was accepted")
		}
	}
}

func createInvitationStoryUser(t *testing.T, base, phone string) (storyAccount, map[string]any) {
	t.Helper()
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	employeeID, employee := createStoryEmployeeIn(t, office, e2ePrefix)
	if phone != "" {
		employee["phone"] = phone
		office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+employeeID, employee)
	}
	email := "invite-" + strings.ToLower(storyPassword()) + "@example.invalid"
	created := office.must(t, http.StatusCreated, "POST", "/api/v1/users", map[string]any{
		"email": email, "roles": []string{"betreuungskraft"}, "employeeId": employeeID,
	}).object(t)
	id := created["user"].(map[string]any)["id"].(string)
	t.Cleanup(func() { office.must(t, http.StatusOK, "POST", "/api/v1/users/"+id+"/block", nil) })
	return storyAccount{id: id, email: email}, created
}

func checkStoryInvitationDelivery(t *testing.T, response map[string]any, email, sms string, fallback bool) {
	t.Helper()
	delivery, _ := response["delivery"].(map[string]any)
	if delivery["email"] != email || delivery["sms"] != sms || (response["link"] != nil) != fallback {
		t.Fatalf("delivery = %v, fallback = %t; want email = %s, SMS = %s, fallback = %t",
			delivery, response["link"] != nil, email, sms, fallback)
	}
	t.Logf("E-Mail %s, SMS %s, Link in der Antwort %t", email, sms, fallback)
}

func resetStoryAccount(t *testing.T, base string) (storyAccount, string) {
	t.Helper()
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	account := inviteStoryAccount(t, office, "betreuungskraft")
	password := account.activate(t, base)
	account.employee["phone"] = storyPhone()
	office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+account.employeeID, account.employee)
	return account, password
}

func storyPhone() string {
	return fmt.Sprintf("+4917%08d", rand.IntN(100_000_000))
}

func storySMSToken(t *testing.T, messages <-chan url.Values, to string) string {
	t.Helper()
	select {
	case message := <-messages:
		if message.Get("to") != to {
			t.Fatal("SMS went to the wrong recipient")
		}
		return storyDeliveryToken(t, message.Get("text"))
	case <-time.After(5 * time.Second):
		t.Fatal("SMS did not reach the test gateway")
		return ""
	}
}

func storyEmailToken(t *testing.T, mailbox deliverytest.SMTP, to string) string {
	t.Helper()
	select {
	case message := <-mailbox.Messages:
		if message.To != to {
			t.Fatal("email went to the wrong recipient")
		}
		return storyDeliveryToken(t, message.Body)
	default:
		t.Fatal("email did not reach the test relay")
		return ""
	}
}

func storyDeliveryToken(t *testing.T, text string) string {
	t.Helper()
	_, link, found := strings.Cut(text, "https://")
	parsed, err := url.Parse("https://" + strings.TrimSpace(link))
	if !found || err != nil || parsed.Host != "nahbar.example" ||
		parsed.Path != "/passwort-festlegen" || parsed.Query().Get("token") == "" {
		t.Fatal("test receiver did not get a password link")
	}
	return parsed.Query().Get("token")
}
