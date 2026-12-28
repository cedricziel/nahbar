# Betriebshandbuch

> **Hive:** Der Stack läuft als TrueNAS Custom App `matthias` (Compose-Projekt
> `ix-matthias`). Einzelbefehle treffen die App-Container über `dc`:
>
> ```bash
> dc() {
>   docker compose -p ix-matthias \
>     -f /mnt/.ix-apps/app_configs/matthias/versions/1.0.0/templates/rendered/docker-compose.yaml "$@"
> }
> ```
>
> Ohne `-f` sucht Compose eine Datei im Arbeitsverzeichnis, die es auf Hive
> nicht gibt; deshalb laufen alle Einzelbefehle über `dc`. `up`, `down` und
> `stop` gehören nicht auf den Host, sondern in TrueNAS Apps. Es gibt nur einen
> Verwalter des Stacks.

Betrieb von Nahbar (Projekt Matthias) auf Hive. Stand 2026-12-07, Code auf `main` (Commit `6bc3093`).

Für Betreiber und Administratoren. Das Dokument beschreibt, was die Dateien in `deploy/hive/` und der Code tatsächlich tun. Die Befehle für Backup, Restore und Rollback hat der Autor gegen einen lokalen Compose-Stack mit denselben Dateien und Demo-Daten ausgeführt (Docker Compose v5, Postgres 16). Den Deploy über die TrueNAS-App hat er am 2026-12-07 auf Hive ausgeführt und mit `/healthz`, `/readyz` und einem Login geprüft. Was weiterhin nur für Hive gilt und nicht belegt ist, steht in Abschnitt 11.

Datenschutzseitig gehören dazu das [Verarbeitungsverzeichnis](../datenschutz/verarbeitungsverzeichnis.md) und die [AVV-Vorlage](../datenschutz/avv-vorlage.md). Die Referenz für Assistent und MCP ist [assistent-und-mcp.md](../assistent-und-mcp.md). Die kurze Deploy-Anleitung steht in [deploy/hive/README.md](../../deploy/hive/README.md).

## 1. Architektur

```
Browser / Feld-App
      │ HTTPS
      ▼
Pangolin (TLS, nahbar.58lab.org)
      │ Tunnel (newt)
      ▼
Hive: nginx "web"  :8088  ──►  API "api" :8080  ──►  Postgres "postgres" :5432
      │ statische Flutter-Web-App          (Volume ix-matthias_pgdata)
      └─ /api/  /mcp  /healthz  /readyz  ──► api
```

- Compose-Projekt `ix-matthias` zur TrueNAS-App `matthias`, Datenbank-Volume `ix-matthias_pgdata` (am 2026-12-07 auf Hive geprüft).
- Die Pangolin-Route auf Hive-Port 8088 stammt aus der Projektbeschreibung und dem README, nicht aus dem Code.
- Öffentliche URL `https://nahbar.58lab.org`. Im LAN zusätzlich `http://192.168.178.6:8088` (README).

Die Compose-Dienste (`deploy/hive/docker-compose.yml`):

| Dienst     | Image                                                | Aufgabe                                                                      | Läuft dauerhaft |
| ---------- | ---------------------------------------------------- | ---------------------------------------------------------------------------- | --------------- |
| `postgres` | `postgres:16-alpine`                                 | Datenbank, Volume `ix-matthias_pgdata`, kein Host-Port                                   | ja              |
| `migrate`  | `ghcr.io/cedricziel/nahbar-api:${IMAGE_TAG:-main}` | Wendet Migrationen an (`/app/migrate`) und beendet sich                      | nein, einmalig  |
| `seed`     | `ghcr.io/cedricziel/nahbar-api:${IMAGE_TAG:-main}` | Legt nur mit `SEED_DEMO=true` Demo-Daten an, falls der Demo-Mandant fehlt    | nein, einmalig  |
| `api`      | `ghcr.io/cedricziel/nahbar-api:${IMAGE_TAG:-main}` | Go-API auf Port 8080, Healthcheck über `wget` auf `/healthz`                 | ja              |
| `web`      | `ghcr.io/cedricziel/nahbar-web:${IMAGE_TAG:-main}` | Statische Web-App, Reverse Proxy zur API, veröffentlicht `${WEB_PORT:-8088}` | ja              |
| `backup`   | `ghcr.io/cedricziel/nahbar-backup:${IMAGE_TAG:-main}` | Nächtlicher, verschlüsselter `pg_dump` (`backup-loop`), siehe Abschnitt 5 | ja              |
| `osrm-download`, `osrm-prepare`, `osrm` | `nahbar-api`, `osrm-backend` | Straßenkarte laden, aufbereiten und Strecken berechnen; nur mit dem Profil `routing`, siehe [Routing einrichten](routing-einrichten.md) | ja |

Startreihenfolge: `postgres` gesund, dann `migrate`, dann `seed`, dann `api` gesund, dann `web`. `backup` gehört nicht dazu: Er hat kein `depends_on`, und kein Dienst wartet auf ihn.

Zwei Datenbankrollen:

- `matthias` ist Superuser und Eigentümer. Nur `migrate`, `seed` und `backup` nutzen sie, dazu manuelle Sicherungen.
- `matthias_app` hat keine Owner-Rechte. Die API verbindet damit, deshalb greift Row-Level-Security. Ihr Passwort kommt aus `APP_DB_PASSWORD` (Abschnitt 4).

## 2. Konfiguration

### 2.1 Datei `.env`

Die `.env` liegt neben `docker-compose.yml` auf Hive (`/mnt/hive/apps/matthias/.env`). Vorlage ist `deploy/hive/.env.example`. Die Datei steht nicht im Repository und wird nur von der TrueNAS-App gelesen. Lege sie mit Rechten `600` an und schreibe keine echten Werte in Tickets, Commits oder Dokumente.

