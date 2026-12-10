# vierzehntaegige-serien Specification

## Purpose

Serien im Dienstplan laufen wöchentlich oder 14-tägig, damit Kunden mit Betreuung alle zwei Wochen ohne einzelne Absagen geplant werden.

## Requirements

### Requirement: Rhythmus einer Serie

Jede Serie MUST einen Rhythmus haben: eines der Muster aus `planungsrhythmus` (wöchentlich jede N. Woche an einem oder mehreren Wochentagen, täglich oder monatlich). „Wöchentlich“ bedeutet jede Woche, „14-tägig“ jede 2. Woche an einem Wochentag. Bestehende und importierte Serien SHALL wöchentlich oder 14-tägig an ihrem einen Wochentag sein, so wie vor der Änderung. Eine 14-tägige Serie MUST eine Startwoche haben; Besuche SHALL nur in der Startwoche und in jeder zweiten Woche danach entstehen, am Wochentag der Serie. Ohne Angabe SHALL die Startwoche die Woche sein, in der die Serie gilt. Der Dienstplan MUST den Rhythmus an der Serie anzeigen.

#### Scenario: 14-tägige Serie anlegen

- **WHEN** Nicole für Werner Müller eine 14-tägige Serie mit Petra dienstags 09:00–12:00 ab Montag, 4. Januar 2027 anlegt
- **THEN** entstehen Besuche am 5. und 19. Januar und am 2. Februar 2027, aber keine am 12. und 26. Januar, und die Serie trägt den Hinweis „alle 14 Tage“

#### Scenario: Startwoche bestimmt die Wochen

- **WHEN** Nicole eine 14-tägige Serie ab dem 4. Januar 2027 mit der Startwoche ab 11. Januar 2027 anlegt
- **THEN** liegt der erste Besuch am 12. Januar 2027 und danach jede zweite Woche, und die Woche ab 4. Januar bleibt für diese Serie leer

#### Scenario: Wochenansicht in der freien Woche

- **WHEN** Nicole die Woche ab 11. Januar 2027 öffnet, in der die 14-tägige Serie von Werner Müller nicht läuft
- **THEN** zeigt der Dienstplan für Werner Müller dienstags keinen Einsatz, und in der Woche ab 18. Januar steht er wieder dort

#### Scenario: Bestehende Serien bleiben wöchentlich

- **WHEN** die Änderung eingespielt wird und Nicole die Serie von Frau Meier öffnet, die vorher bestand
- **THEN** ist die Serie wöchentlich, und ihre Besuche liegen unverändert in jeder Woche

#### Scenario: Bestehende 14-tägige Serie bleibt jede 2. Woche

- **WHEN** die Änderung `planungsrhythmus-serien` eingespielt wird und Nicole die 14-tägige Serie von Werner Müller öffnet, die dienstags mit Startwoche ab 4. Januar 2027 läuft
- **THEN** zeigt der Dialog „Wöchentlich, jede 2. Woche, Dienstag“ mit derselben Startwoche, und die Besuche liegen unverändert am 5. und 19. Januar 2027

### Requirement: 14-tägige Serien bearbeiten

Rhythmus und Startwoche MUST sich wie die übrigen Felder einer Serie bearbeiten lassen, auch ab einem Datum. Eine Serie, die ab einem Datum geteilt wird, MUST Rhythmus und Startwoche behalten, solange die Änderung sie nicht ändert. Künftige, nicht einzeln geänderte Besuche SHALL nach dem neuen Rhythmus neu entstehen; einzeln verschobene, vertretene oder begonnene Besuche MUST bleiben.

#### Scenario: Serie ab einem Datum ändern

- **WHEN** Nicole die 14-tägige Serie von Werner Müller ab Montag, 18. Januar 2027 auf 10:00–13:00 ändert
- **THEN** liegt der Besuch am 19. Januar um 10:00 und der nächste am 2. Februar, die Wochen bleiben also dieselben, und der Besuch am 5. Januar bleibt um 09:00

#### Scenario: Von wöchentlich auf 14-tägig umstellen

- **WHEN** Nicole die wöchentliche Serie von Frau Meier ab dem 4. Januar 2027 auf 14-tägig mit Startwoche ab 4. Januar umstellt
- **THEN** entfallen die künftigen Besuche am 12. und 26. Januar, die Besuche am 5. und 19. Januar bleiben, und ein am 12. Januar bereits einzeln verschobener Besuch bleibt bestehen

### Requirement: Konflikte bei 14-tägigen Serien

Die Konfliktprüfung MUST nur die Tage zählen, an denen eine Serie läuft. Zwei 14-tägige Serien derselben Betreuungskraft am selben Wochentag zur selben Zeit SHALL keine Doppelbelegung sein, wenn sie in verschiedenen Wochen laufen. Abwesenheiten MUST nur dann Konflikte sein, wenn ein Tag der Serie hineinfällt. Die Wochenstunden MUST eine 14-tägige Serie nur in den Wochen zählen, in denen sie läuft.

#### Scenario: Abwechselnde Serien ohne Doppelbelegung

- **WHEN** Petra dienstags 09:00–12:00 eine 14-tägige Serie bei Werner Müller mit Startwoche ab 4. Januar 2027 hat und Nicole für Petra dienstags 09:00–11:00 eine 14-tägige Serie bei Hans Becker mit Startwoche ab 11. Januar 2027 anlegt
- **THEN** speichert Nahbar die Serie ohne Konflikt

#### Scenario: Doppelbelegung in derselben Woche

- **WHEN** Nicole für Petra dieselbe Serie bei Hans Becker mit Startwoche ab 4. Januar 2027 anlegt
- **THEN** lehnt Nahbar sie mit dem Konflikt „Mitarbeiter:in hat bereits einen überschneidenden Einsatz“ ab

#### Scenario: Urlaub in der freien Woche

- **WHEN** Petra vom 11. bis 15. Januar 2027 Urlaub hat und Nicole für sie eine 14-tägige Serie dienstags mit Startwoche ab 4. Januar 2027 anlegt
- **THEN** meldet Nahbar keinen Abwesenheitskonflikt, weil die Serie in dieser Woche nicht läuft

### Requirement: Veröffentlichung und Vertretung bei 14-tägigen Serien

Besuche einer 14-tägigen Serie MUST wie alle Besuche veröffentlicht, abgesagt, verschoben und vertreten werden können. Kundenabwesenheiten SHALL ihre Besuche aussetzen wie bei wöchentlichen Serien.

#### Scenario: Plan mit 14-tägiger Serie veröffentlichen

- **WHEN** Nicole die Woche ab 4. Januar 2027 veröffentlicht, in der die 14-tägige Serie von Werner Müller läuft
- **THEN** sieht Petra den Besuch am 5. Januar in der App, und nach der Veröffentlichung der Woche ab 11. Januar sieht sie für Werner Müller keinen Besuch

#### Scenario: Vertretung für einen 14-tägigen Besuch

- **WHEN** Petra am 19. Januar 2027 krank ist und Nicole für den Besuch bei Werner Müller eine Vertretung aus den Vorschlägen übernimmt
- **THEN** übernimmt die Vertretung nur den Besuch am 19. Januar, und der Besuch am 2. Februar bleibt bei Petra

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
