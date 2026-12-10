# Tasks

Jede Verifikation beginnt als roter Test, bevor das Verhalten gebaut wird.

## 1. Backend

- [x] 1.1 Antwort der Tagesprüfung um Betreuungskraft-ID je Einsatz, km je Einsatz (Summe der Fahrten mit Verweis auf den Einsatz) und den Arbeitstag je Betreuungskraft des Datums erweitern, im bisherigen Umfang nach Team; Verifikation: API-Integrationstest in `apps/api/internal/api` mit zwei Fahrten zu einem Einsatz, einem Einsatz ohne Fahrt, einem erfassten Arbeitstag und einem Einsatz eines anderen Teams, der fehlt
- [x] 1.2 Journey-Test `apps/api/internal/e2etest/journey_tagespruefung_zeitstrahl_test.go`: Petra checkt zweimal ein und aus, erfasst Arbeitstag und Fahrten; Nicole ruft die Tagesprüfung ab und erhält Plan, Ist, km und Arbeitstag wie in „Petras Tag“ und „Tabelle zu Petras Tag“

## 2. App

- [x] 2.1 Umschalter „Liste“/„Zeitstrahl“ mit `view` im Pfad, erhalten beim Tageswechsel; Verifikation: Widget-Tests „Zeitstrahl öffnen“ und „Direktlink auf den Zeitstrahl“
- [x] 2.2 Gemeinsames Zeitstrahl-Widget mit drei Spuren und gemeinsamer Achse, im Inventar von `.claude/skills/ui-components/SKILL.md` eingetragen; Verifikation: Widget-Tests „Petras Tag“, „Ohne erfassten Arbeitstag“ und „Frühe Einsätze erweitern die Achse“
- [x] 2.3 Sonderfälle: fehlender Check-out, abgesagt, nicht stattgefunden, Doppelbesetzung, kein Einsatz; Verifikation: Widget-Tests „Check-out vergessen“, „Abgesagter Einsatz“, „Doppelbesetzung im Zeitstrahl“ und „Tag ohne Einsätze“
- [x] 2.4 Tipp auf einen Balken öffnet den Einsatz mit „Freigeben“ und „Zeiten korrigieren“; Verifikation: Widget-Test „Balken antippen“
- [x] 2.5 Tabelle „Soll und Ist“ mit `NahbarTable`: Sortierung, Filter Betreuungskraft, Summenzeile, CSV-Export; Verifikation: Widget-Tests „Tabelle zu Petras Tag“, „Offene und abgesagte Einsätze in der Tabelle“ und „Gefilterter Export“
- [x] 2.6 Schmale Darstellung; Verifikation: Widget-Test „Zeitstrahl auf dem Handy“ bei 320 px ohne Überlauf; `design_system_lint_test.dart` bleibt im Budget
- [x] 2.7 `docs/oberflaeche.md` nennt den Query-Parameter `view` an `/day-review`; Verifikation: Review der Routentabelle

## 3. Verifikation und Auslieferung

- [x] 3.1 `verify.sh --unit`, `flutter analyze --no-fatal-infos`, `flutter test` und `openspec validate --all` bestehen; `make score` sinkt nicht
- [x] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org) — deployt fcb01ff6 (Job 8566)
