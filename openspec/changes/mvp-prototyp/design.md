# Design

## Context

Greenfield-Projekt. Siehe `proposal.md` für Motivation und Scope, `specs/` für das geforderte Verhalten. Rahmenbedingungen:

- Mandantenfähige SaaS-Lösung für mehrere Betreuungsträger, zunächst ein Deployment.
- Betrieb auf **Hive** (TrueNAS Scale) mit **Docker Compose**, kein Kubernetes, kein Managed Service.
- Büro-Web und Feld-App aus einer Flutter-Codebasis; Feldkräfte nutzen eigene Geräte (BYOD).
- Backend Go, Datenbank Postgres, Dateien in MinIO, PDF über Gotenberg, TLS über Caddy.
- Externe Erreichbarkeit über `hive.lan.58lab.org`; Ziel-Domain für die App wird noch festgelegt.
- Frühzeitiges und dauerhaftes Deployment: nach jedem Meilenstein wird der aktuelle Stand manuell auf Hive ausgerollt und die URL mitgeteilt.

## Goals / Non-Goals

**Goals:**

- Lauffähiger Prototyp mit allen elf Capabilities und realistischen Demo-Daten.
- Strikte Mandantentrennung und rollenbasierter Zugriff.
- Offline-fähige Feld-App mit idempotenter Synchronisation.
- Nachvollziehbare Abrechnung: Preis-Snapshots, lückenlose Nummern, unveränderbare Belege.
- Reproduzierbarer Ein-Kommando-Deploy auf Hive inklusive Migration, Seed und Healthcheck.
- Betrieb ohne Cloud-Abhängigkeiten außer optionalem Routing-Dienst.

**Non-Goals:**

- Hochverfügbarkeit, Autoscaling, Multi-Region.
- Lohn- und Finanzbuchhaltung, DTA an Pflegekassen, rechtlich qualifizierte Signatur.
- Native App-Store-Apps (Flutter-Web-PWA genügt für den Prototyp).
- Mandanten-Selbstregistrierung und Abrechnung der SaaS-Nutzung.
- Vollständige Mandantenisolation über eigene Datenbanken oder Schemata.

## Decisions

### 1. Monorepo mit klarer Trennung

```
apps/api/     Go-API, Migrationen, Seed
apps/app/     Flutter-App (Web + Mobile)
deploy/hive/  Compose, Caddyfile, Deploy-Skript
docs/         Betrieb, Datenschutz, Architektur
openspec/     Specs und Changes
```

Ein Repository hält API, UI und Deployment zusammen und macht den Deploy des aktuellen Stands mit einem Commit reproduzierbar.

**Alternative verworfen:** getrennte Repositories – mehr Koordinationsaufwand bei einem kleinen Team und häufigen Deploys.

### 2. Go mit chi, pgx und handgeschriebenem SQL

- `chi` für Routing und Middleware, `pgx/v5` mit `pgxpool`.
- Kein ORM: SQL bleibt explizit und für Budget-, Auslastungs- und Abrechnungsabfragen optimierbar.
- Migrationen als eingebettete SQL-Dateien, ein kleiner Migrator mit `schema_migrations`.
- Validierung in Handlern, DTOs getrennt von Datenbankmodellen.

**Alternative verworfen:** sqlc (mehr Tooling, Codegen bei jedem Schemawechsel), GORM (verdeckte Abfragen, schlechtere Kontrolle über Reporting-SQL).

### 3. Postgres mit `tenant_id` und Row-Level-Security

Jede fachliche Tabelle erhält `tenant_id UUID NOT NULL`. Die API setzt pro Transaktion `SET LOCAL app.tenant_id`; RLS-Policies filtern zusätzlich zur Repository-Logik. Der Mandant kommt ausschließlich aus dem JWT.

**Alternative verworfen:** Schema-pro-Mandant (Migrationen mal N, aufwendige Provisionierung) und Datenbank-pro-Mandant (Betriebsaufwand auf einem einzelnen TrueNAS).

### 4. Authentifizierung mit JWT und RBAC

- Argon2id-Passwort-Hashes, Login-Rate-Limit.
- JWT (HS256) mit `sub`, `tenant_id`, `role`, `team_id`, 24 Stunden Gültigkeit; kein Refresh-Token im Prototyp.
- Rollenprüfung in Middleware plus objektbezogene Prüfung in Handlern (Feldkraft nur eigene Einsätze, Kunde nur eigene Daten).
- Deaktivierte Benutzer und abgelaufene Token werden abgewiesen.

