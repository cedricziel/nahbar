package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/config"
)

func backupCheck(t *testing.T, statusFile string) (int, map[string]any) {
	t.Helper()
	s := New(config.Config{BackupStatusFile: statusFile, BackupMaxAge: 26 * time.Hour}, nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz?check=backup", nil))
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body %q: %v", rec.Body.String(), err)
	}
	return rec.Code, body
}

func writeBackupStatus(t *testing.T, lastSuccess time.Time) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "status.json")
	content := `{"last_success_at":"` + lastSuccess.UTC().Format(time.RFC3339) +
		`","file":"nahbar-x.dump.age","size_bytes":12,"sha256":"abc"}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// Story: datensicherung: Aktuelle Sicherung
func TestBackupCheckRecentBackupIsOK(t *testing.T) {
	last := time.Now().Add(-3 * time.Hour)
	code, body := backupCheck(t, writeBackupStatus(t, last))
	if code != http.StatusOK || body["status"] != "ok" {
		t.Fatalf("got %d %v", code, body)
	}
	if body["last_success_at"] != last.UTC().Format(time.RFC3339) {
		t.Errorf("last_success_at = %v", body["last_success_at"])
	}
	for _, private := range []string{"file", "size_bytes", "sha256"} {
		if _, ok := body[private]; ok {
			t.Errorf("response exposes %s", private)
		}
	}
}

// Story: datensicherung: Veraltete oder fehlende Sicherung
func TestBackupCheckStaleBackupIsUnavailable(t *testing.T) {
	code, body := backupCheck(t, writeBackupStatus(t, time.Now().Add(-27*time.Hour)))
	if code != http.StatusServiceUnavailable || body["status"] != "backup stale" {
		t.Fatalf("got %d %v", code, body)
	}
}

// Story: datensicherung: Veraltete oder fehlende Sicherung
func TestBackupCheckWithoutBackupIsUnavailable(t *testing.T) {
	code, body := backupCheck(t, filepath.Join(t.TempDir(), "status.json"))
	if code != http.StatusServiceUnavailable || body["status"] != "no backup yet" {
		t.Fatalf("got %d %v", code, body)
	}
}

func TestBackupCheckWithoutStatusFileIsUnavailable(t *testing.T) {
	code, body := backupCheck(t, "")
	if code != http.StatusServiceUnavailable || body["status"] != "backup monitoring not configured" {
		t.Fatalf("got %d %v", code, body)
	}
}

// Story: datensicherung: Bereitschaftsprüfung ohne Zusatz
func TestReadinessIgnoresAStaleBackup(t *testing.T) {
	status := writeBackupStatus(t, time.Now().Add(-27*time.Hour))
	e := newEnvWith(t, func(c *config.Config) {
		c.BackupStatusFile = status
		c.BackupMaxAge = 26 * time.Hour
	})

	rec := e.raw(http.MethodGet, "/readyz", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ready"`) {
		t.Fatalf("readiness with a stale backup: %d %s", rec.Code, rec.Body.String())
	}
	if rec := e.raw(http.MethodGet, "/readyz?check=backup", ""); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("backup check of the same backup: %d, want 503", rec.Code)
	}
}

func TestHealthAndReadinessReportTheBuildCommit(t *testing.T) {
	old := Commit
	Commit = "abc123"
	t.Cleanup(func() { Commit = old })
	e := newEnv(t)

	for _, path := range []string{"/healthz", "/readyz"} {
		rec := e.raw(http.MethodGet, path, "")
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"commit":"abc123"`) {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
}
