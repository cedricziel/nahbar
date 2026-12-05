# Tasks

## 1. Backup-Image und Dienst

- [ ] 1.1 Image `nahbar-backup` (`deploy/hive/backup.Dockerfile`) mit `backup-now`, `backup-loop`, `backup-restore`; `shellcheck` besteht
- [ ] 1.2 Dienst `backup` in `docker-compose.yml` ohne Abhängigkeit der anderen Dienste; `deploy/hive/test/compose-env.sh` prüft Standardwerte und Pflichtverhalten
- [ ] 1.3 Verweigerung ohne `BACKUP_AGE_RECIPIENT`, Aufbewahrung 14/12 ohne Fremddateien; geprüft in `deploy/hive/test/backup-restore.sh`
- [ ] 1.4 Optionaler Upload per rclone (`BACKUP_S3_*`, `BACKUP_RCLONE_REMOTE`); im Test übersprungen, dokumentiert

## 2. Restore

- [ ] 2.1 `backup-restore` in eine neue Datenbank, Abbruch bei vorhandener; `deploy/hive/test/backup-restore.sh` vergleicht die Zeilenzahlen aller Tabellen
- [ ] 2.2 CI: Docker-Job baut das Image und führt `backup-restore.sh` aus; Publish-Job veröffentlicht `nahbar-backup`

## 3. Überwachung

- [ ] 3.1 `/readyz?check=backup` mit `BACKUP_STATUS_FILE` und `BACKUP_MAX_AGE`; Unit-Tests für aktuell, veraltet, fehlend; `/readyz` unverändert
- [ ] 3.2 `api` bindet `backup-status` nur lesend ein; `compose-smoke.sh` prüft `check=backup` nach einer Sicherung

## 4. Dokumentation und Deploy

- [ ] 4.1 `.env.example`, `deploy/hive/README.md`, Betriebshandbuch Abschnitte 5 und 7 (Schlüssel erzeugen, Restore, Monitor); Befehle gegen den lokalen Stack ausgeführt
- [ ] 4.2 Deploy auf Hive durch den Orchestrator: Schlüssel erzeugen, `BACKUP_AGE_RECIPIENT` setzen, Compose-Datei kopieren, erste Sicherung mit `backup-now` auslösen, `https://nahbar.58lab.org/readyz?check=backup` liefert 200
