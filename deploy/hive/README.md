# Hive deployment

Ziel: Docker Compose auf TrueNAS Scale, erreichbar über Pangolin unter
`https://nahbar.58lab.org`.

CI baut die Images und veröffentlicht sie auf ghcr.io. Hive baut nichts und
bekommt keine Dateien per SSH oder rsync, es zieht nur Images:

| Image                              | Inhalt                                                                              |
| ---------------------------------- | ----------------------------------------------------------------------------------- |
| `ghcr.io/cedricziel/nahbar-api`    | Go-Befehle `/app/api`, `/app/migrate`, `/app/seed`, `/app/retention`, `/app/tenant`, `/app/addresses`, `/app/positions` |
| `ghcr.io/cedricziel/nahbar-web`    | nginx mit Flutter-Web und `nginx.conf`                                              |
| `ghcr.io/cedricziel/nahbar-backup` | `pg_dump`, `age` und `rclone` für das nächtliche Backup                             |

Tags je Image: der volle Commit-SHA (unveränderlich), `main` und `latest` (beide
zeigen auf den letzten Stand von `main`). Veröffentlicht wird nur bei einem Push
auf `main`, nachdem Backend- und Flutter-Job bestanden haben.

## Compose-Befehle

Die App hält die Compose-Datei; eine Kopie auf dem Host wird nicht gebraucht. Einzelbefehle
wie `exec`, `run` und `logs` laufen deshalb gegen die Datei, die die App
erzeugt hat. Einmal pro Shell definieren:

```bash
dc() {
  docker compose -p ix-matthias \
    -f /mnt/.ix-apps/app_configs/matthias/versions/1.0.0/templates/rendered/docker-compose.yaml "$@"
}
```

`dc ps`, `dc logs api` und `dc run --rm migrate …` ändern den Stack nicht.
`up`, `down` und `stop` bleiben in TrueNAS Apps.

## Einmalig

1. Dataset auf Hive anlegen, z. B. `/mnt/hive/apps/matthias`. Es hält die
   `.env` mit den Werten und später die Backups. Die Compose-Datei kommt aus
   `deploy/hive/docker-compose.yml` in die App-Konfiguration (Schritt 6);
   `nginx.conf` steckt im Web-Image.
2. `.env` aus `.env.example` kopieren und echte Werte setzen:
   `POSTGRES_PASSWORD`, `JWT_SECRET` (mindestens 32 Zeichen), `APP_DB_PASSWORD`
   (Passwort der DB-Rolle `matthias_app`, nur Buchstaben und Ziffern, z. B.
   `openssl rand -hex 24`; der Dienst `migrate` setzt es bei jedem Deploy) und
   `CORS_ORIGINS`. `SEED_DEMO` bleibt `false`: nur mit `true` legt der Seed die
   Demo-Mandanten mit dem öffentlichen Passwort `demo1234` an.
   `IMAGE_TAG` (Standard `main`) wählt die Version, siehe Deploy.
3. Pangolin-Ressource anlegen:
   - Domain: `nahbar.58lab.org`
   - Ziel: `http://<hive-lan-ip>:8088`
   - Die App bringt ihre eigene Anmeldung mit; Pangolin-SSO kann aus bleiben.
     Wenn SSO an bleibt, muss die App trotzdem erreichbar sein (Healthcheck).
4. `TRUSTED_PROXY_CIDR` in `.env` auf die Adresse setzen, mit der Pangolin (newt)
   nginx erreicht (siehe `dc logs web` bzw. die Quelladresse im
   Zugriffslog; möglichst eine einzelne Adresse, kein ganzes LAN). Nur dieser
   Peer darf die Client-Adresse über `X-Forwarded-For` setzen; alle anderen
   Peers, auch LAN-Hosts auf Port 8088, gelten mit ihrer TCP-Adresse. Ohne die
   Einstellung vertraut nginx niemandem, und IP-gebundene API-Schlüssel sehen
   die Adresse des Proxys. Läuft newt als Container auf Hive, kommt Pangolin
   vom Gateway des App-Netzes; `APP_SUBNET` hält es fest (Standard
   `10.242.17.0/24`, also `TRUSTED_PROXY_CIDR=10.242.17.1/32`). Läuft der Proxy auf Hive selbst, kann
   `WEB_BIND_ADDRESS=127.0.0.1` den Port zusätzlich vom LAN abschirmen.
   Prüfen: `deploy/hive/test/nginx-trust.sh`.
