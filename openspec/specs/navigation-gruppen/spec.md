# navigation-gruppen Specification

## Purpose

Das Büro findet jede Seite in der Gruppe, zu der sie fachlich gehört: Kunde, Abrechnung oder Mitarbeiter. Von einem Kunden führt ein Link direkt zu seiner Budgetsteuerung.

## Requirements

### Requirement: Gruppen in der Büro-Navigation

Die Büro-Navigation SHALL ihre Einträge in dieser Reihenfolge zeigen: ungruppiert „Übersicht“; Gruppe „Kunde“ mit „Kunden“, „Budgetsteuerung“ als eingerücktem Unterpunkt von „Kunden“ und „Termine“; Gruppe „Abrechnung“ mit „Tagesprüfung“, „Unterschriften“, „Monatsfreigabe“, „Rechnungen“, „Monatsabrechnung“ und „Mahnwesen“; Gruppe „Mitarbeiter“ mit „Mitarbeitende“, „Dienstplan“, „Auslastung“, „Urlaub“ und „Fahrtkosten“; ungruppiert am unteren Rand „Assistent“, „Einstellungen“ und „Feld-App“. Jede Gruppe MUST eine Überschrift mit ihrem Namen haben. Pfade, Seitentitel und Untertitel der Einträge MUST unverändert bleiben. Zähler an Einträgen, etwa offene Urlaubsanträge oder überfällige Rechnungen, MUST weiter am jeweiligen Eintrag erscheinen.

#### Scenario: Büro sieht die drei Gruppen

- **WHEN** Matthias mit allen Rechten und allen Modulen bei 1280 px Breite angemeldet ist
- **THEN** zeigt die Seitenleiste unter „Übersicht“ die Überschriften „Kunde“, „Abrechnung“ und „Mitarbeiter“ in dieser Reihenfolge, jede mit ihren Einträgen in der festgelegten Reihenfolge, und darunter „Assistent“, „Einstellungen“ und „Feld-App“

#### Scenario: Budgetsteuerung als Unterpunkt

- **WHEN** Matthias die Seitenleiste ansieht
- **THEN** steht „Budgetsteuerung“ direkt unter „Kunden“ und eingerückt, und kein Eintrag „Budgetsteuerung“ steht auf der Ebene der Gruppen-Einträge

#### Scenario: Zähler bleiben am Eintrag

- **WHEN** zwei Urlaubsanträge offen sind und eine Rechnung überfällig ist
- **THEN** trägt „Urlaub“ in der Gruppe „Mitarbeiter“ den Zähler 2 und „Mahnwesen“ in der Gruppe „Abrechnung“ den Zähler 1

### Requirement: Gruppen nach Rolle und Modul

Eine Gruppe MUST nur die Einträge zeigen, die die angemeldete Person nach `rollenbasierte-navigation` und den aktiven Modulen öffnen darf. Eine Gruppe ohne sichtbaren Eintrag MUST samt Überschrift fehlen. Ist „Kunden“ nicht sichtbar, „Budgetsteuerung“ aber schon, MUST „Budgetsteuerung“ als normaler Eintrag der Gruppe „Kunde“ erscheinen.

#### Scenario: Teamleitung ohne Rechnungen

- **WHEN** Nicole als Teamleitung angemeldet ist
- **THEN** zeigt die Gruppe „Abrechnung“ „Tagesprüfung“, „Unterschriften“ und „Monatsfreigabe“, aber weder „Rechnungen“ noch „Monatsabrechnung“ noch „Mahnwesen“

#### Scenario: Gruppe ohne sichtbaren Eintrag

- **WHEN** eine Rolle angemeldet ist, die keine Seite der Gruppe „Abrechnung“ öffnen darf
- **THEN** zeigt die Seitenleiste weder die Überschrift „Abrechnung“ noch einen ihrer Einträge

#### Scenario: Modul Abrechnung abgeschaltet

- **WHEN** Matthias das Modul „abrechnung“ für den Mandanten abschaltet
- **THEN** verschwinden „Budgetsteuerung“ unter „Kunden“ und „Monatsabrechnung“ in der Gruppe „Abrechnung“, und die übrigen Einträge bleiben

