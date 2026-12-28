# Tasks

## 1. Backend

- [x] 1.1 Migration 091 mit Auswahl und Voreinstellung; Verifikation: Tests in `apps/api/internal/api/care_proof_assignment_integration_test.go`
- [x] 1.2 Auswahl bei der Monatsunterschrift, Voreinstellung und Hinweis in der API; Verifikation: dieselbe Testdatei, dazu `permissions_test.go` und `routes_test.go`
- [x] 1.3 Zeile „Abtretung: …“ auf dem Monatsblatt; Verifikation: `TestMonatsblattNamesOnlyTheChosenAssignments`

## 2. App

- [x] 2.1 Kästchen im Unterschriftsdialog der Kundin; Verifikation: `apps/app/test/client_home_test.dart` bei 320 px und 1280 px
- [x] 2.2 Voreinstellung und Hinweis auf der Seite „Unterschriften“; Verifikation: `apps/app/test/proofs_test.dart` bei 320 px und 1280 px
- [x] 2.3 `AssignmentChoice` in Inventar und Komponentenkatalog; Verifikation: Tests in `apps/widgetbook`

## 3. Auslieferung

- [ ] 3.1 Offene Fragen mit Matthias klären, zuerst den Wortlaut; Verifikation: Antworten stehen im Proposal
- [ ] 3.2 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: `GET /readyz` antwortet `200`, und ein mit Auswahl unterschriebener Demo-Nachweis zeigt die Zeile „Abtretung: …“
