//go:build e2e

package e2etest

import (
	"bytes"
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/api"
	"matthias/api/internal/config"
	"matthias/api/internal/db"
)

const forgotPasswordPath = "/api/v1/auth/forgot-password"

func TestStoriesZugangsversand(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	const noChannel = "kein E-Mail- und SMS-Versand im System (zugangsversand 1.1)"

	// Story: zugangsversand: Petra hat E-Mail und Mobilnummer
	t.Run("Petra hat E-Mail und Mobilnummer", func(t *testing.T) { pending(t, noChannel) })

	// Story: zugangsversand: Nur E-Mail hinterlegt
	t.Run("Nur E-Mail hinterlegt", func(t *testing.T) { pending(t, noChannel) })

	// Story: zugangsversand: Kein Kanal erreichbar
	t.Run("Kein Kanal erreichbar", func(t *testing.T) { pending(t, noChannel) })

	// Story: zugangsversand: Nicole sendet die Einladung erneut
	// No delivery channel exists yet, so the new link goes to Nicole, who
	// hands it over (the spec's answer when no channel is reached).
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
		token := resetStoryToken(t, messages, petra.employee["phone"].(string))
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
		resetStoryToken(t, messages, petra.employee["phone"].(string))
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
		resetStoryToken(t, messages, petra.employee["phone"].(string))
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
	cfg := config.Load()
	dsn, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil || (dsn.Hostname() != "localhost" && dsn.Hostname() != "127.0.0.1" && dsn.Hostname() != "::1") {
		t.Fatal("reset stories need a local throwaway database")
	}
	pool, err := db.Open(t.Context(), cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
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

	cfg.PublicBaseURL = "https://nahbar.example"
	cfg.DeliveryEmailAddress = ""
	cfg.DeliverySMSURL = gateway.URL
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
	return web.URL, messages
}

func resetStoryAccount(t *testing.T, base string) (storyAccount, string) {
	t.Helper()
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	account := inviteStoryAccount(t, office, "betreuungskraft")
	password := account.activate(t, base)
	account.employee["phone"] = fmt.Sprintf("+4917%08d", rand.IntN(100_000_000))
	office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+account.employeeID, account.employee)
	return account, password
}

func resetStoryToken(t *testing.T, messages <-chan url.Values, to string) string {
	t.Helper()
	select {
	case message := <-messages:
		if message.Get("to") != to {
			t.Fatal("SMS went to the wrong recipient")
		}
		_, link, found := strings.Cut(message.Get("text"), "https://")
		parsed, err := url.Parse("https://" + link)
		if !found || err != nil || parsed.Host != "nahbar.example" ||
			parsed.Path != "/passwort-festlegen" || parsed.Query().Get("token") == "" {
			t.Fatal("SMS did not contain a password reset link")
		}
		return parsed.Query().Get("token")
	case <-time.After(5 * time.Second):
		t.Fatal("SMS did not reach the test gateway")
		return ""
	}
}
