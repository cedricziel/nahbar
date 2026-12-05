# Tasks

## 1. Backend

- [ ] 1.1 Migration: Kommentar zur Abweichung am Einsatz, in der Änderungsverfolgung; Verifikation: Migrationstest und `TestEveryTenantTableIsTrackedOrExempt` bestehen
- [ ] 1.2 Check-out verlangt `deviationComment` bei mehr als 30 Minuten Abweichung (drüber und drunter, genau 30 Minuten ohne); Verifikation: Integrationstest mit `422`, Erfolg mit Kommentar und den Grenzen 30 und 31 Minuten
- [ ] 1.3 Bestehende Check-out-Tests und der Offline-Pfad (Idempotenz, Zeitstempel der Gerätezeit) passen sich an; Verifikation: `verify.sh --unit` grün
- [ ] 1.4 Abrechenbare Minuten je Einsatz auf 15 Minuten aufrunden in Abrechnungsvorschau und Rechnungserzeugung; Verifikation: Integrationstest mit 38 Minuten (45), 45 Minuten (45) und zwei Einsätzen zu je 20 Minuten (60)
- [ ] 1.5 Leistungsnachweis und Einsatz zeigen weiter die Ist-Zeit; Verifikation: Test des Nachweis-PDFs mit 10:02 bis 10:40
- [ ] 1.6 Deutsche Meldung für `deviationComment`; Verifikation: `TestUserFacingErrorsHaveGermanMessages`

## 2. App

- [ ] 2.1 Dialog „Einsatz beenden“ mit Pflichtfeld „Kommentar zur Abweichung“ ab 31 Minuten Abweichung, auch offline; Verifikation: Widget-Test bei 320 px und 1280 px
- [ ] 2.2 Abgerechnete Minuten in Rechnung und Abrechnungsvorschau; Verifikation: Widget-Test

## 3. Story-Tests

- [ ] 3.1 `pending` in `story_abrechnungstakt_test.go`, `story_feldapp_test.go` und `abrechnungstakt_test.dart` durch echte Tests ersetzen; Verifikation: `make score` zeigt S5 AK2 und AK4 als erfüllt

## 4. Verifikation und Auslieferung

- [ ] 4.1 `verify.sh --unit`, `flutter test` und `openspec validate --all` bestehen
- [ ] 4.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org)
