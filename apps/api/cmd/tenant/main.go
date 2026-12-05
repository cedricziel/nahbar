// Command tenant onboards tenants and rescues office logins for the operator:
//
//	tenant create --name NAME --admin-email EMAIL --admin-name NAME [--slug S] [master data flags]
//	tenant list
//	tenant admin-reset --tenant SLUG|ID --email EMAIL
//	tenant edit --tenant SLUG|ID [--slug S] [master data flags]
//
// It connects with MIGRATE_DATABASE_URL, the owner connection, and refuses to
// run without it. Password links point at --base-url or PUBLIC_BASE_URL.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"matthias/api/internal/db"
	"matthias/api/internal/tenantadmin"
)

const usage = `Usage / Aufruf:
  tenant create --name NAME --admin-email EMAIL --admin-name NAME [--slug SLUG] [master data]
  tenant list
  tenant admin-reset --tenant SLUG|ID --email EMAIL
  tenant edit --tenant SLUG|ID [--name …] [--slug …] [master data]

Master data / Stammdaten: --street --zip --city --phone --email --tax-id --ik
Needs MIGRATE_DATABASE_URL; links use --base-url or PUBLIC_BASE_URL.
`

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprint(stderr, usage)
		return 2
	}
	cmd, args := args[0], args[1:]
	fs := flag.NewFlagSet("tenant "+cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usage) }
	values := tenantadmin.Values{}
	var ref, adminEmail, adminName, loginEmail string
	baseURL := getenv("PUBLIC_BASE_URL")
	switch cmd {
	case "create", "edit":
		for _, f := range tenantadmin.Fields {
			fs.Func(f.Flag, "tenant "+f.Column, func(v string) error { values[f.Column] = v; return nil })
		}
		if cmd == "edit" {
			fs.StringVar(&ref, "tenant", "", "slug or ID of the tenant")
			break
		}
		fs.StringVar(&adminEmail, "admin-email", "", "e-mail of the first office login")
		fs.StringVar(&adminName, "admin-name", "", "name of the first office login")
		fs.StringVar(&baseURL, "base-url", baseURL, "public address of the app")
	case "admin-reset":
		fs.StringVar(&ref, "tenant", "", "slug or ID of the tenant")
		fs.StringVar(&loginEmail, "email", "", "e-mail of the office login")
		fs.StringVar(&baseURL, "base-url", baseURL, "public address of the app")
	case "list":
	default:
		fmt.Fprintf(stderr, "unknown command / unbekannter Befehl: %s\n\n%s", cmd, usage)
		return 2
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "unexpected arguments / unerwartete Argumente: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}
	if (cmd == "edit" || cmd == "admin-reset") && ref == "" || cmd == "admin-reset" && loginEmail == "" {
		fmt.Fprintln(stderr, "--tenant and, for admin-reset, --email are required / --tenant und bei admin-reset --email sind Pflicht.")
		return 2
	}

	dsn := getenv("MIGRATE_DATABASE_URL")
	if dsn == "" {
		fmt.Fprintln(stderr, "MIGRATE_DATABASE_URL is not set / MIGRATE_DATABASE_URL fehlt: the command needs the owner connection.")
		return 1
	}
	if (cmd == "create" || cmd == "admin-reset") && baseURL == "" {
		fmt.Fprintln(stderr, "PUBLIC_BASE_URL or --base-url is missing / fehlt: the link needs the address of the app.")
		return 1
	}
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		fmt.Fprintf(stderr, "database connection failed / Datenbankverbindung fehlgeschlagen: %v\n", err)
		return 1
	}
	defer pool.Close()

	switch cmd {
	case "create":
		t, link, existed, err := tenantadmin.Create(ctx, pool, values,
			tenantadmin.Admin{Email: adminEmail, Name: adminName}, baseURL)
		if err != nil {
			return failed(stderr, err)
		}
		if existed {
			fmt.Fprintf(stdout, "Tenant %s already exists, nothing changed. / Mandant %s existiert bereits, nichts geändert.\n"+
				"For a new link / Für einen neuen Link: tenant admin-reset --tenant %s --email <office e-mail>\n", t.Slug, t.Slug, t.Slug)
			return 0
		}
		fmt.Fprintf(stdout, "Tenant created / Mandant angelegt: %s (%s, ID %s)\n", t.Name, t.Slug, t.ID)
		printLink(stdout, link)
	case "list":
		tenants, err := tenantadmin.List(ctx, pool)
		if err != nil {
			return failed(stderr, err)
		}
		w := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "SLUG\tNAME\tOFFICE LOGINS / BÜRO-ZUGÄNGE\tCREATED / ANGELEGT\tID")
		for _, t := range tenants {
			fmt.Fprintf(w, "%s\t%s\t%d\t%s\t%s\n", t.Slug, t.Name, t.OfficeLogins, t.CreatedAt.Format(time.DateOnly), t.ID)
		}
		_ = w.Flush()
	case "admin-reset":
		link, err := tenantadmin.ResetAdmin(ctx, pool, ref, loginEmail, baseURL)
		if err != nil {
			return failed(stderr, err)
		}
		fmt.Fprintf(stdout, "Login %s is active, its password and sessions are gone. / Zugang ist aktiv, Passwort und Sitzungen sind gelöscht.\n", loginEmail)
		printLink(stdout, link)
	case "edit":
		t, err := tenantadmin.Edit(ctx, pool, ref, values)
		if err != nil {
			return failed(stderr, err)
		}
		fmt.Fprintf(stdout, "Tenant updated / Mandant geändert: %s (%s)\n", t.Name, t.Slug)
	}
	return 0
}

// berlin is the zone of the German expiry time; the image ships tzdata.
var berlin = func() *time.Location {
	if loc, err := time.LoadLocation("Europe/Berlin"); err == nil {
		return loc
	}
	return time.Local
}()

func printLink(w io.Writer, link tenantadmin.Link) {
	fmt.Fprintf(w, "\nOne-time link to set the password, valid until %s / Einmaliger Link zum Festlegen des Passworts, gültig bis %s:\n%s\n\n"+
		"Hand it over in person or by phone; it is shown only once. / Persönlich oder telefonisch weitergeben; er wird nur einmal angezeigt.\n",
		link.ExpiresAt.Format(time.RFC3339), link.ExpiresAt.In(berlin).Format("02.01.2006 15:04"), link.URL)
}

func failed(w io.Writer, err error) int {
	var invalid tenantadmin.InvalidError
	if errors.As(err, &invalid) {
		fmt.Fprintf(w, "invalid value / ungültiger Wert: --%s: %s\n", flagOf(invalid.Field), invalid.Problem)
		return 1
	}
	fmt.Fprintf(w, "error / Fehler: %v\n", err)
	return 1
}

// flagOf names the command-line flag of a column, or the field itself.
func flagOf(field string) string {
	for _, f := range tenantadmin.Fields {
		if f.Column == field {
			return f.Flag
		}
	}
	return field
}
