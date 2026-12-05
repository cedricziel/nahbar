package main

import (
	"bytes"
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"matthias/api/internal/db"
)

func runWith(t *testing.T, env map[string]string, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), args, func(k string) string { return env[k] }, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestRefusesToRunWithoutTheOwnerConnection(t *testing.T) {
	code, _, stderr := runWith(t, map[string]string{"DATABASE_URL": "postgres://app@localhost/x"}, "list")
	if code != 1 || !strings.Contains(stderr, "MIGRATE_DATABASE_URL") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
}

func TestUsageErrors(t *testing.T) {
	env := map[string]string{"MIGRATE_DATABASE_URL": "postgres://unused"}
	for _, args := range [][]string{
		nil,
		{"drop"},
		{"admin-reset", "--tenant", "x"},
		{"edit", "--name", "X"},
		{"list", "extra"},
	} {
		if code, _, _ := runWith(t, env, args...); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
	if code, _, stderr := runWith(t, env, "create", "--name", "X", "--admin-email", "a@b.de", "--admin-name", "A"); code != 1 ||
		!strings.Contains(stderr, "PUBLIC_BASE_URL") {
		t.Errorf("create without base URL: exit %d, %q", code, stderr)
	}
}

var linkPattern = regexp.MustCompile(`https://nahbar\.example/passwort-festlegen\?token=\S+`)

func TestCreateListResetEdit(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM tenants WHERE slug LIKE 'cli-traeger%'`) })
	env := map[string]string{"MIGRATE_DATABASE_URL": url, "PUBLIC_BASE_URL": "https://nahbar.example"}

	code, out, stderr := runWith(t, env, "create", "--name", "CLI Träger", "--zip", "40210", "--ik", "260512345",
		"--admin-email", "buero@cli-traeger.test", "--admin-name", "Erika Büro")
	if code != 0 || !strings.Contains(out, "cli-traeger") || !linkPattern.MatchString(out) {
		t.Fatalf("create: exit %d\n%s%s", code, out, stderr)
	}
	code, out, _ = runWith(t, env, "create", "--name", "CLI Träger", "--admin-email", "x@cli.test", "--admin-name", "X")
	if code != 0 || linkPattern.MatchString(out) || !strings.Contains(out, "admin-reset") {
		t.Errorf("second create: exit %d\n%s", code, out)
	}
	if code, out, _ = runWith(t, env, "list"); code != 0 || !regexp.MustCompile(`cli-traeger\s+CLI Träger\s+1\s`).MatchString(out) {
		t.Errorf("list: exit %d\n%s", code, out)
	}
	code, out, stderr = runWith(t, env, "admin-reset", "--tenant", "cli-traeger", "--email", "buero@cli-traeger.test")
	if code != 0 || !linkPattern.MatchString(out) {
		t.Errorf("admin-reset: exit %d\n%s%s", code, out, stderr)
	}
	if code, _, stderr = runWith(t, env, "edit", "--tenant", "cli-traeger", "--ik", "12"); code != 1 || !strings.Contains(stderr, "--ik") {
		t.Errorf("edit with a bad IK: exit %d, %q", code, stderr)
	}
	if code, out, _ = runWith(t, env, "edit", "--tenant", "cli-traeger", "--slug", "cli-traeger-koeln"); code != 0 ||
		!strings.Contains(out, "cli-traeger-koeln") {
		t.Errorf("edit: exit %d\n%s", code, out)
	}
}
