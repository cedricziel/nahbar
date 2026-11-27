# Spec Delta

## Purpose

Leistungskatalog und Budgetsteuerung: Welche Leistungen zu welchem Preis erbracht werden und wie viel des monatlichen Entlastungsbetrags ein Kunde verbraucht hat.

## ADDED Requirements

### Requirement: Leistungskatalog

Das System SHALL je Mandant Leistungsarten mit Code, Name, Kategorie, Einheit, Stundensatz und Aktivstatus verwalten. Die Kategorien MUST mindestens Einzelbetreuung, Gruppenbetreuung, hauswirtschaftliche Unterstützung, Begleitung, Entlastung Angehöriger und individuelle Hilfe im Alltag abdecken.

#### Scenario: Neue Leistungsart anlegen

- **WHEN** ein Benutzer der Rolle `office` eine Leistungsart „Einzelbetreuung" mit 35,00 € pro Stunde anlegt
- **THEN** steht sie anschließend in der Dienstplanung und Rechnungserstellung zur Auswahl

#### Scenario: Doppelter Code

- **WHEN** ein Benutzer einen bereits verwendeten Leistungscode anlegt
- **THEN** lehnt das System die Anlage mit einem Eindeutigkeitsfehler ab

### Requirement: Preisänderungen und Preishistorie

Das System SHALL Preisänderungen mit Gültigkeitsdatum erfassen. Bereits abgeschlossene Einsätze und ausgestellte Rechnungen MUST ihren ursprünglichen Preis behalten.

#### Scenario: Preis erhöhen

- **WHEN** der Stundensatz einer Leistungsart zum 1. des Folgemonats erhöht wird
- **THEN** gelten für Einsätze davor der alte und danach der neue Preis

#### Scenario: Rechnung nach Preisänderung

- **WHEN** eine Rechnung für einen Zeitraum vor der Preiserhöhung erstellt wird
- **THEN** verwendet sie den damals gültigen Preis

### Requirement: Monatsbudget je Kunde

Das System SHALL je Kunde das monatliche Entlastungsbudget, den verbrauchten Betrag und das Restbudget anzeigen. Der Verbrauch MUST aus abgeschlossenen, nicht stornierten Einsätzen des Kalendermonats berechnet werden.

#### Scenario: Restbudget im Monat

- **WHEN** ein Kunde ein Budget von 131,00 € hat und Einsätze im Wert von 96,00 € abgeschlossen sind
- **THEN** zeigt das System 35,00 € Restbudget und 73 % Verbrauch

#### Scenario: Monatswechsel

- **WHEN** ein neuer Kalendermonat beginnt
- **THEN** startet der Budgetverbrauch wieder bei 0 €, während die Historie erhalten bleibt

### Requirement: Verhinderungspflege-Budget

Das System SHALL zusätzlich ein jährliches Budget für Verhinderungspflege führen. Der Standardwert MUST 1.612,00 € betragen und pro Kunde überschreibbar sein; Verbrauch und Rest MUST getrennt vom Entlastungsbetrag angezeigt werden.

#### Scenario: Verhinderungspflege abrechnen

- **WHEN** ein Einsatz der Kategorie Verhinderungspflege abgeschlossen wird
- **THEN** reduziert sich das Jahresbudget für Verhinderungspflege, nicht das monatliche Entlastungsbudget

### Requirement: Planung und Verbrauch je Kunde

Das System SHALL je Kunde die geplanten Stunden aus dem Dienstplan und die tatsächlich erbrachten Stunden je Leistungskategorie gegenüberstellen. Die Anzeige MUST den Zeitraum Monat unterstützen.

#### Scenario: Plan-Ist-Vergleich

- **WHEN** für einen Kunden 12 Stunden Betreuung geplant und 10,5 Stunden abgeschlossen sind
- **THEN** zeigt die Kundenansicht 12,0 Soll-, 10,5 Ist-Stunden und eine Abweichung von −1,5 Stunden

### Requirement: Freigabe bei Budgetüberschreitung

Das System SHALL Einsätze, die das Monatsbudget überschreiten würden, blockieren, solange keine Freigabe durch `pdl` oder `office` mit Begründung vorliegt. Die Freigabe MUST im Audit-Trail erscheinen.

#### Scenario: Überschreitung ohne Freigabe

- **WHEN** ein Einsatz das Restbudget um 5,00 € überschreiten würde und keine Freigabe vorliegt
- **THEN** speichert das System den Einsatz nicht und zeigt die Überschreitung an

#### Scenario: Freigabe durch PDL

- **WHEN** die PDL die Überschreitung mit Begründung „medizinisch notwendige Betreuung" freigibt
- **THEN** wird der Einsatz gespeichert und als freigegebene Überschreitung markiert
