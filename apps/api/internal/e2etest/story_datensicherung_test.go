//go:build e2e

package e2etest

import "testing"

// The backup service, its object storage and the restore command are not part
// of the throwaway instance that verify.sh starts (API and Postgres only).
// deploy/hive/test/backup-restore.sh covers them in the CI job for Docker.
func TestStoriesDatensicherung(t *testing.T) {
	const notInInstance = "Sicherungsdienst läuft nicht in der Wegwerf-Instanz; deploy/hive/test/backup-restore.sh prüft ihn in der CI (automatische-backups 2.3)"

	// Story: datensicherung: Sicherung zur eingestellten Zeit
	t.Run("Sicherung zur eingestellten Zeit", func(t *testing.T) { pending(t, notInInstance) })

	// Story: datensicherung: S3-Ziel konfiguriert
	t.Run("S3-Ziel konfiguriert", func(t *testing.T) { pending(t, notInInstance) })

	// Story: datensicherung: Ziel ohne EU-Bestätigung
	t.Run("Ziel ohne EU-Bestätigung", func(t *testing.T) { pending(t, notInInstance) })

	// Story: datensicherung: Wiederherstellung in eine neue Datenbank
	t.Run("Wiederherstellung in eine neue Datenbank", func(t *testing.T) { pending(t, notInInstance) })

	// Story: datensicherung: Wiederherstellbarkeit nachgewiesen
	t.Run("Wiederherstellbarkeit nachgewiesen", func(t *testing.T) { pending(t, notInInstance) })
}