5. DNS für `nahbar.58lab.org` auf Pangolin zeigen lassen.
6. In TrueNAS die Custom App `matthias` anlegen und die vollständige Compose-Datei
   aus `deploy/hive/docker-compose.yml` einsetzen; die `${...}`-Platzhalter mit
   den Werten aus `.env` auflösen. Kein `include` und keine Dateikopie: TrueNAS
   rendert ein `include` als `services: {}` (siehe Deploy).
7. Registry-Zugang: Sind die Pakete auf ghcr.io privat, legt man in TrueNAS
   unter Apps → Registries einen Eintrag für `ghcr.io` an. Benutzer ist ein GitHub-Konto, Passwort ein
   Personal Access Token (classic) mit dem Recht `read:packages`. Das Token
   gehört nicht in Repository oder `.env`. Sind die Pakete öffentlich, ist
   kein Zugang nötig.
8. Backup-Schlüssel anlegen: `dc run --rm --no-deps backup age-keygen`
   (oder `age-keygen -o key.txt` auf einem Admin-Rechner). Den privaten Schlüssel
   (`AGE-SECRET-KEY-…`) außerhalb von Hive aufbewahren, in zwei Kopien. Den
   öffentlichen (`age1…`) als `BACKUP_AGE_RECIPIENT` in `.env` eintragen. Ohne
   ihn schreibt der Dienst `backup` keine Datei.

## Backup

