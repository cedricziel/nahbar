# Tasks

Jeder Test entsteht zuerst rot und wird mit dem Verhalten grün. Die Szenarien „Büro sieht die drei Gruppen“ und „Teamleitung ohne Rechnungen“ behalten ihren Titel, beschreiben aber die neue Reihenfolge. Ihre bestehenden Tests prüfen die alte und zählen im Score weiter als erledigt; der Bau MUST sie umstellen (Task 1.1).

## 1. App

- [x] 1.1 Eintrag `/travel` in `apps/app/lib/screens/shell.dart` hinter `/month-release` verschieben und `NavGroup.abrechnung` zuordnen; Verifikation: die Listen `_officeSidebar` in `apps/app/test/navigation_groups_test.dart` (Zeile 55, Szenario „Büro sieht die drei Gruppen“) und die erwartete Reihenfolge im Test „Teamleitung ohne Rechnungen“ (Zeile 191) sowie `officeMenu` und `teamleadMenu` in `apps/app/test/role_navigation_test.dart` (Zeilen 27 und 44) erwarten heute „Fahrtkosten“ nach „Urlaub“ und werden auf die Position nach „Monatsfreigabe“ umgestellt; `flutter test` ist grün
- [x] 1.2 Neue Szenarien bauen; Verifikation: die Pending-Tests „Fahrtkosten bei der Freigabe“ und „Fahrtkosten ohne Modul Abrechnung“ in `apps/app/integration_test/fahrtkosten_navigation_test.dart` laufen ohne `pending`; der Test der schmalen Seitenleiste (Trennlinie zwischen „Mahnwesen“ und „Mitarbeitende“) bleibt grün

## 2. Verifikation und Auslieferung

- [x] 2.1 Journey-Test `fahrtkosten bei der Freigabe` in `apps/app/integration_test/rollenbasierte_navigation_test.dart`: Büro und Teamleitung finden „Fahrtkosten“ nach „Monatsfreigabe“ und öffnen `/travel`; Verifikation: grün im `verify`-Skill
- [x] 2.2 `flutter analyze --no-fatal-infos`, `flutter test`, `openspec validate --all` und `make score-ratchet` bestehen; Verifikation: Ausgaben im PR
- [ ] 2.3 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: auf https://nahbar.58lab.org steht „Fahrtkosten“ in der Seitenleiste unter „Abrechnung“ nach „Monatsfreigabe“
