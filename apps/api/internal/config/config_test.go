package config

import (
	"testing"
	"time"
)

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

func TestWebhookDefaults(t *testing.T) {
	for _, k := range []string{"WEBHOOK_WORKER_ENABLED", "WEBHOOK_POLL_INTERVAL", "WEBHOOK_ALLOW_PRIVATE_TARGETS"} {
		t.Setenv(k, "")
	}
	c := Load()
	if !c.WebhookWorkerEnabled || c.WebhookPollInterval != 5*time.Second || c.WebhookAllowPrivateTargets {
		t.Fatalf("defaults: worker %v, interval %v, private targets %v", c.WebhookWorkerEnabled, c.WebhookPollInterval, c.WebhookAllowPrivateTargets)
	}
}

func TestWebhookSettingsFromEnv(t *testing.T) {
	t.Setenv("WEBHOOK_WORKER_ENABLED", "false")
	t.Setenv("WEBHOOK_POLL_INTERVAL", "30s")
	t.Setenv("WEBHOOK_ALLOW_PRIVATE_TARGETS", "true")
	c := Load()
	if c.WebhookWorkerEnabled || c.WebhookPollInterval != 30*time.Second || !c.WebhookAllowPrivateTargets {
		t.Fatalf("worker %v, interval %v, private targets %v", c.WebhookWorkerEnabled, c.WebhookPollInterval, c.WebhookAllowPrivateTargets)
	}
}

func TestWebhookPollIntervalFallsBackOnGarbage(t *testing.T) {
	for _, v := range []string{"soon", "0s", "-5s"} {
		t.Setenv("WEBHOOK_POLL_INTERVAL", v)
		if got := Load().WebhookPollInterval; got != 5*time.Second {
			t.Errorf("WEBHOOK_POLL_INTERVAL=%q gives %v, want the 5s default", v, got)
		}
	}
}
