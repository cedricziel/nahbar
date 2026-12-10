package tenantadmin

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/auth"
	"matthias/api/internal/db"
)

const baseURL = "https://nahbar.example"

func TestSlugify(t *testing.T) {
	for name, want := range map[string]string{
		"Nahbar Köln":                     "nahbar-koeln",
		"  Betreuung & Hilfe – Süd GmbH ": "betreuung-hilfe-sued-gmbh",
		"Straße 12":                       "strasse-12",
	} {
		if got := Slugify(name); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestValidationNamesTheField(t *testing.T) {
	for _, tc := range []struct {
		values Values
		field  string
	}{
		{Values{"name": " "}, "name"},
		{Values{"name": "A", "slug": "Groß"}, "slug"},
		{Values{"name": "A", "slug": "ab", "zip": "4021"}, "zip"},
		{Values{"name": "A", "slug": "ab", "ik_number": "12345"}, "ik_number"},
		{Values{"name": "A", "slug": "ab", "email": "kontakt"}, "email"},
	} {
		var invalid InvalidError
		if err := tc.values.validate(); !errors.As(err, &invalid) || invalid.Field != tc.field {
			t.Errorf("validate(%v) = %v, want an error for %s", tc.values, err, tc.field)
		}
	}
	if err := (Values{"name": "A", "slug": "ab", "zip": "", "ik_number": ""}).validate(); err != nil {
		t.Errorf("empty optional fields: %v", err)
	}
}

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// newTenant creates a tenant whose slug and admin e-mail are unique to the
// test and deletes it afterwards.
func newTenant(t *testing.T, pool *pgxpool.Pool) (Tenant, Admin, Link) {
	t.Helper()
	ctx := context.Background()
	suffix := strings.ToLower(strings.ReplaceAll(t.Name(), "/", "-"))
	admin := Admin{Email: "  Buero@" + suffix + ".test ", Name: "Erika Büro"}
	tenant, link, existed, err := Create(ctx, pool,
		Values{"name": "Testträger " + suffix, "slug": "op-" + suffix, "zip": "40210", "ik_number": "123456789"},
		admin, baseURL+"/")
	if err != nil || existed {
		t.Fatalf("create: existed %v, %v", existed, err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM tenants WHERE id = $1`, tenant.ID) })
	admin.Email = "buero@" + suffix + ".test"
	return tenant, admin, link
}

// redeem sets password through the link as the public endpoint does.
func redeem(t *testing.T, pool *pgxpool.Pool, link Link, password string) bool {
	t.Helper()
	u, err := url.Parse(link.URL)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM redeem_password_token($1, $2)`,
		auth.HashToken(u.Query().Get("token")), hash).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n == 1
}

// signIn reports whether the login with email and password gets a session,
// and with which roles.
func signIn(t *testing.T, pool *pgxpool.Pool, email, password string) (bool, string) {
	t.Helper()
	var hash *string
	var roles string
	err := pool.QueryRow(context.Background(), `
		SELECT l.password_hash, (SELECT string_agg(role_key, ',') FROM user_roles WHERE user_id = l.user_id)
		FROM lookup_login_roles($1) l`, email).Scan(&hash, &roles)
	if err != nil {
		return false, ""
	}
	return hash != nil && auth.CheckPassword(*hash, password), roles
}

func TestCreateGivesTheOfficeLoginALink(t *testing.T) {
	pool := testPool(t)
	tenant, admin, link := newTenant(t, pool)

	if !strings.HasPrefix(link.URL, baseURL+"/passwort-festlegen?token=") {
		t.Fatalf("link = %q", link.URL)
	}
	if tenant.OfficeLogins != 1 {
		t.Errorf("office logins = %d", tenant.OfficeLogins)
	}
	if ok, _ := signIn(t, pool, admin.Email, "a-strong-passphrase"); ok {
		t.Fatal("the login has a password before the link is used")
	}
	if !redeem(t, pool, link, "a-strong-passphrase") {
		t.Fatal("link was not accepted")
	}
	ok, roles := signIn(t, pool, admin.Email, "a-strong-passphrase")
	if !ok || roles != "buero" {
		t.Errorf("sign-in after the link: %v with roles %q, want buero", ok, roles)
	}
	if redeem(t, pool, link, "another-passphrase") {
		t.Error("the link worked twice")
	}
}

func TestCreateTwiceChangesNothing(t *testing.T) {
	pool := testPool(t)
	tenant, admin, _ := newTenant(t, pool)

	again, link, existed, err := Create(context.Background(), pool,
		Values{"name": "Anderer Name", "slug": tenant.Slug}, Admin{Email: "other@example.test", Name: "X"}, baseURL)
	if err != nil || !existed || link.URL != "" || again.ID != tenant.ID || again.Name != tenant.Name {
		t.Fatalf("second create: %+v, %q, existed %v, %v", again, link.URL, existed, err)
	}
	var users int
	_ = pool.QueryRow(context.Background(), `SELECT count(*) FROM users WHERE tenant_id = $1`, tenant.ID).Scan(&users)
	if users != 1 {
		t.Errorf("users = %d, want only %s", users, admin.Email)
	}
}

func TestCreateRefusesATakenEMail(t *testing.T) {
	pool := testPool(t)
	_, admin, _ := newTenant(t, pool)

	_, _, _, err := Create(context.Background(), pool, Values{"name": "Zweiter Träger", "slug": "op-second-taken"},
		Admin{Email: strings.ToUpper(admin.Email), Name: "Y"}, baseURL)
	if !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("err = %v, want ErrEmailTaken", err)
	}
	var n int
	_ = pool.QueryRow(context.Background(), `SELECT count(*) FROM tenants WHERE slug = 'op-second-taken'`).Scan(&n)
	if n != 0 {
		t.Error("the tenant was created without its login")
	}
}

func TestResetAdminRescuesABlockedLogin(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	tenant, admin, link := newTenant(t, pool)
	redeem(t, pool, link, "the-old-passphrase")
	if _, err := pool.Exec(ctx, `UPDATE users SET active = false WHERE lower(email) = $1`, admin.Email); err != nil {
		t.Fatal(err)
	}

	link, err := ResetAdmin(ctx, pool, tenant.Slug, strings.ToUpper(admin.Email), baseURL)
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := signIn(t, pool, admin.Email, "the-old-passphrase"); ok {
		t.Error("the old password still works")
	}
	if !redeem(t, pool, link, "the-new-passphrase") {
		t.Fatal("reset link was not accepted")
	}
	if ok, _ := signIn(t, pool, admin.Email, "the-new-passphrase"); !ok {
		t.Error("the rescued login cannot sign in")
	}
	var purpose string
	_ = pool.QueryRow(ctx, `SELECT after->>'purpose' FROM audit_log WHERE tenant_id = $1 AND action = 'issue_link'
		ORDER BY created_at DESC LIMIT 1`, tenant.ID).Scan(&purpose)
	if purpose != "reset" {
		t.Errorf("audit purpose = %q, want reset", purpose)
	}
}

func TestResetAdminRefusesOtherLogins(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	tenant, _, _ := newTenant(t, pool)
	if _, err := pool.Exec(ctx, `INSERT INTO users (tenant_id, email, name, role) VALUES ($1, $2, 'Feld', 'field')`,
		tenant.ID, "feld-"+tenant.Slug+"@example.test"); err != nil {
		t.Fatal(err)
	}
	if _, err := ResetAdmin(ctx, pool, tenant.ID, "feld-"+tenant.Slug+"@example.test", baseURL); !errors.Is(err, ErrNotOffice) {
		t.Errorf("field login: %v, want ErrNotOffice", err)
	}
	if _, err := ResetAdmin(ctx, pool, "no-such-tenant", "x@example.test", baseURL); !errors.Is(err, ErrTenantNotFound) {
		t.Errorf("unknown tenant: %v, want ErrTenantNotFound", err)
	}
}

func TestEditChangesOnlyTheGivenFields(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	tenant, _, _ := newTenant(t, pool)

	edited, err := Edit(ctx, pool, tenant.Slug, Values{"slug": tenant.Slug + "-neu", "city": " Köln "})
	if err != nil {
		t.Fatal(err)
	}
	if edited.Slug != tenant.Slug+"-neu" || edited.Name != tenant.Name {
		t.Errorf("after edit: %+v", edited)
	}
	var city, zip, ik string
	_ = pool.QueryRow(ctx, `SELECT city, zip, ik_number FROM tenants WHERE id = $1`, tenant.ID).Scan(&city, &zip, &ik)
	if city != "Köln" || zip != "40210" || ik != "123456789" {
		t.Errorf("city %q, zip %q, ik %q", city, zip, ik)
	}
	var changes int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM entity_changes WHERE entity = 'tenant' AND entity_id = $1 AND op = 'update'`,
		tenant.ID).Scan(&changes)
	if changes != 1 {
		t.Errorf("change history entries = %d, want 1", changes)
	}
	if _, err := Edit(ctx, pool, tenant.ID, Values{"ik_number": "12"}); err == nil {
		t.Error("an invalid IK number was accepted")
	}

	listed, err := List(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range listed {
		if l.ID == tenant.ID && l.Slug == edited.Slug && l.OfficeLogins == 1 {
			return
		}
	}
	t.Errorf("tenant %s missing from the list", edited.Slug)
}

// Story: erstgespraech: Vorgaben für neue Mandanten
func TestNewTenantStartsWithTheChoiceLists(t *testing.T) {
	pool := testPool(t)
	tenant, _, _ := newTenant(t, pool)

	for kind, want := range map[string]string{
		"task":     "Saugen, Wischen, Bad, Fenster, Küche",
		"health":   "insulinpflichtig / Unterzuckerung möglich, immobil, dement",
		"referral": "Pflegekasse, Pflegeberatung, Hausarzt, Angehörige oder Bekannte, Internet, Zeitung, Sonstiges",
	} {
		var got string
		if err := pool.QueryRow(context.Background(), `
			SELECT string_agg(label, ', ' ORDER BY position) FROM client_choice_lists
			WHERE tenant_id = $1 AND kind = $2 AND active`, tenant.ID, kind).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("Liste %s des neuen Mandanten = %q, erwartet %q", kind, got, want)
		}
	}
	// Setting up the same tenant again leaves the lists alone.
	if _, _, existed, err := Create(context.Background(), pool, Values{"name": tenant.Name, "slug": tenant.Slug},
		Admin{Email: "zweiter@" + tenant.Slug + ".test", Name: "Zweite"}, baseURL); err != nil || !existed {
		t.Fatalf("zweites Create: existed %v, %v", existed, err)
	}
	var count int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM client_choice_lists WHERE tenant_id = $1`, tenant.ID).Scan(&count); err != nil || count != 15 {
		t.Errorf("Einträge nach zweitem Create: %d, %v, erwartet 15", count, err)
	}
}