| Variable                        | Pflicht | Standard in Compose        | Bedeutung                                                                                                                                                 |
| ------------------------------- | ------- | -------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `POSTGRES_PASSWORD`             | ja      | keiner, Start bricht ab    | Passwort der Rolle `matthias`. Wirkt nur beim ersten Anlegen des Volumes.                                                                                 |
| `JWT_SECRET`                    | ja      | keiner, Start bricht ab    | Signaturschlüssel der Tokens. Mindestens 32 Zeichen laut README, der Code erzwingt das nicht.                                                             |
| `APP_DB_PASSWORD`               | ja      | keiner, Start bricht ab    | Passwort der Rolle `matthias_app`. Nur Buchstaben und Ziffern, z. B. `openssl rand -hex 24`.                                                              |
| `TZ`                            | nein    | `Europe/Berlin`            | Zeitzone des Dienstes (IANA-Name), gilt für `api`, `migrate` und `seed`. Sie bestimmt, in welchen Kalendertag und -monat ein Einsatz fällt, also Leistungsnachweise, Monatsfreigaben, Rechnungen und Fristen. Die API setzt dieselbe Zone auch als Zeitzone jeder Datenbanksitzung, damit `CURRENT_DATE` und `::date` übereinstimmen. Ein unbekannter Name stoppt die API beim Start mit einer Fehlermeldung im Log. Ohne `TZ` rechnet der Code in UTC. In der `.env` auf `Europe/Berlin` lassen, solange der Betrieb in Deutschland liegt. |
| `SEED_DEMO`                     | nein    | `false`                    | `true` legt Demo-Mandanten mit dem Passwort `demo1234` an. Im Echtbetrieb `false`.                                                                        |
| `CORS_ORIGINS`                  | nein    | `https://nahbar.58lab.org` | Erlaubte Browser-Ursprünge, kommagetrennt.                                                                                                                |
| `WEB_PORT`                      | nein    | `8088`                     | Host-Port von nginx.                                                                                                                                      |
| `WEB_BIND_ADDRESS`              | nein    | `0.0.0.0`                  | Schnittstelle für den Host-Port. `127.0.0.1`, wenn der Proxy auf Hive selbst läuft.                                                                       |
| `TRUSTED_PROXY_CIDR`            | nein    | `127.0.0.1/32`             | Adresse, mit der Pangolin (newt) nginx erreicht. Nur dieser Peer darf `X-Forwarded-For` setzen. Auf Hive: `10.242.20.1/32`, das Gateway von `APP_SUBNET`. |
| `APP_SUBNET`                    | nein    | `10.242.17.0/24`           | Festes Subnetz des App-Netzes, damit dessen Gateway bei jedem Deployment gleich bleibt. Auf Hive: `10.242.20.0/24`.                                      |
| `ADDRESS_REGISTER_URL` | nein | Datei von Geobasis NRW | Quelle des Adressverzeichnisses. Leer: Es wird nichts geladen. |
| `OSRM_URL` | nein | leer | Eigener Routing-Dienst, im Stack `http://osrm:5000`. Leer: Luftlinie mal Umwegfaktor. Nie ein öffentlicher Server. |
| `COMPOSE_PROFILES` | nein | leer | `routing` startet die drei Routing-Dienste ([Anleitung](routing-einrichten.md)). |
| `OSRM_MAP_URL` | nein | NRW von Geofabrik | Straßenkarte (`.osm.pbf`) mit einer `.md5`-Datei daneben. |
| `OSRM_MAP_MAX_AGE_DAYS` | nein | `30` | Alter in Tagen, ab dem die Karte erneuert wird. |
| `OSRM_PREPARE_MEMORY`, `OSRM_PREPARE_CPUS` | nein | `8g`, `2` | Grenzen beim Aufbereiten der Karte. |
| `ROUTE_DETOUR_FACTOR`           | nein    | `1.3`                      | Umwegfaktor für den Luftlinien-Fallback.                                                                                                                  |
| `API_KEY_RATE_LIMIT_PER_MINUTE` | nein    | `60`                       | Anfragen je API-Schlüssel und Minute auf `/mcp`. `0` schaltet ab.                                                                                         |
| `RETENTION_LOCATION_DAYS`       | nein    | `90`                       | Alter in Tagen, ab dem Geotags und Fahrtkoordinaten gelöscht werden. `0` schaltet die Standortlöschung ab, nicht die Anonymisierung archivierter Datensätze und nicht die Löschung des Änderungsprotokolls nach zehn Jahren. |
| `ASSISTANT_LLM_BASE_URL`        | nein    | leer                       | OpenAI-kompatible Basis-URL. Aktiviert den LLM-Modus nur zusammen mit `ASSISTANT_LLM_MODEL`.                                                              |
| `ASSISTANT_LLM_MODEL`           | nein    | leer                       | Modellname.                                                                                                                                               |
| `ASSISTANT_LLM_API_KEY`         | nein    | leer                       | Optionaler Schlüssel für den LLM-Anbieter.                                                                                                                |
| `CHAT_ENABLED`                  | nein    | `true`                     | `false` schaltet den Chat für die ganze Installation ab: Das Modul `chat` ist dann für jeden Mandanten inaktiv, und kein Mandant kann es einschalten. Räume und Nachrichten bleiben gespeichert. Die Änderung wirkt nach einem Neustart von `api`. |
| `OTEL_EXPORTER_OTLP_ENDPOINT`   | nein    | leer                       | OTLP/HTTP-Collector für Traces, Metriken und Logs der API und der App. Leer: keine Telemetrie.                                                            |
| `OTEL_EXPORTER_OTLP_HEADERS`    | nein    | leer                       | Header für den Collector, z. B. `Authorization=Bearer%20<Schlüssel>`. Nur die API kennt sie.                                                              |
| `OTEL_RESOURCE_ATTRIBUTES`      | nein    | `deployment.environment.name=production` | Zusätzliche Ressourcenattribute der API.                                                                                                    |
| `BACKUP_AGE_RECIPIENT`          | nein    | leer                       | Öffentlicher age-Schlüssel (`age1…`), für den die Backups verschlüsselt werden. Mehrere Schlüssel mit Leerzeichen trennen. Leer: `backup` schreibt keine Datei und loggt einen Fehler. Abschnitt 5. |
| `BACKUP_TIME`                   | nein    | `02:30`                    | Uhrzeit (HH:MM) des täglichen Laufs in `BACKUP_TZ`.                                                                                                       |
| `BACKUP_TZ`                     | nein    | Wert von `TZ`              | Zeitzone für `BACKUP_TIME`.                                                                                                                               |
| `BACKUP_DIR`                    | nein    | `./backups`                | Host-Verzeichnis für die Backups, im Container `/backups`. Auf Hive `/mnt/hive/apps/matthias/backups`.                                                    |
| `BACKUP_KEEP_DAILY`             | nein    | `14`                       | Je Tag das neueste Backup der letzten N Tage mit Backup bleibt.                                                                                           |
| `BACKUP_KEEP_MONTHLY`           | nein    | `12`                       | Je Monat das neueste Backup der letzten N Monate bleibt.                                                                                                  |
| `BACKUP_MAX_AGE`                | nein    | `26h`                      | Go-Dauer. Ist das letzte Backup älter, antwortet `/readyz?check=backup` mit 503. Wirkt im Dienst `api`.                                                   |
| `BACKUP_RCLONE_REMOTE`          | nein    | leer                       | Optionales Upload-Ziel als rclone-Pfad, z. B. `:sftp,host=…,user=…:pfad`.                                                                                 |
| `BACKUP_UPLOAD_EU_CONFIRMED`    | beim Upload | `false`               | Setze `true`, nachdem du den EU-Standort des Ziels bestätigt hast. Gilt für S3 und andere rclone-Ziele. |
| `BACKUP_S3_ENDPOINT`, `_REGION`, `_BUCKET`, `_PREFIX`, `_ACCESS_KEY_ID`, `_SECRET_ACCESS_KEY` | nein | leer | Optionales Upload-Ziel, S3-kompatibel (jeweils mit Präfix `BACKUP_S3`). Wirkt nur ohne `BACKUP_RCLONE_REMOTE`. |

Ein Tippfehler im Namen einer Variable fällt nicht auf. Compose ignoriert unbekannte Einträge in der `.env`.

#### Versand von Einladungen und Links zum Zurücksetzen

Setze `PUBLIC_BASE_URL` auf die öffentliche Adresse der App. Die Versandlinks öffnen dort `/passwort-festlegen`. Die sieben Versandvariablen sind standardmäßig leer. Compose reicht sie ausschließlich an den Dienst `api` weiter.

| Variable | Wert und Beispiel |
| --- | --- |
| `DELIVERY_EMAIL_ADDRESS` | SMTP-Server als Host und Port, z. B. `smtp.example.org:587`. Der Server muss STARTTLS mit einem gültigen Zertifikat anbieten. |
| `DELIVERY_EMAIL_USER` | Benutzername für SMTP AUTH PLAIN. Leer bei einem Relay ohne Anmeldung. |
| `DELIVERY_EMAIL_PASSWORD` | Passwort für die SMTP-Anmeldung. |
| `DELIVERY_EMAIL_FROM` | Absenderadresse, die das Relay zulässt, z. B. `zugang@example.org`. |
| `DELIVERY_SMS_URL` | HTTPS-Adresse des SMS-Gateways, z. B. `https://sms.example.org/send`. |
| `DELIVERY_SMS_TOKEN` | Token für den HTTP-Header `Authorization: Bearer …`, falls das Gateway ihn verlangt. |
| `DELIVERY_SMS_FROM` | Absender, den das Gateway erwartet, z. B. `Nahbar`. |

E-Mail-Versand setzt `DELIVERY_EMAIL_ADDRESS` und `DELIVERY_EMAIL_FROM` voraus. Für SMS sendet die API einen HTTP-POST an `DELIVERY_SMS_URL` mit `application/x-www-form-urlencoded` und den Feldern `to`, `from` und `text`. Eine Antwort mit Status 2xx gilt als angenommen.

