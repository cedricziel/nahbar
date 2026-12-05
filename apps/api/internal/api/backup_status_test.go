package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

func TestBackupCheckStaleBackupIsUnavailable(t *testing.T) {
	code, body := backupCheck(t, writeBackupStatus(t, time.Now().Add(-27*time.Hour)))
	if code != http.StatusServiceUnavailable || body["status"] != "backup stale" {
		t.Fatalf("got %d %v", code, body)
	}
}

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
