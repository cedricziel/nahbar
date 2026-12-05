# Tasks

## 1. Datenbank

- [x] 1.1 Ausnahmetabelle `history_exempt_tables` mit Pflicht-Begründung, befüllt aus `untrackedTables`; Abdeckungstest liest sie aus der Datenbank; Test besteht
- [x] 1.2 Ereignis-Trigger `auto_track_entities` mit Namensmustern für Ausschlüsse, auch bei `ALTER TABLE`; Integrationstests für neue Tabelle, nachträgliche geheime Spalte und Migration ohne Superuser-Recht bestehen
- [ ] 1.3 Pflicht-Kanal in `record_entity_change()` für `matthias_app`, `app.job` als Akteurname; Integrationstest für Änderung ohne Kanal besteht

## 2. Akteur für Jobs

- [ ] 2.1 `db.WithActor` und Umstellung von `tenantTx`, Retention, Webhook-Zustellung, Erasure, OAuth-Bereinigung, Migrate und Seed; Test lässt jeden Job einmal laufen und prüft Kanal und Jobname

## 3. Vorgänge

- [ ] 3.1 Middleware `recordAction` in `moduleRouter.handle`; `Server.audit` puffert statt zu schreiben; Standardvorgang; Test über `s.routes` für jede schreibende Route besteht
- [ ] 3.2 `runTool` nutzt den Puffer; Standardvorgang `tool.<name>`; Werkzeugtests bestehen
- [ ] 3.3 Bestehende Aktionsnamen unverändert; Webhook-Tests bestehen

## 4. Zugriffsprotokoll

- [ ] 4.1 Partitionierte Tabelle `access_log`, Rechte (nur Einfügen und Lesen), Partitionen anlegen und nach 10 Jahren löschen im Aufbewahrungslauf; Integrationstests bestehen
- [ ] 4.2 Gepufferter Schreiber mit `COPY`, synchronem Ausweichweg und Leeren beim Herunterfahren; Unit-Tests für Puffer voll und Herunterfahren bestehen
- [ ] 4.3 Middleware für jede `/api/v1`-Anfrage inkl. 401/403/404/5xx und Anmeldung ohne E-Mail; Werkzeugaufrufe mit UUID-Argumenten; Tests prüfen, dass Suchbegriffe und Abfrageparameter fehlen
- [ ] 4.4 `GET /api/v1/access`, `viewedBy` im Verlauf, MCP-Werkzeug `list_access`, nur `office`/`pdl`; Sicherheitssuite besteht
- [ ] 4.5 Leistungstest: Endpunkte bleiben mit Zugriffsprotokoll im Budget von 100 ms

## 5. App

- [ ] 5.1 Filter „Zugriffe“ im Änderungsprotokoll und Abschnitt „Eingesehen von“ im Verlauf; Widget-Tests bestehen, auch bei 320 px

## 6. Dokumentation und Auslieferung

- [ ] 6.1 Verzeichnis der Verarbeitungstätigkeiten um das Zugriffsprotokoll ergänzen; Entwicklerdoku: „Protokollierung ist automatisch; `audit(...)` benennt nur“
- [ ] 6.2 `verify`-Skill um Zugriffsprotokoll-Smoke ergänzen; Sicherheitssuite und E2E bestehen
- [ ] 6.3 Deploy über den Projekt-Thread; live prüfen: Kundin öffnen erzeugt Zugriffseintrag, neuer Endpunkt erzeugt Vorgang
