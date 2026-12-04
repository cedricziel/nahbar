# Tasks

## 1. Erfassung (Datenbank)

- [ ] 1.1 Migration `020_entity_changes.sql`: Sequenz `change_seq`, Tabelle `entity_changes` mit RLS und nur `SELECT` für `matthias_app`, Spalten `seq`, `tx_id`, Kanal, Schlüssel, Anfrage-ID für `audit_log`; `go run ./cmd/migrate` besteht zweimal hintereinander
- [ ] 1.2 Trigger-Funktion `record_entity_change()` mit Version, geänderten Feldern, ausgeschlossenen Spalten und Überspringen unveränderter Zeilen; Trigger auf allen erfassten Tabellen; Integrationstests für Anlage, Änderung, Löschung, Rollback und unveränderten Wert bestehen
- [ ] 1.3 Test, der jede Tabelle mit `tenant_id` gegen die Liste der erfassten und ausgenommenen Tabellen prüft; Test besteht und scheitert bei einer neuen Tabelle ohne Eintrag
- [ ] 1.4 Test, dass `matthias_app` Einträge weder ändern noch löschen kann; Test besteht

## 2. Kontext und Vorgänge (API)

- [ ] 2.1 `tenantTx` und Hintergrundjobs setzen `app.user_id`, `app.api_key_id`, `app.channel`, `app.request_id`; Integrationstest prüft Kanal `app`, `api`, `mcp`, `assistant` und `system`
- [ ] 2.2 `Server.audit` schreibt den Kontext mit und bricht die Anfrage bei einem Schreibfehler ab; bestehende Tests bestehen

## 3. Lesen (API und MCP)

- [ ] 3.1 `GET /api/v1/changes` mit Filtern, Cursor und Zuordnung zum Vorgang; Integrationstests inkl. Mandantentrennung bestehen
- [ ] 3.2 `GET /api/v1/history/{entity}/{id}` und `/{version}` mit `compare`; Integrationstests bestehen
- [ ] 3.3 MCP-Werkzeuge für Protokoll und Verlauf; Werkzeugtests bestehen
- [ ] 3.4 Neue Routen in der Sicherheits-Routentabelle (nur `office`, `pdl`); Sicherheitssuite besteht

## 4. Aufbewahrung

- [ ] 4.1 `SECURITY DEFINER`-Funktionen zum Löschen nach 10 Jahren und zum Verallgemeinern von Fahrtbezeichnungen in der Historie; Aufbewahrungslauf ruft sie auf; `retention_test.go` deckt beide Fälle ab
- [ ] 4.2 Test, dass Check-in-Koordinaten und Hashes nie in `entity_changes` landen; Test besteht

## 5. App

- [ ] 5.1 Seite „Änderungsprotokoll“ für `office` und `pdl` mit Filtern und gruppierten Vorgängen; Widget-Test besteht, auch bei 320 px
- [ ] 5.2 Reiter „Verlauf“ mit Versionsliste und Unterschiedsansicht an Kunde, Mitarbeitende, Auftrag, Einsatz, Rechnung, Kostenträger, Leistungsart; Widget-Test besteht

## 6. Qualität und Auslieferung

- [ ] 6.1 Leistungstest: Serienbearbeitung über 200 Einsätze höchstens 20 % langsamer als ohne Erfassung
- [ ] 6.2 `verify`-Skill um einen Protokoll-Smoke ergänzen; Sicherheitssuite und E2E-Lauf bestehen
- [ ] 6.3 Auf Hive deployen; `https://nahbar.58lab.org` zeigt „Änderungsprotokoll“ und einen Verlauf an einer Kundin
