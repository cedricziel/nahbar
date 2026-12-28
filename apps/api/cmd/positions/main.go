// Command positions brings existing data up to the address register: it looks
// up every address without a position and calculates the open trips again. It
// prints counts only, never a name or an address.
//
//	positions         show what would change, change nothing
//	positions -apply  change it
//
// It needs the settings of the API (DATABASE_URL, OSRM_URL, ...) and is meant to
// run inside its container. Running it again changes nothing.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"matthias/api/internal/addressbook"
	"matthias/api/internal/api"
	"matthias/api/internal/config"
	"matthias/api/internal/db"
	"matthias/api/internal/zone"
)

func main() {
	apply := flag.Bool("apply", false, "write the changes instead of only showing them")
	flag.Parse()
	if err := run(context.Background(), *apply, os.Stdout); err != nil {
		slog.Error("positions failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, apply bool, out io.Writer) error {
	if err := zone.Apply(); err != nil {
		return err
	}
	cfg := config.Load()
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	reports, err := api.BackfillPositions(ctx, pool, cfg, apply)
	for _, rep := range reports {
		printReport(out, rep)
	}
	if err != nil {
		return err
	}
	if !apply {
		fmt.Fprintln(out, "Probelauf, nichts geändert. Übernehmen mit: positions -apply")
		return nil
	}
	fmt.Fprintln(out, "Übernommen.")
	return nil
}

func printReport(out io.Writer, rep api.PositionBackfill) {
	fmt.Fprintf(out, "Mandant %s\n", rep.Tenant)
	for _, kind := range []struct {
		name   string
		counts map[addressbook.Status]int
	}{{"Büro", rep.Office}, {"Mitarbeitende", rep.Employees}, {"Kundschaft", rep.Clients}} {
		c := kind.counts
		fmt.Fprintf(out, "  Positionen %s: %d gefunden, %d nicht gefunden, %d mehrdeutig, %d außerhalb NRW, %d ohne Adresse\n", kind.name,
			c[addressbook.Found], c[addressbook.NotFound], c[addressbook.Ambiguous], c[addressbook.Outside], c[addressbook.Open])
	}
	fmt.Fprintf(out, "  Offene Fahrten an %d Arbeitstagen\n", rep.Days)
	for _, row := range []struct {
		name string
		sum  api.TripTotals
	}{{"bisher", rep.Before}, {"neu", rep.After}} {
		fmt.Fprintf(out, "    %s: %d Fahrten, davon %d unvollständig und %d geschätzt, %s km, %s €\n", row.name,
			row.sum.Trips, row.sum.Incomplete, row.sum.Estimated, german("%.1f", row.sum.Km), german("%.2f", float64(row.sum.Cents)/100))
	}
	fmt.Fprintf(out, "  Übersprungen wegen anonymisierter Personen: %d Arbeitstage\n", rep.SkippedDays)
	fmt.Fprintf(out, "  Fehlgeschlagen, siehe Log: %d Arbeitstage\n", rep.FailedDays)
	fmt.Fprintf(out, "  Mit Einsatz, aber ohne Fahrt: %d Arbeitstage (bleiben unverändert)\n", rep.DaysWithoutTrips)
}

func german(format string, v float64) string {
	return strings.Replace(fmt.Sprintf(format, v), ".", ",", 1)
}