Beim Anlegen, Importieren und erneuten Senden versucht die API alle hinterlegten Kanäle. Sind die Variablen leer oder akzeptiert kein Kanal die Einladung, erhält das Büro einmalig den Link zur manuellen Weitergabe. Für den Selbstservice stellt die API den Link ausschließlich über den gewählten Kanal zu. Ohne eingerichteten Kanal kann das Büro einen Link zur manuellen Weitergabe erstellen.

Der Versand protokolliert Kanal und Ergebnis. Die Anbieter erhalten die Empfängeradresse oder Mobilnummer und den einmalig nutzbaren Link im Nachrichtentext.

### 2.2 Fest in `docker-compose.yml`

Diese Werte lassen sich nicht über die `.env` ändern, nur durch Bearbeiten der Compose-Datei:

| Variable           | Wert                                                  | Anmerkung                                                              |
| ------------------ | ----------------------------------------------------- | ---------------------------------------------------------------------- |
| `DATABASE_URL`     | `matthias_app` mit `APP_DB_PASSWORD`, Host `postgres` | `sslmode=disable`, nur im Compose-Netz.                                |
| `MIGRATE_ON_START` | `false`                                               | Die API migriert nicht selbst. Das übernimmt der Dienst `migrate`.     |
| `TOKEN_TTL_HOURS`  | `24`                                                  | Laufzeit der Anmelde-Token.                                            |
| `CLIENT_IP_HEADER` | `X-Real-IP`                                           | nginx setzt den Header aus `TRUSTED_PROXY_CIDR` und `X-Forwarded-For`. |
| `PORT`             | `8080`                                                |                                                                        |

Die API kennt weitere Variablen, die Compose nicht durchreicht: `LOGIN_MAX_FAILURES` (Standard 10) und `LOGIN_WINDOW_MINUTES` (Standard 15) für die Login-Sperre sowie `UPLOAD_DIR` und `DEMO_MODE`. Die beiden letzten liest der Code ein, wertet sie aber nirgends aus. Die Login-Sperre auf Hive läuft also mit den Standardwerten, bis jemand die Compose-Datei erweitert.

### 2.3 Variablen für die lokale Entwicklung

`MIGRATE_DATABASE_URL` (Owner-Verbindung für `migrate` und `seed`, in Compose gesetzt) und `DATABASE_URL` haben Entwicklungsstandards auf `localhost:55432`. Sie sind für Hive irrelevant.

## 3. Deploy

### 3.1 Voraussetzungen

- CI hat für den gewünschten Commit auf `main` die Images `ghcr.io/cedricziel/nahbar-api` und `ghcr.io/cedricziel/nahbar-web` veröffentlicht (Tags: voller Commit-SHA, `main`, `latest`).
- Auf Hive: die TrueNAS-App `matthias` mit dem Compose-Projekt in `/mnt/hive/apps/matthias`, die ausgefüllte `.env` und, wenn die Pakete privat sind, ein Registry-Eintrag für `ghcr.io` mit einem Token mit `read:packages` (TrueNAS, Apps → Registries).
- Hive braucht weder Go noch Flutter noch einen SSH-Zugang aus GitHub. Die GitHub-Runner erreichen Hive nicht; ein Deploy-Workflow existiert nicht mehr.

### 3.2 Vor dem Deploy

1. Backup ziehen (Abschnitt 5). Der Deploy legt keines an.
2. Notieren, welche Version läuft: `docker images | grep nahbar-api` zeigt das Tag. Steht dort `main`, hilft das nicht für einen Rollback. Setze deshalb für einen Deploy, den du zurückrollen können willst, `IMAGE_TAG` auf den Commit-SHA und notiere den vorherigen SHA.

### 3.3 Ausführen

Standardweg über TrueNAS:

1. Hat sich `deploy/hive/docker-compose.yml` geändert, die Platzhalter mit den Werten aus `.env` auflösen und die Compose-Datei in der App ersetzen (Apps → `matthias` → Edit). Die App speichert die aufgelöste Fassung; `.env` ist nur die Vorlage.
2. In TrueNAS unter Apps die Images der App `matthias` ziehen und die App neu deployen. `IMAGE_TAG` in der App-Konfiguration bestimmt die Version, Standard ist `main`. Immer nur eine Operation gleichzeitig; nach dem Pull warten, bis der Job `SUCCESS` ist.

Die App führt Migration und Seed als einmalige Dienste vor der API aus. `/healthz` sagt nur, dass der API-Prozess läuft; prüfe danach auch `/readyz` (Abschnitt 7). Schlägt der Pull fehl, bleibt die laufende Version aktiv. Kein `docker compose` auf dem Host: Es würde ein zweites Projekt neben der App mit eigenem Volume und demselben Port erzeugen.

### 3.4 Nach dem Deploy

1. In TrueNAS Apps den Status der App `matthias` prüfen (oder `docker ps --filter name=ix-matthias-`). Erwartet: `postgres`, `api`, `web` laufen, `api` und `postgres` sind `healthy`. `migrate` und `seed` stehen als beendet da.
2. `docker logs ix-matthias-migrate-1`. Erwartet: `migrations applied`.
3. `/readyz` prüfen und einmal anmelden.

## 4. Migrationen und Seed

### Migrationen

- Dateien liegen in `apps/api/internal/db/migrations/` und sind in die Binärdatei eingebettet.
- Der Dienst `migrate` (`/app/migrate`) läuft bei jedem App-Deploy, auch beim erneuten Deploy mit einem anderen Image-Tag.
- Der Runner führt die Dateien in der Reihenfolge ihres Dateinamens aus (`sort.Strings`) und merkt sich jede in `schema_migrations(version)`. Bereits eingetragene Dateien überspringt er. Mehrere Dateien mit gleichem Nummernpräfix (`004_*`, `005_*`) laufen alphabetisch, zum Beispiel `004_api_key_ip_allowlist.sql` vor `004_dunning.sql`.
- Es gibt keine Down-Migrationen und keinen Befehl zum Zurückdrehen.
- Die Migrationen sind additiv: neue Tabellen, neue Spalten mit Standardwerten, neue Check-Constraints. Zwei ersetzen vorhandene Objekte. `004_api_key_ip_allowlist.sql` ersetzt die Funktion `lookup_api_key`, `005_absence_cancel.sql` und `006_trip_discard.sql` ersetzen je einen Check-Constraint durch einen weiteren.
- Ein Fehler in einer Migration lässt `migrate` mit Fehlercode enden. Wegen `depends_on` starten dann weder `seed` noch `api` neu (Compose-Logik, der Fehlerfall wurde nicht nachgestellt).
- Manuell, ohne den Rest des Stacks: `dc run --rm migrate`.

### Seed

Der Dienst `seed` läuft bei jedem Start, tut aber nur etwas, wenn `SEED_DEMO=true` gesetzt ist (Standard in Compose: `false`; im Log steht dann `demo seeding is off`). Mit `true` legt er drei Demo-Mandanten an (120 Kunden, 36 Mitarbeitende), alle Benutzer mit dem öffentlichen Passwort `demo1234`. Er prüft nur, ob der Mandant mit dem Slug `nahbar-duesseldorf` existiert. Fehlt er, legt er alle drei wieder an. Existiert er, ergänzt `seed` nur, was älteren Demo-Daten fehlt: Bankdaten, Versichertennummern, die Anfahrtspauschale an der Einzelbetreuung, Kundenzugänge und die Planungsdaten (Touren bis zum Soll, offener Bedarf, ein Haushalt mit abweichender Anfahrtspauschale, Besonderheiten). Die Planungsdaten legt er je Mandant an, solange der Demo-Kunde Nr. 35 noch keinen Bedarfseinsatz hat; danach überschreibt er Änderungen daran nicht.

Folgen für den Echtbetrieb:

