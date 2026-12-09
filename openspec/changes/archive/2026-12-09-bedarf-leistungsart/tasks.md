# Tasks

Jede Gruppe ist ein PR unter etwa 500 Zeilen, in dieser Reihenfolge. Jeder Build-PR ersetzt die `pending`-Aufrufe seiner Szenarien in `apps/api/internal/e2etest/story_bedarf_leistungsart_test.go` durch echte Tests, führt `make score` aus und committet `stand.md` und `stand.json`.

## 1. Leistungsart am Bedarf, API

- [x] 1.1 Migration 063 (`clients.care_service_type_id` mit mandantenbezogenem Fremdschlüssel); `careDemand.serviceTypeId`, `serviceTypeName`, `serviceTypeActive` in Kunden- und Bedarfsendpunkten; Prüfung auf aktive Leistung; Datenauskunft und Löschung. Verifikation: Story-Tests „Leistungsart erfassen“, „Leistungsart nachpflegen und entfernen“ und „Nur Leistungen des Katalogs“ laufen ohne `pending`; ein Löschtest prüft die geleerte Spalte; `TZ=UTC .claude/skills/verify/scripts/verify.sh --unit` besteht.

## 2. Import

Beginnt erst, wenn keine andere Import-Aufgabe (`serienimport-14-taegig`, `import-lohn-45b-befristung`) offen ist.

- [x] 2.1 Feld `careServiceType` der Art `clients` mit Aliassen, Auflösung ohne Rückfall, Zeilenfehler. Verifikation: Story-Tests „Leistungsart importieren“ und „Unbekannte Leistungsart im Import“ laufen ohne `pending`; Tabellentest der Auflösung (Name, Kürzel, Groß-/Kleinschreibung, leer, unbekannt, inaktiv).

## 3. Einplanen und offener Bedarf, API

- [x] 3.1 `serviceTypeId` optional in `POST /clients/{id}/care-demand/series` mit Vorgabe aus dem Bedarf; Leistungsart in `GET /care-demand/open`. Verifikation: Story-Tests „Serien übernehmen die Leistungsart“, „Abweichende Leistung beim Einplanen“, „Einplanen ohne Leistungsart am Bedarf“ und „Inaktive Leistungsart am Bedarf“ (API-Teil) laufen ohne `pending`; die Story-Tests von „Bedarf in Serien einplanen“ bleiben grün.

## 4. App

- [x] 4.1 Auswahl „Leistungsart“ im Bedarfs- und Kundendialog, Anzeige auf der Kundenseite, Vorauswahl auf der Planungsseite, Spalte mit Filter und Export im offenen Bedarf. Verifikation: Widget-Tests in `care_demand_test.dart`, `care_demand_plan_test.dart` und `open_demand_test.dart` bei 320 px und 1280 px; Story-Test „Leistungsart im offenen Bedarf“ läuft ohne `pending` (API-Feld und Widget-Test für Filter und Export); `flutter analyze --no-fatal-infos` sauber; Budgets in `design_system_lint_test.dart` steigen nicht.

## 5. Meilenstein

- [x] 5.1 Deploy auf Hive durch den Orchestrator und URL melden. Verifikation: Matthias importiert eine Kundenliste mit Leistungsart, und Nicole plant daraus eine Serie mit vorausgewählter Leistung. Bewiesen durch `TestJourneyBedarfLeistungsart` (`apps/api/internal/e2etest/journey_bedarf_leistungsart_test.go`): Import einer Kundenliste mit Spalte „Leistung“ über Vorschau und Lauf, Leistungsart auf `GET /clients/{id}` und im offenen Bedarf, Einplanen ohne `serviceTypeId` und Serien mit der Leistung des Bedarfs.
