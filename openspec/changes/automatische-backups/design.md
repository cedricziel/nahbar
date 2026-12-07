# Design

## Kontext

Hive erhält nur `docker-compose.yml` und `.env`; Images kommen von ghcr.io. Die Datenbank läuft im Dienst `postgres` (Superuser `matthias`), die API verbindet sich als `matthias_app` unter Row-Level-Security. Bisherige manuelle Sicherungen liegen in `/mnt/hive/apps/matthias/backups` als `backup-*.sql.gz` oder `matthias-*.dump`.

## Entscheidungen

### Eigenes Image statt Skripten im Postgres-Image

`postgres:16-alpine` enthält `pg_dump`, aber weder `age` noch `rclone`. Pakete beim Start nachzuinstallieren hängt jeden Neustart an das Netz und an unveränderte Paketquellen. Ein Bind-Mount von Skripten bräuchte weitere Dateien auf Hive neben der Compose-Datei. Das Image `nahbar-backup` baut auf `postgres:16-alpine` auf (gleiche Hauptversion wie der Server), installiert `age`, `rclone` und `tzdata` und enthält die Befehle `backup-loop`, `backup-now` und `backup-restore`. CI baut es wie die anderen Images und taggt es mit dem Commit-SHA, `main` und `latest`.

### Zeitplan

`backup-loop` prüft jede Minute, ob die lokale Uhrzeit (`TZ`, Standard `Europe/Berlin`) `BACKUP_TIME` erreicht hat und heute noch keine Sicherung lief. Eine Schleife statt cron vermeidet einen Root-Daemon und folgt der Sommerzeit ohne Sonderfall. Schlägt eine Sicherung fehl, versucht die Schleife es am nächsten Tag erneut; der Alarm (26 Stunden) greift vorher.

### Ablauf einer Sicherung

1. Ohne `BACKUP_AGE_RECIPIENT` bricht der Lauf mit einer Fehlermeldung ab, ohne eine Datei anzulegen.
2. `pg_dump -Fc` als `matthias` (Superuser, sieht alle Mandanten trotz RLS) wird direkt in `age -r` geleitet. Der Klartext berührt nie die Platte.
3. Die Ausgabe entsteht als versteckte temporäre Datei mit Rechten `600` und wird erst nach Erfolg der ganzen Pipe umbenannt: `nahbar-<UTC-Zeitstempel>.dump.age`.
4. Bei konfiguriertem Upload-Ziel prüft der Dienst `BACKUP_UPLOAD_EU_CONFIRMED=true` und lädt die verschlüsselte Datei per `rclone copy` hoch. Fehlt die Bestätigung oder scheitert der Upload, gilt der Lauf als fehlgeschlagen und die lokale Datei bleibt erhalten.
5. Aufbewahrung, dann Statusdatei.

### Aufbewahrung

Betrachtet werden nur Dateien nach dem Muster `nahbar-*.dump.age`. Behalten wird je Kalendertag (UTC) die neueste Sicherung der letzten `BACKUP_KEEP_DAILY` Tage mit Sicherung und je Kalendermonat die neueste der letzten `BACKUP_KEEP_MONTHLY` Monate mit Sicherung. Alles andere nach diesem Muster wird gelöscht. Manuelle Sicherungen anderer Namen bleiben, damit `./backups` mit der bisherigen Ablage verträglich ist.

### Statusdatei und Alarm

Die Statusdatei `status.json` liegt im benannten Volume `backup-status`, das `backup` schreibt und `api` nur lesend einbindet. So sieht die API nur den Status, nicht das Verzeichnis mit den Sicherungen (dort können ältere unverschlüsselte Handsicherungen liegen). Inhalt: `last_success_at` (RFC 3339), `file`, `size_bytes`, `sha256`.

`/readyz` bleibt ohne Parameter, wie es ist: Ein ausgefallenes Backup darf die App nicht aus dem Proxy nehmen. `/readyz?check=backup` liefert 200 mit Zeitpunkt und Alter, oder 503, wenn die Datei fehlt, nicht lesbar ist oder `last_success_at` älter als `BACKUP_MAX_AGE` (Standard 26 h) ist. Der Pfad ist schon durch nginx geroutet, das Web-Image ändert sich nicht. Die Antwort nennt nur Zeitpunkt und Alter, keine Dateinamen oder Größen.

### Restore

`backup-restore <datei> [ziel-db]` liest den privaten Schlüssel aus `BACKUP_AGE_IDENTITY_FILE` (Standard `/run/secrets/age-identity`, beim Aufruf eingebunden), legt die Datenbank (Standard `matthias_restore`) neu an und bricht ab, wenn sie schon existiert. Fehlt die cluster-weite Rolle `matthias_app` (frisches Volume), legt der Befehl sie ohne Passwort an; `migrate` setzt es beim nächsten Deploy. `age -d | pg_restore --exit-on-error` spielt den Dump mit Eigentümern und Rechten ein. Den Austausch gegen die Produktivdatenbank (umbenennen bei gestoppter API) beschreibt das Betriebshandbuch; er ist bewusst nicht automatisiert.

## Deployment-Auswirkungen

- Neuer Dienst `backup` ohne `depends_on` und ohne Healthcheck, den andere Dienste abwarten. Er verbindet sich erst zur Sicherungszeit mit der Datenbank; ist sie dann nicht erreichbar, schlägt der Lauf fehl und der Alarm greift.
- `api` bindet `backup-status` nur lesend ein und erhält `BACKUP_STATUS_FILE`; sonst ändert sich der Start nicht.
- Bind-Mount `${BACKUP_DIR:-./backups}` nach `/backups`. Die Datei `docker-compose.yml` muss nach Hive kopiert werden.
- Der Betreiber erzeugt ein Schlüsselpaar mit `age-keygen`, trägt den öffentlichen Schlüssel als `BACKUP_AGE_RECIPIENT` ein und bewahrt den privaten Schlüssel außerhalb von Hive auf.

## Datenschutz

Sicherungen enthalten alle personenbezogenen Daten einschließlich Gesundheitsdaten, Standortdaten der Aufbewahrungsfrist und Anhänge. Sie liegen nur verschlüsselt im Verzeichnis und auf dem Upload-Ziel. Gelöschte oder anonymisierte Daten bleiben bis zum Ablauf der Aufbewahrung (höchstens 12 Monate) in älteren Sicherungen; das Verarbeitungsverzeichnis muss diese Frist nennen.
