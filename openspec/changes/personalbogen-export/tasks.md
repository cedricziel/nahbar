# Tasks

Jeder Test wird zuerst rot geschrieben und läuft in CI. Die Story-Tests stehen in `apps/api/internal/e2etest/story_personalbogen_export_test.go` und rufen anfangs `pending`. Keine bestehende Anforderung ändert ihr Verhalten.

## 1. Backend

- [x] 1.1 Berechtigung `personalbogen.exportieren` im Katalog und in den Vorlagen Büro, Geschäftsführung, Verwaltung; Verifikation: Einträge in `permissions_test.go`
- [x] 1.2 Gemeinsamer Aufbau der Personalbogendaten (Stammdaten, Vertrag, Personalangaben, Lohn) mit Prüfung von `personalakte.lesen` und `verguetung.lesen` je Kraft; Verifikation: Unit-Test mit Minijob- und Teilzeitkraft
- [x] 1.3 `GET /employees/{id}/personnel-sheet.pdf` mit dem vorhandenen PDF-Paket, `Cache-Control: no-store`; Verifikation: Integrationstests „Petras Personalbogen“ und „Minijob-Angaben im Personalbogen“ prüfen den extrahierten Text
- [ ] 1.4 `GET /employees/personnel-sheets.csv` mit den Filtern der Mitarbeiterliste; Verifikation: Integrationstest „Team A für die Steuerberatung“
- [ ] 1.5 Zugriffsprotokoll mit `Entity = "personnel_sheet"` und `EntityIDs`, auch bei `403`; Verifikation: Integrationstests „Export nachvollziehen“, „Abgelehnter Versuch im Protokoll“, „PDL und Teamleitung ohne Export“

## 2. App

- [ ] 2.1 Schaltfläche „Personalbogen exportieren“ auf der Mitarbeiterseite und „Personalbögen (CSV)“ im Export der gemeinsamen Tabelle der Mitarbeiterliste, beide nur mit `personalbogen.exportieren`; Verifikation: Widget-Test mit und ohne Berechtigung bei 320 px und 1280 px
- [ ] 2.2 Link von der Mitarbeiterseite auf das nach dieser Kraft gefilterte Zugriffsprotokoll; Verifikation: Widget-Test

## 3. Verifikation und Auslieferung

- [ ] 3.1 Journey-Test `TestJourneyPersonalbogenExport` in `apps/api/internal/e2etest/journey_personalbogen_export_test.go`; Story-Tests ohne `pending`; Verifikation: beide laufen in CI grün
- [ ] 3.2 `verify`-Skill einschließlich Security-Suite, `flutter analyze --no-fatal-infos`, `flutter test`, `openspec validate --all`; `make score-ratchet` besteht
- [ ] 3.3 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: `/readyz` der neuen Version antwortet, Matthias lädt auf Hive einen Personalbogen der Demo-Daten herunter
