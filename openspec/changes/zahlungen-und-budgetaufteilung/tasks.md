# Tasks

## 1. Spezifikation

- [x] 1.1 Proposal, Design, Tasks und Specs; `npx -y @fission-ai/openspec@2.2.0 validate --all` besteht

## 2. Zahlungen und Kürzungen (Backend)

- [x] 2.1 Migration `invoice_payments` mit RLS, Änderungsprotokoll und Übernahme bezahlter Rechnungen; `go run ./cmd/migrate` läuft auf leerer und bestehender Datenbank
- [x] 2.2 `POST /invoices/{id}/payments`, `DELETE /invoices/{id}/payments/{paymentId}`, Buchungen im Rechnungsdetail; Integrationstests für Teilzahlung, Ausgleich, Kürzung, Überzahlung und Löschen bestehen
- [x] 2.3 Rechnungen liefern `paidCents`, `cutCents`, `openCents` und `paymentState`; `POST /invoices/{id}/pay` bucht den offenen Betrag; Integrationstest besteht
- [x] 2.4 Mahnliste, Mahnung und Mahnschreiben nutzen den offenen Betrag; Integrationstest besteht
- [x] 2.5 Kürzungen mindern den Budgetverbrauch; Integrationstest besteht

## 3. Aufteilung bei Überschreitung (Backend)

- [x] 3.1 Gedeckter Betrag per Binärsuche; Unit-Test für mehrmonatige Rechnungen besteht
- [x] 3.2 `splitBudget` beim Ausstellen mit Kürzungsposition, verknüpfter Privatrechnung und Audit-Eintrag; Integrationstests für Aufteilung, nichts gedeckt und gleichzeitige Freigabe bestehen; `TestUserFacingErrorsHaveGermanMessages` besteht

## 4. Anfangsbestand und Fremdnutzung (Backend)

- [x] 4.1 Kontoberechnung mit festgelegtem Übertrag und Fremdnutzung; Unit-Tests bestehen
- [x] 4.2 Migration `client_budget_adjustments`, Endpunkte und Einträge im Jahreskonto; Integrationstests inklusive Rechteprüfung bestehen

## 5. App

- [x] 5.1 Zahlungsdialog mit Teilzahlung und Kürzung; Rechnungsdetail zeigt Buchungen und offenen Betrag; Widget-Tests bei 320 px und 1280 px bestehen
- [x] 5.2 Ausstellen-Dialog bietet Aufteilung und Freigabe an; Widget-Tests bei 320 px und 1280 px bestehen
- [x] 5.3 Budgetkonto-Karte zeigt und erfasst Übertrag und Fremdnutzung; Widget-Tests bei 320 px und 1280 px bestehen; `flutter test` besteht

## 6. Auslieferung

- [ ] 6.1 Mit dem Verify-Skill gegen eine Wegwerf-Instanz prüfen; `verify: all checks passed`
- [ ] 6.2 Nach dem Merge auf Hive deployen und die URL melden

## 7. Folgeaufgaben

- [ ] 7.1 Kontoauszugsimport (CAMT.053/054) mit Zuordnung über Rechnungsnummer im Verwendungszweck; eigene Änderung, Verifikation dort festlegen
