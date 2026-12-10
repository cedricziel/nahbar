# Tasks

Jede Verifikation beginnt als roter Test, bevor das Verhalten gebaut wird.

## 1. App

- [x] 1.1 `NavEntry` um Gruppe und übergeordneten Eintrag erweitern, Reihenfolge und Zuordnung aus der Spec; Verifikation: Widget-Test `apps/app/test/navigation_groups_test.dart` mit „Büro sieht die drei Gruppen“, „Budgetsteuerung als Unterpunkt“ und „Zähler bleiben am Eintrag“
- [x] 1.2 Gruppen nach Rolle und Modul filtern, leere Gruppen ausblenden, Budgetsteuerung ohne sichtbare Kundenliste als normaler Eintrag; Verifikation: Widget-Tests „Teamleitung ohne Rechnungen“, „Gruppe ohne sichtbaren Eintrag“ und „Modul Abrechnung abgeschaltet“; `role_navigation_test.dart` und `navigation_test.dart` bleiben grün
- [x] 1.3 Hervorhebung von Eintrag und übergeordnetem Eintrag, auch für Unterseiten und Direktlinks; Verifikation: Widget-Tests „Budgetsteuerung per Direktlink“ und „Kundendetail hebt Kunden hervor“
- [x] 1.4 Trennlinien und Tooltips in der schmalen Seitenleiste, Überschriften in der Schublade; Verifikation: Widget-Tests „Schmale Seitenleiste“ bei 1000 px und „Schublade auf dem Handy“ bei 320 px ohne Überlauf
- [x] 1.5 Link „Budgetsteuerung öffnen“ im Budget-Abschnitt der Kundenseite und Query-Parameter `client` an `/budgets` mit „Alle Kunden“ und „Kunde nicht gefunden“; Verifikation: Widget-Tests „Link auf der Kundenseite“, „Kein Link ohne Recht“ und „Unbekannte Kunden-ID“
- [x] 1.6 `docs/oberflaeche.md` nennt den Query-Parameter `client` an `/budgets`; Verifikation: Review der Routentabelle

## 2. Verifikation und Auslieferung

- [x] 2.1 `flutter analyze --no-fatal-infos`, `flutter test` und `openspec validate --all` bestehen; `make score` sinkt nicht
- [x] 2.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org) — deployt fcb01ff6 (Job 8566)
