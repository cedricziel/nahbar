# Tasks

## 1. Spezifikation

- [x] 1.1 Proposal, Design und Spec-Deltas; `openspec validate budget-2027 --strict` besteht

## 2. Backend

- [x] 2.1 Kontoberechnung mit Quartalsregel und Beträgen je Pflegegrad; `go test ./internal/budget` besteht, die Tests bis 2026 sind unverändert
- [x] 2.2 Migration `090_budget_2027.sql`; `go run ./cmd/migrate` läuft
- [x] 2.3 Laden, Warnungen, Budgetkorrekturen und Prognose; die Story-Tests in `budget_2027_stories_test.go` bestehen

## 3. App

- [x] 3.1 Texte für 2026 und 2027 in Budgetsteuerung und Kontoansicht; `flutter test test/budget_account_test.dart` besteht bei 320 px und 1280 px

## 4. Auslieferung

- [ ] 4.1 Beträge nach der Verkündung mit dem Bundesgesetzblatt vergleichen; Abweichungen als neue Migration
- [ ] 4.2 Nach dem Merge auf Hive deployen und die URL melden
