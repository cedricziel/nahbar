# Tasks

## 1. Abtretungserklärung je Budget

- [x] 1.1 Migration mit Tabelle, Übernahme und Prüfung der Deckung; Verifikation: `apps/api/internal/db/assignment_declarations_migration_test.go`
- [x] 1.2 API zum Anlegen, Auflisten, Widerrufen und für das Dokument; Verifikation: `apps/api/internal/api/assignment_declarations_integration_test.go`, dazu `permissions_test.go` und `routes_test.go`
- [x] 1.3 Kundenformular, Rechnung und Monatsabrechnung lesen die Erklärung; Verifikation: `assignment_validity_integration_test.go` und `billing_run_integration_test.go`
- [x] 1.4 Datenauskunft und Löschung; Verifikation: `personal_data_integration_test.go`

## 2. Text aus den Stammdaten

- [x] 2.1 Text je genutztem Budget auf dem Nachweis, festgeschrieben mit Unterschrift und Freigabe; Verifikation: `care_proof_assignment_integration_test.go`, `proof_sheet_test.go` und `assignment_text_migration_test.go`
- [x] 2.2 Auswahl, Voreinstellung und Hinweis in API, App und Komponentenkatalog entfernen; Verifikation: `client_home_test.dart` und `proofs_test.dart` bei 320 px und 1280 px

## 3. Digital unterschreiben

- [x] 3.1 Unterschrift im eigenen Zugang und auf einem Gerät der Verwaltung, unveränderlich, mit PDF; Verifikation: `assignment_signature_integration_test.go` und `apps/api/internal/pdf/assignment_test.go`

## 4. Erklärungen in der App

- [x] 4.1 Unterschrift in der Kundenansicht; Verifikation: `apps/app/test/assignment_declarations_test.dart` bei 320 px und 1280 px
- [x] 4.2 Bereich „Abtretungserklärungen“ auf der Kundenseite; Verifikation: `apps/app/test/assignment_declarations_test.dart` bei 320 px und 1280 px

## 5. Auslieferung

- [ ] 5.1 Wortlaut der digitalen Erklärung mit Matthias klären; Verifikation: Antwort steht im Proposal
- [ ] 5.2 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: `GET /readyz` antwortet `200`, und eine übernommene Abtretung erscheint in der Datenauskunft einer Demokundin
