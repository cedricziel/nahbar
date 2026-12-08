//go:build e2e && backup

package e2etest

import (
	"os/exec"
	"testing"
)

// Story: datensicherung: Sicherung zur eingestellten Zeit
// Story: datensicherung: S3-Ziel konfiguriert
// Story: datensicherung: Ziel ohne EU-Bestätigung
// Story: datensicherung: Wiederherstellung in eine neue Datenbank
// Story: datensicherung: Wiederherstellbarkeit nachgewiesen
// Story: datensicherung: Kein Schlüssel konfiguriert
// Story: datensicherung: Abgebrochene Sicherung
// Story: datensicherung: Ältere Tagessicherung
// Story: datensicherung: Manuelle Sicherung
// Story: datensicherung: Zieldatenbank existiert
func TestStoriesDatensicherung(t *testing.T) {
	cmd := exec.Command("../../../../deploy/hive/test/backup-restore.sh")
	output, err := cmd.CombinedOutput()
	t.Logf("%s", output)
	if err != nil {
		t.Fatal(err)
	}
}