- `SEED_DEMO` im Echtbetrieb auf `false` lassen. Wer `true` setzt und die Demo-Mandanten löscht, bekommt sie beim nächsten Deploy zurück.
- Echte Mandanten legt der Befehl `/app/tenant` an, nicht der Seed (siehe „Mandanten einrichten“).
- Eine E-Mail-Adresse darf systemweit nur einmal vorkommen (Migration 014). Gibt es doppelte Adressen über Mandanten hinweg, bricht die Migration ab; die Duplikate müssen vorher bereinigt werden.

### Adressverzeichnis

Der Dienst `addresses` lädt nach den Migrationen das Verzeichnis der Hausadressen in NRW ([Datenquellen](../datenquellen.md)). Er läuft bei jedem Start und überspringt einen Bestand, der jünger als 90 Tage ist. Kein Dienst wartet auf ihn. Schlägt er fehl, endet er mit Fehlercode, und das bisherige Verzeichnis bleibt in Gebrauch. Solange es leer ist, erhalten neue Adressen keine Position.

```bash
dc logs addresses                              # „address register loaded“ mit Anzahl und Datenstand
dc run --rm addresses /app/addresses           # sofort neu laden
dc run --rm -v /pfad/datei.zip:/x.zip:ro addresses /app/addresses -file /x.zip   # ohne Internetzugang
```

Gemessen am 28.12.2026 auf einem stark ausgelasteten Rechner: 90 MB Download, 106 Sekunden zum Laden, 341 MB Arbeitsspeicher, 112 MB in der Datenbank. Während des Austauschs belegt die Datenbank kurz etwa den doppelten Platz.

### Positionen im Bestand nachtragen

Der Befehl `/app/positions` sucht die Position aller Adressen mit dem Stand „offen“ und berechnet danach die offenen, automatisch ermittelten Fahrten neu. Führe ihn nach dem ersten Laden des Adressverzeichnisses aus. Bis dahin sind neue Fahrten zu bestehenden Adressen unvollständig.

```bash
dc exec api /app/positions           # Probelauf: zeigt Anzahlen, Kilometer und Beträge, ändert nichts
dc exec api /app/positions -apply    # übernehmen
```

Starte beide Läufe außerhalb der Einsatzzeiten: Bis der Lauf eines Mandanten endet, können Check-ins und Änderungen an denselben Datensätzen warten. Sichere die Datenbank vor der Übernahme, sie lässt sich sonst nicht zurücknehmen. Fahrten in einer Abrechnung sowie korrigierte und verworfene Fahrten bleiben unverändert. Fahrten ohne bekannte Position werden unvollständig und zählen 0 km, bis das Büro die Position setzt oder die Fahrt korrigiert. Die Ausgabe enthält keine Namen und keine Adressen. Ein weiterer Lauf ändert nichts, solange Adressen und Routing gleich bleiben.

### Mandanten einrichten

Der Befehl `/app/tenant` im API-Image legt Mandanten an, listet und ändert sie und rettet ausgesperrte Büro-Zugänge. Er braucht die Owner-Verbindung `MIGRATE_DATABASE_URL` und bricht ohne sie ab. Deshalb läuft er im Dienst `migrate`, nicht in `api`. Links zum Festlegen des Passworts zeigen auf `PUBLIC_BASE_URL` (oder `--base-url`). Auf Hive ist der Stack die TrueNAS-App `matthias`, das Compose-Projekt heißt `ix-matthias`:

```bash
# dc ist oben definiert.

# Neuer Mandant mit erstem Büro-Zugang; gibt einen einmaligen Link aus
dc run --rm migrate /app/tenant create --name "Betreuung Beispiel GmbH" \
  --street "Musterweg 1" --zip 40210 --city Düsseldorf --ik 123456789 \
  --admin-email buero@beispiel.example --admin-name "Erika Muster"

dc run --rm migrate /app/tenant list

# Passwort vergessen oder Zugang gesperrt: neuer Link, Zugang wieder aktiv
dc run --rm migrate /app/tenant admin-reset --tenant betreuung-beispiel-gmbh \
  --email buero@beispiel.example

# Stammdaten oder Kürzel (Slug) ändern; nur angegebene Felder ändern sich
dc run --rm migrate /app/tenant edit --tenant betreuung-beispiel-gmbh --slug beispiel
```

- `create` erzeugt kein Passwort. Der ausgegebene Link gilt 72 Stunden und nur einmal; gib ihn persönlich oder telefonisch weiter. Ohne `--slug` entsteht das Kürzel aus dem Namen.
- `create` mit einem vorhandenen Kürzel ändert nichts und verweist auf `admin-reset`. Eine E-Mail-Adresse, die schon vergeben ist, lehnt der Befehl ab.
- `admin-reset` gilt nur für Zugänge mit der Rolle Büro. Er löscht das Passwort, beendet alle Sitzungen, macht offene Links ungültig und entsperrt den Zugang. Ist das Austrittsdatum der verknüpften Mitarbeiterin vorbei, bricht er ab.
- Felder für `create` und `edit`: `--name`, `--slug`, `--street`, `--zip`, `--city`, `--phone`, `--email`, `--tax-id`, `--ik`.
- Änderungen stehen im Änderungsprotokoll mit dem Kanal `system`, ausgegebene Links im Audit-Trail.
- Name, Anschrift und Kontaktdaten pflegt das Büro danach selbst unter `Einstellungen → Mandant`, weitere Zugänge unter `Einstellungen → Benutzer & Zugänge`.

### Das Passwort der App-Rolle

Migration 001 legt `matthias_app` mit dem Entwicklungspasswort `matthias_app_dev` an, das im Repository steht. Setzt man beim Lauf von `migrate` die Variable `APP_DB_PASSWORD`, ersetzt der Befehl das Passwort danach per `ALTER ROLE` (Wert wird serverseitig mit `format('%L')` quotiert) und die API verbindet sich damit. Compose verlangt die Variable (`:?`), ohne sie bricht jeder Compose-Befehl ab. Ein Deploy mit Skript prüft sie vorab.

- Erstmalig: `APP_DB_PASSWORD=$(openssl rand -hex 24)` in die `.env` auf Hive eintragen, dann deployen. Zwischen Migration 001 und dem `ALTER ROLE` liegen Sekunden; Postgres hat keinen Host-Port.
- Rotation: Wert in der App-Konfiguration ändern und die App in TrueNAS neu deployen (der Dienst `migrate` setzt das neue Passwort, `api` startet mit der neuen URL neu).
- Lokal und in CI bleibt ohne `APP_DB_PASSWORD` das Entwicklungspasswort. Das Passwort steht in einer URL: nur Buchstaben und Ziffern verwenden.
- Prüfen: `deploy/hive/test/compose-env.sh`.

## 5. Backup

Die Daten liegen im Docker-Volume `ix-matthias_pgdata`. Der Dienst `backup` sichert sie jede Nacht verschlüsselt. Ein Snapshot des Datasets oder eine manuelle Sicherung ergänzt das, ersetzt es nicht. Teste die Wiederherstellung.

### Automatisches Backup

`backup` führt `backup-loop` aus: täglich um `BACKUP_TIME` (Standard 02:30) in `BACKUP_TZ` (Standard der Wert von `TZ`, sonst `Europe/Berlin`) läuft `backup-now`. Ein Container, der nach `BACKUP_TIME` startet, wartet auf den nächsten Tag. Ein fehlgeschlagener Lauf wird erst am nächsten Tag wiederholt.

Ein Lauf:

1. Ohne `BACKUP_AGE_RECIPIENT` bricht er ab (`BACKUP_AGE_RECIPIENT is not set; refusing to write an unencrypted dump`, Exit 1) und legt keine Datei an.
2. `pg_dump -Fc` als `matthias` wird direkt in `age -r` geleitet. Der Klartext berührt nie die Platte.
3. Die Ausgabe entsteht als `.nahbar-….partial` mit Rechten `600` und wird nach Erfolg zu `nahbar-YYYYMMDDTHHMMSSZ.dump.age` (UTC) umbenannt, in `BACKUP_DIR`. Das ist auf Hive `/mnt/hive/apps/matthias/backups`, also das Verzeichnis mit den manuellen Sicherungen. Diese Dateien fasst `backup` nie an.
4. Optional: Upload (unten). Dann Aufbewahrung, dann die Statusdatei.