Der Dienst `backup` schreibt täglich um `BACKUP_TIME` (02:30, `Europe/Berlin`)
einen mit age verschlüsselten `pg_dump` nach `/mnt/hive/apps/matthias/backups`
(`nahbar-YYYYMMDDTHHMMSSZ.dump.age`). Behalten werden 14 Tage und 12 Monate.
Einmal von Hand: `dc exec backup backup-now`. Einrichtung, Upload,
Restore und Austausch der Datenbank stehen im
[Betriebshandbuch, Abschnitt 5](../../docs/betrieb/betriebshandbuch.md#5-backup).
Setze für Uploads `BACKUP_UPLOAD_EU_CONFIRMED=true`, sobald du den EU-Standort
des Ziels bestätigt hast. Der Alarm für ausbleibende Backups ist
`/readyz?check=backup` (siehe Health).

## Sicherheits-Header

nginx setzt auf jede Antwort, auch auf die durchgereichte API, HSTS, eine
Content-Security-Policy mit `frame-ancestors 'none'`, `X-Frame-Options: DENY`,
`X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer` und eine
`Permissions-Policy`, die Kamera, Mikrofon und Standort nur der App selbst
erlaubt. `server_tokens off` blendet die nginx-Version aus. Die CSP lässt nur
Quellen dieser Origin zu; die Web-App lädt deshalb CanvasKit und Schriften
selbst (`--no-web-resources-cdn`, `fontFallbackBaseUrl`). Wer neue externe
Quellen einbindet, muss die CSP in `nginx.conf` erweitern.
Prüfen: `deploy/hive/test/nginx-headers.sh`.

## Start des Web-Containers

nginx löst `api` erst bei jeder Anfrage über Dockers DNS (`127.0.0.11`) auf.
Der Web-Container startet deshalb in wenigen Sekunden und liefert die App aus,
auch wenn der API-Container fehlt oder gerade ersetzt wird; `/api`, `/mcp`,
`/healthz` und `/readyz` antworten bis dahin mit 502. Das Web-Image enthält das
IPv6-Skript des nginx-Images nicht mehr: Im IPv6-Netz auf Hive hielt es den
Start rund 90 Sekunden auf. Der Healthcheck des Dienstes `web` prüft `/`.
Prüfen: `deploy/hive/test/nginx-startup.sh`.

## OAuth für MCP-Clients

ChatGPT und Claude verbinden sich über OAuth mit `/mcp`. Die API ist dafür ihr
eigener Autorisierungsserver. nginx reicht `/oauth/…` und die Metadaten unter
`/.well-known/oauth-protected-resource` und `…/oauth-authorization-server` an
sie durch (auch `…/openid-configuration`, das die API mit 404 beantwortet, damit
kein HTML der App zurückkommt), mit denselben Sicherheits-Headern und
derselben Client-Adresse wie `/api`. Die Anmeldeseite `/oauth/authorize` sendet
ihre eigene Content-Security-Policy (mit Nonce und der Weiterleitungsadresse
des Clients in `form-action`); nginx sendet für genau diesen Pfad keine, weil
sonst zwei Richtlinien gleichzeitig gelten und Chrome die Rückleitung zum
Client blockiert.

`PUBLIC_BASE_URL` in `.env` muss die Adresse sein, unter der Clients die App
erreichen (ohne Schrägstrich am Ende, Standard `https://nahbar.58lab.org`).
Metadaten und das Token-Publikum (`PUBLIC_BASE_URL/mcp`) entstehen daraus, nie
aus Request-Headern. Eine falsche Adresse macht jede Verbindung ungültig.
`OAUTH_ALLOWED_ROLES` (leer = alle Rollen) beschränkt, wer eine App verbinden
darf. Pangolin muss die Pfade `/oauth/…` und `/.well-known/…` wie den Rest der
Domain durchreichen. Prüfen: `deploy/hive/test/nginx-headers.sh` und
`deploy/hive/test/compose-smoke.sh`.

## Installation und Updates der Web-App

Die Web-App ist auf Android, iOS und am Desktop als „Nahbar“ installierbar. Ein
Service Worker (`apps/app/web/sw.js`) lädt die App-Dateien zuerst aus dem Netz
und greift nur ohne Netz auf die zuletzt geladene Kopie zurück. API, `/mcp`,
`/oauth`, `/.well-known`, `/healthz` und `/readyz` laufen nie über seinen Cache.

Flutter ändert die Dateinamen nicht pro Build. Deshalb verschiebt
`version-web.sh` beim Bau des Web-Images alle Build-Dateien außer den
Einstiegspunkten (`index.html`, `flutter_bootstrap.js`, `sw.js`, Manifest,
Icons) nach `v/<Inhalts-Hash>/`. nginx liefert `v/` mit
`Cache-Control: public, max-age=31536000, immutable` aus, alles andere mit
`no-cache`. Ein Neustart der App lädt deshalb sofort den neuen Build und mischt
nie Dateien zweier Builds; nicht mehr ausgelieferte Builds unter `v/` antworten
mit 404. Der Cache des Service Workers trägt denselben Hash, ein neuer Build
löscht die Caches älterer. Die Emoji-Schriften unter `fallback-fonts/` bleiben an
ihrem Platz: Ihre Namen tragen die Schriftversion, nginx liefert sie als
unveränderlich aus, und der Service Worker behält sie über neue Builds hinweg. Eine offene App fragt das ETag von
`flutter_bootstrap.js` beim Start, bei der Rückkehr in den Vordergrund und alle
15 Minuten ab und bietet „Neu laden“ an, sobald es sich ändert. Ein Deployment
braucht dafür keinen zusätzlichen Schritt.

Das veröffentlichte Web-Image wird ohne `--dart-define=DEMO=true` gebaut: Die
Anmeldung ist leer, auch wenn der Stack mit `SEED_DEMO=true` Demo-Mandanten
anlegt. Die Demo-Zugangsdaten stehen in der `README.md` im Wurzelverzeichnis.

## Deploy

Der Stack läuft als TrueNAS Custom App `matthias`. Die App enthält die
vollständige Compose-Datei; es gibt kein `include`, keine Dateikopie und kein
`docker compose` von Hand auf Hive.

- App: `matthias`, Compose-Projekt `ix-matthias`
- Compose: vollständig in der App-Konfiguration
  (`/mnt/.ix-apps/app_configs/matthias/versions/1.0.0/user_config.yaml`)
- Vorlage: `deploy/hive/docker-compose.yml`, Werte aus
  `/mnt/hive/apps/matthias/.env`
- Netz: `10.242.20.0/24`, Gateway `10.242.20.1`
  (`TRUSTED_PROXY_CIDR=10.242.20.1/32`)
- Backups: `/mnt/hive/apps/matthias/backups`

Beim Anlegen löst die App die `${...}`-Platzhalter der Vorlage mit den Werten
aus `.env` auf und speichert die aufgelöste Datei. Die App-Konfiguration ist
danach die maßgebliche Fassung; `.env` bleibt die Vorlage für die Werte. Eine
Kopie von `docker-compose.yml` unter `/mnt/hive/apps/matthias` ist damit
überflüssig und kann gelöscht werden; die Befehle oben lesen die Datei der App.

Ablauf:

1. Warten, bis der CI-Lauf auf `main` grün ist. Er veröffentlicht
   `ghcr.io/cedricziel/nahbar-{api,web,backup}:<Commit-SHA>`, `:main` und
   `:latest`.
2. Hat sich `deploy/hive/docker-compose.yml` geändert: Platzhalter mit den
   Werten aus `.env` auflösen und die Compose-Datei in der App ersetzen
   (Apps → `matthias` → Edit, oder `app.update_config`). Reine
   Code-Änderungen brauchen diesen Schritt nicht.
3. In TrueNAS unter Apps die Images ziehen und die App neu deployen. Genau
   **eine** Operation gleichzeitig: nach dem Pull warten, bis der Job
   `SUCCESS` ist, erst dann Redeploy/Start.
4. Prüfen: `https://nahbar.58lab.org/healthz` und `/readyz` liefern 200,
   danach ein Login-Smoke. `curl -fsS https://nahbar.58lab.org/readyz` muss in
   `commit` den SHA von `main` nennen; sonst läuft noch ein älteres Image.

Migration und Seed laufen bei jedem Deploy als einmalige Dienste vor der API.
`IMAGE_TAG=main` folgt dem neuesten Stand; `pull_policy: always` in der
Compose-Datei zieht die Images auch bei einem Neustart des Projekts frisch.

**Warum kein `include`:** Eine App-Konfiguration, die nur aus `include`
besteht, rendert TrueNAS als `services: {}`. Die App kennt dann keine Dienste
und keine Portale, und ein hängender Lifecycle-Job ist kaum noch zu deuten.
Deshalb steht die vollständige Compose-Datei in der App.

**Kein `docker compose` auf Hive.** Ein manuelles `up` würde ein zweites
Compose-Projekt (`matthias-*`) neben der App (`ix-matthias`) mit eigenem Volume
und demselben Port erzeugen. Die App ist die einzige Quelle für Container,
Netzwerk und Volumes.

### Wenn ein Deploy hängt

Ein abgebrochenes oder überlapptes `docker compose up` der App kann einen
Container in `created`-Zustand hinterlassen, den die App nicht mehr übernimmt.
Jedes weitere `up` scheitert dann mit
`Conflict. The container name "/ix-matthias-postgres-1" is already in use`.

1. Immer nur eine App-Operation gleichzeitig; keinen zweiten Pull/Redeploy
   starten, solange ein Job `RUNNING` ist.
2. `/var/log/app_lifecycle.log` lesen. Steht dort `name is already in use`, den
   genannten Container auf Hive entfernen:
   `docker rm -f <container>`, danach einmal neu deployen.
3. Keinen Docker-Dienst-Neustart als Reparatur verwenden; er nimmt alle Apps
   mit und löst das Compose-Problem nicht.
4. Nicht parallel zur App ein Compose-Projekt von Hand starten.
5. Bleibt `app.delete` bei 20 % stehen und `app.query` läuft in einen
   60-Sekunden-Timeout, hängt ein Container der alten App. `docker rm -f` auf
   die verbliebenen Container, danach
   `docker network rm ix-<app>_default`. Solange das Netz steht, scheitert ein
   neues Projekt mit
   `invalid pool request: Pool overlaps with other one on this address space`.

## Rollback

Die Images sind pro Commit unveränderlich getaggt. Ein Rollback setzt
`IMAGE_TAG` in der App-Konfiguration auf den Commit-SHA der vorherigen Version,
zieht die Images und startet die App in TrueNAS neu. Den laufenden
Stand zeigt `docker images | grep nahbar`; den vorherigen SHA liefert die
Commit-Liste auf GitHub oder ein früherer Wert von `IMAGE_TAG`. Danach
`IMAGE_TAG` auf `main` zurückzustellen, holt wieder den neuesten Stand.

Ein Rollback reicht nur bis zum ersten Commit mit den Image-Namen
`nahbar-api` und `nahbar-web` zurück. Ältere Stände wurden als `matthias-api`
und `matthias-web` veröffentlicht; diese Pakete sind nach der Umbenennung
gelöscht. Für einen älteren Stand baut man das Image aus dem Commit neu.

Die Datenbank liegt im Volume `ix-matthias_pgdata` und ist vom Image-Wechsel nicht
betroffen. Vor einem riskanten Deploy am einfachsten die App-Sicherung auslösen
(`docker exec ix-matthias-backup-1 backup-now`, verschlüsselt, siehe Backup).
Die manuelle Sicherung bleibt gültig und nennt das App-Projekt explizit:

```bash
ssh hive "docker compose -p ix-matthias \
  -f /mnt/.ix-apps/app_configs/matthias/versions/1.0.0/templates/rendered/docker-compose.yaml \
  exec -T postgres pg_dump -U matthias matthias | gzip > backup-$(date +%F-%H%M).sql.gz"
```

Migrationen sind additiv; ein Rollback der Anwendung ist ohne Datenverlust
möglich, solange keine neue Migration produktiv genutzt wurde.

Lokal geprüft: `deploy/hive/test/compose-smoke.sh` startet den Stack aus lokal
gebauten Images, prüft Health, Demo-Login und Web-App und wechselt mit
`PREVIOUS_TAG` auf die vorherige Version zurück.

## Aufbewahrung von Standortdaten

Die API löscht täglich (und beim Start) die Rohstandortdaten, die älter als
`RETENTION_LOCATION_DAYS` Tage sind (Standard 90, `0` schaltet den Job aus):
Check-in-/Check-out-Position und Genauigkeit der Einsätze sowie die
Koordinaten der Fahrten. Deren Bezeichnungen (Kundenname, Privatanschrift)
ersetzt er durch „Wohnung“, „Büro“ oder „Kunde“, solange die Fahrt nicht zu
einer eingereichten oder genehmigten Abrechnung gehört. Zeiten, Preise, Distanzen, Beträge, Abrechnungen und
Rechnungen bleiben. Der Job läuft mit der App-Rolle, je Mandant in einer
eigenen Transaktion mit gesetztem Mandantenkontext, sodass Row-Level-Security
gilt. Ein zweiter Lauf ändert nichts. Manuell:

```bash
dc exec -T api /app/retention
```

Derselbe Lauf anonymisiert archivierte Kundinnen, Kunden und Mitarbeitende,
deren Aufbewahrungsfristen abgelaufen sind (je Mandant einstellbar, Standard
3 Jahre Pflegedokumentation und 10 Jahre Abrechnungsunterlagen). Dieser Teil
läuft auch bei `RETENTION_LOCATION_DAYS=0`. Details im
Verarbeitungsverzeichnis (`docs/datenschutz/verarbeitungsverzeichnis.md`).

## Mandanten anlegen und Büro-Zugänge retten

`/app/tenant` braucht die Owner-Verbindung und läuft deshalb im Dienst
`migrate`. Das Compose-Projekt der TrueNAS-App heißt `ix-matthias`:

```bash
dc run --rm migrate /app/tenant create \
  --name "Betreuung Beispiel GmbH" --zip 40210 --city Düsseldorf \
  --admin-email buero@beispiel.example --admin-name "Erika Muster"
dc run --rm migrate /app/tenant list
dc run --rm migrate /app/tenant admin-reset \
  --tenant betreuung-beispiel-gmbh --email buero@beispiel.example
```

`create` und `admin-reset` geben einen einmaligen Link zum Festlegen des
Passworts aus (72 Stunden gültig, Basis `PUBLIC_BASE_URL`). Weitere Optionen
und Regeln stehen im Betriebshandbuch, Abschnitt „Mandanten einrichten“.

## Webhooks

Webhooks stellt ein Hintergrundprozess im API-Container zu; es gibt keinen
zusätzlichen Dienst. Der Container braucht ausgehende HTTPS-Verbindungen zu den
Zielen der Mandanten. Die Variablen stehen in `.env.example`:

| Variable                        | Standard | Wirkung                                                                                                                                                         |
| ------------------------------- | -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `WEBHOOK_WORKER_ENABLED`        | `true`   | `false` schaltet die Zustellung in diesem Container ab. Mehrere Instanzen dürfen laufen, jede Zustellung wird nur einmal vergeben.                              |
| `WEBHOOK_POLL_INTERVAL`         | `5s`     | Wie oft der Prozess nach fälligen Zustellungen sucht (Go-Dauer, z. B. `10s`). Ungültige oder nicht positive Werte ergeben `5s`.                                 |
| `WEBHOOK_DISPATCH_TIMEOUT`      | `30s`    | Obergrenze für eine Runde des Verteilers, der Änderungen in Zustellungen umwandelt. Eine längere Runde wird zurückgerollt und beim nächsten Takt wiederholt. |
| `WEBHOOK_ALLOW_PRIVATE_TARGETS` | `false`  | Hebt die Prüfung auf HTTPS und auf Loopback-, private, Link-Local-, CGNAT- und Multicast-Adressen auf. Nur für Tests und lokale Entwicklung, nie in Produktion. |

Das Zustellprotokoll löscht der Aufbewahrungsjob (siehe oben) nach 30 Tagen.

## Telemetrie (SignalDB)

Die API exportiert Traces, Metriken und Logs per OTLP/HTTP (http/protobuf),
aber nur, wenn `OTEL_EXPORTER_OTLP_ENDPOINT` gesetzt ist. Leer heißt aus
(Standard). `OTEL_SDK_DISABLED=true` schaltet den Export ebenfalls ab. Die
eigenen OTLP-Exporte der App leitet die API über
`/api/v1/telemetry/{traces,logs,metrics}` mit demselben Endpoint und denselben
Headern weiter. Browser und Mobil-App sehen den Schlüssel nie.

Ziel ist SignalDB auf Hive, Mandant `homelab`, Dataset `apps`. Der Schlüssel ist auf dieses Dataset beschränkt. In `/mnt/hive/apps/matthias/.env`:

```bash
OTEL_EXPORTER_OTLP_ENDPOINT=https://o11y-ingest.58lab.org
OTEL_EXPORTER_OTLP_HEADERS=authorization=Bearer%20<api-key>,x-tenant-id=homelab,x-dataset-id=apps
```

Der Endpoint ist der HTTP-Ingest, nicht der gRPC-Host
`o11y-ingest-grpc.58lab.org`. Die Exporter hängen `/v1/traces` usw. selbst an.
Header-Namen klein, Leerzeichen als `%20`, Einträge durch Komma getrennt.
Optional: `OTEL_RESOURCE_ATTRIBUTES` (Standard in der Compose-Datei:
`deployment.environment.name=production`).

Der API-Key gehört nur in die `.env`, nie ins Repository. Er braucht die
Scopes `traces:write`, `logs:write` und `metrics:write`. SignalDB zeigt den
Klartext nur einmal, beim Anlegen.

Aktivieren: Werte in die `.env` eintragen, dann die TrueNAS-App `matthias`
neu deployen. Die Compose-Datei reicht die Variablen schon durch.

Prüfen: In SignalDB (`https://o11y.58lab.org/ui`, Mandant `homelab`, Dataset `apps`) erscheint
der Service `matthias-api`. Traces heißen nach dem Routenmuster, etwa
`GET /api/v1/clients/{id}`. Dazu kommen Logs und Metriken wie
`http.server.request.duration`, `go.goroutine.count`, `go.memory.used`,
`pgxpool.acquired_connections` und `db.client.operation.duration`. Die Daten
brauchen bis zu etwa eine Minute.

Datenschutz:

- Spannamen und `http.route` tragen das Routenmuster, nicht den Pfad mit IDs.
- Query-Strings sowie Request- und Response-Bodies werden nicht erfasst.
- SQL-Statements stehen ohne Parameter da (Platzhalter wie `$1`).
- Health-Probes und das Telemetrie-Relay selbst werden nicht getraced.
- Spans enthalten `client.address` und `user_agent.original`, dieselben Daten
  wie das nginx-Access-Log-Format `privacy`.

## Health

- `GET /healthz` – Prozess läuft
- `GET /readyz` – Datenbank erreichbar
- `GET /readyz?check=backup` – 200, wenn das letzte Backup jünger als `BACKUP_MAX_AGE`
  (26 h) ist, sonst 503. Für einen Uptime-Monitor; nicht als Proxy-Healthcheck nutzen.
- Logs: `dc logs -f api`
