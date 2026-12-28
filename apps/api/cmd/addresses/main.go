// Command addresses loads the register of house addresses in North
// Rhine-Westphalia, in which the API looks up positions. It connects as the
// database owner and downloads one public file; no address of a client or
// employee leaves the database.
//
//	addresses              load the current file
//	addresses -max-age 90  do nothing while the register is younger than 90 days
//	addresses -file x.zip  load a file that is already here
//
// ADDRESS_REGISTER_URL replaces the source; empty switches the download off.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"time"

	"matthias/api/internal/addressbook"
	"matthias/api/internal/config"
	"matthias/api/internal/db"
)

func main() {
	maxAge := flag.Int("max-age", 0, "skip while the register is younger than this many days")
	file := flag.String("file", "", "archive to load instead of downloading it")
	flag.Parse()
	if err := run(context.Background(), *maxAge, *file); err != nil {
		slog.Error("could not load the address register; the previous one stays in use", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, maxAgeDays int, file string) error {
	pool, err := db.Open(ctx, config.Load().OwnerDatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if maxAgeDays > 0 {
		fresh, err := addressbook.Fresh(ctx, pool, time.Duration(maxAgeDays)*24*time.Hour)
		if err != nil {
			return err
		}
		if fresh {
			slog.Info("address register is up to date")
			return nil
		}
	}
	if file == "" {
		url, set := os.LookupEnv("ADDRESS_REGISTER_URL")
		if !set {
			url = addressbook.SourceURL
		}
		if url == "" {
			slog.Info("ADDRESS_REGISTER_URL is empty; the address register is not loaded")
			return nil
		}
		ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
		defer cancel()
		if file, err = addressbook.Download(ctx, url); err != nil {
			return err
		}
		defer os.Remove(file)
	}
	sum, err := addressbook.LoadArchive(ctx, pool, file, addressbook.MinAddresses)
	if err != nil {
		return err
	}
	slog.Info("address register loaded", "addresses", sum.Addresses, "streets", sum.Streets, "dataDate", sum.DataDate)
	return nil
}
