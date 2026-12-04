# Tasks

## 1. App

- [x] 1.1 Wirkungslose Schaltflächen anbinden; `flutter test test/detail_actions_test.dart` besteht
- [x] 1.2 Tooltips für alle Icon-Buttons; `flutter analyze` mit dem Plugin `tools/nahbar_lints` besteht
- [x] 1.3 CSV-Exporte für Kunden, Mitarbeitende, Budgets, Termine, Mahnliste und Bericht; `flutter test test/csv_export_test.dart test/client_export_test.dart test/employee_export_test.dart test/budget_export_test.dart test/termine_export_test.dart test/dunning_export_test.dart test/dashboard_test.dart` besteht
- [x] 1.4 Einsätze öffnen („Alle anzeigen“, „Details“, Pfeil in der Terminliste); `flutter test test/visit_links_test.dart` besteht
- [x] 1.5 Konflikthinweis im Dienstplan aus Abwesenheiten berechnen; `flutter test test/schedule_conflicts_test.dart test/schedule_conflict_hint_test.dart` besteht
- [x] 1.6 Kopfzeilen-Suche über Kunden, Mitarbeitende und Rechnungen; `flutter test test/global_search_test.dart` besteht
- [x] 1.7 Wischgesten für Feld-App-Tabs und Dienstplan-Tage, langes Drücken zum Verschieben auf Touch-Geräten; `flutter test test/gestures_test.dart` besteht

## 2. Auslieferung

- [ ] 2.1 Mit dem Verify-Skill (`--web`) gegen eine Wegwerf-Instanz prüfen; `verify: all checks passed`
- [ ] 2.2 Auf Hive deployen; `https://nahbar.58lab.org` findet über die Kopfzeile eine Rechnung nach Nummer
