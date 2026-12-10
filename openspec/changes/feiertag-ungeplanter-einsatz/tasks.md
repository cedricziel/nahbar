# Tasks

Jeder Test entsteht zuerst rot und wird mit dem Verhalten grün. Die Szenarien „Ostermontag fällt aus“, „Feiertag im Monatsmuster“, „Vorschau der nächsten Termine“ und „Kurztext im Dienstplan“ behalten ihren Titel, beschreiben aber das neue Verhalten. Ihre bestehenden Tests prüfen das alte Verhalten und zählen im Score weiter als erledigt; der Bau MUST sie umstellen (Tasks 1.2, 1.3, 2.1, 2.2).

## 1. Backend

- [x] 1.1 Migration `077_visit_replan_reason.sql` mit `visits.replan_reason` und Teilindex; Verifikation: Migrationstest, der eine bestehende Zeile mit `replan_reason IS NULL` und die Ablehnung eines unbekannten Werts prüft
- [x] 1.2 `seriesRunsOn` liefert am Feiertag `true`, neue Funktion `seriesHolidayConflict`; Wochenstunden, Auslastung, Konflikte, Abwesenheiten und Budgetprognose überspringen Konflikttage; Verifikation: Unit-Tests in `apps/api/internal/api/series_pattern_test.go`. Die Tests mit `Story: planungsrhythmus: Ostermontag fällt aus` (Zeile 100) und `Story: planungsrhythmus: Feiertag im Monatsmuster` (Zeile 109) prüfen heute das Entfallen und werden auf die Markierung „ungeplant“ umgestellt. `series_pattern_planning_integration_test.go` („Wochenstunden mit Werktagsmuster“) bleibt unverändert grün
- [x] 1.3 Besuchserzeugung und `GET /schedule` legen den Feiertagseinsatz mit `replan_reason = 'holiday'` an und liefern `replanReason` und `unplannedCount`; Veröffentlichung, Feld-App-Tagesplan, Rechnung und Budgetprognose filtern ungeplante Einsätze; Verifikation: Story-Test „Ungeplanter Einsatz bleibt der Kraft verborgen“ in `apps/api/internal/e2etest/story_feiertag_ungeplanter_einsatz_test.go` ohne `pending`; der Schritt „Ostermontag fällt aus“ in `apps/api/internal/e2etest/journey_planungsrhythmus_test.go` (Zeile 110) prüft heute, dass kein Besuch entsteht, und wird auf den ungeplanten Einsatz umgestellt; der Integrationstest `Story: planungsrhythmus: Kurztext im Dienstplan` in `apps/api/internal/api/series_pattern_integration_test.go` (Zeile 198) prüft zusätzlich `replanReason` am Ostermontag
- [ ] 1.4 `POST /visits/{id}/resolve-unplanned` (`keep`, `cancel`) und Leeren von `replan_reason` beim Verschieben, Recht `einsaetze.umplanen`, `409` für geplante Einsätze, Änderungsverlauf; Verifikation: Story-Tests „Feiertagseinsatz findet statt“, „Feiertagseinsatz verschieben“, „Feiertagseinsatz absagen“ und „Feldkraft darf nicht auflösen“ ohne `pending`

## 2. App

- [ ] 2.1 Dienstplan hebt ungeplante Einsätze hervor („Ungeplant – Feiertag“), Hinweis-Chip im Wochenkopf, Auflösen im Einsatz-Menü; Verifikation: der Pending-Test „Ungeplanter Einsatz im Dienstplan“ in `apps/app/integration_test/feiertag_ungeplant_test.dart` wird gebaut, bei 320 px und 1280 px; die Tests mit `Story: planungsrhythmus: Kurztext im Dienstplan` in `apps/app/test/series_pattern_test.dart` (Zeilen 94 und 232) prüfen zusätzlich die Markierung am Ostermontag
- [ ] 2.2 Vorschau im Serien-Dialog zeigt Feiertage als „wird ungeplant“; Verifikation: die Tests mit `Story: planungsrhythmus: Vorschau der nächsten Termine` in `apps/app/test/series_pattern_test.dart` (Zeilen 103 und 139) erwarten heute fünf Termine ohne Feiertagszeilen und werden auf die Zeilen „Karfreitag – wird ungeplant“ und „Ostermontag – wird ungeplant“ umgestellt

## 3. Verifikation und Auslieferung

- [ ] 3.1 Journey-Test `TestJourneyFeiertagUngeplant` in `apps/api/internal/e2etest/journey_feiertag_ungeplant_test.go`: Serie mit „Nicht an Feiertagen“, Woche mit Ostermontag anlegen, ungeplanter Einsatz erscheint nicht bei Petra, Nicole verschiebt ihn, Petra sieht ihn am 30. März; Verifikation: Test grün im `verify`-Skill
- [ ] 3.2 `verify`-Skill (Security-, E2E- und Story-Suite), `flutter analyze --no-fatal-infos`, `flutter test`, `openspec validate --all` und `make score-ratchet` bestehen; Verifikation: Ausgaben im PR
- [ ] 3.3 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: `GET /readyz` auf https://nahbar.58lab.org antwortet `200`, und der Dienstplan der Woche ab 29. März 2027 zeigt einen ungeplanten Einsatz der Demo-Serie mit „Nicht an Feiertagen“
