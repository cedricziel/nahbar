# assistent Specification

## Purpose
Ein eingebauter Assistent, der Anfragen in natürlicher Sprache versteht und ausschließlich die Werkzeuge nutzt, die der angemeldete Benutzer aufgrund seiner Rolle selbst ausführen darf.

## Requirements

### Requirement: Rollenparität

Der Assistent SHALL ausschließlich Tools ausführen, die für die Rolle des angemeldeten Benutzers freigegeben sind. Er MUST NOT durch Umformulierung, Verkettung oder Wiederholung Rechte erweitern. Teamleitungen MUST in Assistent und MCP dieselbe Reichweite haben wie in der REST-API: Listen und Kennzahlen zu Einsätzen, Abwesenheiten, Übersicht und Auslastung zeigen alle Teams, Fahrten und Fahrtkostenabrechnungen nur das eigene Team. Planen, Verschieben, Vertreten und Freigeben MUST auf Mitarbeitende des eigenen Teams beschränkt bleiben, auch bei der Bestätigung einer vorgemerkten Aktion.

#### Scenario: Feldkraft fragt nach Budgets

- **WHEN** eine Feldkraft den Assistenten nach Budget-Warnungen fragt
- **THEN** verweigert der Assistent die Ausführung und nennt die für sie verfügbaren Tools

#### Scenario: Teamleitung genehmigt Urlaub eines anderen Teams

- **WHEN** eine Teamleitung `approve_absence` für einen Mitarbeiter eines anderen Teams aufruft, über MCP oder durch Bestätigen im Assistenten
- **THEN** meldet das Tool einen Fehler und der Antrag bleibt offen; `office` und `pdl` können ihn weiterhin genehmigen

#### Scenario: Kunde fragt nach eigenen Rechnungen

- **WHEN** ein Kunde den Assistenten nach seinen Rechnungen oder nächsten Einsätzen fragt
- **THEN** ruft der Assistent `list_my_invoices` oder `list_my_visits` auf und nennt nur Daten des eigenen Kunden

#### Scenario: Feldkraft bleibt bei den eigenen Daten

- **WHEN** eine Feldkraft den Assistenten eine fremde Abwesenheit stornieren oder eine fremde Fahrtkostenabrechnung einreichen lässt, über MCP oder durch Bestätigen
- **THEN** meldet das Tool einen Fehler und nichts ändert sich; eigene Abwesenheiten und Abrechnungen kann sie beantragen, stornieren und einreichen

#### Scenario: Büro fragt nach Budgets

- **WHEN** ein Benutzer der Rolle `office` nach Budget-Warnungen fragt
- **THEN** führt der Assistent `budget_warnings` aus und zeigt die betroffenen Kunden

#### Scenario: Teamleitung fragt nach einem anderen Team

- **WHEN** Nicole als Teamleitung von Team Nord den Assistenten nach den Einsätzen von Sandra aus Team Süd in dieser Woche fragt und ihn danach bittet, einen davon Petra zu übertragen
- **THEN** nennt der Assistent Sandras Einsätze, und die Vertretung lehnt das Tool mit einem Fehler ab

### Requirement: Tool-Registry

Das System SHALL eine zentrale Registry mit Name, Beschreibung, JSON-Schema, MCP-Annotationen (deutscher Titel, Hinweise auf Lesen, Zerstören, Wiederholbarkeit), erlaubten Rollen und Ausführungsfunktion je Tool führen. Assistent und MCP MUST dieselbe Registry verwenden.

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

Der Assistent SHALL schreibende Aktionen (Genehmigen, Anlegen, Planen, Rechnung ausstellen, Zahlung erfassen, Einsatz verschieben oder übergeben) nur nach einer eindeutigen Benutzeranfrage ausführen und das Ergebnis mit den betroffenen Datensätzen zurückmelden. Mehrdeutige Anfragen MUST der Assistent nachfragen statt zu raten.

#### Scenario: Mehrdeutiger Urlaubsantrag

- **WHEN** zwei offene Anträge auf den genannten Namen passen
- **THEN** fragt der Assistent nach, welcher Antrag gemeint ist, und genehmigt keinen

#### Scenario: Mehrdeutiger Name im Schreib-Tool

