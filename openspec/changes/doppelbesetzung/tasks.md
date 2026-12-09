# Tasks

Jede Gruppe ist ein PR unter etwa 500 Zeilen, in dieser Reihenfolge. Jeder Build-PR ersetzt die `pending`-Aufrufe seiner Szenarien in `apps/api/internal/e2etest/story_doppelbesetzung_test.go` durch echte Tests, führt `make score` aus und committet `stand.md` und `stand.json`.

## 1. Datenmodell, Bedarf und Deckung

- [x] 1.1 Migration 065; `careDemand.staff`; `openDemandSQL` gruppiert nach Platz und zählt Paare einmal; `staff` und `incompletePairs` in `GET /care-demand/open`. Verifikation: Story-Tests „Bedarf mit zwei Kräften erfassen“, „Doppelbesetzung zählt einmal“ und „Doppelbesetzter Bedarf mit nur einer Kraft“ laufen ohne `pending`; die Story-Tests von „Offener Betreuungsbedarf in der Planung“ bleiben grün; `TZ=UTC .claude/skills/verify/scripts/verify.sh --unit` besteht.

## 2. Doppelbesetzte Serien, API

- [x] 2.1 `secondEmployeeId` in `POST /assignments`; gemeinsame Felder in `PUT`, `split` und `DELETE`; `second-employee` und `staffing-pair` an Serien; `pairOf`; Felder `partner*` an `Assignment` und `ScheduleAssignment`. Verifikation: Story-Tests „Serie mit zwei Kräften anlegen“ (API-Teil), „Zweimal dieselbe Kraft“, „Konfliktprüfung je Kraft“, „Gemeinsame Angaben ändern“, „Kraft einer Doppelbesetzung tauschen“, „Zweite Kraft fehlt“ und „Arbeitszeit beider Kräfte“ laufen ohne `pending`; die Story-Tests von `vierzehntaegige-serien` bleiben grün.
- [x] 2.2 `POST /clients/{id}/care-demand/series` mit zweiter Kraft, `excludeEmployeeId` für Vorschläge. Verifikation: Story-Test „Doppelbesetzten Bedarf einplanen“ läuft ohne `pending`; die Story-Tests von „Bedarf in Serien einplanen“ bleiben grün.

## 3. Doppelbesetzte Einsätze, API

- [x] 3.1 `staffing_pair_key` in `ensureVisits`; `POST /visits/{id}/second-employee`; Verschieben beider Zeilen, Absage beider Zeilen, Vertretung einer Zeile; `partner` an `Visit`. Verifikation: Story-Tests der Anforderung „Doppelbesetzte Einsätze“ sowie „Jede Kraft checkt selbst ein“ laufen ohne `pending`.

## 4. Abrechnung

- [ ] 4.1 Eigene Rechnungsposition „…, 2 Kräfte“; `DoubleStaffed` im Leistungsnachweis; Tests für Budgetverbrauch und Fahrten je Kraft. Verifikation: Story-Tests der Anforderung „Abrechnung der Doppelbesetzung“ laufen ohne `pending` (der Leistungsnachweis mit PDF-Inhaltstest in `apps/api/internal/pdf`); die Story-Tests von `monatsabrechnung` und `fahrtkosten` bleiben grün.

## 5. App

- [ ] 5.1 Bedarfsdialog, Seriendialog mit zweiter Kraft, `StatusChip.doubleStaffed` und `StatusChip.partnerMissing` im Dienstplan und im Inventar des Skills, „2. Kraft hinzufügen“, offener Bedarf mit Spalte „Kräfte“, Planungsseite mit zwei Plätzen. Verifikation: Widget-Tests `double_staffing_test.dart` bei 320 px und 1280 px; Story-Test „Doppelbesetzung im Dienstplan“ läuft ohne `pending`; Budgets in `design_system_lint_test.dart` steigen nicht.
- [ ] 5.2 Feld-App zeigt „mit <Name>“ und „2. Kraft fehlt“ in Heute, Woche und Detail. Verifikation: Story-Test „Kollegin in der Feld-App“ (API-Feld `partner` und Widget-Test in `field_double_staffing_test.dart`) läuft ohne `pending`; `flutter analyze --no-fatal-infos` sauber.

## 6. Meilenstein

- [ ] 6.1 Deploy auf Hive durch den Orchestrator und URL melden. Verifikation: Nicole plant auf der gemeldeten URL Herrn Krause mit Petra und Sandra ein, beide sehen sich in der Feld-App, und die Januarrechnung zeigt die doppelte Zeit. Bewiesen durch `TestJourneyDoppelbesetzung` (`apps/api/internal/e2etest/journey_doppelbesetzung_test.go`): Bedarf „braucht 2 Kräfte“ setzen, aus dem offenen Bedarf mit zwei Kräften einplanen, Vertretung für Sandra an einem Tag, beide Kräfte checken getrennt ein und aus, Rechnung mit Position „…, 2 Kräfte“ über die doppelte Zeit, zwei Zeilen im Leistungsnachweis und je eine Fahrt pro Kraft.

Das Szenario „Eine lange Serie ersetzt keine zwei Besuche“ beschreibt heutiges Verhalten. Sein Story-Test in `story_betreuungsbedarf_test.go` ist schon echt und muss in 1.1 grün bleiben.
