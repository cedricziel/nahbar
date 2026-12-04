package config

import "testing"

func TestSeedDemoIsOptIn(t *testing.T) {
	t.Setenv("SEED_DEMO", "")
	if Load().SeedDemo {
		t.Fatal("demo seeding must be off unless SEED_DEMO is set")
	}
	t.Setenv("SEED_DEMO", "true")
	if !Load().SeedDemo {
		t.Fatal("SEED_DEMO=true must enable demo seeding")
	}
}

func TestAppDBPasswordFromEnv(t *testing.T) {
	t.Setenv("APP_DB_PASSWORD", "")
	if Load().AppDBPassword != "" {
		t.Fatal("no password expected when unset")
	}
	t.Setenv("APP_DB_PASSWORD", "x y")
	if Load().AppDBPassword != "x y" {
		t.Fatal("password not read from APP_DB_PASSWORD")
	}
}
