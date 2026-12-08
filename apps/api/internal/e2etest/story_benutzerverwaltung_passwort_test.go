//go:build e2e

package e2etest

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/auth"
	"matthias/api/internal/config"
	"matthias/api/internal/db"
)

func TestStoriesBenutzerverwaltungPasswort(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))

	// activeAccount is a login with a password and one signed-in session.
	activeAccount := func(t *testing.T) (storyAccount, string, *session) {
		t.Helper()
		acc := inviteStoryAccount(t, office, "betreuungskraft")
		password := acc.activate(t, base)
		return acc, password, acc.signIn(t, base, password, http.StatusOK)
	}

	// Story: benutzerverwaltung: Zurücksetzen sperrt das alte Passwort
	t.Run("Zurücksetzen sperrt das alte Passwort", func(t *testing.T) {
		acc, oldPassword, _ := activeAccount(t)
		link := office.must(t, http.StatusOK, "POST", "/api/v1/users/"+acc.id+"/password-reset", nil).object(t)["token"].(string)

		acc.signIn(t, base, oldPassword, http.StatusUnauthorized)

		acc.link = link
		newPassword := acc.activate(t, base)
		acc.signIn(t, base, oldPassword, http.StatusUnauthorized)
		acc.signIn(t, base, newPassword, http.StatusOK)
	})

	// Story: benutzerverwaltung: Häufiges Passwort
	t.Run("Häufiges Passwort", func(t *testing.T) {
		acc := inviteStoryAccount(t, office, "betreuungskraft")
		res := anonymous(base).must(t, http.StatusBadRequest, "POST", "/api/v1/auth/set-password",
			map[string]string{"token": acc.link, "password": "Passwort123"})
		if !strings.Contains(string(res.body), "Passwort") {
			t.Fatalf("answer %s gives no hint on the password rules", res.body)
		}
		acc.signIn(t, base, "Passwort123", http.StatusUnauthorized)
		// The link survives the rejected password.
		acc.signIn(t, base, acc.activate(t, base), http.StatusOK)
	})

	// Story: benutzerverwaltung: Falsches bisheriges Passwort
	t.Run("Falsches bisheriges Passwort", func(t *testing.T) {
		acc, password, sess := activeAccount(t)
		sess.must(t, http.StatusBadRequest, "POST", "/api/v1/auth/password",
			map[string]string{"currentPassword": storyPassword(), "newPassword": storyPassword()})
		acc.signIn(t, base, password, http.StatusOK)
		sess.must(t, http.StatusOK, "GET", "/api/v1/me", nil)
	})

	// Story: benutzerverwaltung: Erfolgreiche Änderung
	t.Run("Erfolgreiche Änderung", func(t *testing.T) {
		acc, oldPassword, sess := activeAccount(t)
		other := acc.signIn(t, base, oldPassword, http.StatusOK)
		newPassword := storyPassword()
		res := sess.must(t, http.StatusOK, "POST", "/api/v1/auth/password",
			map[string]string{"currentPassword": oldPassword, "newPassword": newPassword})
		fresh := &session{base: base, email: acc.email, token: res.object(t)["token"].(string)}

		acc.signIn(t, base, oldPassword, http.StatusUnauthorized)
		acc.signIn(t, base, newPassword, http.StatusOK)
		sess.must(t, http.StatusUnauthorized, "GET", "/api/v1/me", nil)
		other.must(t, http.StatusUnauthorized, "GET", "/api/v1/me", nil)
		fresh.must(t, http.StatusOK, "GET", "/api/v1/me", nil)
	})

	// Story: benutzerverwaltung: Austrittsdatum überschritten
	t.Run("Austrittsdatum überschritten", func(t *testing.T) {
		acc, password, sess := activeAccount(t)
		acc.employee["exitDate"] = day(localToday().AddDate(0, 0, -1))
		office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+acc.employeeID, acc.employee)

		acc.signIn(t, base, password, http.StatusUnauthorized)
		sess.must(t, http.StatusUnauthorized, "GET", "/api/v1/me", nil)
	})

	// Story: benutzerverwaltung: Rollenwechsel
	t.Run("Rollenwechsel", func(t *testing.T) {
		acc, _, sess := activeAccount(t)
		office.must(t, http.StatusOK, "PUT", "/api/v1/users/"+acc.id+"/roles", map[string]any{"roles": []string{"teamleitung"}})
		sess.must(t, http.StatusUnauthorized, "GET", "/api/v1/me", nil)
	})

	// Story: benutzerverwaltung: Audit ohne Geheimnisse
	t.Run("Audit ohne Geheimnisse", func(t *testing.T) {
		acc, password, _ := activeAccount(t)
		link := office.must(t, http.StatusOK, "POST", "/api/v1/users/"+acc.id+"/password-reset", nil).object(t)["token"].(string)
		officeID := office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)["id"].(string)

		feed := office.must(t, http.StatusOK, "GET", "/api/v1/changes?entity=user&entityId="+acc.id+"&limit=100", nil)
		var issued map[string]any
		for _, item := range feed.items(t) {
			if item["action"] == "issue_link" {
				issued = item
			}
		}
		if issued == nil {
			t.Fatalf("no issue_link entry for the reset link: %s", feed.body)
		}
		if issued["actorUserId"] != officeID || issued["entityId"] != acc.id {
			t.Fatalf("entry names actor %v and login %v, want %s and %s", issued["actorUserId"], issued["entityId"], officeID, acc.id)
		}
		for _, secret := range []string{link, acc.link, password, "password_hash", "passwordHash"} {
			if strings.Contains(string(feed.body), secret) {
				t.Fatalf("the audit trail leaks %q", secret)
			}
		}
	})

	// The two stories below need a clock on links and a failure budget of
	// their own, so they run against an API in this process.
	// Story: benutzerverwaltung: Abgelaufener Link
	t.Run("Abgelaufener Link", func(t *testing.T) {
		own := startDeliveryStoryAPI(t, "", "")
		unknown := anonymous(own).must(t, http.StatusBadRequest, "POST", "/api/v1/auth/set-password",
			map[string]string{"token": storyPassword(), "password": storyPassword()})

		acc := inviteStoryAccount(t, office, "betreuungskraft")
		expireLink(t, office, acc.link)
		expired := anonymous(own).must(t, http.StatusBadRequest, "POST", "/api/v1/auth/set-password",
			map[string]string{"token": acc.link, "password": storyPassword()})
		if string(expired.body) != string(unknown.body) {
			t.Fatalf("expired link answers %s, unknown link %s", expired.body, unknown.body)
		}
		if acc.hasPassword(t, office) {
			t.Fatal("the expired link set a password")
		}
	})

	// Story: benutzerverwaltung: Zu viele Fehlversuche
	t.Run("Zu viele Fehlversuche", func(t *testing.T) {
		own := startDeliveryStoryAPI(t, "", "")
		limit := config.Load().LoginMaxFailures
		for i := 0; i < limit; i++ {
			anonymous(own).must(t, http.StatusBadRequest, "POST", "/api/v1/auth/set-password",
				map[string]string{"token": storyPassword(), "password": storyPassword()})
		}
		res := anonymous(own).must(t, http.StatusTooManyRequests, "POST", "/api/v1/auth/set-password",
			map[string]string{"token": storyPassword(), "password": storyPassword()})
		if seconds, err := strconv.Atoi(res.header.Get("Retry-After")); err != nil || seconds <= 0 {
			t.Fatalf("Retry-After = %q, want a positive number of seconds", res.header.Get("Retry-After"))
		}
	})
}

// expireLink ages the invitation link by four days, the way waiting does.
func expireLink(t *testing.T, office *session, link string) {
	t.Helper()
	cfg := config.Load()
	if err := requireLocalDeliveryDatabase(cfg.DatabaseURL); err != nil {
		t.Fatal(err)
	}
	pool, err := db.Open(t.Context(), cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tenantID := office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)["tenantId"].(string)
	err = pgx.BeginFunc(context.Background(), pool, func(tx pgx.Tx) error {
		if err := db.WithActor(t.Context(), tx, db.Actor{TenantID: tenantID, Channel: "system", Job: "e2e-expire-link"}); err != nil {
			return err
		}
		tag, err := tx.Exec(t.Context(), `UPDATE password_tokens SET expires_at = now() - interval '1 day' WHERE token_hash = $1`, auth.HashToken(link))
		if err == nil && tag.RowsAffected() != 1 {
			t.Fatalf("aged %d links, want 1", tag.RowsAffected())
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