Aufbewahrung: Behalten wird das neueste Backup je Tag der letzten `BACKUP_KEEP_DAILY` Tage mit Backup (14) und das neueste je Monat der letzten `BACKUP_KEEP_MONTHLY` Monate (12). Betrachtet werden nur Dateien `nahbar-*.dump.age`. Gelöschte Daten bleiben damit bis zu 12 Monate in Backups (Verarbeitungsverzeichnis).

Die Backups enthalten alle personenbezogenen Daten einschließlich Gesundheitsdaten. Sie liegen nur verschlüsselt auf der Platte und auf dem Upload-Ziel.

### Einrichten

Einmalig, vor dem ersten Deploy mit dem Dienst `backup`:

1. Schlüsselpaar erzeugen, auf einem Admin-Rechner (`age-keygen -o key.txt`) oder mit dem Image:

   ```bash
   dc run --rm --no-deps backup age-keygen
   ```

   Die Ausgabe enthält den privaten Schlüssel (`AGE-SECRET-KEY-…`) und die Zeile `# public key: age1…`.
2. Den privaten Schlüssel außerhalb von Hive aufbewahren (Passwortmanager, offline), in zwei Kopien. Ohne ihn lässt sich kein Backup lesen.
3. Nur den öffentlichen Schlüssel in die `.env` eintragen: `BACKUP_AGE_RECIPIENT=age1…`.
4. Nach dem Deploy einmal von Hand sichern (nächster Abschnitt) und den Restore proben.

### Status prüfen und von Hand sichern

```bash
dc logs --tail=50 backup
dc exec backup cat /var/lib/nahbar-backup/status.json   # last_success_at, file, size_bytes, sha256
dc exec backup backup-now
```

`backup-now` empfiehlt sich nach dem ersten Deploy und vor jedem riskanten Deploy (Abschnitt 3.2). Die Statusdatei liegt im Volume `backup-status`; `api` bindet es nur lesend ein.

### Upload auf ein externes Ziel

Trage für die externe Kopie die Variablen `BACKUP_S3_*` für einen S3-kompatiblen Bucket oder `BACKUP_RCLONE_REMOTE` für ein anderes rclone-Ziel in die `.env` ein. Prüfe den Speicherort des Buckets beim Anbieter und setze danach `BACKUP_UPLOAD_EU_CONFIRMED=true`. Prüfe den Speicherort erneut, wenn du das Ziel wechselst. Fehlt die Bestätigung oder scheitert der Upload, bleibt die verschlüsselte lokale Datei erhalten und die Statusdatei behält den letzten erfolgreichen Lauf.

Löse nach der Einrichtung `backup-now` aus. Lade das Objekt aus dem Bucket herunter und vergleiche seine SHA-256-Prüfsumme mit `sha256` in der Statusdatei. Nutze das heruntergeladene Objekt für den Restore-Test in eine neue Datenbank. Die Aufbewahrung im Bucket regelst du beim Anbieter. `backup-prune` räumt das lokale Verzeichnis auf.

### Restore aus dem verschlüsselten Backup

`backup-restore` spielt in eine neue Datenbank ein und fasst die laufende nicht an. Den privaten Schlüssel bindest du nur für diesen Aufruf ein:

```bash
dc run --rm -v /pfad/zu/key.txt:/run/secrets/age-identity:ro \
  backup backup-restore /backups/nahbar-YYYYMMDDTHHMMSSZ.dump.age [ziel-db]
```

- Standardziel ist `matthias_restore`. Existiert die Datenbank schon, bricht der Befehl ab.
- Die Rolle `matthias_app` legt er an, falls sie fehlt (sie ist cluster-weit und steckt nicht im Dump). `migrate` setzt ihr Passwort beim nächsten Deploy.
- Er führt `age -d | pg_restore --exit-on-error` aus. Einen anderen Pfad für den Schlüssel setzt `BACKUP_AGE_IDENTITY_FILE`.
- Der Schlüssel liegt nur für die Dauer des Restores auf Hive. Lösche ihn danach.

Wiederhergestellte Datenbank in Betrieb nehmen (von Hand, nicht automatisiert). Umbenennen scheitert, solange Sitzungen an `matthias` hängen. Stoppe deshalb `web`, `api` und `backup` (`backup` ist nur während eines Laufs verbunden):

```bash
dc stop web api backup
dc exec postgres psql -U matthias -d postgres -c 'ALTER DATABASE matthias RENAME TO matthias_alt'
dc exec postgres psql -U matthias -d postgres -c 'ALTER DATABASE matthias_restore RENAME TO matthias'
dc start web api backup
```

Danach `/readyz`, Anmeldung und Kundenliste prüfen. Erst wenn alles stimmt, später `DROP DATABASE matthias_alt` ausführen.

Frisches Volume (Totalausfall): App in TrueNAS stoppen, Volume `ix-matthias_pgdata` löschen, App starten (der Dienst `migrate` legt Rolle und Schema an), Restore in `matthias_restore` wie oben, dann die leere Datenbank `matthias` löschen (`DROP DATABASE matthias`), `matthias_restore` in `matthias` umbenennen und die App in TrueNAS neu starten. Die Backups in `./backups` überstehen den Verlust des Volumes, weil sie auf dem Host liegen.

Im Docker-Job der CI startet `TestStoriesDatensicherung` das Skript `deploy/hive/test/backup-restore.sh`. Es prüft die geplante Uhrzeit mit einer Testuhr und sichert eine befüllte PostgreSQL-Datenbank. Es vergleicht den verschlüsselten Dump mit dem Objekt aus einem lokalen S3-Server, stellt das heruntergeladene Objekt wieder her und vergleicht die Zeilenzahlen der Anwendungstabellen. Weitere Prüfungen decken fehlende Schlüssel, fehlende EU-Bestätigung, abgebrochene Dumps, bestehende Zieldatenbanken und die lokale Aufbewahrung ab.

### Manuelle Sicherung mit `pg_dump` (Ausweichweg)

Wenn der Dienst `backup` nicht läuft oder du einen Stand außerhalb des Zeitplans brauchst. Auf Hive:

```bash
umask 077
dc exec -T postgres pg_dump -U matthias -d matthias -Fc \
  > /mnt/hive/backups/matthias-$(date +%F-%H%M).dump
```

- `postgres` ist der Compose-Dienst, `matthias` Rolle und Datenbank. Das Format `-Fc` ist komprimiert und für `pg_restore` gedacht.
- Als `matthias` laufen, nicht als `matthias_app`. Die Tabellen haben `FORCE ROW LEVEL SECURITY`. Die App-Rolle würde ohne Mandantenkontext leere Tabellen sichern, der Superuser sieht alles.
- Lege das Zielverzeichnis `/mnt/hive/backups` vorher an, es gehört nicht zum Repository. Der Pfad ist ein Beispiel. Das Backup enthält alle personenbezogenen Daten: Rechte `600`, Ablage auf einem verschlüsselten Dataset, getrennt vom Volume.
- Fotos und Sprachmemos der Feld-App liegen in der Datenbank (Tabelle `visit_attachments`, höchstens 10 MB je Datei, 20 je Einsatz) und sind deshalb im Dump enthalten. Rechne mit einem wachsenden Backup und sichere das Volume `ix-matthias_pgdata` samt Dump, nicht nur Teile davon.
- Prüfe jede Sicherung wenigstens auf Größe und Lesbarkeit: `pg_restore -l datei.dump | head`.

