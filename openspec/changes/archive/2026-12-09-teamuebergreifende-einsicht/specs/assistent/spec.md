# Spec Delta

## MODIFIED Requirements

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