**Alternative verworfen:** Keycloak/Zitadel – zusätzlicher Dienst und Betriebsaufwand für fünf Rollen.

### 5. Flutter mit Riverpod, go_router und Dio

- Eine Codebasis, zwei Layouts: Admin-Shell mit NavigationRail für Web, mobile Shell mit Bottom Navigation für das Feld.
- Riverpod für Zustand und Abhängigkeiten, go_router für Deep Links, Dio für HTTP.
- Material 3, eigenes Farbschema, deutsche Formatierung (`intl`, EUR, `Europe/Berlin`).
- Keine externen Fonts; Systemschriften für Offline-Fähigkeit.

**Alternative verworfen:** separates React-Admin – der Kunde hat Flutter vorgegeben und eine Codebasis für beide Oberflächen ist hier wertvoller.

### 6. Offline-First in der Feld-App

- Lokaler Cache und Warteschlange über `hive_ce` (Web und Mobile).
- Client-generierte UUIDs und `Idempotency-Key` je Mutation.
- Server gewinnt bei Planänderungen, Feld gewinnt bei Ist-Zeiten; Konflikte nach Rechnungsstellung werden abgelehnt und zur Klärung markiert.
- Anhänge (Unterschrift, Fotos, Sprachmemo) werden base64-kodiert mit Größenlimit übertragen; später Object Storage direkt.
- Sichtbarer Sync-Status: online/offline, ausstehend, Fehler, letzter Sync.

**Alternative verworfen:** Drift/SQLite – auf Flutter Web nur mit WASM-SQLite und zusätzlicher Ladezeit; für den Prototyp reicht ein dokumentorientierter Cache.

### 7. Geotagging und Fahrtkosten

- GPS wird ausschließlich bei Check-in und Check-out gelesen (`geolocator`), nie im Hintergrund.
- Fahrtkette je Arbeitstag: erster Kunde, Wege zwischen Kunden, letzter Kunde.
- Erste und letzte Fahrt: Vergleich Büro ↔ Wohnort, jeweils kürzere Strecke.
- Distanz über OSRM `/route/v1/driving`; Fallback Luftlinie × 1,3, als Schätzung markiert.
- Kilometerpreis mit Gültigkeitsdatum; Betrag = gerundete Kilometer × Satz.
- Nur interne Erstattung, keine Weitergabe an Kundenrechnungen.
- Rohkoordinaten werden 90 Tage nach Freigabe gelöscht; Distanz und Betrag bleiben.

**Alternative verworfen:** kontinuierliches Tracking (datenschutzrechtlich und betriebsverfassungsrechtlich riskant) und Google Directions (API-Kosten, Abhängigkeit).

### 8. Rechnungen serverseitig, unveränderbar

- Rechnungsnummer über Postgres-Advisory-Lock je Mandant und Jahr, Format `RE-2026-0001`.
- Preise werden beim Abschluss eines Einsatzes als Snapshot gespeichert.
- Ausgestellte Rechnungen sind unveränderbar; Storno erzeugt eine Gegenrechnung.
- PDF über Gotenberg aus HTML-Template mit Pflichtangaben und § 4 Nr. 16g UStG-Hinweis.
- PDF und Rechnung werden in MinIO abgelegt, mit Hash im Audit-Trail.

**Alternative verworfen:** PDF in Go mit fpdf – Layoutpflege und Templates sind in HTML/CSS deutlich einfacher.

### 9. Deployment auf Hive