### Requirement: Aktiver Eintrag und Direktlinks

Der Eintrag der geöffneten Seite MUST hervorgehoben sein; bei einem Unterpunkt MUST zusätzlich der übergeordnete Eintrag als geöffnet erkennbar sein. Unterseiten wie `/clients/:id` MUST ihren Eintrag hervorheben. Alle bisherigen Pfade, auch `/budgets`, MUST als Direktlink weiter funktionieren.

#### Scenario: Budgetsteuerung per Direktlink

- **WHEN** Matthias `/budgets` direkt aufruft
- **THEN** öffnet sich die Budgetsteuerung, „Budgetsteuerung“ ist hervorgehoben und „Kunden“ als übergeordneter Eintrag erkennbar

#### Scenario: Kundendetail hebt Kunden hervor

- **WHEN** Matthias `/clients/<id>` von Frau Meier öffnet
- **THEN** ist „Kunden“ in der Gruppe „Kunde“ hervorgehoben

### Requirement: Gruppen bei schmaler Breite

Die schmale Seitenleiste (ab 900 px und unter 1180 px Breite) MUST statt der Überschriften eine Trennlinie zwischen den Gruppen zeigen; jedes Symbol MUST seinen Namen als Tooltip und für Screenreader tragen. Die Schublade auf schmalen Bildschirmen (unter 900 px) MUST dieselben Gruppen mit Überschriften zeigen wie die breite Seitenleiste und bei 320 px ohne waagrechtes Scrollen bedienbar sein.

#### Scenario: Schmale Seitenleiste

- **WHEN** Matthias die App bei 1000 px Breite öffnet
- **THEN** zeigt die Seitenleiste nur Symbole, zwischen „Termine“ und „Tagesprüfung“ sowie zwischen „Mahnwesen“ und „Mitarbeitende“ steht je eine Trennlinie, und das Symbol von „Budgetsteuerung“ nennt im Tooltip „Budgetsteuerung“

#### Scenario: Schublade auf dem Handy

- **WHEN** Nicole die App bei 320 px Breite öffnet und das Menü aufklappt
- **THEN** zeigt die Schublade die Überschriften und Einträge der für sie sichtbaren Gruppen, und ein Tipp auf „Urlaub“ öffnet die Urlaubsseite und schließt die Schublade

### Requirement: Vom Kunden zur Budgetsteuerung

Der Budget-Abschnitt der Kundenseite MUST einen Link „Budgetsteuerung öffnen“ zeigen, wenn die Person `/budgets` öffnen darf. Der Link MUST `/budgets?client=<Kunden-ID>` öffnen. Die Budgetsteuerung MUST mit diesem Parameter nur diesen Kunden zeigen, seinen Namen als aktiven Filter anzeigen und „Alle Kunden“ zum Zurücksetzen anbieten. Eine unbekannte Kunden-ID oder die ID eines Kunden, den die Person nicht sehen darf, MUST zur vollständigen Liste mit dem Hinweis „Kunde nicht gefunden“ führen.

#### Scenario: Link auf der Kundenseite

- **WHEN** Matthias auf der Kundenseite von Frau Meier „Budgetsteuerung öffnen“ wählt
- **THEN** öffnet sich `/budgets?client=<ID von Frau Meier>`, die Liste zeigt nur Frau Meier, und nach „Alle Kunden“ zeigt sie wieder alle aktiven Kunden

#### Scenario: Kein Link ohne Recht

- **WHEN** eine Rolle die Kundenseite von Frau Meier öffnet, die `/budgets` nicht öffnen darf
- **THEN** zeigt der Budget-Abschnitt keinen Link „Budgetsteuerung öffnen“

#### Scenario: Unbekannte Kunden-ID

- **WHEN** Matthias `/budgets?client=unbekannt` öffnet
- **THEN** zeigt die Budgetsteuerung alle aktiven Kunden und den Hinweis „Kunde nicht gefunden“
