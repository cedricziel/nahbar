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

> Das Monatsbudget je Kunde ersetzt der Change `entlastungsbetrag-jahreskonto` durch ein Jahreskonto.

> Das Verhinderungspflege-Budget ersetzt der Change `entlastungsbetrag-jahreskonto` durch das Konto des Gemeinsamen Jahresbetrags.

### Requirement: Planung und Verbrauch je Kunde

Das System SHALL je Kunde die geplanten Stunden aus dem Dienstplan und die tatsächlich erbrachten Stunden je Leistungskategorie gegenüberstellen. Die Anzeige MUST den Zeitraum Monat unterstützen.

#### Scenario: Plan-Ist-Vergleich

- **WHEN** für einen Kunden 12 Stunden Betreuung geplant und 10,5 Stunden abgeschlossen sind
- **THEN** zeigt die Kundenansicht 12,0 Soll-, 10,5 Ist-Stunden und eine Abweichung von −1,5 Stunden

> Die Freigabe bei Budgetüberschreitung ersetzt der Change `entlastungsbetrag-jahreskonto`; sie erfolgt beim Ausstellen der Rechnung.
