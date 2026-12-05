package api

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"time"
)

// backupReady answers /readyz?check=backup for uptime monitors: 200 while the
// backup service's last success is younger than BackupMaxAge, 503 otherwise.
// It names only the time of the backup, never its file, size or hash.
func (s *Server) backupReady(w http.ResponseWriter) {
	unavailable := func(status string) {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": status})
	}
	if s.cfg.BackupStatusFile == "" {
		unavailable("backup monitoring not configured")
		return
	}
	raw, err := os.ReadFile(s.cfg.BackupStatusFile)
	if errors.Is(err, fs.ErrNotExist) {
		unavailable("no backup yet")
		return
	}
	var status struct {
		LastSuccessAt time.Time `json:"last_success_at"`
	}
	if err != nil || json.Unmarshal(raw, &status) != nil || status.LastSuccessAt.IsZero() {
		unavailable("backup status unreadable")
		return
	}
	age := time.Since(status.LastSuccessAt)
	body := map[string]any{"last_success_at": status.LastSuccessAt.UTC().Format(time.RFC3339), "age_hours": int(age.Hours())}
	if age > s.cfg.BackupMaxAge {
		body["status"] = "backup stale"
		writeJSON(w, http.StatusServiceUnavailable, body)
		return
	}
	body["status"] = "ok"
	writeJSON(w, http.StatusOK, body)
}
