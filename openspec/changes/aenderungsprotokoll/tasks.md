# Tasks

## 1. Erfassung (Datenbank)

- [x] 1.1 Migration `024_entity_changes.sql`: Sequenz `change_seq`, Tabelle `entity_changes` mit RLS und nur `SELECT` für `matthias_app`, Spalten `seq`, `tx_id`, Kanal, Schlüssel, Anfrage-ID für `audit_log`; `go run ./cmd/migrate` besteht zweimal hintereinander
- [x] 1.2 Trigger-Funktion `record_entity_change()` mit Versionszähler in `entity_versions`, geänderten Feldern, ausgeschlossenen Spalten und Überspringen unveränderter Zeilen; Trigger auf allen erfassten Tabellen; Integrationstests für Anlage, Änderung, Löschung, Rollback und unveränderten Wert bestehen
- [x] 1.3 Test, der jede Tabelle mit `tenant_id` gegen die Liste der erfassten und ausgenommenen Tabellen prüft; Test besteht und scheitert bei einer neuen Tabelle ohne Eintrag
- [x] 1.4 Test, dass `matthias_app` Einträge weder ändern noch löschen kann; Test besteht

## 2. Kontext und Vorgänge (API)

- [x] 2.1 `tenantTx` und Hintergrundjobs setzen `app.user_id`, `app.api_key_id`, `app.channel`, `app.request_id`; Integrationstest prüft Kanal `app`, `api`, `mcp`, `assistant` und `system`
- [x] 2.2 `tenantTx` rollt bei Status ab 400 zurück; Handler, die trotz Fehler schreiben müssen, nutzen eine eigene Transaktion; Integrationstest für eine fehlgeschlagene Einsatzänderung besteht
- [x] 2.3 `Server.audit` schreibt den Kontext mit und bricht die Anfrage bei einem Schreibfehler ab; bestehende Tests bestehen

## 3. Lesen (API und MCP)

- [x] 3.1 `GET /api/v1/changes` mit Filtern, Cursor und Zuordnung zum Vorgang; Integrationstests inkl. Mandantentrennung bestehen
- [x] 3.2 `GET /api/v1/history/{entity}/{id}` und `/{version}` mit `compare`; Integrationstests bestehen
- [x] 3.3 MCP-Werkzeuge für Protokoll und Verlauf; Werkzeugtests bestehen
- [x] 3.4 Neue Routen in der Sicherheits-Routentabelle (nur `office`, `pdl`); Sicherheitssuite besteht

## 4. Aufbewahrung

- [x] 4.1 `SECURITY DEFINER`-Funktionen zum Löschen nach 10 Jahren und zum Verallgemeinern von Fahrtbezeichnungen in der Historie; Aufbewahrungslauf ruft sie auf; `retention_test.go` deckt beide Fälle ab
- [x] 4.2 `SECURITY DEFINER`-Funktionen, um die Historie eines Datensatzes zu löschen oder Felder darin zu leeren, nur für gelöschte oder von einer Löschung erfasste Datensätze; `erasure.Execute` und `ProcessDue` rufen sie in jedem Schritt auf (Löschen, Archivieren, Pflegedokumentation, Anonymisieren), auch für abhängige Zeilen und den Namen des Handelnden; Integrationstest über `Execute`/`ProcessDue` inkl. Eintrag des Schritts selbst besteht
- [x] 4.3 Test, dass nach Löschung der gesamten Historie die nächste Version weiterzählt; Test besteht
- [x] 4.4 Test, dass Check-in-Koordinaten, Wohn- und Büro-Koordinaten und Hashes nie in `entity_changes` landen; Test besteht

## 5. App

- [x] 5.1 Seite „Änderungsprotokoll“ für `office` und `pdl` mit Filtern und gruppierten Vorgängen; Widget-Test besteht, auch bei 320 px
- [ ] 5.2 Reiter „Verlauf“ mit Versionsliste und Unterschiedsansicht an Kunde, Mitarbeitende, Auftrag, Einsatz, Rechnung, Kostenträger, Leistungsart; Widget-Test besteht

## 6. Qualität und Auslieferung

- [x] 6.1 Leistungstest: Serienbearbeitung über 200 Einsätze mit Erfassung bleibt im Budget von 100 ms der übrigen Endpunkte; `perf_test.go` besteht (gemessen 30,5 ms statt 13,6 ms ohne Erfassung)
- [x] 6.2 `verify`-Skill um einen Protokoll-Smoke ergänzen; Sicherheitssuite und E2E-Lauf bestehen
- [ ] 6.3 Auf Hive deployen; `https://nahbar.58lab.org` zeigt „Änderungsprotokoll“ und einen Verlauf an einer Kundin
