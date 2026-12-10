# Tasks

Builders schreiben jeden genannten Test zuerst und sehen ihn rot, bevor sie das Verhalten bauen.

## 1. Backend

- [x] 1.1 Migration `client_photos` mit RLS, Rechten und Änderungsverlauf ohne Bildinhalt; Verifikation: Migrationstest, `TestEveryTenantTableIsTrackedOrExempt` besteht
- [x] 1.2 Routen zum Hochladen, Ersetzen, Abrufen und Entfernen mit Typ-, Größen- und Einwilligungsprüfung; Verifikation: Journey-Test `apps/api/internal/e2etest/journey_kundenfoto_test.go` zu „Foto hochladen“, „Foto ersetzen“ und „Foto entfernen“; API-Integrationstests zu „Falscher Dateityp“, „Zu großes Foto“ und „Ohne Einwilligung“
- [x] 1.3 Zugriff der Feld-App nur bei eigenem veröffentlichtem Einsatz, Kundenzugang ohne Foto; Verifikation: Journey-Test zu „Petra erkennt Frau Meier“ und „Kein Foto für Fremde“
- [x] 1.4 Auskunft und Löschung; Verifikation: Test der Datenauskunft und der Löschung zu „Foto in Auskunft und Löschung“, `TestEveryTrackedTableOfAPersonIsCoveredByTheirErasure` besteht

## 2. App

- [x] 2.1 Variante des gemeinsamen `Avatar` mit Bild und Initialen als Rückfall (Skill `ui-components`); Verifikation: Widget-Test zu „Ohne Foto bleiben Initialen“
- [x] 2.2 Kundenseite mit Foto im Kopf und Aktionen Hochladen, Ersetzen, Entfernen samt Einwilligungsbestätigung; Kundenliste mit Foto-Avatar; Verifikation: Widget-Test bei 320 px und 1280 px zu „Foto hochladen“ und „Foto entfernen“
- [x] 2.3 Einsatzkarte der Feld-App zeigt das Foto; Verifikation: Widget-Test zu „Petra erkennt Frau Meier“

## 3. Verifikation und Auslieferung

- [x] 3.1 `flutter analyze --no-fatal-infos`, `flutter test`, Go-Tests, Journey-Tests und `openspec validate --all` bestehen; `make score` sinkt nicht
- [x] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org) — deployt fcb01ff6 (Job 8566)
