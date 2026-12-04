# Spec Delta

## Purpose

Ein Dashboard, das den aktuellen Betriebszustand auf einen Blick zeigt: Kunden, Mitarbeiter, Auslastung, Budgets, Rechnungen und offene Anträge.

## ADDED Requirements

### Requirement: Dashboard-Kennzahlen

Das System SHALL auf dem Dashboard mindestens aktive Kunden, aktive Mitarbeiter, geplante und tatsächliche Stunden des laufenden Monats, durchschnittliche Auslastung, offene Rechnungen mit Betrag, offene Urlaubsanträge und Kunden mit Budgetwarnung anzeigen.

#### Scenario: Dashboard öffnen

- **WHEN** ein Benutzer der Rolle `pdl` das Dashboard öffnet
- **THEN** sieht er die Kennzahlen des aktuellen Monats für seinen Mandanten

#### Scenario: Keine Daten

- **WHEN** ein neu angelegter Mandant noch keine Kunden oder Einsätze hat
- **THEN** zeigt das Dashboard Nullwerte mit einem Hinweis zum Anlegen der ersten Stammdaten

### Requirement: Filter nach Zeitraum und Team

Das System SHALL die Dashboard-Kennzahlen nach Monat, Team und Standort filtern. Die Filter MUST sich auf alle Kennzahlen und Listen auswirken.

#### Scenario: Team auswählen

- **WHEN** eine Teamleitung das Dashboard auf ihr Team filtert
- **THEN** beziehen sich Kunden, Stunden, Auslastung und Rechnungen nur auf dieses Team

#### Scenario: Teamleitung kann den Zuschnitt nicht erweitern

- **WHEN** eine Teamleitung ein fremdes Team als Filter wählt
- **THEN** zeigt das Dashboard für Mitarbeitende, Stunden, Einsätze und Abwesenheiten Nullwerte

### Requirement: Drilldown

Das System SHALL von jeder Kennzahl in die zugehörige Liste führen. Ein Klick auf „offene Rechnungen" MUST die gefilterte Rechnungsliste, ein Klick auf „Budgetwarnungen" die betroffenen Kunden öffnen. Auslastung und Stunden MUST in die Auslastungsansicht mit dem gewählten Monat, Team und Standort führen.

#### Scenario: Offene Rechnungen öffnen

- **WHEN** ein Benutzer auf die Kachel „offene Rechnungen" klickt
- **THEN** öffnet sich die Rechnungsliste mit Filter `issued`, gewähltem Team und Standort

#### Scenario: Rechnungsliste nach Team und Standort filtern

- **WHEN** das Büro in der Rechnungsliste das Team „Team B" wählt
- **THEN** zeigen Liste, Belegzahl und Kennzahlen nur Rechnungen mit Einsätzen von Mitarbeitenden aus Team B, und „Alle" hebt den Filter wieder auf

Offene Rechnungen werden unabhängig vom gewählten Monat gezählt, weil unbezahlte Rechnungen früherer Monate offen bleiben. Mit Team- oder Standortfilter zählen Rechnungen, die Einsätze der gewählten Mitarbeitenden enthalten.

### Requirement: Budgetwarnungen

Das System SHALL Kunden mit einem Budgetverbrauch ab 80 % sowie Kunden mit Überschreitung auf dem Dashboard listen. Die Liste MUST nach Verbrauchsprozent absteigend sortiert sein.

#### Scenario: Warnliste anzeigen

- **WHEN** drei Kunden über 80 % Verbrauch liegen
- **THEN** erscheinen sie in der Warnliste, der Kunde mit dem höchsten Verbrauch zuerst

### Requirement: Tagesübersicht

Das System SHALL auf dem Dashboard die heutigen Einsätze, aktuell laufende Einsätze und heute abwesende Mitarbeiter anzeigen. Die Tagesübersicht MUST für Büro, PDL und Teamleitung sichtbar sein.

#### Scenario: Laufende Einsätze

- **WHEN** ein Einsatz vor 30 Minuten gestartet und noch nicht beendet wurde
- **THEN** erscheint er als „läuft" mit Startzeit und Mitarbeiter

#### Scenario: Abwesende Mitarbeiter

- **WHEN** ein Mitarbeiter heute krankgemeldet ist
- **THEN** erscheint er in der Tagesübersicht als abwesend

### Requirement: Aktualität

Das System SHALL Kennzahlen bei jedem Laden neu berechnen und den Zeitpunkt der letzten Aktualisierung anzeigen. Veraltete Kennzahlen MUST nicht als aktuell dargestellt werden.

#### Scenario: Neuer Einsatz

- **WHEN** ein Einsatz angelegt wird und das Dashboard neu geladen wird
- **THEN** enthält die Stundenkennzahl den neuen Einsatz

### Requirement: Rollenabhängige Sicht

Das System SHALL Kennzahlen und Drilldowns entsprechend der Rolle einschränken. Feldkräfte MUST kein betriebsweites Dashboard sehen, Kunden MUST ausschließlich ihre eigenen Einsätze und Rechnungen sehen.

#### Scenario: Feldkraft öffnet Dashboard

- **WHEN** eine Feldkraft das Dashboard aufruft
- **THEN** sieht sie ausschließlich ihre persönliche Tages- und Wochenübersicht
