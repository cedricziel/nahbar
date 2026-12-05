# Proposal

## Why

Nahbar speichert Gesundheitsdaten nach Art. 9 DSGVO. Das Repository enthält kein automatisches Backup (Betriebshandbuch, Abschnitt 5), ein Deploy legt keines an, und das Monitoring kennt nur `/healthz` und `/readyz`. Fällt das Volume `pgdata` aus oder beschädigt eine Migration Daten, gibt es nur die Sicherungen, die jemand von Hand gezogen hat. Das blockiert den Produktivbetrieb.

## What Changes

- Ein Dienst `backup` im Hive-Compose-Stack sichert die Datenbank jede Nacht (Standard 02:30 Europe/Berlin) mit `pg_dump` im Custom-Format, verschlüsselt den Dump mit `age` für einen öffentlichen Schlüssel aus der Umgebung und legt ihn im Verzeichnis `BACKUP_DIR` (Standard `./backups`) ab.
- Ohne öffentlichen Schlüssel schreibt der Dienst kein Backup und meldet einen eindeutigen Fehler. Unverschlüsselte Dumps entstehen nie.
- Aufbewahrung: die letzten 14 Tagessicherungen und die letzten 12 Monatssicherungen (einstellbar). Andere Dateien im Verzeichnis, etwa vorhandene manuelle Sicherungen, bleiben unberührt.
- Eine Statusdatei hält Zeitpunkt, Größe und SHA-256 der letzten erfolgreichen Sicherung fest.
- Optional lädt der Dienst jede verschlüsselte Sicherung per rclone auf ein S3-kompatibles Ziel oder ein anderes rclone-Ziel.
- Ein Restore-Befehl entschlüsselt eine Sicherung mit dem zur Laufzeit übergebenen privaten Schlüssel und spielt sie in eine neue, leere Datenbank ein.
- `GET /readyz?check=backup` antwortet mit 503, wenn die letzte erfolgreiche Sicherung älter als 26 Stunden ist oder fehlt. Ein Uptime-Monitor kann darauf zeigen; `/readyz` ohne Parameter bleibt unverändert.
- Ein neues Image `ghcr.io/cedricziel/nahbar-backup` (Postgres-16-Client, `age`, `rclone`, Skripte), weil Hive nur die Compose-Datei erhält und das Postgres-Image weder `age` noch `rclone` enthält.
- CI sichert den Compose-Stack, spielt die Sicherung in eine neue Datenbank ein und vergleicht die Zeilenzahlen.

Nicht-Ziele: Point-in-Time-Recovery (WAL-Archivierung), Sicherung der `.env` oder der Images, automatischer Austausch der Produktivdatenbank beim Restore, Sicherung vor jedem Deploy, Verwaltung des privaten Schlüssels, eine Oberfläche in der App, Benachrichtigungen per E-Mail oder Chat, Snapshots des TrueNAS-Datasets.

## Capabilities

### New Capabilities

- `datensicherung`: automatische, verschlüsselte Sicherung der Datenbank mit Aufbewahrung, Wiederherstellung und Überwachung.

### Modified Capabilities

Keine.

## Impact

- **Deployment:** neuer Dienst `backup` und neues Image `nahbar-backup`; ein benanntes Volume für die Statusdatei, das `api` nur lesend einbindet. Neue Variablen `BACKUP_*` in `.env.example`; Pflicht für eine Sicherung ist `BACKUP_AGE_RECIPIENT`. Die Startreihenfolge von `migrate`, `seed`, `api` und `web` ändert sich nicht.
- **Backend:** `/readyz` prüft mit `check=backup` die Statusdatei; neue Variablen `BACKUP_STATUS_FILE` und `BACKUP_MAX_AGE`.
- **CI:** der Docker-Job baut das Backup-Image und testet Sicherung und Restore; der Publish-Job veröffentlicht es.
- **Datenschutz:** Sicherungen enthalten alle Personen- und Gesundheitsdaten und verlassen den Container nur verschlüsselt. Der private Schlüssel liegt nie auf Hive; er wird nur für ein Restore übergeben.
