# Tasks

## 1. Backend

- [ ] 1.1 Budgets und Reihenfolge je Kunde, Standard je Mandant; Verifikation: Integrationstest zu „Reihenfolge je Kunde“
- [ ] 1.2 Umwandlungsanspruch als Budget mit Beträgen nach Gültigkeitsdatum; Verifikation: `go test ./internal/budget`
- [ ] 1.3 Verteilung beim Erzeugen und Ausstellen, eine Rechnung je Budget; Verifikation: Story-Tests der Capability `budgetkaskade`

## 2. App

- [ ] 2.1 Budgetwahl und Reihenfolge im Kundendialog, Verteilung in der Vorschau; Verifikation: Widget-Tests bei 320 px und 1280 px

## 3. Auslieferung

- [ ] 3.1 Deploy auf Hive und URL melden; Verifikation: `/readyz` der neuen Version antwortet
