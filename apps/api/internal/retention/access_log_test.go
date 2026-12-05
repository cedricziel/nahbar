package retention

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"testing"
	"time"

	"matthias/api/internal/db"
)

// ownDatabase migrates a database of its own and returns an env on it. The test
// below drops and creates partitions of access_log, which locks the table
// against every writer; on the shared test database that deadlocks with the
// writes of the tests that run in parallel in other packages.
func ownDatabase(t *testing.T) *env {
	t.Helper()
	ownerURL := os.Getenv("TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	ctx := context.Background()
	admin, err := db.Open(ctx, ownerURL)
	if err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	name := "rettest_" + hex.EncodeToString(b)
	if _, err := admin.Exec(ctx, `CREATE DATABASE `+name); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	u, _ := url.Parse(ownerURL)
	u.Path = "/" + name
	owner, err := db.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, owner); err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("matthias_app", "matthias_app_dev")
	app, err := db.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		app.Close()
		owner.Close()
		_, _ = admin.Exec(ctx, `DROP DATABASE IF EXISTS `+name+` WITH (FORCE)`)
		admin.Close()
	})
	return &env{owner: owner, app: app}
}

func TestMaintainAccessLogCreatesNextMonthAndDropsExpiredPartitions(t *testing.T) {
	e := ownDatabase(t)
	ctx := context.Background()
	next := time.Now().UTC().AddDate(0, 1, 0)
	nextName := "access_log_" + next.Format("200601")
	if _, err := e.owner.Exec(ctx, `DROP TABLE `+nextName); err != nil {
		t.Fatal(err)
	}
	old := time.Date(now.Year()-11, now.Month(), 1, 0, 0, 0, 0, time.UTC)
	oldName := "access_log_" + old.Format("200601")
	if _, err := e.owner.Exec(ctx, `DROP TABLE IF EXISTS `+oldName); err != nil {
		t.Fatal(err)
	}
	if _, err := e.owner.Exec(ctx, `CREATE TABLE `+oldName+` PARTITION OF access_log FOR VALUES FROM ('`+
		old.Format(time.RFC3339)+`') TO ('`+old.AddDate(0, 1, 0).Format(time.RFC3339)+`')`); err != nil {
		t.Fatal(err)
	}

	res, err := MaintainAccessLog(ctx, e.app)
	if err != nil {
		t.Fatal(err)
	}
	if res.Created < 1 || res.Dropped < 1 {
		t.Fatalf("result %+v, want the next month created and the 11 year old month dropped", res)
	}
	if got := e.scalar(t, `SELECT (to_regclass('public.`+nextName+`') IS NOT NULL AND to_regclass('public.`+oldName+`') IS NULL)::text`); got != "true" {
		t.Fatal("after the run the next month is missing or the old one remains")
	}
}
