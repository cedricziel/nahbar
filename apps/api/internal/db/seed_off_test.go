package db

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Story: mandanten-und-zugriff: Produktivstart ohne Demo-Daten
func TestSeedCommandCreatesNothingWithoutSeedDemo(t *testing.T) {
	ownerURL := os.Getenv("TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	ctx := context.Background()
	owner, err := Open(ctx, ownerURL)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()

	b := make([]byte, 4)
	_, _ = rand.Read(b)
	name := "seed_off_" + hex.EncodeToString(b)
	if _, err := owner.Exec(ctx, `CREATE DATABASE `+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = owner.Exec(ctx, `DROP DATABASE IF EXISTS `+name+` WITH (FORCE)`) })
	u, err := url.Parse(ownerURL)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name

	bin := filepath.Join(t.TempDir(), "seed")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/seed").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(), "SEED_DEMO=", "MIGRATE_DATABASE_URL="+u.String())
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("seed without SEED_DEMO failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "demo seeding is off") {
		t.Fatalf("seed output %q does not say that seeding is off", out)
	}

	// The scratch database was never migrated: any tenant insert would have failed above,
	// and no table of any kind was created.
	scratch, err := Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer scratch.Close()
	var tables int
	if err := scratch.QueryRow(ctx, `SELECT count(*) FROM pg_tables WHERE schemaname='public'`).Scan(&tables); err != nil || tables != 0 {
		t.Fatalf("tables=%d err=%v, want an untouched database", tables, err)
	}
}
