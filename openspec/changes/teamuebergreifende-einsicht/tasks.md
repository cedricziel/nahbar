# Tasks

Jede Gruppe ist ein PR unter etwa 500 Zeilen, in dieser Reihenfolge. Jeder Build-PR ersetzt die `pending`-Aufrufe seiner Szenarien in `apps/api/internal/e2etest/story_teamuebergreifende_einsicht_test.go` durch echte Tests, führt `make score` aus und committet `stand.md` und `stand.json`.

## 1. Lesen über alle Teams, API

- [ ] 1.1 Grants der Systemrolle `teamleitung` (`uebersicht.lesen`, `dienstplan.lesen`, `einsaetze.lesen`, `abwesenheiten.lesen` auf `alle`) in `permissions.go` und `access.dart`; `list_visits` prüft `einsaetze.lesen`; Anhänge fremder Einsätze nur mit `anhaenge.lesen` in Reichweite. Die Szenarien und Tests aus der Tabelle „Specs, die das alte Leseverhalten festschreiben“ werden im selben PR umgeschrieben, die Tests von „Teamleitung und fremdes Team“ auf den neuen Inhalt umgestellt. Verifikation: Story-Tests der Anforderungen „Teamleitung sieht alle Teams“ (ohne „Eigenes Team ist vorausgewählt“), „Ausnahmen von der teamübergreifenden Einsicht“ und „Rollenebenen des Betriebs“ sowie „Teamleitung fragt nach einem anderen Team“ laufen ohne `pending`, und die Tests von „Teamleitung und fremdes Team“ prüfen den neuen Inhalt; `TZ=UTC .claude/skills/verify/scripts/verify.sh --unit` und die Sicherheits-Suite bestehen.

## 2. Schreiben bleibt im Team

- [ ] 2.1 Regressionstests je Schreibstelle der Design-Tabelle gegen das fremde Team (API und Werkzeuge), `securitytest/scope_test.go` ergänzt. Verifikation: Story-Tests der Anforderung „Teamleitung ändert nur ihr eigenes Team“ laufen ohne `pending` (der App-Teil der Szenarien folgt in 3.1); „Teamleitung plant nur ihr Team ein“ bleibt grün.

Wenn 1.1 und 2.1 zusammen unter 500 Zeilen bleiben, dürfen sie ein PR sein.

## 3. App

- [ ] 3.1 Teamfilter mit eigenem Team als Vorgabe in Dienstplan, Urlaubskalender, Übersicht und Auslastung; `Access.canChangeFor` blendet Aktionen für fremde Serien und Einsätze aus. Verifikation: Widget-Tests `apps/app/test/team_insight_test.dart` bei 320 px und 1280 px für Vorgabe, Wechsel auf „Alle Teams“ und fehlende Aktionen an einer fremden Serie; das Szenario „Eigenes Team ist vorausgewählt“ läuft ohne `pending`; `flutter analyze --no-fatal-infos` sauber; Budgets in `design_system_lint_test.dart` steigen nicht.

## 4. Meilenstein

- [ ] 4.1 Deploy auf Hive durch den Orchestrator und URL melden. Verifikation: Nicole sieht auf der gemeldeten URL den Dienstplan von Team Süd und kann dort nichts ändern. Bewiesen durch `TestJourneyTeamuebergreifendeEinsicht` (`apps/api/internal/e2etest/journey_teamuebergreifende_einsicht_test.go`): Nicole liest Dienstplan, Einsätze, Urlaubskalender und Auslastung von Team Süd, scheitert mit 403 beim Ändern einer Serie und bei einer Vertretung dort, und plant im eigenen Team weiter ein.