- **WHEN** der Name in `approve_absence`, `reject_absence`, `cancel_absence`, `request_absence`, `approve_travel_statement`, `reject_travel_statement`, `submit_travel_statement`, `plan_visit`, `substitute_visit` oder `create_client` auf mehrere Datensätze passt
- **THEN** meldet das Tool die Kandidaten mit IDs als Fehler und ändert nichts, und der Assistent kann mit der gewählten ID erneut aufrufen

### Requirement: Optionaler LLM-Modus

Das System SHALL den Assistenten optional über einen OpenAI-kompatiblen Chat-Completions-Endpunkt beantworten, wenn `ASSISTANT_LLM_BASE_URL` und `ASSISTANT_LLM_MODEL` gesetzt sind; ohne Konfiguration MUST der regelbasierte Intent-Router antworten. Das Modell MUST nur die Tools der Rolle des Benutzers erhalten, und Tool-Aufrufe MUST serverseitig mit denselben Rollenprüfungen und demselben Audit-Trail laufen. Modellrunden und Tool-Aufrufe je Runde MUST begrenzt sein. Schreibende Tools (`approve_absence`, `reject_absence`, `cancel_absence`, `request_absence`, `approve_travel_statement`, `reject_travel_statement`, `submit_travel_statement`, `plan_visit`, `create_client`, `issue_invoice`, `mark_invoice_paid`, `reschedule_visit`, `substitute_visit`) MUST im LLM-Modus nie direkt vom Modell ausgeführt werden: Der Server merkt den Aufruf als ausstehende Aktion für Benutzer und Mandant vor (zehn Minuten gültig) und liefert sie in der Antwort; erst `POST /api/v1/assistant/confirm` des Benutzers führt sie genau einmal mit Rollenprüfung und Audit-Trail aus. Genehmigungs-, Ablehnungs- und Stornierungs-Tools MUST ein Ziel (Mitarbeitername oder ID des Datensatzes) verlangen. Lehnt das Modell ab (`refusal`), MUST die Ablehnung als Antwort erscheinen.

#### Scenario: Tool-Aufruf über das Modell

- **WHEN** das Modell für eine Anfrage das Tool `whoami` aufruft
- **THEN** führt der Server es mit den Rechten des Benutzers aus, protokolliert den Aufruf, gibt das Ergebnis an das Modell zurück und liefert dessen Antwort samt Tool-Karte

#### Scenario: Modell ruft ein nicht freigegebenes Tool auf

- **WHEN** das Modell für eine Feldkraft `budget_warnings` aufruft
- **THEN** führt der Server das Tool nicht aus und meldet dem Modell, dass es nicht verfügbar ist

#### Scenario: Schreibendes Tool wird nur vorgemerkt

- **WHEN** das Modell `create_client` aufruft
- **THEN** legt der Server keinen Kunden an, liefert die Aktion als `pendingActions`-Eintrag und meldet dem Modell, dass sie auf Bestätigung wartet

#### Scenario: Rechnung wird nur vorgemerkt

- **WHEN** das Modell `issue_invoice` aufruft
- **THEN** stellt der Server die Rechnung nicht aus und liefert die Aktion als `pendingActions`-Eintrag; erst die Bestätigung des Benutzers stellt sie aus

#### Scenario: Bestätigung führt die Aktion einmal aus

- **WHEN** derselbe Benutzer die ausstehende Aktion bestätigt
- **THEN** wird sie ausgeführt und protokolliert, und eine zweite Bestätigung mit derselben ID wird mit `404` abgelehnt

#### Scenario: Fremde oder abgelaufene Bestätigung

- **WHEN** ein anderer Benutzer oder Mandant die ID bestätigt oder die Gültigkeit abgelaufen ist
- **THEN** antwortet der Server mit `404` und führt nichts aus; der berechtigte Benutzer kann innerhalb der Frist weiterhin bestätigen

#### Scenario: Modell nicht erreichbar

- **WHEN** der LLM-Endpunkt mit einem Fehler antwortet, bevor ein Tool lief (auch nach einem abgelehnten oder nur vorgemerkten Aufruf)
- **THEN** beantwortet der regelbasierte Router die Anfrage

#### Scenario: Modell nicht erreichbar nach ausgeführtem Tool

- **WHEN** der LLM-Endpunkt ausfällt, nachdem bereits ein Tool lief
- **THEN** meldet der Assistent die ausgeführten Aktionen und startet keinen zweiten Versuch, damit nichts doppelt ausgeführt wird
