# Tasks

Jede Gruppe ist ein PR unter etwa 500 Zeilen, in dieser Reihenfolge. Jeder Build-PR ersetzt die `pending`-Aufrufe seiner Szenarien in `apps/api/internal/e2etest/story_import_lohn_45b_befristung_test.go` durch echte Tests, führt `make score` aus und committet `stand.md` und `stand.json`.

## 1. Stammdaten, API

- [ ] 1.1 Migration 064; `contractEnd` an Mitarbeitenden mit Prüfung und weicher Warnung in Serien- und Einsatzprüfung; Berechtigungen `verguetung.lesen` und `verguetung.bearbeiten`; Lohnhistorie-Endpunkte und `currentWage`; Datenauskunft und Löschung. Verifikation: Story-Tests der Anforderungen „Lohn mit Gültigkeit“ und „Befristung“ (ohne „Befristung endet bald“) laufen ohne `pending`; Sicherheitstest gegen Lohnangaben für Teamleitung und Betreuungskraft; `TZ=UTC .claude/skills/verify/scripts/verify.sh --unit` besteht.
- [x] 1.2 `reliefInUse`, `reliefEntitlementCents` und Filter `reliefInUse` an `GET /clients`. Verifikation: Story-Tests „Anspruch aus dem Pflegegrad“, „Nutzung erfassen“ und „Kunden nach Nutzung filtern“ (API) laufen ohne `pending`.

## 2. Import

Beginnt erst, wenn keine andere Import-Aufgabe (`bedarf-leistungsart` Task 2, `serienimport-14-taegig` Task 1) offen ist.

- [x] 2.1 `csvimport.Euro` mit Tabellentest; vier Mitarbeiterfelder und zwei Kundenfelder; Berechtigungsprüfung für Lohnfelder; `matthias_beispieldaten_test.go` ohne die Lücken „Befristet bis“ und „Gesamtlohn“. Verifikation: Story-Tests der Anforderung „Lohn und Befristung importieren“ sowie „Entlastungsbetrag importieren“ und „Unlesbare Nutzung im Import“ laufen ohne `pending`, mit `testdata/matthias/matthias-testdaten.xlsx` und den CSV-Fassungen.

## 3. App

- [ ] 3.1 Mitarbeiterseite mit Befristung und Abschnitt „Vergütung“, Lohndialog, Feld im Mitarbeiterdialog, Markierung und Spalte in der Mitarbeiterliste; Entlastungsbetrag auf der Kundenseite, im Kundendialog und als Filter der Kundenliste. Verifikation: Widget-Tests `employee_wage_test.dart` und `client_relief_test.dart` bei 320 px und 1280 px (Abschnitt fehlt ohne `verguetung.lesen`, Markierung 30 Tage, Filter und Export); Story-Test „Befristung endet bald“ läuft ohne `pending`; `flutter analyze --no-fatal-infos` sauber; Budgets in `design_system_lint_test.dart` steigen nicht.

## 4. Meilenstein

- [ ] 4.1 Deploy auf Hive durch den Orchestrator und URL melden. Verifikation: Matthias importiert seine Mitarbeiterliste auf der gemeldeten URL und sieht Lohn und Befristung je Mitarbeiterin; Nicole sieht keine Löhne. Bewiesen durch `TestJourneyLohnBefristung` (`apps/api/internal/e2etest/journey_lohn_befristung_test.go`): Import der Arbeitsmappe über Vorschau und Lauf, Lohn und Befristung aller zehn Mitarbeiterinnen auf `GET /employees/{id}` und `GET /employees/{id}/wages`, Lohnerhöhung per API, Warnung beim Planen über die Befristung hinaus, 403 auf die Lohnhistorie für die Teamleitung, und Import einer Kundenliste mit Nutzung des Entlastungsbetrags.
