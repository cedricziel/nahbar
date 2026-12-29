# Spec Delta

## MODIFIED Requirements

### Requirement: Gruppen in der Büro-Navigation

Die Büro-Navigation SHALL ihre Einträge in dieser Reihenfolge zeigen: ungruppiert „Übersicht“ und „Chat“; Gruppe „Kunde“ mit „Kunden“, „Budgetsteuerung“ als eingerücktem Unterpunkt von „Kunden“ und „Termine“; Gruppe „Abrechnung“ mit „Tagesprüfung“, „Unterschriften“, „Monatsfreigabe“, „Fahrtkosten“, „Rechnungen“, „Monatsabrechnung“ und „Mahnwesen“; Gruppe „Mitarbeiter“ mit „Mitarbeitende“, „Dienstplan“, „Planungstafel“, „Auslastung“ und „Urlaub“; ungruppiert am unteren Rand „Assistent“, „Einstellungen“ und „Feld-App“. Jede Gruppe MUST eine Überschrift mit ihrem Namen haben. Pfade, Seitentitel und Untertitel der Einträge MUST unverändert bleiben. Zähler an Einträgen, etwa offene Urlaubsanträge oder überfällige Rechnungen, MUST weiter am jeweiligen Eintrag erscheinen.

#### Scenario: Büro sieht die drei Gruppen

- **WHEN** Matthias mit allen Rechten und allen Modulen bei 1280 px Breite angemeldet ist
- **THEN** zeigt die Seitenleiste unter „Übersicht“ und „Chat“ die Überschriften „Kunde“, „Abrechnung“ und „Mitarbeiter“ in dieser Reihenfolge, jede mit ihren Einträgen in der festgelegten Reihenfolge, und darunter „Assistent“, „Einstellungen“ und „Feld-App“

#### Scenario: Budgetsteuerung als Unterpunkt

- **WHEN** Matthias die Seitenleiste ansieht
- **THEN** steht „Budgetsteuerung“ direkt unter „Kunden“ und eingerückt, und kein Eintrag „Budgetsteuerung“ steht auf der Ebene der Gruppen-Einträge

#### Scenario: Zähler bleiben am Eintrag

- **WHEN** zwei Urlaubsanträge offen sind und eine Rechnung überfällig ist
- **THEN** trägt „Urlaub“ in der Gruppe „Mitarbeiter“ den Zähler 2 und „Mahnwesen“ in der Gruppe „Abrechnung“ den Zähler 1

#### Scenario: Fahrtkosten bei der Freigabe

- **WHEN** Matthias mit allen Rechten bei 1280 px Breite die Seitenleiste ansieht und auf „Fahrtkosten“ tippt
- **THEN** steht „Fahrtkosten“ in der Gruppe „Abrechnung“ zwischen „Monatsfreigabe“ und „Rechnungen“, die Gruppe „Mitarbeiter“ endet mit „Urlaub“, und `/travel` öffnet sich mit „Fahrtkosten“ hervorgehoben

#### Scenario: Planungstafel in der Navigation

- **WHEN** Matthias mit allen Rechten bei 1280 px Breite auf „Planungstafel“ tippt
- **THEN** steht „Planungstafel“ in der Gruppe „Mitarbeiter“ zwischen „Dienstplan“ und „Auslastung“, `/utilization/board` öffnet sich, und „Planungstafel“ ist hervorgehoben, nicht „Auslastung“

#### Scenario: Chat in der Navigation
- **Story:** S23 AK2

- **WHEN** Matthias in einem Raum erwähnt wurde und bei 1280 px Breite die Seitenleiste ansieht
- **THEN** steht „Chat“ ungruppiert direkt unter „Übersicht“ und trägt den Zähler 1
