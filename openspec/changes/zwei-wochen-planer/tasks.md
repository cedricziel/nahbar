# Tasks

Jeder Test wird zuerst rot geschrieben und läuft in CI. Die Story-Tests stehen in `apps/api/internal/e2etest/story_zwei_wochen_planer_test.go` und rufen anfangs `pending`. Keine bestehende Anforderung ändert ihr Verhalten.

## 1. Backend

- [ ] 1.1 Wochenpaar aus einem Datum (ungerade KW als A, KW 53 mit folgender KW 1); Verifikation: Tabellentest mit 04.01.2027, 13.01.2027, 28.12.2026 (KW 53) und 01.01.2027
- [ ] 1.2 Soll je Woche aus der Soll-Rechnung der Auslastung herausziehen, ohne die Monatswerte zu ändern; Verifikation: bestehende Auslastungstests bleiben grün, neuer Unit-Test „Urlaub mindert das Soll einer Woche“
- [ ] 1.3 `GET /utilization/two-weeks` mit Filtern, Unterschied, Markierung und Summen; Verifikation: Integrationstests aller Szenarien von `zwei-wochen-planer`

## 2. App

- [ ] 2.1 Route `/utilization/two-weeks` mit Rechteeintrag in `access.dart`, Umschalter „Monat | Zwei Wochen“ in der Auslastung; Verifikation: Router-Test und Test in `rollenbasierte_navigation`
- [ ] 2.2 Ansicht über die gemeinsame Tabelle mit Spaltengruppen, Summenzeile, Sortierung, Export und Chip „ungleich verteilt“; Tipp öffnet den Dienstplan der Woche; Verifikation: Widget-Test bei 320 px und 1280 px, `design_system_lint_test.dart` bleibt im Budget

## 3. Verifikation und Auslieferung

- [ ] 3.1 Journey-Test `TestJourneyZweiWochenPlaner` in `apps/api/internal/e2etest/journey_zwei_wochen_planer_test.go`; Story-Tests ohne `pending`; Verifikation: beide laufen in CI grün
- [ ] 3.2 `verify`-Skill, `flutter analyze --no-fatal-infos`, `flutter test`, `openspec validate --all`; `make score-ratchet` besteht
- [ ] 3.3 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: `/readyz` der neuen Version antwortet, Nicole öffnet auf Hive die Ansicht „Zwei Wochen“
