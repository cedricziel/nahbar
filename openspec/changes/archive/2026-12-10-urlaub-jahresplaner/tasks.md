# Tasks

Jede Verifikation beginnt als roter Test, bevor das Verhalten gebaut wird.

## 1. Backend

- [x] 1.1 Prüfen, ob `GET /api/v1/absences` die Abwesenheiten eines Jahres im Umfang der Person liefert, einschließlich solcher, die über den Jahreswechsel reichen; sonst einen Jahresfilter ergänzen; Verifikation: API-Integrationstest mit Urlaub 28.12.2026–08.01.2027, einem abgelehnten Antrag und einer Teamleitung, die nur ihr Team erhält

## 2. App

- [x] 2.1 Umschalter „Monat“/„Jahr“ mit `view` und `year` im Pfad, Jahreswechsel und „Dieses Jahr“; Verifikation: Widget-Tests „Jahresplaner öffnen“ und „Jahr wechseln“
- [x] 2.2 Gemeinsames Jahresplaner-Widget mit Zeilen, Monatsüberschriften, Schattierung, Markierungen und Legende, im Inventar von `.claude/skills/ui-components/SKILL.md` eingetragen; Verifikation: Widget-Tests „Genehmigter und beantragter Urlaub“, „Feiertage und Wochenenden“, „Abgelehnter Antrag fehlt“, „Urlaub über den Jahreswechsel“ und „Mitarbeiterin ohne Abwesenheit“
- [x] 2.3 Teamfilter und Umfang wie im Monatskalender; Verifikation: Widget-Tests „Teamleitung öffnet den Jahresplaner“ und „Betreuungskraft sieht nur sich“
- [x] 2.4 Abwesenheit per Tipp öffnen, mit den vorhandenen Aktionen; Verifikation: Widget-Tests „Antrag aus dem Planer genehmigen“ und „Keine Freigabe ohne Recht“
- [x] 2.5 Schmale Darstellung mit stehender Namensspalte und Scroll zum aktuellen Monat; Verifikation: Widget-Test „Jahresplaner auf dem Handy“ bei 320 px ohne Überlauf; `design_system_lint_test.dart` bleibt im Budget
- [x] 2.6 `docs/oberflaeche.md` nennt `view` und `year` an `/vacation`; Verifikation: Review der Routentabelle

## 3. Verifikation und Auslieferung

- [x] 3.1 `flutter analyze --no-fatal-infos`, `flutter test` und `openspec validate --all` bestehen; `make score` sinkt nicht
- [x] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org) — deployt fcb01ff6 (Job 8566)
