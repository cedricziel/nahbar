# Tasks

Jeder Test wird zuerst rot geschrieben und läuft in CI.

## 1. Backend

- [x] 1.1 Migration: `signed_at`, `signed_by`, `signature_data` an `travel_statements`, `signatureState` in der API; Verifikation: Migrationstest, Änderungsverlauf ohne Unterschriftsbild
- [x] 1.2 Hinweis an die Kraft nach der Genehmigung; Verifikation: Integrationstests „Petra erfährt von der Genehmigung“ und „Eingereichte Abrechnung“
- [x] 1.3 `POST /travel-statements/{id}/sign` mit Bindung an den Zugang der Kraft, `403`/`409`/`422`; Verifikation: Integrationstests „Petra unterschreibt“, „Büro unterschreibt nicht für Petra“ und „Zweite Unterschrift“, Eintrag in `permissions_test.go`
- [x] 1.4 Bestätigungsblock im PDF, Spalte „Unterschrieben am“ in Einzel-CSV und Lohnexport; Verifikation: PDF-Texttests „PDF mit Unterschrift“ und „PDF vor der Unterschrift“, CSV-Test „Lohnexport mit Unterschriftsdatum“
- [x] 1.5 Filter `signature` in der Abrechnungsliste; Verifikation: Integrationstests „Offene Unterschriften finden“ und „Ungültiger Filter“
- [x] 1.6 Journey-Test in `apps/api/internal/e2etest`: Fahrten erzeugen, Abrechnung einreichen, genehmigen, Petra unterschreibt, PDF und Lohnexport tragen die Unterschrift; Verifikation: Test läuft in CI grün

## 2. App

- [x] 2.1 Karte „Fahrtkosten unterschreiben“ in der Feld-App mit Fahrten, Summen und dem vorhandenen Unterschriftenfeld, Offline-Warteschlange; Verifikation: Widget-Test bei 320 px, Test der Warteschlange für „Unterschrift ohne Netz“
- [x] 2.2 Spalte und Filter „Unterschrift“ in der gemeinsamen Tabelle der Fahrtkostenseite; Verifikation: Widget-Test bei 1280 px

## 3. Verifikation und Auslieferung

- [x] 3.1 `verify.sh --unit`, `flutter analyze --no-fatal-infos`, `flutter test` und `openspec validate --all` bestehen; `make score` sinkt nicht
- [x] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org) — deployt fcb01ff6 (Job 8566)
