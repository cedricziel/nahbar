# Tasks

Jeder Test wird zuerst rot geschrieben und läuft in CI. Die Story-Tests stehen in `apps/api/internal/e2etest/story_vollzeit_fuehrungszeugnis_test.go` und rufen anfangs `pending`.

## 1. Vollzeit 39,5 Stunden

- [x] 1.1 Migration 080: Vorgabe 39,5, Umstellung der Mandanten mit 40 samt Änderungsprotokoll, Teilzeitkräfte mit mindestens 39,5 Stunden werden Vollzeit; Verifikation: Migrationstest mit einem Mandanten auf 40 und einem auf 38 (Szenario „Frühere Vorgabe 40 wird 39,5“)
- [x] 1.2 `defaultFullTimeHours = 39.5` in `apps/api/internal/api/employment.go` und `apps/app/lib/models.dart`; die bestehende Prüfung in `apps/api/internal/api/employment_integration_test.go:158` (erwartet „40.00“) auf „39.50“ umstellen; Verifikation: Integrationstest „Vollzeit ab 39,5 Stunden“ und `go test ./internal/api/ -run FullTime`
- [x] 1.3 Betriebsdaten zeigen und lesen „39,5“; Verifikation: Widget-Test neben `apps/app/test/employee_entry_test.dart:285`

## 2. Führungszeugnis als Datei

- [x] 2.1 Migration 080: Spalte `seen_only`, Bestandsdaten markieren, neue Prüfregel, kein INSERT-Recht auf `seen_only`; Verifikation: Migrationstest, dass ein INSERT ohne Datei als `matthias_app` scheitert und alte Einsichten erhalten bleiben
- [x] 2.2 API lehnt jedes neue Dokument ohne Datei mit `422` und `fields.file` ab und liefert `seenOnly` für alte Einsichten; den bisherigen Test `apps/api/internal/api/employee_documents_integration_test.go:99` („Einsicht vermerken“) auf „Führungszeugnis ohne Datei“ umschreiben; Verifikation: Integrationstests „Führungszeugnis als Datei ablegen“, „Führungszeugnis ohne Datei“, „Frühere Einsicht bleibt sichtbar“, „Ohne Datei bei anderer Art“
- [x] 2.3 Dialog „Dokument hinzufügen“ ohne „nur eingesehen“; alte Einträge weiter als „nur eingesehen“ in der Liste; den Widget-Test `apps/app/test/employee_documents_test.dart:237` („Einsicht vermerken“) umschreiben; Verifikation: Widget-Test bei 320 px und 1280 px

## 3. Verifikation und Auslieferung

- [x] 3.1 Journey-Test `TestJourneyVollzeitUndFuehrungszeugnis` in `apps/api/internal/e2etest/journey_vollzeit_fuehrungszeugnis_test.go`; Story-Tests ohne `pending`; Verifikation: beide laufen in CI grün
- [x] 3.2 `verify`-Skill, `flutter analyze --no-fatal-infos`, `flutter test`, `openspec validate --all`; `make score-ratchet` besteht
- [ ] 3.3 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: `/readyz` der neuen Version antwortet, die Betriebsdaten von Matthias zeigen 39,5
