package db

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// The migration of the change kundenfoto: one photo per client in its own
// table, with the rights of a photo that is replaced and removed, and a change
// history that never holds the image.

// photoBytes is a recognisable stand-in for an image; the history must never
// carry any part of it.
var photoBytes = append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte("GEHEIMES-BILD"), 20)...)

type photoFixture struct {
	*pgxTest
	tenant, client, user string
}

func newPhotoFixture(t *testing.T) photoFixture {
	t.Helper()
	p, tenant := migrated(t)
	client := p.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date)
		VALUES ($1, 'Anna', 'Meier', '1950-01-01') RETURNING id::text`, tenant)
	user := p.scalar(`INSERT INTO users (tenant_id, email, name, role) VALUES ($1, 'm@t.test', 'Matthias', 'office') RETURNING id::text`, tenant)
	return photoFixture{p, tenant, client, user}
}

func (f photoFixture) insertPhoto(data []byte) {
	f.t.Helper()
	f.exec(`INSERT INTO client_photos (tenant_id, client_id, content_type, size_bytes, data, consent_confirmed_by)
		VALUES ($1, $2, 'image/jpeg', $3, $4, $5)`, f.tenant, f.client, len(data), data, f.user)
}

func TestClientPhotosMigrationLeavesClientsAndTheirHistoryAlone(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "076"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	client := p.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date)
		VALUES ($1, 'Anna', 'Meier', '1950-01-01') RETURNING id::text`, tenant)
	before := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity NOT IN ('tenant', 'service_type', 'service_price_version')`, tenant)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	if got := p.scalar(`SELECT count(*)::text FROM client_photos`); got != "0" {
		t.Errorf("client_photos holds %s rows after the migration, want none", got)
	}
	if got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity NOT IN ('tenant', 'service_type', 'service_price_version')`, tenant); got != before {
		t.Errorf("the migration wrote %s instead of %s history entries", got, before)
	}
	if got := p.scalar(`SELECT first_name FROM clients WHERE id=$1`, client); got != "Anna" {
		t.Errorf("the client changed: %s", got)
	}
}

func TestClientHasAtMostOnePhoto(t *testing.T) {
	f := newPhotoFixture(t)
	f.insertPhoto(photoBytes)
	if _, err := f.pool.Exec(context.Background(), `INSERT INTO client_photos (tenant_id, client_id, content_type, size_bytes, data)
		VALUES ($1, $2, 'image/png', 3, '\x010203')`, f.tenant, f.client); err == nil {
		t.Error("a second photo of the same client was accepted")
	}
}

func TestPhotoRefusesWhatIsNeitherJPEGNorPNGNorWithinFiveMegabytes(t *testing.T) {
	f := newPhotoFixture(t)
	ctx := context.Background()
	for name, c := range map[string]struct {
		contentType string
		data        []byte
		size        int
	}{
		"PDF":          {"application/pdf", []byte("%PDF-1.7"), 8},
		"WebP":         {"image/webp", []byte("RIFFxxxxWEBP"), 12},
		"empty":        {"image/png", []byte{}, 0},
		"size lies":    {"image/png", []byte{1, 2, 3}, 2},
		"over 5 MB":    {"image/jpeg", make([]byte, 5<<20+1), 5<<20 + 1},
		"negative len": {"image/png", []byte{1}, -1},
	} {
		if _, err := f.pool.Exec(ctx, `INSERT INTO client_photos (tenant_id, client_id, content_type, size_bytes, data)
			VALUES ($1, $2, $3, $4, $5)`, f.tenant, f.client, c.contentType, c.size, c.data); err == nil {
			t.Errorf("%s was accepted as a photo", name)
		}
	}
	if _, err := f.pool.Exec(ctx, `INSERT INTO client_photos (tenant_id, client_id, content_type, size_bytes, data)
		VALUES ($1, $2, 'image/png', $3, $4)`, f.tenant, f.client, 5<<20, make([]byte, 5<<20)); err != nil {
		t.Errorf("a photo of exactly 5 MB was refused: %v", err)
	}
}

func TestPhotoBelongsToAClientOfTheSameTenantAndGoesWithIt(t *testing.T) {
	f := newPhotoFixture(t)
	other := f.scalar(`INSERT INTO tenants (name, slug) VALUES ('U', 'u') RETURNING id::text`)
	if _, err := f.pool.Exec(context.Background(), `INSERT INTO client_photos (tenant_id, client_id, content_type, size_bytes, data)
		VALUES ($1, $2, 'image/png', 3, '\x010203')`, other, f.client); err == nil {
		t.Error("a photo of tenant U points at a client of tenant T")
	}
	f.insertPhoto(photoBytes)
	f.exec(`DELETE FROM clients WHERE id=$1`, f.client)
	if got := f.scalar(`SELECT count(*)::text FROM client_photos`); got != "0" {
		t.Errorf("deleting the client left %s photos", got)
	}
}

