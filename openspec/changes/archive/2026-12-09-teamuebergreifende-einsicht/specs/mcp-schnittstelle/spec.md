# Spec Delta

## MODIFIED Requirements

### Requirement: Lesende Tools für Zeiträume, Abrechnungen, Abwesenheiten und Kunden

Der MCP-Server SHALL lesende Tools anbieten, die die Zugriffsregeln der gleichnamigen REST-Listen übernehmen: Feldkräfte sehen ausschließlich ihre eigenen Datensätze, Teamleitungen Einsätze und Abwesenheiten aller Teams, Fahrten und Fahrtkostenabrechnungen aber nur die ihres Teams, `client` nur die des eigenen Kunden. `list_visits` MUST einen Zeitraum aus `from` und `to` (JJJJ-MM-TT, Standard heute, höchstens 31 Tage) sowie Mitarbeiter:in und Kunde per Name oder ID als Filter entgegennehmen; `list_today_visits` MUST erhalten bleiben. `list_trips` MUST einen optionalen `month` (JJJJ-MM, Standard der laufende Monat) annehmen. `list_travel_statements` MUST Abrechnungen mit ID nach `month` und `status` filtern, damit deren ID als `statementId` für `approve_travel_statement` dient. `list_absences` MUST Anträge aller Status nach `status`, Zeitraum (höchstens 366 Tage) und Mitarbeiter:in filtern, `absence_balance` Anspruch, Übertrag, genehmigte und beantragte Tage sowie Resturlaub eines Jahres liefern. Für `client` MUST `list_my_invoices` die eigenen Rechnungen ohne Entwürfe und `list_my_visits` die eigenen veröffentlichten Einsätze mit dem Vornamen der Betreuungskraft liefern, ohne Zeitraum für die nächsten 30 Tage. Ein ungültiges Datum, ein Zeitraum mit Ende vor Beginn oder über der Obergrenze und ein unbekannter Status MUST als `isError: true` zurückkommen. Eine Feldkraft MUST mit fremder `employeeId` weiterhin nur die eigenen Daten erhalten. Eine Teamleitung MUST Mitarbeitende anderer Teams in `list_visits`, `list_absences` und `absence_balance` finden, in `list_trips` und `list_travel_statements` nicht.

#### Scenario: Einsätze einer Woche

- **WHEN** `office` `list_visits` mit `from` und `to` aus einer Woche aufruft
- **THEN** enthält die Antwort die Einsätze aller Mitarbeitenden in diesem Zeitraum samt `id`, `clientId` und `employeeId`

#### Scenario: Zeitraum zu lang

- **WHEN** `list_visits` mit einem Zeitraum von mehr als 31 Tagen aufgerufen wird
- **THEN** antwortet das Tool mit `isError: true` und nennt die Obergrenze

#### Scenario: Feldkraft sieht nur eigene Einsätze

- **WHEN** eine Feldkraft `list_visits` mit der `employeeId` einer Kollegin aufruft
- **THEN** enthält die Antwort ausschließlich ihre eigenen veröffentlichten Einsätze

#### Scenario: Teamleitung und fremdes Team

- **WHEN** Nicole als Teamleitung von Team Nord `list_visits`, `list_absences` und `absence_balance` mit dem Namen von Sandra aus Team Süd und danach `list_travel_statements` aufruft
- **THEN** liefern die ersten drei Tools Sandras Einsätze, Anträge und Urlaubskonto, und `list_travel_statements` zeigt nur Abrechnungen von Team Nord

#### Scenario: Abrechnung finden und genehmigen

- **WHEN** `office` `list_travel_statements` mit `status` `submitted` aufruft und die zurückgegebene `id` als `statementId` an `approve_travel_statement` übergibt
- **THEN** wird genau diese Abrechnung genehmigt

#### Scenario: Urlaubskonto

- **WHEN** eine Feldkraft `absence_balance` ohne Angaben aufruft
- **THEN** enthält die Antwort ihr eigenes Konto mit `entitlement`, `carryover`, `approved`, `pending`, `remaining` und `available`

#### Scenario: Kunde sieht nur Eigenes

- **WHEN** ein Kunde `list_my_invoices` oder `list_my_visits` aufruft
- **THEN** enthält die Antwort nur Rechnungen ohne Entwürfe und veröffentlichte Einsätze des eigenen Kunden, die Betreuungskraft nur mit Vornamen
