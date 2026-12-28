package addressbook

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// source is invented: municipalities, streets and points carry no real address.
const source = `N;ID1;A;05;Nordrhein-Westfalen;1;Musterbezirk;99;Musterkreis;001;Musterhausen (Westf.);0000;;00001;Musterstraße;12;a;32;344500.000;5678200.000;2026-10-01
N;ID2;A;05;Nordrhein-Westfalen;1;Musterbezirk;99;Musterkreis;001;Musterhausen (Westf.);0000;;00001;Musterstraße;14;;32;344540.000;5678200.000;2026-10-01
N;ID3;A;05;Nordrhein-Westfalen;1;Musterbezirk;99;Musterkreis;001;Musterhausen (Westf.);0000;;00002;Doppelstr.;1;;32;344500.000;5678200.000;2026-10-01
N;ID4;A;05;Nordrhein-Westfalen;1;Musterbezirk;99;Musterkreis;001;Musterhausen (Westf.);0000;;00003;Doppelstr.;1;;32;346500.000;5678200.000;2026-10-01
N;ID5;A;05;Nordrhein-Westfalen;1;Musterbezirk;99;Musterkreis;001;Musterhausen (Westf.);0000;;00002;Doppelstr.;2;;32;344500.000;5678200.000;2026-10-01
N;ID6;A;05;Nordrhein-Westfalen;1;Musterbezirk;99;Musterkreis;001;Musterhausen (Westf.);0000;;00002;Doppelstr.;2;;32;344520.000;5678200.000;2026-10-01
N;ID7;A;05;Nordrhein-Westfalen;1;Musterbezirk;99;Musterkreis;002;Halle (Westf.);0000;;00001;Musterstraße;12;;32;345500.000;5679200.000;2026-10-01
`

// newRegister creates a database of its own, because loading replaces the
// whole register that other packages' tests share.
func newRegister(t *testing.T) *pgxpool.Pool {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	raw := make([]byte, 6)
	_, _ = rand.Read(raw)
	name := "addresses_" + hex.EncodeToString(raw)
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)") })
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	pool, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	migration, err := os.ReadFile("../db/migrations/099_address_register.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}
	return pool
}

func find(t *testing.T, q Querier, street, zip, city string) Position {
	t.Helper()
	p, err := Find(context.Background(), q, Address{street, zip, city})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFindInTheLoadedRegister(t *testing.T) {
	pool := newRegister(t)
	ctx := context.Background()

	// Story: adresskoordinaten: Verzeichnis nicht geladen
	if p := find(t, pool, "Musterstr. 12a", "", "Musterhausen"); p.Status != Open || p.Valid() {
		t.Fatalf("empty register: %+v, want open without a point", p)
	}
	sum, err := Load(ctx, pool, strings.NewReader(source), 1)
	if err != nil {
		t.Fatal(err)
	}
	if sum != (Summary{Addresses: 7, Streets: 3, DataDate: "2026-10-01"}) {
		t.Fatalf("summary %+v", sum)
	}
	for _, tc := range []struct {
		name, street, zip, city string
		want                    Status
	}{
		{"other spelling", "Musterstr. 12 A", "", "Musterhausen", Found},
		{"with an NRW postal code", "Musterstr. 12a", "40210", "Musterhausen", Found},
		// Story: adresskoordinaten: Hausnummer unbekannt
		{"unknown number", "Musterstr. 13", "", "Musterhausen", NotFound},
		{"number without its suffix", "Musterstr. 12", "", "Musterhausen", NotFound},
		{"no house number", "Musterstraße", "", "Musterhausen", NotFound},
		{"unknown street", "Phantasieweg 1", "", "Musterhausen", NotFound},
		{"no place", "Musterstr. 14", "", "", NotFound},
		// Story: adresskoordinaten: Adresse mehrdeutig
		{"two places 2 km apart", "Doppelstr. 1", "", "Musterhausen", Ambiguous},
		{"two entries 20 m apart", "Doppelstr. 2", "", "Musterhausen", Found},
		// Story: adresskoordinaten: Adresse außerhalb von NRW
		{"namesake in another state", "Musterstr. 12", "06108", "Halle", Outside},
		{"unknown place", "Musterstr. 12", "", "Anderswo", Outside},
		{"no address", " ", "40210", "Musterhausen", Open},
	} {
		p := find(t, pool, tc.street, tc.zip, tc.city)
		if p.Status != tc.want || p.Valid() != tc.want.Known() {
			t.Errorf("%s: %+v, want %s", tc.name, p, tc.want)
		}
	}
	if p := find(t, pool, "Musterstr. 12a", "", "Musterhausen"); p.Lat != 51.233961 || p.Lng != 6.7726 {
		t.Errorf("position %v, want 51.233961, 6.772600", p.Point)
	}
}

func TestFailedLoadKeepsTheRegister(t *testing.T) {
	pool := newRegister(t)
	ctx := context.Background()
	if _, err := Load(ctx, pool, strings.NewReader(source), 1); err != nil {
		t.Fatal(err)
	}
	for name, broken := range map[string]string{
		"too few addresses":  strings.SplitAfter(source, "\n")[0],
		"other column count": "a;b;c\n",
		"no coordinates":     strings.Replace(source, "344500.000", "", 1),
		"empty":              "",
	} {
		if _, err := Load(ctx, pool, strings.NewReader(broken), 5); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	if p := find(t, pool, "Musterstr. 14", "", "Musterhausen"); p.Status != Found {
		t.Errorf("after failed loads: %+v, want the old register", p)
	}
	for age, want := range map[time.Duration]bool{time.Hour: true, 0: false} {
		if fresh, err := Fresh(ctx, pool, age); err != nil || fresh != want {
			t.Errorf("Fresh(%v) = %v, %v, want %v", age, fresh, err, want)
		}
	}
}