- **Compose-Stack:** `caddy`, `postgres`, `minio`, `gotenberg`, `api`, `web`.
- **CI baut die Images, Hive zieht sie:** Der CI-Lauf baut `ghcr.io/cedricziel/matthias-api` (alle vier Go-Befehle in einem Multi-Stage-Build) und `ghcr.io/cedricziel/matthias-web` (nginx mit Flutter-Web und `nginx.conf`) für `linux/amd64`. Bei einem Push auf `main` veröffentlicht er sie mit den Tags `<Commit-SHA>`, `main` und `latest`, nachdem Backend- und Flutter-Job bestanden haben. Auf Hive sind weder Go noch Flutter, SSH-Schlüssel in GitHub oder rsync nötig; die Compose-Datei referenziert die Images über `IMAGE_TAG`.
- **Deploy:** Die TrueNAS-App `matthias` lädt das Compose-Projekt aus `/mnt/hive/apps/matthias`. Ein Deploy kopiert die `docker-compose.yml` nur, wenn sie sich geändert hat, zieht die Images und deployt die App neu. `deploy/hive/deploy.sh` macht dasselbe aus einer Shell auf Hive (`docker compose pull`, `up -d`, Healthcheck). GitHub-Runner erreichen Hive im LAN nicht, deshalb gibt es keinen Deploy-Workflow.
- **Caddy** terminiert TLS und liefert die Flutter-Web-App unter `/`, proxied `/api/*` an die API und `/files/*` an MinIO.
- **Migration und Seed** laufen als einmalige Compose-Jobs (`migrate`, `seed`) vor dem Start der API.
- **Healthcheck:** `/healthz` (Prozess) und `/readyz` (DB, MinIO, Gotenberg); Deploy gilt erst nach HTTP 200 als erfolgreich.
- **Rollback:** Die Commit-SHA-Tags sind unveränderlich. Ein Rollback setzt `IMAGE_TAG` auf den SHA der vorherigen Version und deployt neu. Ein fehlgeschlagener Pull lässt die laufende Version aktiv.
- **URLs:** `https://<app-domain>` für die App, `https://<app-domain>/api/v1` für die API. Die endgültige Domain wird vor dem ersten Deploy festgelegt.
- **Deploy-Rhythmus:** nach jedem Meilenstein (siehe `tasks.md`), mindestens nach jedem größeren Feature-Block. Die URL wird jeweils mitgeteilt.

**Alternative verworfen:** Lokal bauen und per `rsync` über SSH nach Hive synchronisieren – das Deployment hing an einem Entwicklerrechner, ein CI-Workflow kam wegen des LAN-Hosts nicht an Hive heran, und der Stand auf Hive war nicht an einen Commit gebunden. Die Registry (ghcr.io) kostet einen Pull-Zugang (`read:packages`) in TrueNAS.

### 10. Demo-Daten und Prototyp-Modus

- Seed erzeugt drei Träger, ~120 Kunden, ~35 Mitarbeiter, Leistungen, Kostenträger, Einsätze, Abwesenheiten, Rechnungen und Fahrten.
- Idempotenter Seed (`ON CONFLICT DO NOTHING` bzw. fester Seed-Schlüssel), damit wiederholte Deploys keine Duplikate erzeugen.
- Demo-Logins je Rolle mit dokumentierten Passwörtern; im Produktivbetrieb deaktiviert.
- Musterpreise: Einzelbetreuung 35 €/h, Gruppenbetreuung 18 €/h, Hauswirtschaft 30 €/h, Begleitung 32 €/h, Entlastung 34 €/h, individuelle Hilfe 33 €/h.

### 11. Teststrategie

- Go: Unit-Tests für Preis-, Budget-, Auslastungs- und Fahrtenlogik; Integrationstests gegen temporäre Postgres-Instanz.
- Flutter: Widget-Tests für Kernmasken, Unit-Tests für Formatierung und Sync-Queue.
- API-Vertragstests über HTTP gegen den laufenden Server.
- Deployment-Smoke-Test: Login, Kundenliste, Dashboard, Rechnung als PDF, Feld-App-Sync.

## Risks / Trade-offs

- **RLS-Lücke oder fehlender `tenant_id`-Filter** → Defense in Depth (RLS + Repository-Filter), Integrationstest mit zwei Mandanten, Code-Review-Checkliste.
- **Offline-Konflikte bei Ist-Zeiten** → Idempotenzschlüssel, Server-Zeitstempel, Konfliktliste, Sperre nach Rechnungsstellung.
- **Geotagging rechtlich angreifbar** → nur Check-in/Check-out, Zweckbindung, Löschfrist, Transparenz, Betriebsvereinbarung vor Produktivbetrieb.
- **TrueNAS als Single Point of Failure** → tägliche Postgres-Dumps, Release-Rollback, Monitoring und Neustart-Policies; HA ist nicht Teil des Prototyps.
- **Flutter Web auf älteren BYOD-Geräten** → schlanke Bundles, keine externen Fonts, Lazy Loading, Test auf realen Geräten vor Rollout.
- **Gotenberg-Ausfall** → Healthcheck, Rechnung bleibt im Status `draft`, PDF wird erneut erzeugt; API bleibt verfügbar.
- **Steuerliche Anforderungen an Rechnungen** → Template mit Steuerberater abstimmen, Pflichtangaben zentral konfigurierbar.
- **Rechte an Demo-Daten** → ausschließlich synthetische Namen und Adressen, keine echten Kundendaten im Seed.