Die Methode im [Hive-README](../../deploy/hive/README.md) (`pg_dump | gzip`) liefert eine Klartext-SQL-Datei. Sie lässt sich mit `psql` einspielen, aber nicht mit `pg_restore`.

### Restore einer `pg_dump`-Sicherung

Vorab prüfen: Der Dump muss zum Schema des laufenden Codes passen oder älter sein. Nach dem Einspielen wendet `migrate` fehlende Migrationen an, weil `schema_migrations` im Dump steht.

Auf einem frischen Volume (Totalausfall, Umzug), ausgeführt gegen einen lokalen Stack mit denselben Dateien:

```bash
# In TrueNAS Apps: matthias stoppen (entfernt Container, nicht das Volume).
docker volume rm ix-matthias_pgdata            # Namen vorher mit: docker volume ls | grep pgdata
# In TrueNAS Apps: matthias starten; migrate legt Rolle matthias_app und Schema an.
dc exec -T postgres pg_restore -U matthias -d matthias \
  --clean --if-exists --exit-on-error < /mnt/hive/backups/matthias-DATUM.dump
dc restart api web
```

- `docker volume rm` löscht alle Daten im Volume unwiderruflich. Tu das nur mit geprüftem Dump in der Hand.
- Die Rolle `matthias_app` ist cluster-weit und steckt nicht im Dump. Der Zwischenschritt `migrate` legt sie an. Ohne ihn fehlt beim Einspielen die Rolle für die `GRANT`-Anweisungen des Dumps und `pg_restore` bricht mit `--exit-on-error` ab (aus der Dump-Struktur geschlossen, nicht ohne den Zwischenschritt getestet).
- `--clean --if-exists` ersetzt das frisch migrierte Schema durch den Inhalt des Dumps.
- Nach dem Start prüfen: `/readyz`, Anmeldung, Kundenliste.
- Bei einem Dump aus der Zeit, in der der Demo-Mandant noch existierte, tut der `seed` danach nichts. Fehlt der Demo-Mandant im Dump, legt ihn der `seed` nur mit `SEED_DEMO=true` an (Abschnitt 4).

In dasselbe Volume zurückspielen (versehentlich gelöschte oder veränderte Daten): erst `dc stop web api`, dann nur `pg_restore ... --clean --if-exists`, danach `dc start web api`. Das ersetzt alle Tabellen durch den Stand des Dumps. Daten, die nach dem Dump entstanden sind, gehen verloren.

### Was die Sicherung nicht enthält

- Den Inhalt des Adressverzeichnisses. Der Dienst `addresses` lädt es beim nächsten Start neu.
- Die `.env` mit den Geheimnissen. Sichere sie getrennt und verschlüsselt.
- Die Images. Sie liegen auf ghcr.io und entstehen aus dem Repository neu.
- Nicht abgelaufene Anmelde-Token und die Zähler der Rate-Limits. Beides liegt nicht in der Datenbank. Wer `JWT_SECRET` wechselt, meldet damit alle Nutzer ab.

## 6. Rollback

Die Images sind pro Commit unveränderlich getaggt, ein Rollback ist ein Deploy des vorherigen Tags. Die TrueNAS-App legt keine Backups an; die Versionsangabe steht in `IMAGE_TAG`.

### Anwendung zurückrollen

1. Entscheiden, auf welchen Commit zurück: der bei Abschnitt 3.2 notierte SHA, oder ein früherer Commit von `main` aus der Commit-Liste auf GitHub.
2. `IMAGE_TAG` in `/mnt/hive/apps/matthias/.env` auf diesen SHA setzen, in TrueNAS Apps die Images ziehen und die App neu deployen. Das Image-Tag muss noch auf ghcr.io liegen.
3. Danach Abschnitt 3.4 abarbeiten. Soll Hive wieder dem neuesten Stand folgen, `IMAGE_TAG` auf `main` zurücksetzen.

Die Datenbank wird dabei nicht zurückgesetzt. Das ältere Image arbeitet gegen das neuere Schema. Das ist möglich, weil die Migrationen additiv sind und neue Spalten Standardwerte haben. Der Rollback der Anwendung ist deshalb in der Regel ohne Datenverlust. Das gilt nicht für Funktionen des neueren Stands, die die ältere Version nicht kennt, etwa Statuswerte wie `cancelled` bei Abwesenheiten oder `discarded` bei Fahrten, die das ältere Programm eventuell falsch darstellt.

### Rollback mit Datenbank

Nur wenn eine Migration oder der neue Code Daten beschädigt hat: Anwendung zurückrollen und die Datenbank aus dem Backup vor dem Deploy wiederherstellen (Abschnitt 5, "Restore aus dem verschlüsselten Backup" oder "Restore einer `pg_dump`-Sicherung"). Alles, was seit dem Backup erfasst wurde, geht verloren. Beim Zurückspielen und dem anschließenden App-Deploy wendet `migrate` die Migrationen des gerade deployten Codes an. Ein Rollback auf eine ältere Anwendung kennt nur ihre eigenen, eingebetteten Migrationen und lässt neuere unberührt.

### Hinweis zur Migration 004 und API-Schlüsseln

Aus dem Betrieb kam die Annahme, ein Zurückrollen der API über Migration 004 hinaus entwerte die `nk_`-Schlüssel. Das ließ sich nicht bestätigen. Geprüft wurde es so: lokaler Stack mit aktuellem Code, API-Schlüssel erzeugt, dann die Binärdatei von vor dem Pull Request #13 (Commit `419b274^`, ohne IP-Allow-List) gegen dieselbe, bereits migrierte Datenbank gestartet. Der Schlüssel funktionierte weiter (`/mcp` antwortete 200). Der Grund: Der alte Code liest die Spalten von `lookup_api_key` beim Namen, und die zusätzliche Spalte `allowed_cidrs` stört ihn nicht.

Das Gegenteil bricht tatsächlich. Läuft der neue Code gegen eine Datenbank, in der `004_api_key_ip_allowlist.sql` fehlt, scheitert die Abfrage `allowed_cidrs` und jeder `nk_`-Schlüssel bekommt 401 (nachgestellt auf SQL-Ebene). Das tritt ein, wenn jemand die neue API gegen ein Schema vor 004 startet. Zum Beispiel, wenn nach dem Einspielen eines alten Dumps nur `api` neu startet, ohne dass `migrate` lief. Wer einen Dump zurückspielt, startet deshalb immer die App in TrueNAS neu oder führt `dc run --rm migrate` aus.

Zusätzlich gilt: Schlüssel mit IP-Allow-List verlieren beim Zurückrollen auf einen Stand vor Pull Request #13 die Einschränkung. Die alte API kennt die Liste nicht und wendet sie nicht an. Das Rate-Limit entfällt ebenso. Behandle einen solchen Rollback als Sicherheitsrückschritt und widerrufe in dem Fall betroffene Schlüssel.

## 7. Health-Checks und Monitoring

| Prüfung                    | Befehl                                                        | Bedeutung                                                                                    |
| -------------------------- | ------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| Prozess lebt               | `curl -fsS https://nahbar.58lab.org/healthz`                  | Antwort `{"status":"ok"}`. Sagt nichts über die Datenbank.                                   |
| Datenbank erreichbar       | `curl -fsS https://nahbar.58lab.org/readyz`                   | `{"status":"ready"}` oder HTTP 503 `database unavailable`. Der Ping hat 2 Sekunden Zeit.     |
| Container                  | `dc ps`                                                       | `api` und `postgres` zeigen `healthy`.                                                       |
| Backup aktuell             | `curl -fsS https://nahbar.58lab.org/readyz?check=backup`      | 200, wenn das letzte Backup jünger als `BACKUP_MAX_AGE` ist (Standard 26 h). Sonst 503.      |
| API-Healthcheck von Docker | in der Compose-Datei, `wget` auf `/healthz`, alle 10 Sekunden | Ein ungesunder `api`-Container startet `web` nicht und wird nicht automatisch neu gestartet. |

