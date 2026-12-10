# Tasks

Jeder Test wird zuerst rot geschrieben und läuft in CI. Die Story-Tests stehen in `apps/api/internal/e2etest/story_lohn_zulage_einsicht_test.go` und rufen anfangs `pending`.

## 1. Zulage § 45b

- [x] 1.1 Migration 081: `allowance_45b_cents` mit Prüfregel „nur mit Stundenlohn“; Verifikation: Migrationstest, dass bestehende Einträge ohne Zulage bleiben (Szenario „Bisheriger Stundenlohn bleibt der Gesamtlohn“)
- [x] 1.2 Lohnrouten und `currentWage` mit `allowance45bCents` und `totalHourlyCents`, `422` bei Zulage ohne Stundenlohn; Verifikation: Integrationstests „Grundlohn mit Zulage § 45b“, „Kraft ohne Zulage“, „Zulage nur mit Stundenlohn“
- [ ] 1.3 Lohndialog und Historie mit Grundlohn, Zulage und Summe; Verifikation: Widget-Test neben `apps/app/test/employee_wage_test.dart` bei 320 px und 1280 px

## 2. Import

- [x] 2.1 Aliasse in `apps/api/internal/api/import_fields.go:72` umstellen, Feld `allowance45b`, „Gesamtlohn €/Std.“ nur ohne Grundlohn-Spalte, Zeilenfehler bei Zulage ohne Grundlohn; den bestehenden Test `apps/api/internal/e2etest/story_import_lohn_45b_befristung_test.go:156` umschreiben, der heute „Gesamtlohn €/Std.“ als Zuordnung erwartet und Grundlohn und Zulage verbietet; Verifikation: Story-Tests „Matthias' Mitarbeiterliste mit Lohn und Befristung“, „Nur Gesamtlohn in der Liste“, „Zulage ohne Grundlohn im Import“

## 3. Einsicht für PDL und Teamleitung

- [x] 3.1 `verguetung.lesen` mit Reichweite Alle/Eigene Teams im Katalog, Vorlagen PDL (`alle`) und Teamleitung (`team`), Migration 081 hebt eigene Rollen auf `verguetung.lesen:alle`; Verifikation: Einträge in `permissions_test.go`, Migrationstest „Eigene Rolle behält die Einsicht“
- [x] 3.2 Prüfung je Kraft in `currentWages`, `listWages`, Änderungsverlauf und Datenauskunft; die bestehenden Tests `apps/api/internal/api/employee_wage_integration_test.go:121` und `apps/api/internal/e2etest/story_import_lohn_45b_befristung_test.go:79` („Lohn nur für Berechtigte“) erwarten heute `403` für die Teamleitung und werden auf die Betreuungskraft umgestellt; Verifikation: Integrationstests „PDL sieht alle Löhne“, „Teamleitung sieht die Löhne ihres Teams“, „Lohn nur für Berechtigte“
- [x] 3.3 Rolleneditor zeigt die Reichweite für „Löhne ansehen“; Verifikation: Widget-Test

## 4. Verifikation und Auslieferung

- [x] 4.1 Journey-Test `TestJourneyLohnZulageUndEinsicht` in `apps/api/internal/e2etest/journey_lohn_zulage_einsicht_test.go`; Story-Tests ohne `pending`; Verifikation: beide laufen in CI grün
- [ ] 4.2 `verify`-Skill, `flutter analyze --no-fatal-infos`, `flutter test`, `openspec validate --all`; `make score-ratchet` besteht
- [ ] 4.3 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: `/readyz` der neuen Version antwortet, Nicole (team@) sieht auf Hive Petras Lohn
