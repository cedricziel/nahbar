# Spec Delta

## ADDED Requirements

### Requirement: 14-tägige Serien importieren

Der Serienimport SHALL die Felder „Besuchsrhythmus“ und „Startwoche“ anbieten und Spalten mit diesen Namen oder den Aliassen „Rhythmus“, „Turnus“, „Häufigkeit“ bzw. „Erste Woche“, „Ab Woche“ von selbst zuordnen. Der Rhythmus MUST in denselben Schreibweisen erkannt werden wie beim Import des Betreuungsbedarfs. Ein Rhythmus mit einem Besuch je Woche MUST eine wöchentliche, ein 14-täglicher Rhythmus eine 14-tägige Serie ergeben; eine leere Zelle MUST eine wöchentliche Serie ergeben. Ein Rhythmus mit mehr als einem Besuch je Woche MUST ein Fehler der Zeile sein, weil eine Zeile eine Serie an einem Wochentag beschreibt. Die Startwoche MUST ein Datum sein und für den Montag seiner Woche stehen; fehlt sie bei einer 14-tägigen Serie, MUST die Woche von „gültig ab“ gelten. Bei einer wöchentlichen Serie MUST die Startwoche ohne Wirkung bleiben. Die Prüfung auf Überschneidungen innerhalb der Datei und die Konfliktprüfung MUST den Rhythmus wie beim Anlegen von Hand berücksichtigen. Wie bisher MUST der Import bei einem Fehler nichts anlegen.

#### Scenario: 14-tägige Serien importieren

- **WHEN** Matthias einen Einsatzplan mit den Spalten „Besuchsrhythmus“ und „Startwoche“ importiert, in dem Werner Müller dienstags 09:00–12:00 bei Petra „14-tägig“ ab „gültig ab“ 4. Januar 2027 mit Startwoche 11. Januar 2027 steht
- **THEN** ordnet die Vorschau beide Spalten von selbst zu, und der Dienstplan zeigt die Serie am 12. und 26. Januar 2027 mit „alle 14 Tage“, aber nicht am 5. und 19. Januar

#### Scenario: Schreibweisen im Serienimport

- **WHEN** Matthias einen Einsatzplan importiert, dessen Zeilen „wöchentlich“, „1x wöchentlich“, „alle 14 Tage“, „Vierzehntägig“ und „zweiwöchentlich“ als Rhythmus tragen
- **THEN** sind die ersten beiden Serien wöchentlich und die übrigen drei 14-tägig

#### Scenario: Startwoche aus einem beliebigen Tag

- **WHEN** eine 14-tägige Zeile die Startwoche „14.01.2027“, einen Donnerstag, trägt
- **THEN** hat die Serie die Startwoche ab Montag, dem 11. Januar 2027

#### Scenario: Startwoche fehlt

- **WHEN** eine 14-tägige Zeile mit „gültig ab“ 6. Januar 2027 keine Startwoche trägt
- **THEN** hat die Serie die Startwoche ab Montag, dem 4. Januar 2027

#### Scenario: Leerer Rhythmus bleibt wöchentlich

- **WHEN** Matthias einen Einsatzplan ohne Spalte „Besuchsrhythmus“ oder mit leeren Rhythmuszellen importiert
- **THEN** sind alle Serien wöchentlich wie bisher, auch Zeilen mit einer Startwoche

#### Scenario: Mehrere Besuche in einer Serienzeile

- **WHEN** Zeile 3 des Einsatzplans den Rhythmus „wöchentlich 2x“ trägt
- **THEN** meldet die Vorschau für Zeile 3 in der Spalte „Besuchsrhythmus“ den Fehler „Eine Serie läuft an einem Wochentag; bitte je Wochentag eine Zeile anlegen“, und der Import legt keine Serie an

#### Scenario: Unbekannter Rhythmus im Serienimport

- **WHEN** Zeile 4 des Einsatzplans den Rhythmus „monatlich“ trägt
- **THEN** meldet die Vorschau für Zeile 4 in der Spalte „Besuchsrhythmus“ den Fehler „Unbekannter Besuchsrhythmus „monatlich““, und der Import legt keine Serie an

#### Scenario: Abwechselnde Serien in einer Datei

- **WHEN** der Einsatzplan für Petra montags 10:00–11:30 eine 14-tägige Serie bei Werner Müller mit Startwoche 4. Januar 2027 und eine 14-tägige Serie bei Hans Becker mit Startwoche 11. Januar 2027 enthält
- **THEN** meldet die Vorschau keinen Konflikt, und der Import legt beide Serien an

#### Scenario: Überschneidung in derselben Woche

- **WHEN** der Einsatzplan für Petra montags 10:00–11:30 eine wöchentliche Serie und eine 14-tägige Serie zur selben Zeit enthält
- **THEN** meldet die Vorschau für die zweite Zeile „Mitarbeiter:in hat bereits einen überschneidenden Einsatz in der Datei“, und der Import legt nichts an
