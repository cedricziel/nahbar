# Tasks

## 1. Genutzte Budgets

- [x] 1.1 Angaben am Kunden mit Übernahme; Verifikation: `apps/api/internal/db/assignment_text_migration_test.go` und `apps/api/internal/api/care_proof_assignment_integration_test.go`
- [x] 1.2 Häkchen im Kundenformular; Verifikation: `apps/app/test/client_relief_test.dart`

## 2. Verteilung

- [ ] 2.1 Umwandlungsanspruch, Reihenfolge und Verteilung spezifizieren und bauen, sobald Budgetkonto 2027 und Kassenstammdaten auf `main` sind; Verifikation: `openspec validate budgetkaskade` und Integrationstests der Abrechnung

## 3. Auslieferung

- [ ] 3.1 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: `GET /readyz` antwortet `200`, und eine Demokundin zeigt „Verhinderungspflege genutzt“ nach dem Speichern
