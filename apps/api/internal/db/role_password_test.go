package db

import (
	"context"
	"net/url"
	"os"
	"testing"
)

// Story: mandanten-und-zugriff: Passwort der App-Rolle gesetzt
func TestSetRolePasswordAcceptsAnyCharacters(t *testing.T) {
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

	const role = "matthias_pw_test"
	if _, err := owner.Exec(ctx, `DROP ROLE IF EXISTS `+role); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `CREATE ROLE `+role+` LOGIN PASSWORD 'initial'`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		c, err := Open(ctx, ownerURL)
		if err == nil {
			_, _ = c.Exec(ctx, `DROP ROLE IF EXISTS `+role)
			c.Close()
		}
	})

	password := `s3cret'; DROP TABLE tenants; --"\`
	if err := SetRolePassword(ctx, owner, role, password); err != nil {
		t.Fatal(err)
	}

	u, _ := url.Parse(ownerURL)
	connect := func(pw string) error {
		u.User = url.UserPassword(role, pw)
		p, err := Open(ctx, u.String())
		if err == nil {
			p.Close()
		}
		return err
	}
	if err := connect(password); err != nil {
		t.Fatalf("login with the new password failed: %v", err)
	}
	if err := connect("initial"); err == nil {
		t.Fatal("the old password still works")
	}
}
