# Tasks

Jeder Test wird zuerst rot geschrieben und läuft in CI. Die Story-Tests stehen in `apps/api/internal/e2etest/story_bedarf_einsaetze_test.go` und rufen anfangs `pending`.

Bestehende Tests, die das alte Format prüfen und angepasst werden müssen:

- `apps/api/internal/e2etest/story_betreuungsbedarf_test.go`, Szenario „Bedarf erfassen“ (Zeile 130): liest `care_visits`, `care_interval_weeks` und `care_minutes` aus dem Änderungsverlauf des Kunden. Danach stehen die Werte am Einsatz 1.
- `apps/api/internal/api/personal_data_integration_test.go` (Zeilen 61, 89, 92, 247): setzt und prüft die Bedarfsspalten an `clients`. Danach prüft er die Einsätze in der Datenauskunft und im Löschprotokoll.
- `apps/api/internal/api/care_demand_pattern_integration_test.go` und `apps/api/internal/db/care_demand_pattern_migration_test.go`: schreiben oder lesen die Bedarfsspalten direkt.

Unverändert grün bleiben müssen die Story-Tests der Anforderung „Bedarf in Serien einplanen“ in `story_betreuungsbedarf_test.go` und `story_bedarf_leistungsart_test.go`, außerdem `care_demand_open_pattern_integration_test.go` und `care_demand_series_pattern_integration_test.go`. Bei Kunden mit einem Einsatz ändert sich nichts.

## 1. Datenmodell

- [ ] 1.1 Migration `083_care_slots.sql` mit `client_care_slots`, `assignments.care_slot_id`, Übernahme als „Einsatz 1“, Zählprüfung und Löschen der Bedarfsspalten an `clients`; Verifikation: Migrationstest „Bedarf wird Einsatz 1“ für wöchentlich, 14-tägig, täglich, monatlich, nach Bedarf, nur „2 Kräfte“ und Kunde ohne Bedarf
- [ ] 1.2 Datenauskunft und Löschung (`erasure.go`) um Einsätze erweitern; Verifikation: angepasster `personal_data_integration_test.go`

## 2. Backend

- [ ] 2.1 `CareDemand` je Einsatz lesen und schreiben, Routen `…/care-demand/slots`, flache Route schreibt Einsatz 1 und antwortet bei mehreren Einsätzen mit 409; Verifikation: Story-Tests der Anforderung „Bedarfseinsätze am Kunden“ und „Bestehender Bedarf wird Einsatz 1“
- [ ] 2.2 Zuordnung Serie → Einsatz nach `design.md` und offener Bedarf je Einsatz mit `unassignedSeries`; Verifikation: Unit-Tabellentest der Zuordnung (verknüpft, ein Einsatz, Beginn, Fenstergrenzen, mehrdeutig, keiner) und Story-Tests „Offener Bedarf je Bedarfseinsatz“
- [ ] 2.3 `careSlotId` an Serien mit Prüfung auf denselben Kunden; Verifikation: Story-Test „Einsatz eines anderen Kunden“
- [ ] 2.4 Vorschläge und Einplanen mit `slotId`: Stammkraft zuerst, Vorauswahl mit Grund bei Konflikt, Fensterwarnung, Serien mit `care_slot_id`; Verifikation: Story-Tests „Einsatz mit Stammkraft einplanen“, „Stammkraft mit Konflikt“, „Beginn außerhalb des Zeitfensters“; die bestehenden Szenarios der Anforderung bleiben grün
- [ ] 2.5 Import legt „Einsatz 1“ an; Verifikation: Story-Test „Import legt Einsatz 1 an“, bestehende Import-Story-Tests bleiben grün

## 3. App

- [ ] 3.1 Kundenseite: Einsatzliste mit Hinzufügen, Bearbeiten und Entfernen; ein Einsatz ohne Bezeichnung, Zeit und Stammkraft wird wie bisher angezeigt; Verifikation: Widget-Test für beide Darstellungen
- [ ] 3.2 Bedarf-Dialog je Einsatz mit Bezeichnung, Zeit und Stammkraft über `SearchSelect<T>`; Verifikation: Widget-Test bei 320 px und 1280 px, `design_system_lint_test.dart` bleibt im Budget
- [ ] 3.3 Offener Bedarf: Spalten „Einsatz“, „Zeit“, „Stammkraft“, Hinweis „Serien ohne Einsatz“, Stammkraft-Filter, Export; Einplanen mit Vorauswahl; Verifikation: Widget-Test der Tabelle und des Exports
- [ ] 3.4 Serien-Dialog: Auswahl „Einsatz“ bei Kunden mit mehreren Einsätzen; Verifikation: Widget-Test

## 4. Verifikation und Auslieferung

- [ ] 4.1 Journey-Test `TestJourneyBedarfEinsaetze` in `apps/api/internal/e2etest/journey_bedarf_einsaetze_test.go`; Story-Tests ohne `pending`; Verifikation: beide laufen in CI grün
- [ ] 4.2 `verify`-Skill, `flutter analyze --no-fatal-infos`, `flutter test`, `openspec validate --all`; Verifikation: alle grün, `make score-ratchet` besteht
- [ ] 4.3 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: nächtliche Sicherung vor dem Deploy vorhanden, `/readyz` der neuen Version antwortet, ein Bestandskunde zeigt auf Hive seinen Bedarf als „Einsatz 1“ unverändert
