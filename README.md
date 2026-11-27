# Nahbar – Projekt Matthias

Mandantenfähige Software für **niedrigschwellige Betreuungsdienste** nach § 45a/45b SGB XI und AnFöVO NRW. „Matthias" ist der Auftraggeber, **Nahbar** der vorläufige Produktname.

> **Stand:** klickbarer Prototyp mit vollständiger Flutter-Oberfläche und lauffähiger Go/Postgres-API inkl. Seed. Die UI nutzt aktuell Demo-Daten; die Anbindung an die API ist der nächste Schritt.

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

| Kunden                              | Dienstplan                               | Feld-App                            |
| ----------------------------------- | ---------------------------------------- | ----------------------------------- |
| ![Kunden](docs/screens/clients.png) | ![Dienstplan](docs/screens/schedule.png) | ![Feld-App](docs/screens/field.png) |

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
go run ./cmd/seed

# API
go run ./cmd/server

# App (zweites Terminal)
cd apps/app
flutter run -d chrome --web-port 8081
```

Demo-Logins (Passwort jeweils `demo1234`):

| Rolle       | E-Mail             |
| ----------- | ------------------ |
| Büro        | `demo@matthias.de` |
| PDL         | `pdl@matthias.de`  |
| Teamleitung | `team@matthias.de` |
| Feldkraft   | `feld@matthias.de` |

Direkte Demo-URLs für Screenshots: `?demo=0` (Dashboard) bis `?demo=8` (Einstellungen), `?demo=field` (Feld-App).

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

## Deployment

```bash
cp deploy/hive/.env.example deploy/hive/.env   # Werte eintragen
HIVE_HOST=hive HIVE_DEST=/mnt/tank/apps/matthias ./deploy/hive/deploy.sh
```

Ziel-URL: `https://mcsoft.58lab.org` (Pangolin → Hive:8088). Details in [deploy/hive/README.md](deploy/hive/README.md).

## Bekannte Lücken

- UI-Anbindung an die API (aktuell Demo-Daten in der Oberfläche).
- Offline-Sync mit Idempotenzschlüsseln und Konfliktliste.
- 90-Tage-Löschjob für Rohstandortdaten.
- DTA-/Kassen-Schnittstellen, Lohn- und Finanzbuchhaltung, rechtlich qualifizierte Signatur.
- OSRM-Container; aktuell greift die API auf den Haversine-Fallback zurück, wenn `OSRM_URL` leer ist.
