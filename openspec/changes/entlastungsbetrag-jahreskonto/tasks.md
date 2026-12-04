# Tasks

## 1. Spezifikation

- [ ] 1.1 Proposal, Design und Spec `budgetkonto`; `openspec validate entlastungsbetrag-jahreskonto --strict` besteht

## 2. Backend

- [ ] 2.1 Migration `022_budget_accounts.sql` mit Standardbeträgen, Mandantenbeträgen und optionalen Kundenbeträgen; `go run ./cmd/migrate` läuft auf leerer und bestehender Datenbank
- [ ] 2.2 Kontoberechnung mit Übertrag, Verfall am 30.06. und Verhinderungspflege; Unit-Tests für Jahreswechsel und Stichtag bestehen
- [ ] 2.3 `GET /clients/{id}/budget-account` mit Rollenprüfung; Integrationstest inklusive Jahreswechsel und Verfall besteht
- [ ] 2.4 Budgetprüfung beim Ausstellen gegen das Konto, `budget_exceeded` mit deutscher Meldung; Integrationstests für Quartalsrechnung und Freigabe bestehen, `TestUserFacingErrorsHaveGermanMessages` besteht
- [ ] 2.5 Kundenliste, Dashboard-Warnungen und Assistenz-Werkzeuge rechnen gegen den verfügbaren Betrag; `go test ./...` besteht
- [ ] 2.6 Mandantenbeträge per `GET/POST /budget-rates` (Büro, PDL); Integrationstest besteht

## 3. App

- [ ] 3.1 Budgetseite zeigt je Kunde Anspruch, Verbrauch, Übertrag mit Verfallsdatum und verfügbar; Widget-Test bei 320 px besteht
- [ ] 3.2 Kundendetailseite zeigt das Jahreskonto und den Hinweis auf verfallenden Übertrag; Widget-Test bei 320 px besteht
- [ ] 3.3 „Meine Betreuung“ zeigt dem Kunden sein Jahreskonto; Widget-Test bei 320 px besteht
- [ ] 3.4 Bestätigungsdialog nennt den verfügbaren statt des Monatsbudgets; `flutter test` besteht

## 4. Auslieferung

- [ ] 4.1 Mit dem Verify-Skill gegen eine Wegwerf-Instanz prüfen; `verify: all checks passed`
- [ ] 4.2 Nach dem Merge auf Hive deployen und die URL melden
