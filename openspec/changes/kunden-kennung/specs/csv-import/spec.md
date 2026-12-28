## ADDED Requirements

### Requirement: Kennung beim Kunden-Import

Das System SHALL beim Kunden-Import das Feld „Kennung“ anbieten und Spalten wie „Kennung“, „Kundennummer“, „Kunden-Nr.“ und „Kundenkennung“ als Zuordnung vorschlagen. Für die Kennung MUST dieselbe Längenregel wie bei der Eingabe von Hand gelten. Eine leere Zelle MUST einen Kunden ohne Kennung ergeben.

#### Scenario: Kennung importieren

- **WHEN** Matthias eine Kundendatei importiert, deren Spalte „Kundennummer“ bei Frau Meier „K-0017“ nennt und bei Herrn Krause leer ist
- **THEN** hat Frau Meier die Kennung „K-0017“ und Herr Krause keine

#### Scenario: Kennung im Import zu lang

- **WHEN** eine Zeile der Datei eine Kennung mit 101 Zeichen nennt
- **THEN** meldet die Vorschau die Zeile mit der Spalte und dem Grund „Die Kennung darf höchstens 100 Zeichen lang sein“, und es entsteht kein Kunde der Datei
