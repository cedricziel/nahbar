## MODIFIED Requirements

### Requirement: Gruppen in der Büro-Navigation

Die Büro-Navigation SHALL ihre Einträge in dieser Reihenfolge zeigen: ungruppiert „Übersicht“; Gruppe „Kunde“ mit „Kunden“, „Budgetsteuerung“ als eingerücktem Unterpunkt von „Kunden“ und „Termine“; Gruppe „Abrechnung“ mit „Tagesprüfung“, „Unterschriften“, „Monatsfreigabe“, „Fahrtkosten“, „Rechnungen“, „Monatsabrechnung“ und „Mahnwesen“; Gruppe „Mitarbeiter“ mit „Mitarbeitende“, „Dienstplan“, „Auslastung“ und „Urlaub“; ungruppiert am unteren Rand „Assistent“, „Einstellungen“ und „Feld-App“. Jede Gruppe MUST eine Überschrift mit ihrem Namen haben. Pfade, Seitentitel und Untertitel der Einträge MUST unverändert bleiben. Zähler an Einträgen, etwa offene Urlaubsanträge oder überfällige Rechnungen, MUST weiter am jeweiligen Eintrag erscheinen.

#### Scenario: Büro sieht die drei Gruppen

- **WHEN** Matthias mit allen Rechten und allen Modulen bei 1280 px Breite angemeldet ist
- **THEN** zeigt die Seitenleiste unter „Übersicht“ die Überschriften „Kunde“, „Abrechnung“ und „Mitarbeiter“ in dieser Reihenfolge, jede mit ihren Einträgen in der festgelegten Reihenfolge, und darunter „Assistent“, „Einstellungen“ und „Feld-App“

#### Scenario: Budgetsteuerung als Unterpunkt

- **WHEN** Matthias die Seitenleiste ansieht
- **THEN** steht „Budgetsteuerung“ direkt unter „Kunden“ und eingerückt, und kein Eintrag „Budgetsteuerung“ steht auf der Ebene der Gruppen-Einträge

#### Scenario: Zähler bleiben am Eintrag

- **WHEN** zwei Urlaubsanträge offen sind und eine Rechnung überfällig ist
- **THEN** trägt „Urlaub“ in der Gruppe „Mitarbeiter“ den Zähler 2 und „Mahnwesen“ in der Gruppe „Abrechnung“ den Zähler 1

#### Scenario: Fahrtkosten bei der Freigabe

- **WHEN** Matthias mit allen Rechten bei 1280 px Breite die Seitenleiste ansieht und auf „Fahrtkosten“ tippt
- **THEN** steht „Fahrtkosten“ in der Gruppe „Abrechnung“ zwischen „Monatsfreigabe“ und „Rechnungen“, die Gruppe „Mitarbeiter“ endet mit „Urlaub“, und `/travel` öffnet sich mit „Fahrtkosten“ hervorgehoben

### Requirement: Gruppen nach Rolle und Modul

Eine Gruppe MUST nur die Einträge zeigen, die die angemeldete Person nach `rollenbasierte-navigation` und den aktiven Modulen öffnen darf. Eine Gruppe ohne sichtbaren Eintrag MUST samt Überschrift fehlen. Ist „Kunden“ nicht sichtbar, „Budgetsteuerung“ aber schon, MUST „Budgetsteuerung“ als normaler Eintrag der Gruppe „Kunde“ erscheinen.

#### Scenario: Teamleitung ohne Rechnungen

- **WHEN** Nicole als Teamleitung angemeldet ist
- **THEN** zeigt die Gruppe „Abrechnung“ „Tagesprüfung“, „Unterschriften“, „Monatsfreigabe“ und „Fahrtkosten“, aber weder „Rechnungen“ noch „Monatsabrechnung“ noch „Mahnwesen“

#### Scenario: Gruppe ohne sichtbaren Eintrag

- **WHEN** eine Rolle angemeldet ist, die keine Seite der Gruppe „Abrechnung“ öffnen darf
- **THEN** zeigt die Seitenleiste weder die Überschrift „Abrechnung“ noch einen ihrer Einträge

#### Scenario: Modul Abrechnung abgeschaltet

- **WHEN** Matthias das Modul „abrechnung“ für den Mandanten abschaltet
- **THEN** verschwinden „Budgetsteuerung“ unter „Kunden“ und „Monatsabrechnung“ in der Gruppe „Abrechnung“, und die übrigen Einträge bleiben

#### Scenario: Fahrtkosten ohne Modul Abrechnung

- **WHEN** Matthias das Modul „abrechnung“ für den Mandanten abschaltet
- **THEN** bleibt „Fahrtkosten“ in der Gruppe „Abrechnung“ sichtbar, und die Gruppe trägt weiter ihre Überschrift
