# Spec Delta

## Purpose

Eine Rechnung an den Kostenträger, die das verfügbare Budget übersteigt, in den gedeckten Teil und eine Privatrechnung aufteilen.

## ADDED Requirements

### Requirement: Aufteilung beim Ausstellen

Das System SHALL bei einer Budgetüberschreitung mit `splitBudget` die Kassenrechnung über den gedeckten Betrag ausstellen, mit einer negativen Position über den nicht gedeckten Teil, und über diesen Teil eine verknüpfte Privatrechnung an die versicherte Person ausstellen. Beides MUST in einer Transaktion geschehen und im Audit-Log stehen. Ohne Überschreitung MUST die Rechnung unverändert ausgestellt werden.

#### Scenario: Überschreitung aufteilen

- **WHEN** eine Rechnung an die Kasse über 300,00 € ausgestellt wird, von der das Konto 262,00 € deckt, und das Büro die Aufteilung wählt
- **THEN** ist die Kassenrechnung über 262,00 € ausgestellt und eine verknüpfte Privatrechnung über 38,00 € ausgestellt
- **AND** das Jahreskonto zählt 262,00 € als Verbrauch

#### Scenario: Nichts gedeckt

- **WHEN** das Konto in den Leistungsmonaten nichts deckt und die Aufteilung gewählt wird
- **THEN** antwortet das System mit `409` und einer deutschen Meldung und stellt nichts aus

#### Scenario: Aufteilung und Freigabe zugleich

- **WHEN** eine Anfrage `splitBudget` und `overrideBudget` zugleich setzt
- **THEN** antwortet das System mit `400` und einer deutschen Meldung

### Requirement: Gedeckter Betrag

Das System SHALL als gedeckten Betrag den größten Betrag nennen, der nach Verteilung auf die Einsätze der Rechnung in deren Leistungsmonaten vollständig gedeckt ist. Die Antwort `budget_exceeded` MUST diesen Betrag enthalten.

#### Scenario: Rechnung über zwei Monate

- **WHEN** eine Rechnung je 100,00 € im Januar und Februar enthält und nur im Februar 150,00 € verfügbar sind
- **THEN** nennt das System einen gedeckten Betrag, bei dem kein Monat ungedeckt bleibt

### Requirement: Aufteilung in der App

Der Dialog bei Budgetüberschreitung SHALL drei Wege anbieten: aufteilen (gedeckter Teil an die Kasse, Rest privat), mit Begründung vollständig an die Kasse ausstellen, oder abbrechen. Deckt das Konto nichts, MUST die Aufteilung fehlen. Der Dialog MUST bei 320 px und 1280 px bedienbar sein.

#### Scenario: Aufteilen in der App

- **WHEN** das Büro im Dialog „Aufteilen“ wählt
- **THEN** stellt die App die Rechnung mit Aufteilung aus und meldet beide Rechnungsnummern
