# Tasks

## 1. Backup-Image und Dienst

- [x] 1.1 Image `nahbar-backup` (`deploy/hive/backup.Dockerfile`) mit `backup-now`, `backup-loop`, `backup-restore`; `shellcheck` besteht
- [x] 1.2 Dienst `backup` in `docker-compose.yml` ohne Abhängigkeit der anderen Dienste; `deploy/hive/test/compose-env.sh` prüft Standardwerte und Pflichtverhalten
- [x] 1.3 Verweigerung ohne `BACKUP_AGE_RECIPIENT`, Aufbewahrung 14/12 ohne Fremddateien; geprüft in `deploy/hive/test/backup-restore.sh`
- [x] 1.4 Optionaler Upload per rclone (`BACKUP_S3_*`, `BACKUP_RCLONE_REMOTE`). Der Test vergleicht das Objekt auf einem lokalen S3-Server mit der verschlüsselten Datei.
- [x] 1.5 Upload nur mit ausdrücklicher Bestätigung des EU-Standorts, sonst fehlgeschlagene Sicherung mit Protokollmeldung; geprüft in `deploy/hive/test/backup-restore.sh`, Betriebshandbuch nennt die Variable

## 2. Restore

- [x] 2.1 `backup-restore` in eine neue Datenbank, Abbruch bei vorhandener; `deploy/hive/test/backup-restore.sh` vergleicht die Zeilenzahlen aller Tabellen
- [x] 2.2 CI: Docker-Job baut das Image und führt `backup-restore.sh` über `TestStoriesDatensicherung` aus. Der Publish-Job veröffentlicht `nahbar-backup` bei Pushes auf `main`.
- [x] 2.3 `TestStoriesDatensicherung` prüft Zeitplan, Backup, S3-Upload und Restore in einem Wegwerf-Stack. `make score` zeigt S21 AK1 und AK2 erfüllt.

## 3. Überwachung

- [x] 3.1 `/readyz?check=backup` mit `BACKUP_STATUS_FILE` und `BACKUP_MAX_AGE`; Unit-Tests für aktuell, veraltet, fehlend; `/readyz` unverändert
- [x] 3.2 `api` bindet `backup-status` nur lesend ein; `compose-smoke.sh` prüft `check=backup` nach einer Sicherung

## 4. Dokumentation und Deploy

- [x] 4.1 `.env.example`, `deploy/hive/README.md`, Betriebshandbuch Abschnitte 5 und 7 (Schlüssel erzeugen, Restore, Monitor); Befehle gegen den lokalen Stack ausgeführt
- [ ] 4.2 Bei der Inbetriebnahme auf Hive den Standort des EU-Buckets bestätigen, `BACKUP_AGE_RECIPIENT` und die Upload-Variablen setzen und die Compose-Datei kopieren. Eine erste Sicherung mit `backup-now` auslösen, das Objekt aus dem Bucket wiederherstellen und `/readyz?check=backup` auf Status 200 prüfen.