## Migration Plan

1. **Phase 0 – Deploy-Pipeline:** Caddy, Postgres, MinIO und eine Statussseite auf Hive; URL melden. Damit ist der Deploy-Weg validiert, bevor Fachlogik entsteht.
2. **Phase 1 – Fundament:** Migrationen, Mandanten, Auth, Kunden, Mitarbeiter, Leistungen; Deploy und URL.
3. **Phase 2 – Planung:** Dienstplan, Auslastung, Urlaub, Dashboard; Deploy und URL.
4. **Phase 3 – Abrechnung:** Rechnungen, PDF, Fahrtkosten, Lohnexport; Deploy und URL.
5. **Phase 4 – Feld-App:** PWA, Offline-Sync, Check-in/Out, Unterschrift, Anhänge; Deploy und URL.
6. **Rollback:** `IMAGE_TAG` auf den vorherigen Commit-SHA setzen, Images ziehen und neu deployen; Migrationen sind abwärtskompatibel zu halten.

## Open Questions

- **Produktname:** Vorschlag „Nahbar"; „Matthias" bleibt Projekt- und Auftraggebername.
- **App-Domain:** z. B. `matthias.58lab.org` oder `betreuung.58lab.org`; beeinflusst nur Caddy-Konfiguration.
- **Routing-Dienst:** OSRM-Container auf Hive vs. externer Dienst; Design rechnet mit OSRM.
- **Betriebsvereinbarung Geotagging:** vor Produktivbetrieb mit dem Betriebsrat klären.
- **Steuerberater-Freigabe:** Rechnungslayout und § 4 Nr. 16g UStG-Hinweis vor Produktivbetrieb prüfen.

## Abweichungen vom gebauten Stand (Vorschlag)

Der gebaute Stack weicht in vier Punkten vom Plan ab. Aufgabe 2.2 bleibt offen, bis die Formulierung entschieden ist; Aufgabe 5.3 ist mit der fpdf-Formulierung erledigt.

| Plan | Gebaut | Beleg |
| --- | --- | --- |
| Caddy terminiert TLS und liefert die Web-App | nginx im Compose-Stack liefert die Web-App und proxied `/api/` und `/mcp`; TLS liegt bei Pangolin | `deploy/hive/nginx.conf`, `deploy/hive/README.md` |
| PDF über Gotenberg aus HTML | PDF in Go mit fpdf (`apps/api/internal/pdf`) | `invoice.go`, `travel.go`, `dunning.go` |
| Dateien in MinIO | Nur die Einstellung `UPLOAD_DIR` besteht; Upload-Endpunkte fehlen noch (Aufgabe 6.4) | `apps/api/internal/config/config.go` |
| `/readyz` prüft DB, MinIO, Gotenberg | `/readyz` prüft die Datenbank | `apps/api/internal/api/server.go` |

Vorgeschlagene Formulierung für die Aufgaben:

- 2.2: „Compose-Stack mit nginx, Postgres, API, Migration und Statusseite schreiben; `docker compose config` validiert ohne Fehler". Die Prüfung besteht bereits: `docker compose --env-file deploy/hive/.env.example -f deploy/hive/docker-compose.yml config` endet ohne Fehler.
- 5.3: „PDF-Template mit allen Pflichtangaben in Go (fpdf) bauen; Test prüft Pflichtfelder im erzeugten PDF". Erledigt: Tests lesen den Text aus dem erzeugten PDF für Rechnung (Pflichtangaben nach Spec, Umlaute, €), Fahrtkostenabrechnung und Mahnschreiben.
- Decision 8 und 9 und `proposal.md` nennen Gotenberg, MinIO und Caddy weiterhin als Ziel. Wird die Abweichung bestätigt, wandern sie dort nach „Später" und der Absatz „Alternative verworfen" in Decision 8 dreht sich um.

