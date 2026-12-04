# Nahbar – Projekt Matthias

![CI](https://github.com/cedricziel/matthias/actions/workflows/ci.yml/badge.svg)

Mandantenfähige Software für **niedrigschwellige Betreuungsdienste** nach § 45a/45b SGB XI und AnFöVO NRW. „Matthias" ist der Auftraggeber, **Nahbar** der vorläufige Produktname.

> **Stand:** API-integrierter Prototyp mit vollständiger Flutter-Oberfläche, Go/Postgres-API, Assistent und MCP. Die UI nutzt live die API; der Demo-Modus bleibt als Fallback. Der Hive-Stack läuft im LAN, die öffentliche Pangolin-Route ist noch einzurichten.

![Dashboard](docs/screens/dashboard.png)

## Was drin ist

- **Kundenverwaltung** – Stammdaten, Pflegegrad, Kostenträger, Abtretung, Monatsbudget und Verhinderungspflege.
- **Mitarbeitende** – Beschäftigungsart, Wochenstunden, Qualifikationen, Urlaubsanspruch.
- **Leistungsplanung** – Leistungskatalog mit Musterpreisen, Budgetverbrauch und Freigabe bei Überschreitung.
- **Dienstplanung** – wiederkehrende Einsätze, Wochenansicht, Konfliktprüfung, Vertretung und Veröffentlichung.
- **Auslastungsplanung** – Soll, Plan und Ist je Mitarbeiter inkl. Über-/Unterstunden.
- **Urlaub & Abwesenheit** – Anträge, Genehmigung, Salden, Krankmeldungen und Kalender.
- **Rechnungen** – je Kostenträger, aus abgeschlossenen Einsätzen, fortlaufende Nummer, PDF und Storno.
- **Fahrtkosten** – 0,30 €/km, Geotagging nur bei Check-in/Check-out, Routing, Freigabe und Lohnexport.
- **Feld-App** – Tagesplan, Check-in/Out, Unterschrift, Fotos, Sprachmemo, Offline-Warteschlange.
- **Dashboard** – Kennzahlen, Budgetwarnungen, Tagesübersicht und Drilldowns.
- **Termine** – Tages- und Wochenansicht, offene Nachweise, direkter Sprung in den Dienstplan.
- **Budgetsteuerung** – Verbrauch, Restbudget, Warnschwellen und Freigaben je Kunde.
- **Mahnwesen** – überfällige Rechnungen, Mahnstufen, Gebühren und Mahnverlauf.
- **Assistent** – rollenbewusster Chat mit Tool-Karten und MCP-Zugang für eigene Assistenten.

| Kunden                              | Dienstplan                               | Feld-App                            |
| ----------------------------------- | ---------------------------------------- | ----------------------------------- |
| ![Kunden](docs/screens/clients.png) | ![Dienstplan](docs/screens/schedule.png) | ![Feld-App](docs/screens/field.png) |

## Assistent & MCP

Der eingebaute Assistent und der MCP-Server nutzen dieselbe Tool-Registry und dieselben Rollenprüfungen. Eine Feldkraft sieht im MCP nur `whoami` und `list_today_visits`; ein Büro-Benutzer sieht alle freigegebenen Tools. Jeder Aufruf landet im Audit-Trail.

```bash
# API-Schlüssel erzeugen (Büro/PDL)
curl -X POST https://nahbar.58lab.org/api/v1/api-keys \
  -H "Authorization: Bearer <JWT>" -H "Content-Type: application/json" \
  -d '{"name":"Claude Desktop","expiresInDays":90}'

# MCP initialisieren
curl -X POST https://nahbar.58lab.org/mcp \
  -H "Authorization: Bearer nk_…" -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}'
```

Der MCP-Endpunkt unterstützt `initialize`, `tools/list`, `tools/call` und `ping`. Einrichtung, Limits und LLM-Modus: [docs/assistent-und-mcp.md](docs/assistent-und-mcp.md).

![Assistent](docs/screens/assistant.png)

## Architektur

```
apps/api/     Go 1.27, chi, pgx, Postgres 16, JWT, fpdf
apps/app/     Flutter 3.50 (Web + Mobile), Riverpod, fl_chart, signature
deploy/hive/  Docker Compose für TrueNAS Scale, nginx, Postgres
openspec/     Specs und Change mvp-prototyp
docs/         Screenshots und Betriebsdokumentation
```

- **Mandanten:** jeder Datensatz trägt `tenant_id`, die API leitet den Mandanten aus dem JWT ab. RLS-Policies sind angelegt; die App-Rolle ist vom Owner getrennt.
- **Rechnungen:** Preis-Snapshot je Einsatz, lückenloser Nummernkreis `RE-2026-0001` per Advisory Lock, Storno als Gegenrechnung.
- **Feld:** Geotagging ausschließlich bei Check-in/Check-out, keine Hintergrundverfolgung.
- **Deploy:** `deploy/hive/deploy.sh` baut API und Flutter-Web lokal, synchronisiert nach Hive und startet den Compose-Stack.

## Schnellstart

Voraussetzungen: Go 1.27, Flutter 3.50, Postgres 16.

```bash
# Lokale Datenbank (einmalig)
initdb -D /tmp/matthias-pg -U matthias --auth=trust
pg_ctl -D /tmp/matthias-pg -o "-p 55432" -l /tmp/matthias-pg.log start
createdb -h localhost -p 55432 -U matthias matthias

# Migration + Demo-Daten
cd apps/api
go run ./cmd/migrate
SEED_DEMO=true go run ./cmd/seed

# API
go run ./cmd/server

# App (zweites Terminal)
cd apps/app
flutter run -d chrome --web-port 8081
```

Der Seed legt die Demo-Mandanten nur mit `SEED_DEMO=true` an (Standard: aus). Demo-Logins (Passwort jeweils `demo1234`):

| Rolle       | E-Mail             |
| ----------- | ------------------ |
| Büro        | `demo@matthias.de` |
| PDL         | `pdl@matthias.de`  |
| Teamleitung | `team@matthias.de` |
| Feldkraft   | `feld@matthias.de` |

Direkte Demo-URLs für Screenshots: `?demo=0` (Dashboard) bis `?demo=8` (Einstellungen), `?demo=field` (Feld-App).

## URLs & Routing

Die App nutzt `go_router` mit echten Pfad-URLs statt Hash-Navigation:

- `/dashboard`, `/termine`, `/clients`, `/clients/:id`
- `/employees`, `/employees/:id`, `/schedule`, `/utilization`
- `/vacation`, `/invoices`, `/invoices/:id`, `/dunning`
- `/travel`, `/settings`, `/assistant`, `/field`

Deep Links benötigen einen SPA-Fallback (`try_files $uri $uri/ /index.html`); die nginx-Konfiguration unter `deploy/hive/nginx.conf` bringt ihn mit. Die Demo-Einstiege `?demo=0` bis `?demo=12` bleiben für Screenshots erhalten.

## Tests

```bash
make test    # Go + Flutter
make lint    # go vet + flutter analyze
```

## OpenSpec

Der Change `mvp-prototyp` enthält Proposal, 11 Capability-Specs, Design und Tasks:

```bash
openspec show mvp-prototyp
openspec validate mvp-prototyp --strict
```

## CI & Deployment

[CI](.github/workflows/ci.yml) prüft API, Flutter, OpenSpec und das Docker-Image. [Deploy](.github/workflows/deploy.yml) startet manuell für das GitHub-Environment `hive`. Dafür sind die Secrets `HIVE_HOST`, `HIVE_USER`, `HIVE_SSH_KEY`, `HIVE_DEST`, `APP_URL` und `WEB_PORT` erforderlich. Auf Hive muss unter `HIVE_DEST` bereits eine konfigurierte `.env` liegen.

## Deployment

```bash
cp deploy/hive/.env.example deploy/hive/.env   # Werte eintragen
HIVE_HOST=hive HIVE_DEST=/mnt/hive/apps/matthias ./deploy/hive/deploy.sh
```

Ziel-URL: `https://nahbar.58lab.org` (Pangolin → Hive:8088). Details in [deploy/hive/README.md](deploy/hive/README.md).

## Betrieb und Datenschutz

- [Betriebshandbuch](docs/betrieb/betriebshandbuch.md) – Architektur auf Hive, Konfiguration, Deploy, Backup und Restore, Rollback, Health-Checks, Notfallkontakte.
- [Verarbeitungsverzeichnis](docs/datenschutz/verarbeitungsverzeichnis.md) – Entwurf nach Art. 30 DSGVO, abgeleitet aus dem Datenmodell, mit technischen und organisatorischen Maßnahmen.
- [AVV-Vorlage](docs/datenschutz/avv-vorlage.md) – Gliederung eines Auftragsverarbeitungsvertrags mit Platzhaltern; juristisch zu prüfen.

Aktueller Stand: `https://nahbar.58lab.org` ist live; im LAN zusätzlich `http://192.168.178.6:8088`.

## Bekannte Lücken

- Offline-Synchronisierung, PDF-Export, Rechnungserstellung und Medien-Uploads sind im UI noch Prototypfunktionen.
- Gerätebindung für MCP-Schlüssel; Rate-Limit und IP-Allow-List sind umgesetzt.
- Offline-Sync mit Idempotenzschlüsseln und Konfliktliste.
- DTA-/Kassen-Schnittstellen, Lohn- und Finanzbuchhaltung, rechtlich qualifizierte Signatur.
- OSRM-Container; aktuell greift die API auf den Haversine-Fallback zurück, wenn `OSRM_URL` leer ist.
