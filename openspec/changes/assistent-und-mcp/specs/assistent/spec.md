# Spec Delta

## Purpose

Ein eingebauter Assistent, der Anfragen in natürlicher Sprache versteht und ausschließlich die Werkzeuge nutzt, die der angemeldete Benutzer aufgrund seiner Rolle selbst ausführen darf.

## ADDED Requirements

### Requirement: Rollenparität

Der Assistent SHALL ausschließlich Tools ausführen, die für die Rolle des angemeldeten Benutzers freigegeben sind. Er MUST NOT durch Umformulierung, Verkettung oder Wiederholung Rechte erweitern.

#### Scenario: Feldkraft fragt nach Budgets

- **WHEN** eine Feldkraft den Assistenten nach Budget-Warnungen fragt
- **THEN** verweigert der Assistent die Ausführung und nennt die für sie verfügbaren Tools

#### Scenario: Büro fragt nach Budgets

- **WHEN** ein Benutzer der Rolle `office` nach Budget-Warnungen fragt
- **THEN** führt der Assistent `budget_warnings` aus und zeigt die betroffenen Kunden

### Requirement: Tool-Registry

Das System SHALL eine zentrale Registry mit Name, Beschreibung, JSON-Schema, erlaubten Rollen und Ausführungsfunktion je Tool führen. Assistent und MCP MUST dieselbe Registry verwenden.

#### Scenario: Tool mit Schema aufrufen

- **WHEN** ein Tool mit Pflichtfeld ohne gültigen Wert aufgerufen wird
- **THEN** lehnt das System den Aufruf mit einer verständlichen Fehlermeldung ab

#### Scenario: Unbekanntes Tool

- **WHEN** ein Client ein nicht registriertes Tool aufruft
- **THEN** antwortet das System mit einem Fehler und führt nichts aus

### Requirement: Chat und Tool-Transparenz

Der Assistent SHALL Antworten in natürlicher Sprache liefern und jeden ausgeführten Tool-Aufruf mit Name, Kurzargumenten und Ergebnis sichtbar machen. Bei fehlender Berechtigung MUST der blockierte Aufruf als solcher erkennbar sein.

#### Scenario: Ausgeführter Aufruf

- **WHEN** der Assistent `dashboard_summary` ausführt
- **THEN** zeigt die Oberfläche eine Tool-Karte mit Namen, Status „ausgeführt" und einer Zusammenfassung

#### Scenario: Blockierter Aufruf

- **WHEN** ein nicht freigegebenes Tool angefragt wird
- **THEN** zeigt die Oberfläche eine Karte mit Status „blockiert" und dem Grund

### Requirement: Mandanten- und Datenbindung

Der Assistent SHALL alle Abfragen im Mandanten und mit den Objektfiltern des Benutzers ausführen. Feldkräfte MUST ausschließlich eigene Einsätze sehen; Kunden MUST ausschließlich eigene Daten sehen.

#### Scenario: Feldkraft fragt nach heutigen Einsätzen

- **WHEN** eine Feldkraft „Welche Einsätze habe ich heute?" fragt
- **THEN** enthält die Antwort ausschließlich ihre eigenen Einsätze

#### Scenario: Fremder Mandant

- **WHEN** ein Benutzer von Träger A nach Daten von Träger B fragt
- **THEN** liefert der Assistent keine Daten des anderen Trägers

### Requirement: Audit-Trail

Das System SHALL jeden Assistenten-Tool-Aufruf mit Benutzer, Rolle, Mandant, Tool, Argumenten, Ergebnis oder Fehler und Zeitpunkt protokollieren. Der Audit-Eintrag MUST unveränderbar sein.

#### Scenario: Aufruf protokollieren

- **WHEN** der Assistent eine Urlaubsgenehmigung ausführt
- **THEN** enthält der Audit-Trail einen Eintrag mit Benutzer, Tool `approve_absence` und dem genehmigten Antrag

### Requirement: Hilfe und Vorschläge

Der Assistent SHALL eine rollenabhängige Hilfe anbieten, die die verfügbaren Tools und Beispielanfragen nennt. Die Oberfläche MUST Vorschläge anzeigen, die nur freigegebene Aktionen auslösen.

#### Scenario: Hilfe anfordern

- **WHEN** ein Benutzer „Was kannst du?" fragt
- **THEN** listet der Assistent ausschließlich die für seine Rolle verfügbaren Tools und Beispiele

### Requirement: Keine stillen Schreibaktionen

Der Assistent SHALL schreibende Aktionen (Genehmigen, Anlegen, Planen) nur nach einer eindeutigen Benutzeranfrage ausführen und das Ergebnis mit den betroffenen Datensätzen zurückmelden. Mehrdeutige Anfragen MUST der Assistent nachfragen statt zu raten.

#### Scenario: Mehrdeutiger Urlaubsantrag

- **WHEN** zwei offene Anträge auf den genannten Namen passen
- **THEN** fragt der Assistent nach, welcher Antrag gemeint ist, und genehmigt keinen
