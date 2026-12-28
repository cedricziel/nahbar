// Package tenantadmin is what the operator command does: create tenants with
// their first office login, list and edit them, and hand out a new password
// link when an office login is locked out. It runs as the database owner,
// across tenants, and never sees a plaintext password.
package tenantadmin

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/addressbook"
	"matthias/api/internal/db"
	"matthias/api/internal/fieldcheck"
	"matthias/api/internal/passwordlink"
	"matthias/api/internal/travel"
)

var (
	ErrTenantNotFound = errors.New("tenant not found / Mandant nicht gefunden")
	ErrEmailTaken     = errors.New("e-mail address is already in use / E-Mail-Adresse ist bereits vergeben")
	ErrNotOffice      = errors.New("no office login with this e-mail in the tenant / kein Büro-Zugang mit dieser E-Mail im Mandanten")
	ErrCannotSignIn   = errors.New("login cannot sign in, e.g. after the employee's exit date / Zugang kann sich nicht anmelden, z. B. nach dem Austrittsdatum")
	ErrSlugTaken      = errors.New("slug is already in use / Slug ist bereits vergeben")
)

// InvalidError names a field whose value is missing or malformed.
type InvalidError struct{ Field, Problem string }

func (e InvalidError) Error() string { return e.Field + ": " + e.Problem }

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,62}$`)

// Field is a tenant column the operator may set and its command-line flag.
type Field struct{ Flag, Column string }

// Fields lists the settable columns in a fixed order.
var Fields = []Field{
	{"name", "name"}, {"slug", "slug"}, {"street", "street"}, {"zip", "zip"}, {"city", "city"},
	{"phone", "phone"}, {"email", "email"}, {"tax-id", "tax_id"}, {"ik", "ik_number"},
}

// Values maps a column of Fields to its new value.
type Values map[string]string

// Admin is the first office login of a new tenant.
type Admin struct{ Email, Name string }

// Tenant is one line of the tenant list.
type Tenant struct {
	ID, Slug, Name string
	OfficeLogins   int
	CreatedAt      time.Time
}

// Link is a one-time link to set a password.
type Link struct {
	URL       string
	ExpiresAt time.Time
}

// Slugify derives a slug from a tenant name, e.g. "Nahbar Köln" → "nahbar-koeln".
func Slugify(name string) string {
	s := strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss").Replace(strings.ToLower(name))
	var b strings.Builder
	dash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

// validate trims v in place and checks every value it holds.
func (v Values) validate() error {
	for _, f := range Fields {
		value, ok := v[f.Column]
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		v[f.Column] = value
		if problem := problemWith(f.Column, value); problem != "" {
			return InvalidError{f.Column, problem}
		}
	}
	return nil
}

// problemWith describes what is wrong with value for column, or is empty.
func problemWith(column, value string) string {
	switch {
	case column == "name" && value == "":
		return "required / Pflichtangabe"
	case column == "slug" && !slugPattern.MatchString(value):
		return "2–63 lower-case letters, digits or dashes / 2–63 Kleinbuchstaben, Ziffern oder Bindestriche"
	case utf8.RuneCountInString(value) > 200:
		return "too long / zu lang"
	case value == "":
		return ""
	case column == "zip" && !fieldcheck.Zip.MatchString(value):
		return "five digits / fünf Ziffern"
	case column == "email" && !fieldcheck.Email.MatchString(value):
		return "not an e-mail address / keine E-Mail-Adresse"
	case column == "ik_number" && !fieldcheck.IK.MatchString(value):
		return "nine digits / neun Ziffern"
	}
	return ""
}

// Create adds the tenant and its first office login and returns the link to
// set that login's password. existed reports that a tenant with the slug was
// already there; then nothing changes and the link is empty.
func Create(ctx context.Context, pool *pgxpool.Pool, values Values, admin Admin, baseURL string) (t Tenant, link Link, existed bool, err error) {
	if values["slug"] == "" {
		values["slug"] = Slugify(values["name"])
	}
	if err := values.validate(); err != nil {
		return t, link, false, err
	}
	admin.Email = strings.ToLower(strings.TrimSpace(admin.Email))
	admin.Name = strings.TrimSpace(admin.Name)
	if !fieldcheck.Email.MatchString(admin.Email) {
		return t, link, false, InvalidError{"admin-email", "not an e-mail address / keine E-Mail-Adresse"}
	}
	if admin.Name == "" {
		return t, link, false, InvalidError{"admin-name", "required / Pflichtangabe"}
	}
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if found, err := findTenant(ctx, tx, values["slug"]); err == nil {
			t, existed = found, true
			return nil
		} else if !errors.Is(err, ErrTenantNotFound) {
			return err
		}
		columns, args := values.columns()
		placeholders := make([]string, len(args))
		for i := range args {
			placeholders[i] = fmt.Sprintf("$%d", i+1)
		}
		if err := tx.QueryRow(ctx, `INSERT INTO tenants (`+strings.Join(columns, ", ")+`)
			VALUES (`+strings.Join(placeholders, ", ")+`) RETURNING id::text, slug, name, created_at`, args...).
			Scan(&t.ID, &t.Slug, &t.Name, &t.CreatedAt); err != nil {
			return err
		}
		if err := addressbook.Office.Refresh(ctx, tx, t.ID, t.ID, addressbook.Place{}, travel.Point{}); err != nil {
			return err
		}
		var userID string
		// users.role office makes the users_default_role trigger grant the buero role.
		err := tx.QueryRow(ctx, `
			INSERT INTO users (tenant_id, email, name, role) VALUES ($1, $2, $3, 'office') RETURNING id::text`,
			t.ID, admin.Email, admin.Name).Scan(&userID)
		if db.IsUniqueViolation(err) {
			return ErrEmailTaken
		}
		if err != nil {
			return err
		}
		t.OfficeLogins = 1
		if _, err := db.EnsureDefaultTravelFlat(ctx, tx, t.ID); err != nil {
			return err
		}
		link, err = issueLink(ctx, tx, t.ID, userID, "invite", baseURL)
		return err
	})
	return t, link, existed, err
}

// List returns every tenant with its number of active office logins.
func List(ctx context.Context, pool *pgxpool.Pool) ([]Tenant, error) {
	rows, err := pool.Query(ctx, tenantQuery+` ORDER BY t.slug`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanTenant)
}

// ResetAdmin unblocks the office login with email in the tenant named by ref,
// deletes its password, ends its sessions and returns a new link.
func ResetAdmin(ctx context.Context, pool *pgxpool.Pool, ref, email, baseURL string) (link Link, err error) {
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		t, err := findTenant(ctx, tx, ref)
		if err != nil {
			return err
		}
		var userID string
		var hadPassword bool
		err = tx.QueryRow(ctx, `
			SELECT u.id::text, u.password_hash IS NOT NULL FROM users u
			WHERE u.tenant_id = $1 AND lower(u.email) = lower($2)
			  AND EXISTS (SELECT 1 FROM user_roles ur WHERE ur.user_id = u.id AND ur.role_key = 'buero')
			FOR UPDATE`, t.ID, strings.TrimSpace(email)).Scan(&userID, &hadPassword)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotOffice
		}
		if err != nil {
			return err
		}
		// The users_revoke_tokens trigger ends the sessions when active or the password changes.
		if _, err := tx.Exec(ctx, `UPDATE users SET active = true, password_hash = NULL WHERE id = $1`, userID); err != nil {
			return err
		}
		var canSignIn bool
		if err := tx.QueryRow(ctx, `SELECT user_can_sign_in($1)`, userID).Scan(&canSignIn); err != nil {
			return err
		}
		if !canSignIn {
			return ErrCannotSignIn
		}
		purpose := "invite"
		if hadPassword {
			purpose = "reset"
		}
		link, err = issueLink(ctx, tx, t.ID, userID, purpose, baseURL)
		return err
	})
	return link, err
}

// Edit sets the given columns of the tenant named by ref.
func Edit(ctx context.Context, pool *pgxpool.Pool, ref string, values Values) (t Tenant, err error) {
	if len(values) == 0 {
		return t, errors.New("nothing to change / nichts zu ändern")
	}
	if err := values.validate(); err != nil {
		return t, err
	}
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		found, err := findTenant(ctx, tx, ref)
		if err != nil {
			return err
		}
		place, err := addressbook.Office.Load(ctx, tx, found.ID, found.ID)
		if err != nil {
			return err
		}
		columns, args := values.columns()
		sets := make([]string, len(columns))
		for i, column := range columns {
			sets[i] = fmt.Sprintf("%s = $%d", column, i+2)
		}
		_, err = tx.Exec(ctx, `UPDATE tenants SET `+strings.Join(sets, ", ")+` WHERE id = $1`,
			append([]any{found.ID}, args...)...)
		if db.IsUniqueViolation(err) {
			return ErrSlugTaken
		}
		if err != nil {
			return err
		}
		if err := addressbook.Office.Refresh(ctx, tx, found.ID, found.ID, place, travel.Point{}); err != nil {
			return err
		}
		t, err = findTenant(ctx, tx, found.ID)
		return err
	})
	return t, err
}

// columns lists the set columns of v in the order of Fields, with their values.
func (v Values) columns() ([]string, []any) {
	var columns []string
	var args []any
	for _, f := range Fields {
		if value, ok := v[f.Column]; ok {
			columns = append(columns, f.Column)
			args = append(args, value)
		}
	}
	return columns, args
}

const tenantQuery = `
	SELECT t.id::text, t.slug, t.name, t.created_at,
	       (SELECT count(*) FROM users u JOIN user_roles ur ON ur.user_id = u.id AND ur.role_key = 'buero'
	        WHERE u.tenant_id = t.id AND u.active)::int
	FROM tenants t`

func scanTenant(row pgx.CollectableRow) (Tenant, error) {
	var t Tenant
	err := row.Scan(&t.ID, &t.Slug, &t.Name, &t.CreatedAt, &t.OfficeLogins)
	return t, err
}

// findTenant resolves a slug or a tenant ID.
func findTenant(ctx context.Context, tx pgx.Tx, ref string) (Tenant, error) {
	rows, err := tx.Query(ctx, tenantQuery+` WHERE t.slug = $1 OR t.id::text = $1`, strings.TrimSpace(ref))
	if err != nil {
		return Tenant{}, err
	}
	t, err := pgx.CollectExactlyOneRow(rows, scanTenant)
	if errors.Is(err, pgx.ErrNoRows) {
		return t, ErrTenantNotFound
	}
	return t, err
}

// issueLink issues a link as the operator and records it in the audit trail.
func issueLink(ctx context.Context, tx pgx.Tx, tenantID, userID, purpose, baseURL string) (Link, error) {
	link, err := passwordlink.Issue(ctx, tx, tenantID, userID, purpose, nil)
	if err != nil {
		return Link{}, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_log (tenant_id, action, entity, entity_id, after)
		VALUES ($1, 'issue_link', 'user', $2, jsonb_build_object('purpose', $3::text, 'expiresAt', $4::timestamptz, 'by', 'operator'))`,
		tenantID, userID, purpose, link.ExpiresAt); err != nil {
		return Link{}, err
	}
	return Link{URL: passwordlink.URL(baseURL, link.Token), ExpiresAt: link.ExpiresAt}, nil
}