`/readyz?check=backup` ist öffentlich, braucht keine Anmeldung und läuft wie `/readyz` durch nginx. Die Antwort bei 200 ist `{"status":"ok","last_success_at":"…","age_hours":N}`. Bei 503 steht in `status`: `backup stale` (älter als `BACKUP_MAX_AGE`), `no backup yet`, `backup status unreadable` oder `backup monitoring not configured`. Dateiname, Größe und Prüfsumme nennt die Antwort nie. Das einfache `/readyz` bleibt unverändert: Richte den Health-Check des Proxys nicht auf die Backup-Variante, sonst nimmt ein ausgebliebenes Backup die App aus dem Netz.

Für den Alarm: ein Uptime-Monitor (z. B. Uptime Kuma, Typ HTTP(s), Status 200 oder Schlüsselwort `ok`, Intervall höchstens eine Stunde) auf `https://nahbar.58lab.org/readyz?check=backup`.

`web` startet nur, wenn `api` gesund ist. Docker startet einen ungesunden Container allein wegen des Healthchecks nicht neu. Nur ein beendeter Prozess löst `restart: unless-stopped` aus.

Logs:

```bash
dc logs -f api            # Anfragen, Warnungen, Fehler
dc logs --tail=200 web    # nginx-Zugriffe
dc logs migrate seed
```

Was in den Logs steht: Die API protokolliert mit dem Request-Logger von chi Methode, Pfad ohne Query-String, Status und Client-Adresse. Anfrage-Bodys und Header stehen nicht darin. nginx schreibt Client-Adresse, Methode, Pfad (`$uri`), Status, Größe und User-Agent, aber weder Query-String noch Referer (`log_format privacy` in `nginx.conf`, geprüft von `deploy/hive/test/nginx-log.sh`). Die Kundensuche (`?query=`) steht damit nicht mehr im Log. Das Fehlerprotokoll von nginx kann bei Upstream-Fehlern die Anfragezeile samt Query-String enthalten. Behandle die Logs weiter als personenbezogen: Sie enthalten Client-Adressen und Datensatz-IDs in Pfaden. Aufbewahrung und Rotation der Docker-Logs auf Hive sind nicht geprüft.

Weitere Meldungen der API: `api key rejected: address not allowed` (Schlüssel-ID und Adresse), `assistant LLM failed`, `could not derive trips`, `commit failed`.

Was es nicht gibt: Alarmierung oder einen Uptime-Monitor im Repository. Metriken und zentrales Logging gibt es nur mit OpenTelemetry (siehe unten). Empfohlen als Minimum, vom Betreiber einzurichten:

1. Ein externer Check auf `/readyz` im Minutentakt mit Alarm.
2. Ein Check auf `/readyz?check=backup` (siehe oben). Er meldet ein ausgebliebenes Backup, sobald jemand ihn einrichtet.
3. Eine Überwachung des freien Platzes auf dem Hive-Dataset.

Die API exportiert Traces, Metriken und Logs per OpenTelemetry, sobald `OTEL_EXPORTER_OTLP_*` gesetzt ist (siehe Abschnitt 2.1). Die Einrichtung für SignalDB steht im Abschnitt „Telemetrie (SignalDB)“ in [deploy/hive/README.md](../../deploy/hive/README.md). Einen Prometheus-Scrape-Endpunkt gibt es nicht.

## 8. Laufender Betrieb

| Aufgabe                  | Vorgehen                                                                                                                                                                                                                                                                                                                                                                                      |
| ------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| API neu starten          | `dc restart api`. Die Zähler der Rate-Limits sind danach leer.                                                                                                                                                                                                                                                                                                                    |
| LLM-Modus an oder aus    | `ASSISTANT_LLM_*` in der `.env` setzen oder leeren, dann die App in TrueNAS neu deployen. Vorher Datenschutz klären (Verarbeitungsverzeichnis, VT 10).                                                                                                                                                                                                                                             |
| API-Schlüssel widerrufen | App unter `Assistent`, oder `DELETE /api/v1/api-keys/{id}`. Sie wirken sofort. Siehe [assistent-und-mcp.md](../assistent-und-mcp.md).                                                                                                                                                                                                                                                         |
| Nutzer sperren           | App unter `Einstellungen → Benutzer & Zugänge`, oder `POST /api/v1/users/{id}/block`. Wirkt sofort: Tokens und API-Schlüssel des Zugangs werden abgelehnt. Mitarbeitende nach ihrem Austrittsdatum sind automatisch gesperrt. Den letzten aktiven Zugang mit der Rolle Büro sperrt die API nicht (409).                                                                                                                                                                 |
| Passwort zurücksetzen    | Auf der Anmeldeseite **Passwort vergessen?** wählen. Die API stellt einen Link per E-Mail oder SMS zu. Das bisherige Passwort gilt bis zum Festlegen des neuen. Wenn das Büro unter **Benutzer & Zugänge** zurücksetzt, endet die Gültigkeit des bisherigen Passworts sofort. Das Büro gibt den Link persönlich weiter. Beide Links gelten einmalig und 72 Stunden. |
| Audit-Trail einsehen     | Kein Endpunkt, nur SQL: `dc exec postgres psql -U matthias -d matthias -c "SELECT created_at, action, entity FROM audit_log ORDER BY created_at DESC LIMIT 50"`. Der Superuser umgeht RLS.                                                                                                                                                                                        |
| `JWT_SECRET` wechseln    | Neuen Wert in die App-Konfiguration, dann die App in TrueNAS neu deployen. Alle Sitzungen enden. API-Schlüssel (`nk_`) bleiben gültig, sie hängen nicht am Secret.                                                                                                                                                                                                                                            |
| Proxy-Adresse ändern     | `TRUSTED_PROXY_CIDR` in der App-Konfiguration, dann die App in TrueNAS neu deployen. Prüfung: `WEB_IMAGE=<web-image> deploy/hive/test/nginx-trust.sh` (braucht Docker).                                                                                                                                                                                                                                       |
| Löschjob                 | Läuft in der API beim Start und danach alle 24 Stunden. Archivierte Kunden und Mitarbeitende anonymisiert er nach Ablauf der Fristen des Mandanten (`record retention finished`, Zähler `careRecords` und `anonymized`), auch bei `RETENTION_LOCATION_DAYS=0`. Ergebnis im Log: `dc logs api \| grep retention` (`retention finished`, Zähler je Lauf). Manuell: `dc exec -T api /app/retention`. Der Job nullt Koordinaten und verallgemeinert Fahrtbezeichnungen samt ihrer Historieneinträge (Zähler `tripLabels`). Er löscht außerdem Änderungsprotokoll und Audit-Trail nach zehn Jahren (Zähler `historyChanges`, `historyEvents`) und läuft auch bei `RETENTION_LOCATION_DAYS=0`. Details im Verarbeitungsverzeichnis, Abschnitt 5. |
| Updates der Basisimages  | Dependabot ist im Repository aktiv. Neue Basisimages stecken im nächsten CI-Build der Images und kommen mit dem nächsten Deploy. `postgres:16-alpine` ziehst du bei Bedarf mit `dc pull`.                                                                                                                                                                                         |

Bei SQL-Zugriff auf die Datenbank gelten die Datenschutzregeln aus dem Verarbeitungsverzeichnis. Jeder Zugriff als `matthias` umgeht die Mandantentrennung und taucht nicht im Audit-Trail auf. Halte solche Zugriffe schriftlich fest.

### CSV-Import von Bestandsdaten

Das Büro übernimmt Kunden, Mitarbeitende und laufende Einsatzserien aus dem Altsystem über den Import-Assistenten auf den Seiten **Kunden**, **Mitarbeitende** und **Dienstplan** (Knopf „Import“). Der Assistent führt in drei Schritten: Datei wählen, Spalten zuordnen und Vorschau prüfen, importieren. Er speichert die Datei nicht, auch nicht bei der Vorschau. Presets enthalten nur Spaltenüberschriften und Zielfelder.