func TestPhotoHistoryNamesWhoAndWhenButNeverTheImage(t *testing.T) {
	f := newPhotoFixture(t)
	f.insertPhoto(photoBytes)
	f.exec(`UPDATE client_photos SET content_type='image/png', size_bytes=3, data='\x010203', created_at=now() + interval '1 minute'
		WHERE client_id=$1`, f.client)

	got := f.scalar(`SELECT string_agg(op || ':' || array_to_string(changed_fields, ','), ' | ' ORDER BY version)
		FROM entity_changes WHERE tenant_id=$1 AND entity='client_photo'`, f.tenant)
	for _, want := range []string{"create:", "update:", "content_type", "size_bytes"} {
		if !strings.Contains(got, want) {
			t.Errorf("the history of the photo %q lacks %q", got, want)
		}
	}
	if strings.Contains(got, "data") {
		t.Errorf("the history names the image column: %s", got)
	}
	whole := f.scalar(`SELECT coalesce(string_agg(c::text, ' '), '') FROM entity_changes c WHERE c.tenant_id=$1 AND c.entity='client_photo'`, f.tenant)
	for _, secret := range []string{"GEHEIMES", "R0VIRU1FUw", `"data"`, "010203", "ffd8ffe0"} {
		if strings.Contains(strings.ToLower(whole), strings.ToLower(secret)) {
			t.Errorf("the history carries %q: %s", secret, whole)
		}
	}
	if got := f.scalar(`SELECT after ->> 'consent_confirmed_by' FROM entity_changes
		WHERE tenant_id=$1 AND entity='client_photo' AND op='create'`, f.tenant); got != f.user {
		t.Errorf("the creation names %q as the one who confirmed the consent, want %s", got, f.user)
	}
}

// The history of a photo is found under the id of its client.
func TestPhotoHistoryIsKeyedByTheClient(t *testing.T) {
	f := newPhotoFixture(t)
	f.insertPhoto(photoBytes)
	if got := f.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='client_photo' AND entity_id=$2`, f.tenant, f.client); got != "1" {
		t.Errorf("%s history entries of the photo under the client id, want 1", got)
	}
}

// Replacing a photo with identical content still leaves a trace: the time of
// the current photo moves.
func TestReplacingAPhotoWithTheSameImageIsInTheHistory(t *testing.T) {
	f := newPhotoFixture(t)
	f.insertPhoto(photoBytes)
	f.exec(`UPDATE client_photos SET created_at=now() + interval '1 minute' WHERE client_id=$1`, f.client)
	if got := f.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='client_photo' AND op='update'`, f.tenant); got != "1" {
		t.Errorf("%s update entries after a replacement, want 1", got)
	}
}

func TestApplicationRoleMaySetReplaceAndRemoveAPhotoOfItsOwnTenantOnly(t *testing.T) {
	f := newPhotoFixture(t)
	other := f.scalar(`INSERT INTO tenants (name, slug) VALUES ('U', 'u') RETURNING id::text`)
	otherClient := f.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date)
		VALUES ($1, 'Paul', 'Pohl', '1950-01-01') RETURNING id::text`, other)
	f.exec(`INSERT INTO client_photos (tenant_id, client_id, content_type, size_bytes, data)
		VALUES ($1, $2, 'image/png', 3, '\x010203')`, other, otherClient)

	app := appPool(t, f.pool)
	ctx := context.Background()
	tx, err := app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true), set_config('app.channel', 'app', true)`, f.tenant); err != nil {
		t.Fatal(err)
	}
	step := func(name, sql string, args ...any) {
		t.Helper()
		if _, err := tx.Exec(ctx, sql, args...); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	step("insert", `INSERT INTO client_photos (tenant_id, client_id, content_type, size_bytes, data)
		VALUES ($1, $2, 'image/jpeg', 3, '\x010203')`, f.tenant, f.client)
	step("replace", `UPDATE client_photos SET content_type='image/png', size_bytes=4, data='\x01020304' WHERE client_id=$1`, f.client)
	var seen int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM client_photos`).Scan(&seen); err != nil || seen != 1 {
		t.Errorf("the application role sees %d photos (%v), want only its own tenant's", seen, err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO client_photos (tenant_id, client_id, content_type, size_bytes, data)
		VALUES ($1, $2, 'image/png', 3, '\x010203')`, other, otherClient); err == nil {
		t.Error("the application role wrote a photo into another tenant")
	}
}

func TestApplicationRoleMayRemoveAPhoto(t *testing.T) {
	f := newPhotoFixture(t)
	f.insertPhoto(photoBytes)
	app := appPool(t, f.pool)
	ctx := context.Background()
	tx, err := app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true), set_config('app.channel', 'app', true)`, f.tenant); err != nil {
		t.Fatal(err)
	}
	tag, err := tx.Exec(ctx, `DELETE FROM client_photos WHERE client_id=$1`, f.client)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("removing the photo: %v, %d rows", err, tag.RowsAffected())
	}
	var live int
	if err := tx.QueryRow(ctx, `SELECT delete_entity_history($1::uuid, 'client_photo', ARRAY(SELECT entity_id FROM entity_changes WHERE entity='client_photo'))`, f.tenant).Scan(&live); err != nil {
		t.Errorf("the history of a removed photo cannot be erased: %v", err)
	}
}

func TestHistoryOfAPhotoThatIsStillThereCannotBeErased(t *testing.T) {
	f := newPhotoFixture(t)
	f.insertPhoto(photoBytes)
	app := appPool(t, f.pool)
	ctx := context.Background()
	tx, err := app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true), set_config('app.channel', 'app', true)`, f.tenant); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `SELECT delete_entity_history($1::uuid, 'client_photo', ARRAY(SELECT entity_id FROM entity_changes WHERE entity='client_photo'))`, f.tenant); err == nil {
		t.Error("the history of a photo that is still stored was erased")
	}
}
