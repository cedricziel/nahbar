## ADDED Requirements

### Requirement: Anfahrtspauschale als Vorgabe im Katalog

Jeder Mandant SHALL die Leistung „Anfahrtspauschale“ mit dem Kürzel „AF“, der Abrechnungsart „pauschal je Einsatz“, dem Preis 5,00 € und der Kategorie Entlastung im Katalog haben. Ein neu angelegter Mandant MUST sie beim Anlegen bekommen, ein bestehender Mandant MUST sie einmalig bekommen. Die Vorgabe MUST keiner Leistung als Zusatzleistung zugeordnet sein. Ein Mandant, der schon eine Leistung mit dem Kürzel „AF“ oder eine pauschale Leistung „Anfahrtspauschale“ hat, MUST keinen zweiten Eintrag bekommen, und sein Preis MUST unverändert bleiben.

#### Scenario: Neuer Mandant hat die Anfahrtspauschale

- **WHEN** der Betrieb einen neuen Mandanten anlegt und sich dessen Büro-Zugang anmeldet
- **THEN** zeigt der Katalog „Anfahrtspauschale“ mit „5,00 € je Einsatz“, und keine Leistung trägt den Hinweis „+ Anfahrtspauschale je Einsatz“

#### Scenario: Bestehende eigene Pauschale bleibt

- **WHEN** ein Mandant vor dem Update schon eine pauschale Leistung „Anfahrtspauschale“ zu 6,00 € hatte
- **THEN** hat er nach dem Update genau eine „Anfahrtspauschale“, und sie kostet weiter 6,00 €

### Requirement: Pauschaler Preis im Katalogdialog

Wählt das Büro im Katalogdialog für eine neue Leistung „pauschal je Einsatz“, ohne den vorgeschlagenen Preis geändert zu haben, MUST der Dialog 5,00 € als Preis vorschlagen. Ein selbst eingegebener Preis und der Preis einer bestehenden Leistung MUST NOT überschrieben werden.

#### Scenario: Dialog schlägt 5,00 € vor

- **WHEN** Matthias im Katalog „Neue Leistung“ öffnet und die Abrechnungsart „pauschal je Einsatz“ wählt
- **THEN** steht im Feld „Preis“ „5,00“

#### Scenario: Eigener Preis bleibt

- **WHEN** Matthias in „Neue Leistung“ zuerst 7,50 als Preis eingibt und dann „pauschal je Einsatz“ wählt
- **THEN** steht im Feld „Preis“ weiter „7,50“

### Requirement: Anfahrtspauschale in den Demodaten

Die Demomandanten MUST die Anfahrtspauschale zu 5,00 € als Zusatzleistung der Leistung „Einzelbetreuung“ haben, damit Rechnungen an die Pflegekasse und das Budgetkonto sie zeigen. Andere Demoleistungen MUST ohne Zusatzleistung bleiben.

#### Scenario: Demorechnung an die Pflegekasse mit Anfahrt

- **WHEN** Nicole im Demomandanten für eine Kundin mit Abtretung an die Pflegekasse vier abgeschlossene Einsätze „Einzelbetreuung“ zu je 60 Minuten im März abrechnet
- **THEN** enthält die Rechnung an die Pflegekasse die Position „Anfahrtspauschale“ mit Anzahl 4 und 20,00 €, und das Budgetkonto der Kundin zählt diese 20,00 € zum Entlastungsbetrag nach § 45b
