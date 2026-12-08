package api

import (
	"bytes"
	"context"
	"net/http"
	"net/url"
	"os"
	osexec "os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
)

const setupBaseURL = "https://nahbar.example"

var (
	tenantBinaryOnce sync.Once
	tenantBinary     string
	tenantBinaryErr  error
	setupLink        = regexp.MustCompile(`https://nahbar\.example/passwort-festlegen\?token=\S+`)
)

// tenantCommand builds the operator command once and runs it with exactly the
// given environment, the way the operator would on the server.
func tenantCommand(t *testing.T, env []string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	tenantBinaryOnce.Do(func() {
		dir, err := os.MkdirTemp("", "tenant-cmd")
		if err != nil {
			tenantBinaryErr = err
			return
		}
		tenantBinary = filepath.Join(dir, "tenant")
		if out, err := osexec.Command("go", "build", "-o", tenantBinary, "../../cmd/tenant").CombinedOutput(); err != nil {
			tenantBinaryErr = &buildError{err, string(out)}
		}
	})
	if tenantBinaryErr != nil {
		t.Fatalf("build the tenant command: %v", tenantBinaryErr)
	}
	cmd := osexec.Command(tenantBinary, args...)
	cmd.Env = env
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	if exit, ok := err.(*osexec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return code, out.String(), errOut.String()
}

type buildError struct {
	err error
	out string
}

func (b *buildError) Error() string { return b.err.Error() + ": " + b.out }

// operator runs the command with the owner connection of the test database.
func (e *itEnv) operator(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	return tenantCommand(t, []string{
		"MIGRATE_DATABASE_URL=" + os.Getenv("TEST_DATABASE_URL"),
		"PUBLIC_BASE_URL=" + setupBaseURL, "TZ=UTC", "PATH=" + os.Getenv("PATH"),
	}, args...)
}

// onboard creates a tenant through the command and returns its link.
func (e *itEnv) onboard(t *testing.T, slug, email string, extra ...string) string {
	t.Helper()
	t.Cleanup(func() {
		_, _ = e.owner.Exec(context.Background(), `DELETE FROM tenants WHERE slug = $1 OR slug = $2`, slug, slug+"-neu")
	})
	args := append([]string{"create", "--name", "Setup " + slug, "--slug", slug, "--admin-email", email, "--admin-name", "Erika Büro"}, extra...)
	code, out, stderr := e.operator(t, args...)
	link := setupLink.FindString(out)
	if code != 0 || link == "" {
		t.Fatalf("create: exit %d\n%s%s", code, out, stderr)
	}
	return link
}

func (e *itEnv) setPassword(t *testing.T, link, password string) int {
	t.Helper()
	u, _ := url.Parse(link)
	status, _ := e.call(t, "POST", "/api/v1/auth/set-password", "",
		map[string]string{"token": u.Query().Get("token"), "password": password})
	return status
}

func (e *itEnv) signIn(t *testing.T, email, password string) (int, string) {
	t.Helper()
	status, out := e.call(t, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": password})
	token, _ := out["token"].(string)
	return status, token
}

// Story: mandanten-einrichtung: Neuer Mandant
func TestOperatorCreatesATenantWithAnOfficeLoginAndLink(t *testing.T) {
	e := newEnv(t)
	slug := "setup-neu-" + e.scalar(t, `SELECT substr(md5(random()::text),1,6)`)
	email := "buero@" + slug + ".test"
	link := e.onboard(t, slug, email, "--ik", "260512345", "--zip", "40210")

	if hasPassword := e.scalar(t, `SELECT (password_hash IS NOT NULL)::text FROM users WHERE lower(email)=$1`, email); hasPassword != "false" {
		t.Fatal("the login has a password before the link is used")
	}
	_, out, _ := e.operator(t, "list")
	if !regexp.MustCompile(slug + `\s+Setup ` + slug + `\s+1\s`).MatchString(out) {
		t.Errorf("list lacks the new tenant:\n%s", out)
	}
	if status, _ := e.signIn(t, email, "a-strong-passphrase"); status != http.StatusUnauthorized {
		t.Fatalf("sign-in before the link: %d, want 401", status)
	}
	if status := e.setPassword(t, link, "a-strong-passphrase"); status != http.StatusNoContent {
		t.Fatalf("set-password: %d", status)
	}
	status, token := e.signIn(t, email, "a-strong-passphrase")
	if status != http.StatusOK {
		t.Fatalf("sign-in after the link: %d", status)
	}
	me := e.expect(t, 200, "GET", "/api/v1/me", token, nil)
	if roles, _ := me["roles"].([]any); len(roles) != 1 || roles[0].(map[string]any)["key"] != "buero" {
		t.Errorf("roles = %v, want buero only", me["roles"])
	}
	if left := e.scalar(t, `SELECT (extract(epoch FROM expires_at - now()) / 3600)::int::text FROM password_tokens
		WHERE user_id = (SELECT id FROM users WHERE lower(email)=$1) ORDER BY created_at DESC LIMIT 1`, email); left != "71" && left != "72" {
		t.Errorf("link valid for another %s hours, want 72", left)
	}
}

// Story: mandanten-einrichtung: Wiederholter Aufruf
func TestOperatorCreateTwiceChangesNothing(t *testing.T) {
	e := newEnv(t)
	slug := "setup-twice-" + e.scalar(t, `SELECT substr(md5(random()::text),1,6)`)
	e.onboard(t, slug, "buero@"+slug+".test")

	code, out, stderr := e.operator(t, "create", "--name", "Anderer Name", "--slug", slug,
		"--admin-email", "zweiter@"+slug+".test", "--admin-name", "Zweiter")
	if code != 0 || stderr != "" || setupLink.MatchString(out) || !strings.Contains(out, "admin-reset") {
		t.Fatalf("second create: exit %d\n%s%s", code, out, stderr)
	}
	if name := e.scalar(t, `SELECT name FROM tenants WHERE slug=$1`, slug); name != "Setup "+slug {
		t.Errorf("name = %q, the second call changed it", name)
	}
	if users := e.scalar(t, `SELECT count(*)::text FROM users WHERE tenant_id=(SELECT id FROM tenants WHERE slug=$1)`, slug); users != "1" {
		t.Errorf("%s users, want only the first login", users)
	}
}

// Story: mandanten-einrichtung: Vergebene E-Mail-Adresse
func TestOperatorCreateRefusesATakenEmail(t *testing.T) {
	e := newEnv(t)
	slug := "setup-mail-" + e.scalar(t, `SELECT substr(md5(random()::text),1,6)`)
	email := "buero@" + slug + ".test"
	e.onboard(t, slug, email)

	other := slug + "-zwei"
	t.Cleanup(func() { _, _ = e.owner.Exec(context.Background(), `DELETE FROM tenants WHERE slug=$1`, other) })
	code, out, stderr := e.operator(t, "create", "--name", "Zweiter Träger", "--slug", other,
		"--admin-email", strings.ToUpper(email), "--admin-name", "Y")
	if code == 0 || setupLink.MatchString(out) {
		t.Fatalf("exit %d, want a failure without a link\n%s%s", code, out, stderr)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM tenants WHERE slug=$1`, other); n != "0" {
		t.Error("the tenant was created although the login failed")
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM users WHERE lower(email)=lower($1)`, email); n != "1" {
		t.Errorf("%s logins with the address, want the existing one only", n)
	}
}

// Story: mandanten-einrichtung: Passwort vergessen
func TestOperatorResetInvalidatesOldPasswordSessionsAndLinks(t *testing.T) {
	e := newEnv(t)
	slug := "setup-reset-" + e.scalar(t, `SELECT substr(md5(random()::text),1,6)`)
	email := "buero@" + slug + ".test"
	first := e.onboard(t, slug, email)
	if status := e.setPassword(t, first, "the-old-passphrase"); status != http.StatusNoContent {
		t.Fatalf("set-password: %d", status)
	}
	_, session := e.signIn(t, email, "the-old-passphrase")
	e.expect(t, 200, "GET", "/api/v1/me", session, nil)
	_, outOpen, _ := e.operator(t, "admin-reset", "--tenant", slug, "--email", email)
	openLink := setupLink.FindString(outOpen)

	code, out, stderr := e.operator(t, "admin-reset", "--tenant", slug, "--email", email)
	fresh := setupLink.FindString(out)
	if code != 0 || fresh == "" {
		t.Fatalf("admin-reset: exit %d\n%s%s", code, out, stderr)
	}
	if status, _ := e.signIn(t, email, "the-old-passphrase"); status != http.StatusUnauthorized {
		t.Errorf("sign-in with the old password: %d, want 401", status)
	}
	if status, _ := e.call(t, "GET", "/api/v1/me", session, nil); status != http.StatusUnauthorized {
		t.Errorf("old session: %d, want 401", status)
	}
	if status := e.setPassword(t, openLink, "via-the-older-link"); status == http.StatusNoContent {
		t.Error("a link issued before the newest one still works")
	}
	if status := e.setPassword(t, fresh, "the-new-passphrase"); status != http.StatusNoContent {
		t.Fatalf("set-password with the new link: %d", status)
	}
	if status, _ := e.signIn(t, email, "the-new-passphrase"); status != http.StatusOK {
		t.Errorf("sign-in with the new password: %d", status)
	}
}

// Story: mandanten-einrichtung: Gesperrter Zugang
func TestOperatorResetUnblocksTheOfficeLogin(t *testing.T) {
	e := newEnv(t)
	slug := "setup-lock-" + e.scalar(t, `SELECT substr(md5(random()::text),1,6)`)
	email := "buero@" + slug + ".test"
	e.setPassword(t, e.onboard(t, slug, email), "the-old-passphrase")
	e.exec(t, `UPDATE users SET active=false WHERE lower(email)=$1`, email)
	if status, _ := e.signIn(t, email, "the-old-passphrase"); status == http.StatusOK {
		t.Fatal("a blocked login can sign in")
	}

	code, out, stderr := e.operator(t, "admin-reset", "--tenant", slug, "--email", email)
	link := setupLink.FindString(out)
	if code != 0 || link == "" {
		t.Fatalf("admin-reset: exit %d\n%s%s", code, out, stderr)
	}
	if active := e.scalar(t, `SELECT active::text FROM users WHERE lower(email)=$1`, email); active != "true" {
		t.Errorf("active = %s, want true", active)
	}
	if status := e.setPassword(t, link, "the-new-passphrase"); status != http.StatusNoContent {
		t.Fatalf("the link: %d", status)
	}
	if status, _ := e.signIn(t, email, "the-new-passphrase"); status != http.StatusOK {
		t.Errorf("sign-in: %d", status)
	}
}

// Story: mandanten-einrichtung: Slug ändern
func TestOperatorEditChangesTheSlugAndKeepsTheRest(t *testing.T) {
	e := newEnv(t)
	slug := "setup-slug-" + e.scalar(t, `SELECT substr(md5(random()::text),1,6)`)
	e.onboard(t, slug, "buero@"+slug+".test", "--city", "Düsseldorf", "--ik", "260512345")

	code, out, stderr := e.operator(t, "edit", "--tenant", slug, "--slug", slug+"-neu")
	if code != 0 {
		t.Fatalf("edit: exit %d\n%s%s", code, out, stderr)
	}
	_, list, _ := e.operator(t, "list")
	if !strings.Contains(list, slug+"-neu ") || regexp.MustCompile(slug+`\s+Setup`).MatchString(list) {
		t.Errorf("list does not show the tenant under the new slug only:\n%s", list)
	}
	var name, city, ik string
	if err := e.owner.QueryRow(context.Background(), `SELECT name, city, ik_number FROM tenants WHERE slug=$1`, slug+"-neu").
		Scan(&name, &city, &ik); err != nil {
		t.Fatal(err)
	}
	if name != "Setup "+slug || city != "Düsseldorf" || ik != "260512345" {
		t.Errorf("master data = %q %q %q, want it unchanged", name, city, ik)
	}
	if code, _, _ := e.operator(t, "edit", "--tenant", slug+"-neu", "--ik", "12"); code == 0 {
		t.Error("an IK number without nine digits was accepted")
	}
}

// Story: mandanten-einrichtung: Fehlende Verbindung
func TestOperatorCommandWithoutOwnerConnectionAborts(t *testing.T) {
	// The app connection is no replacement for the owner connection.
	code, out, stderr := tenantCommand(t, []string{"DATABASE_URL=postgres://matthias_app@localhost/x", "TZ=UTC", "PATH=" + os.Getenv("PATH")}, "list")
	if code != 1 || out != "" || !strings.Contains(stderr, "MIGRATE_DATABASE_URL") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, stderr)
	}
}
