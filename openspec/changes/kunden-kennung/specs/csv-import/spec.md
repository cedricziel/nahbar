## ADDED Requirements

### Requirement: Kennung beim Kunden-Import

Das System SHALL beim Kunden-Import das Feld „Kennung“ anbieten und die Spalten „Kennung“ und „Kundenkennung“ als Zuordnung vorschlagen. Eine Spalte „Kundennummer“ gehört zur Kundennummer (Capability `kundennummer`), nicht zur Kennung. Für die Kennung MUST dieselbe Längenregel wie bei der Eingabe von Hand gelten. Eine leere Zelle MUST einen Kunden ohne Kennung ergeben.

#### Scenario: Kennung importieren

- **WHEN** Matthias eine Kundendatei importiert, deren Spalte „Kundenkennung“ bei Frau Meier „K-0017“ nennt und bei Herrn Krause leer ist
- **THEN** hat Frau Meier die Kennung „K-0017“ und Herr Krause keine

#### Scenario: Kennung im Import zu lang

- **WHEN** eine Zeile der Datei eine Kennung mit 101 Zeichen nennt
- **THEN** meldet die Vorschau die Zeile mit der Spalte und dem Grund „Die Kennung darf höchstens 100 Zeichen lang sein“, und es entsteht kein Kunde der Datei
