# Tasks

Jeder Test wird zuerst rot geschrieben und läuft in CI. Die Story-Tests stehen in `apps/api/internal/e2etest/story_befristung_entscheidung_test.go` und rufen anfangs `pending`. Bestehende Tests der Anforderung „Befristung“ bleiben unverändert, weil sich deren Verhalten nicht ändert.

## 1. Backend

- [x] 1.1 Migration 082: `employee_contract_decisions` mit RLS und `track_entity`, Hinweisart `contract_decision_due` mit `employee_id` und eindeutigem Index; Verifikation: Migrationstest, `TestEveryTenantTableIsTrackedOrExempt`, `TestEveryTrackedTableOfAPersonIsCoveredByTheirErasure`
- [x] 1.2 Fälligkeit (vier Kalendermonate, Austritt schließt aus) und `GET /contract-decisions/open`; Verifikation: Tabellentest der Fälligkeit mit 31.01. und 31.03. als Vertragsende, Integrationstests „Frage vier Monate vorher“, „Austritt vor dem Vertragsende“, „Teamleitung bekommt keine Frage“
- [x] 1.3 Hinweis beim Lesen der Hinweise genau einmal je Zugang; Verifikation: Integrationstest „Hinweis nur einmal“
- [x] 1.4 `POST /employees/{id}/contract-decision` mit den drei Antworten, „Auslaufen lassen“ über `endPlanningAtExit`; Verifikation: Integrationstests „Übernehmen“, „Verlängern“, „Verlängern ohne späteres Ende“, „Auslaufen lassen“, „Entscheiden ohne Recht“

## 2. App

- [x] 2.1 Abschnitt „Befristungen entscheiden“ in der Übersicht über die gemeinsame Listenkomponente; Verifikation: Widget-Test bei 320 px und 1280 px, mit und ohne `mitarbeitende.bearbeiten`
- [x] 2.2 Dialog „Befristung entscheiden“ und Verlauf auf der Mitarbeiterseite, Hinweis öffnet die Mitarbeiterseite; Verifikation: Widget-Test für alle drei Antworten

## 3. Verifikation und Auslieferung

- [x] 3.1 Journey-Test `TestJourneyBefristungEntscheidung` in `apps/api/internal/e2etest/journey_befristung_entscheidung_test.go`; Story-Tests ohne `pending`; Verifikation: beide laufen in CI grün
- [x] 3.2 `verify`-Skill, `flutter analyze --no-fatal-infos`, `flutter test`, `openspec validate --all`; `make score-ratchet` besteht
- [ ] 3.3 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: `/readyz` der neuen Version antwortet, die Übersicht von Matthias zeigt den Abschnitt
