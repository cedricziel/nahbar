# Spec Delta

## ADDED Requirements

### Requirement: Kostenträger beim Kunden-Import

Das System SHALL beim Kunden-Import das Feld Kostenträger anbieten, das der Spalte „Krankenkasse“ oder „Kostenträger“ zugeordnet vorgeschlagen wird. Das System MUST den Namen einem aktiven Kostenträger des Mandanten zuordnen und ihn als Kostenträger des Kunden speichern. Die Zuordnung MUST Groß- und Kleinschreibung, Leerzeichen, Bindestriche und Umlautschreibung übergehen und MUST nicht unscharf raten. Nennt eine Zeile einen Kostenträger, den es im Mandanten nicht gibt, MUST das System die Zeile mit dem Grund „Kostenträger nicht gefunden“ melden, bei zwei gleich benannten Kostenträgern mit „Kostenträger nicht eindeutig“. Das System MUST beim Import keinen Kostenträger anlegen. Die Einträge „Privatversichert“, „Selbstzahler“ und eine leere Zelle MUST einen Selbstzahler ohne Kostenträger ergeben. Die Abrechnungsart des importierten Kunden MUST `private` bleiben.

#### Scenario: Kostenträger wird zugeordnet

- **Story:** S19 AK1
- **WHEN** Matthias eine Kundendatei importiert, deren Spalte „Krankenkasse“ „techniker krankenkasse“ und „DAK Gesundheit“ nennt und die Kostenträger „Techniker Krankenkasse“ und „DAK-Gesundheit“ im Mandanten angelegt sind
- **THEN** zeigt die Vorschau den Kostenträger je Zeile, und die importierten Kunden haben diese Kostenträger

#### Scenario: Privatversichert ist Selbstzahler

- **Story:** S19 AK1
- **WHEN** die Krankenkasse einer Zeile „Privatversichert“ lautet oder leer ist
- **THEN** hat der importierte Kunde keinen Kostenträger und die Abrechnungsart Selbstzahler, und es entsteht kein Kostenträger „Privatversichert“

#### Scenario: Unbekannter Kostenträger

- **Story:** S19 AK4
- **WHEN** Zeile 2 der Datei einen Kostenträger nennt, den es im Mandanten nicht gibt, etwa „TK“
- **THEN** meldet das System Zeile 2 mit der Spalte Krankenkasse und dem Grund „Kostenträger nicht gefunden“, es entsteht kein Kunde der Datei und kein Kostenträger