**Format der Datei**

- CSV mit Kopfzeile. Trennzeichen ist Semikolon oder Komma; erkannt wird das Zeichen, das in der Kopfzeile häufiger vorkommt.
- Kodierung UTF-8 (mit oder ohne BOM) oder Windows-1252, wie Excel auf einem deutschen Windows speichert.
- Deutsche Daten als `TT.MM.JJJJ` (auch `T.M.JJJJ`) oder `JJJJ-MM-TT`, deutsche Dezimalkommas (`1.234,56`, `20,5`). Uhrzeiten als `HH:MM`.
- Höchstens 5 MB und 5.000 Datenzeilen. Eine leere Zeile zählt nicht.
- Pflichtspalten je Art: Kunden `Nachname`, `Vorname`, `Geburtsdatum`; Mitarbeitende `Nachname`, `Vorname`, `E-Mail`; Serien `Kunde`, `Mitarbeiter`, `Wochentag`, `Beginn`, `Ende`, `Gültig ab`. Fehlt eine Pflichtspalte, nennt die Vorschau sie und der Import wird abgelehnt.

Beispiel Kunden (Semikolon, Windows-1252 aus Excel):

```csv
Nachname;Vorname;Geb.-Datum;Straße;PLZ;Ort;Vers.-Nr
Müller;Jürgen;01.02.1940;Hauptstraße 1;40217;Düsseldorf;A123456780
```

Beispiel Serien (Komma, UTF-8). `Kunde` und `Mitarbeiter` nennen den Namen wie in der App; `Wochentag` ist 1–7 (Montag = 1) oder ein deutscher Tagesname. Die Leistungsart ist optional und fällt auf die erste Leistungsart des Mandanten zurück.

```csv
Kunde,Mitarbeiter,Wochentag,Beginn,Ende,Gültig ab
Karl Kunde,Erika Muster,1,08:00,09:00,01.01.2026
```

**Ablauf und Prüfung**

1. Datei wählen. Der Assistent schlägt gleichnamige Spalten automatisch zu und listet die vorhandenen Presets.
2. Zuordnung prüfen oder ein Preset anwenden. Fehlt eine Spalte des Presets in der Datei, nennt das System sie und behält die übrigen Zuordnungen. Ein vorhandener Presetname wird nur nach Bestätigung überschrieben.
3. Vorschau: Zahl der Zeilen und der fehlerhaften, die ersten 20 Zeilen wie gespeichert, jeder Fehler mit Zeile, Spalte und deutschem Grund. Die Vorschau schreibt nichts.
4. Importieren. Die Prüfung nutzt dieselben Regeln wie die manuelle Eingabe, dazu Dubletten in der Datei und im Bestand (Kunde: gleiche Versichertennummer oder gleicher Name mit Geburtsdatum; Mitarbeiter:in: gleiche E-Mail-Adresse) und bei Serien die Verweise auf Kunden und Mitarbeitende samt Überschneidung, Abwesenheit und Austrittsdatum. Bei mindestens einem Fehler speichert das System nichts, auch keine Zugänge.
5. Beim Mitarbeitenden-Import entsteht je Person ein Zugang der Rolle Betreuungskraft ohne Passwort. Das System sendet die Einladung über alle hinterlegten Kanäle. Wenn kein Versand gelingt, gibt das Ergebnis den Link einmalig aus. Lade solche Links als CSV herunter. Die Datei enthält Name, E-Mail-Adresse und Link. Unter **Benutzer & Zugänge** lässt sich eine Einladung erneut senden.

Jeder erfolgreiche Import steht als ein Vorgang im Änderungsprotokoll: handelnde Person, Art, Dateiname und Zeilenzahl, ohne Inhalte oder Links. Die Beispiele oben wurden gegen eine Wegwerf-Instanz mit derselben Migration und Demo-Daten geprüft; dabei liefen Vorschau, Import, Dubletten-, Serien- und Preset-Prüfung sowie die Zugangsanlage durch.

## 9. Notfallkontakte

Vom Betreiber auszufüllen. Keine echten Zugangsdaten in dieses Dokument schreiben.

| Rolle                                          | Name  | Telefon | E-Mail | Erreichbarkeit |
| ---------------------------------------------- | ----- | ------- | ------ | -------------- |
| Technischer Betrieb Hive                       | `[ ]` | `[ ]`   | `[ ]`  | `[ ]`          |
| Vertretung Technischer Betrieb                 | `[ ]` | `[ ]`   | `[ ]`  | `[ ]`          |
| Pangolin-Betreiber                             | `[ ]` | `[ ]`   | `[ ]`  | `[ ]`          |
| Entwicklung Nahbar                             | `[ ]` | `[ ]`   | `[ ]`  | `[ ]`          |
| Fachlich verantwortliche Person (Auftraggeber) | `[ ]` | `[ ]`   | `[ ]`  | `[ ]`          |
| Datenschutzbeauftragte/r                       | `[ ]` | `[ ]`   | `[ ]`  | `[ ]`          |
| Geschäftsführung (Auftraggeber)                | `[ ]` | `[ ]`   | `[ ]`  | `[ ]`          |
| Zuständige Aufsichtsbehörde                    | `[ ]` | `[ ]`   | `[ ]`  | `[ ]`          |

## 10. Störungen und Datenpannen

Erste Schritte, bevor jemand nachdenkt:

1. Dienst down: `dc ps`, `dc logs --tail=200 api web postgres`, `/readyz`. Disk voll? `docker system df`, `df -h`.
2. Nach einem Deploy kaputt: Abschnitt 6.
3. Verdacht auf Datenpanne (Zugriff Unbefugter, verlorenes Gerät mit Schlüssel, ungewollter Export):
   - Schaden eingrenzen: betroffene API-Schlüssel widerrufen, Konten sperren, bei Bedarf `JWT_SECRET` wechseln.
   - Zeitpunkt und Umfang festhalten (Audit-Trail, Docker-Logs, Pangolin-Logs). Das Protokoll enthält keine lesenden Zugriffe.
   - Verantwortlichen sofort informieren (Kontakte in Abschnitt 9). Die Meldefrist an die Aufsichtsbehörde nach Art. 33 DSGVO beträgt 72 Stunden ab Kenntnis, und der Auftragnehmer muss den Verantwortlichen unverzüglich informieren. Die Bewertung liegt beim Verantwortlichen.

## 11. Nicht belegt

Diese Angaben stammen nicht aus dem Code oder aus eigener Prüfung:

- Pangolin-Konfiguration (Ressource, SSO, Header `X-Forwarded-For`). `docs/assistent-und-mcp.md` nennt das ebenfalls ungeprüft und beschreibt vier Prüfschritte.
- Ob das Dataset `/mnt/hive/apps/matthias` verschlüsselt ist und ob Snapshots laufen.
- Rotation und Aufbewahrung der Docker-Logs auf Hive.
- Ob der Backup-Container in `/mnt/hive/apps/matthias/backups` schreiben darf. Der Pfad ist als `BACKUP_DIR` gesetzt; der erste nächtliche Lauf hat noch nicht geschrieben.
- Der erste nächtliche Lauf auf Hive sowie Standort, Zugangsdaten und Erreichbarkeit des konkreten EU-Buckets. Die CI prüft die S3-Übertragung gegen einen lokalen Server. Ohne `BACKUP_UPLOAD_EU_CONFIRMED=true` lädt der Dienst nicht hoch.
- Der Hinweis im [Hive-README](../../deploy/hive/README.md), wonach auf Hive ein Rollback der Anwendung ohne Datenverlust möglich sei. Er ist mit den Migrationen von heute konsistent, wurde aber nur im Test mit der Binärdatei von vor Pull Request #13 durchgespielt.
- Die Aussage, `docker compose up` starte `migrate` bei jedem Deploy neu: lokal mit Compose v5.8 bestätigt, auf Hive nicht.
