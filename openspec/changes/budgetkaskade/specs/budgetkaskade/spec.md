# Spec Delta

## Purpose

Der Kunde nutzt mehrere Budgets mit einem Leistungsnachweis. Welcher Betrag aus welchem Budget kommt, entscheidet erst die Abrechnung.

## ADDED Requirements

### Requirement: Budgets je Kunde

Das System SHALL je Kunde festhalten, welche Budgets er nutzt: Entlastungsbetrag (§ 45b), Verhinderungspflege und Umwandlungsanspruch (§ 45a). Der Entlastungsbetrag MUST als genutzt gelten, solange nicht „Nicht genutzt“ erfasst ist. Eine Änderung MUST protokolliert werden.

#### Scenario: Genutzte Budgets festhalten

- **WHEN** Nicole bei Frau Meier Verhinderungspflege als genutzt einträgt und den Entlastungsbetrag nicht ändert
- **THEN** gelten beide Budgets als genutzt und der Umwandlungsanspruch nicht, und eine spätere Speicherung ohne diese Angaben ändert daran nichts

#### Scenario: Genutzte Budgets im Kundenformular

- **WHEN** Nicole im Kundenformular von Frau Meier „Verhinderungspflege genutzt“ ankreuzt und speichert
- **THEN** ist das Häkchen beim nächsten Öffnen gesetzt und „Umwandlungsanspruch genutzt“ nicht
