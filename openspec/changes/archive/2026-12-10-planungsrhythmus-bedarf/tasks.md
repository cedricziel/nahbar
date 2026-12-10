# Tasks

Setzt `planungsrhythmus-serien` voraus. Jeder Test entsteht zuerst rot und wird mit dem Verhalten grün.

## 1. Backend

- [x] 1.1 Migration für die Musterfelder des Bedarfs mit Bestandsübernahme; Verifikation: Migrationstest „Bedarf nach dem Einspielen“ mit einem wöchentlichen und einem 14-tägigen Bedarf
- [x] 1.2 Validierung und Kurztext des Bedarfs mit Mustern, Wunschtagen und „nach Bedarf“; Verifikation: Unit-Tests in `care_demand_test.go` für „Unzulässiger Rhythmus“, „Täglicher Bedarf mit Wunschtagen“ und „Betreuung nach Bedarf“; die bestehenden Tests in `journey_betreuungsbedarf_test.go` bleiben grün
- [x] 1.3 Umrechnung `weeklyVisits` und offener Bedarf nach Muster, ohne „nach Bedarf“; Verifikation: tabellengetriebener Unit-Test der Umrechnung und Integrationstests „Werktage decken keinen täglichen Bedarf“, „Jeden dritten Tag und monatlich umgerechnet“, „Gleiches Muster deckt den Bedarf“; `journey_doppelbesetzung_test.go` bleibt grün
- [x] 1.4 Einplanen nach Muster mit vorausgewählten Wunschtagen; Verifikation: Journey-Test `apps/api/internal/e2etest/journey_planungsrhythmus_bedarf_test.go` mit „Täglichen Bedarf einplanen“ und „Wunschtage sind vorausgewählt“ (Vorauswahl in der Antwort, nichts angelegt ohne Bestätigung)
- [x] 1.5 Import schreibt das wöchentliche Muster; Verifikation: Integrationstest „Import bildet auf das neue Muster ab“; `journey_bedarf_leistungsart_test.go` und `journey_serienimport_14_taegig_test.go` bleiben grün

## 2. App

- [x] 2.1 Bedarf-Dialog mit Musterarten, „Nach Bedarf“ und Wunschtagen; Verifikation: Widget-Test „Wunschtage passen nicht zur Zahl der Besuche“ bei 320 px und 1280 px in `apps/app/test/care_demand_test.dart`
- [x] 2.2 Kundenseite und offener Bedarf mit Kurztexten und Dezimalwerten; Verifikation: Widget-Tests in `care_demand_test.dart` und `open_demand_test.dart` mit den Texten aus „Täglicher Bedarf mit Wunschtagen“ und „Jeden dritten Tag und monatlich umgerechnet“
- [x] 2.3 Planungsdialog: Wunschtage vorausgewählt, keine Wochentagswahl bei täglichem oder monatlichem Bedarf; Verifikation: Widget-Test in `care_demand_plan_test.dart`

## 3. Verifikation und Auslieferung

- [x] 3.1 `verify`-Skill (Security-, E2E- und Story-Suite), `flutter analyze --no-fatal-infos`, `flutter test` und `openspec validate --all` bestehen; `make score` zeigt keinen Rückgang
- [x] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org) — deployt fcb01ff6 (Job 8566)
