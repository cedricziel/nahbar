# Tasks

Builders schreiben jeden genannten Test zuerst und sehen ihn rot, bevor sie das Verhalten bauen.

## 1. Backend

- [x] 1.1 Postleitzahlenliste aus GeoNames aufbereiten, mit Quelle und Abrufdatum einbetten, Skript zur Aktualisierung; Verifikation: Unit-Test im neuen Paket `apps/api/internal/postcode` („40210“ → genau ein Ort, eine Postleitzahl mit mehreren Orten → alle Orte, „00000“ → leer)
- [x] 1.2 Route `POST /api/v1/postcodes/lookup` (Postleitzahl im Body) mit Berechtigung `klienten.bearbeiten`; Verifikation: API-Integrationstest zu „Eindeutige Postleitzahl“, „Unbekannte Postleitzahl“ und „Ungültige Postleitzahl“, `403` für einen Feld-Zugang und ein Test, dass die aufgezeichnete Zeile des Anfrage-Loggers die Postleitzahl nicht enthält
- [x] 1.3 Geburtsdatum nach heute beim Anlegen und Ändern eines Kunden mit `422` ablehnen; Verifikation: API-Integrationstest zu „Geburtsdatum in der Zukunft“, der für Anlegen und Ändern die deutsche Meldung am Feld `birthDate` prüft (heute liefert die API nur `invalid`, der Test ist also zuerst rot)

## 2. App

- [x] 2.1 Variante des gemeinsamen `DateField` mit Tippeingabe (Skill `ui-components`: eine Implementierung, keine Kopie im Dialog); Verifikation: Widget-Test `apps/app/test/date_field_typed_test.dart` zu „Geburtsdatum ohne Trennzeichen“, „Geburtsdatum mit Punkten“, „Unmögliches Datum“ und „Geburtsdatum in der Zukunft“
- [x] 2.2 Kundendialog nutzt die Variante, Kalender öffnet bei leerem Feld im Jahr 1940; Verifikation: Widget-Test zu „Kalender öffnet 1940“
- [x] 2.3 Ortsvorschlag im Kundendialog; Verifikation: Widget-Test mit gefälschtem API-Client zu „Ort wird gefüllt“, „Postleitzahl mit mehreren Orten“, „Unbekannte Postleitzahl“ und „Ort bereits eingetragen“ bei 320 px und 1280 px
- [x] 2.4 Handbuch: Abschnitt „Datenquellen“ mit Namensnennung GeoNames (CC BY 4.0); Verifikation: `make handbook` baut ohne Fehler

## 3. Verifikation und Auslieferung

- [x] 3.1 `flutter analyze --no-fatal-infos`, `flutter test`, Go-Tests und `openspec validate --all` bestehen; `make score` sinkt nicht
- [x] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org) — deployt fcb01ff6 (Job 8566)
