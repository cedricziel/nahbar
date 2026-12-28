# Tasks

## 1. Backend

- [ ] 1.1 Budgets und Reihenfolge je Kunde, Standard je Mandant; Verifikation: Integrationstest zu „Reihenfolge je Kunde“
- [ ] 1.2 Umwandlungsanspruch als Budget mit Beträgen nach Gültigkeitsdatum; Verifikation: `go test ./internal/budget`
- [ ] 1.3 Verteilung beim Erzeugen und Ausstellen, eine Rechnung je Budget und eine Privatrechnung über den Rest; Verifikation: Story-Tests der Capability `budgetkaskade`
- [ ] 1.4 Monatswerte je Kunde (Rechnungsbetrag, Verteilung, privat, Rest) aus Rechnungen, erbrachten und geplanten Einsätzen; Verifikation: Story-Tests zu „Budgetübersicht je Monat“
- [ ] 1.5 Monatsgrenze für Verhinderungspflege je Kunde; Verifikation: Story-Tests zu „Monatsgrenze für Verhinderungspflege“

## 2. App

- [ ] 2.1 Budgetwahl, Reihenfolge und Monatsgrenze im Kundendialog, Verteilung in der Vorschau; Verifikation: Widget-Tests bei 320 px und 1280 px
- [ ] 2.2 Monatstabelle je Kunde auf der Kundenseite und in der Budgetsteuerung; Verifikation: Story-Tests zu „Budgetübersicht je Monat“ und Widget-Test bei 320 px und 1280 px

## 3. Auslieferung

- [ ] 3.1 Deploy auf Hive und URL melden; Verifikation: `/readyz` der neuen Version antwortet
