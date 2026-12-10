# planungsrhythmus Specification

## Purpose

TBD - created by archiving change planungsrhythmus-serien. Update Purpose after archive.

## Requirements

### Requirement: Wöchentliches Muster

Eine Serie SHALL wöchentlich laufen können: jede N. Woche, N von 1 bis 12, an einem oder mehreren Wochentagen von Montag bis Sonntag. Ab N = 2 MUST die Serie eine Startwoche haben; Besuche SHALL nur in der Startwoche und in jeder N. Woche danach entstehen, an jedem gewählten Wochentag. Ohne Angabe SHALL die Startwoche die Woche von „gültig ab“ sein. Eine Serie ohne Wochentag oder mit N außerhalb von 1 bis 12 MUST abgelehnt werden.

#### Scenario: Zwei Wochentage in einer Serie

- **WHEN** Nicole für Frau Meier eine wöchentliche Serie mit Petra montags und donnerstags 10:00–11:30 ab Montag, 4. Januar 2027 anlegt
- **THEN** entstehen Besuche am 4., 7., 11. und 14. Januar 2027, und der Dienstplan zeigt eine Serie mit „wöchentlich Mo, Do“

#### Scenario: Jede dritte Woche

- **WHEN** Nicole für Werner Müller eine Serie „jede 3. Woche, Mittwoch“ 09:00–11:00 mit Startwoche ab 4. Januar 2027 anlegt
- **THEN** entstehen Besuche am 6. und 27. Januar und am 17. Februar 2027, aber keine am 13. und 20. Januar, und die Serie trägt den Hinweis „jede 3. Woche Mi“

#### Scenario: Muster ohne Wochentag

- **WHEN** Nicole eine wöchentliche Serie speichern will, ohne einen Wochentag zu wählen, oder „jede 13. Woche“ wählt
- **THEN** lehnt Nahbar die Serie mit dem Hinweis „Bitte mindestens einen Wochentag wählen“ bzw. „Das Intervall muss zwischen 1 und 12 Wochen liegen“ ab

### Requirement: Tägliches Muster

Eine Serie SHALL täglich laufen können, in genau einer dieser Varianten: jeden Tag; jeden N. Tag mit N von 2 bis 31, gezählt ab „gültig ab“; jeden Werktag, das heißt Montag bis Freitag; nur Sonn- und Feiertage; Samstag, Sonntag und Feiertage. Feiertage MUST die gesetzlichen Feiertage in Nordrhein-Westfalen sein.

#### Scenario: Jeden dritten Tag

- **WHEN** Nicole für Werner Müller eine Serie „jeden 3. Tag“ 18:00–18:30 ab Montag, 4. Januar 2027 anlegt
- **THEN** entstehen Besuche am 4., 7., 10. und 13. Januar 2027, auch am Sonntag, dem 10. Januar, und die Serie trägt den Hinweis „jeden 3. Tag“

#### Scenario: Jeden Werktag

- **WHEN** Nicole für Frau Meier eine Serie „jeden Werktag“ 08:00–08:45 ab 4. Januar 2027 anlegt
- **THEN** entstehen in der Woche ab 4. Januar Besuche von Montag bis Freitag und keine am 9. und 10. Januar

#### Scenario: Nur Sonn- und Feiertage

- **WHEN** Nicole für Werner Müller eine Serie „nur Sonn- und Feiertage“ 11:00–12:00 ab 22. März 2027 anlegt
- **THEN** entstehen bis zum 4. April 2027 Besuche am 26. März (Karfreitag), 28. März, 29. März (Ostermontag) und 4. April und an keinem anderen Tag

#### Scenario: Wochenende und Feiertage

- **WHEN** Nicole für Frau Meier eine Serie „Samstag, Sonntag und Feiertage“ ab 3. Mai 2027 anlegt
- **THEN** entstehen in der Woche ab 3. Mai Besuche am 6. Mai (Christi Himmelfahrt), 8. und 9. Mai und an keinem Werktag sonst

### Requirement: Monatliches Muster

Eine Serie SHALL monatlich laufen können: am 1., 2., 3., 4. oder letzten gewählten Wochentag eines Monats. Ein Monat ohne einen solchen Tag, etwa ohne fünften Montag, kann nicht vorkommen, weil nur der 1. bis 4. und der letzte wählbar sind.

#### Scenario: Jeden ersten Montag

- **WHEN** Nicole für Werner Müller eine Serie „monatlich am 1. Montag“ 14:00–16:00 ab 1. Januar 2027 anlegt
- **THEN** entstehen Besuche am 4. Januar, 1. Februar, 1. März und 5. April 2027, und die Serie trägt den Hinweis „monatlich am 1. Mo“

#### Scenario: Letzter Freitag im Monat

- **WHEN** Nicole für Frau Meier eine Serie „monatlich am letzten Freitag“ ab 1. Januar 2027 anlegt
- **THEN** entstehen Besuche am 29. Januar, 26. Februar und 26. März 2027

### Requirement: Nicht an Feiertagen

Eine Serie mit wöchentlichem, monatlichem oder täglichem Muster SHALL die Option „Nicht an Feiertagen“ haben, außer bei „nur Sonn- und Feiertage“ und „Samstag, Sonntag und Feiertage“. Mit der Option MUST an einem gesetzlichen Feiertag in Nordrhein-Westfalen kein Besuch der Serie entstehen, und Nahbar MUST keinen Ersatztermin anlegen. Ein Besuch, der vor dem Setzen der Option schon einzeln verschoben, vertreten oder begonnen wurde, MUST bleiben.

#### Scenario: Ostermontag fällt aus

- **WHEN** Petra montags eine wöchentliche Serie bei Frau Meier mit „Nicht an Feiertagen“ hat
- **THEN** entsteht am 29. März 2027 (Ostermontag) kein Besuch, am 22. März und am 5. April 2027 je einer, und am 30. März entsteht kein Ersatz

#### Scenario: Feiertag im Monatsmuster

- **WHEN** die Serie „monatlich am letzten Freitag“ von Frau Meier „Nicht an Feiertagen“ trägt
- **THEN** entfällt der Besuch am 26. März 2027 (Karfreitag), und die Besuche am 26. Februar und 30. April 2027 bleiben

#### Scenario: Option bei Feiertagsmustern

- **WHEN** Nicole eine Serie „nur Sonn- und Feiertage“ mit „Nicht an Feiertagen“ speichern will
- **THEN** bietet der Dialog die Option nicht an, und die API lehnt die Kombination mit dem Hinweis „Dieses Muster schließt Feiertage ein“ ab

### Requirement: Planung mit Mustern

Wochenansicht, Konfliktprüfung, Abwesenheitskonflikte, Wochenstunden und Auslastung MUST bei jedem Muster nur die Tage zählen, an denen die Serie läuft. Zwei Serien derselben Betreuungskraft mit überschneidender Uhrzeit und Gültigkeit SHALL nur dann eine Doppelbelegung sein, wenn sie an mindestens einem gemeinsamen Tag laufen; die Meldung MUST den ersten gemeinsamen Tag nennen. Besuche jedes Musters MUST wie alle Besuche veröffentlicht, abgesagt, verschoben und vertreten werden können, und Kundenabwesenheiten SHALL sie aussetzen. Eine Doppelbesetzung MUST für beide Kräfte dasselbe Muster haben.

#### Scenario: Konflikt am gemeinsamen Tag

- **WHEN** Petra montags 10:00–11:00 eine wöchentliche Serie bei Frau Meier hat und Nicole für Petra ab 4. Januar 2027 eine Serie „jeden 3. Tag“ 10:00–11:00 bei Werner Müller anlegen will
- **THEN** lehnt Nahbar die Serie mit „Mitarbeiter:in hat bereits einen überschneidenden Einsatz“ ab und nennt Montag, 4. Januar 2027

#### Scenario: Abwechselnde Wochen ohne Konflikt

- **WHEN** Petra mittwochs 09:00–11:00 eine Serie „jede 2. Woche“ mit Startwoche ab 4. Januar 2027 hat und Nicole für sie mittwochs 09:00–11:00 eine Serie „jede 4. Woche“ mit Startwoche ab 11. Januar 2027 anlegt
- **THEN** speichert Nahbar die Serie ohne Konflikt

#### Scenario: Urlaub nur an Tagen der Serie

- **WHEN** Petra vom 6. bis 8. Januar 2027 Urlaub hat und Nicole für sie eine Serie „monatlich am 1. Montag“ ab 1. Januar 2027 anlegt
- **THEN** meldet Nahbar keinen Abwesenheitskonflikt, weil der 4. Januar vor dem Urlaub liegt

#### Scenario: Wochenstunden mit Werktagsmuster

- **WHEN** Petra eine Serie „jeden Werktag, nicht an Feiertagen“ über 60 Minuten hat und Nicole die Auslastung der Woche ab 29. März 2027 öffnet
- **THEN** rechnet die Auslastung Petra 4 Stunden an, weil der Ostermontag entfällt

#### Scenario: Doppelbesetzung mit täglichem Muster

- **WHEN** Nicole für Herrn Krause eine Serie „jeden Werktag“ 08:00–09:00 mit Petra und Sandra ab 4. Januar 2027 anlegt
- **THEN** stehen beide Kräfte an jedem Werktag beim Besuch, und eine Änderung des Musters gilt für beide

#### Scenario: Vertretung eines Besuchs im Muster

- **WHEN** Petra am 7. Januar 2027 krank ist und Nicole für den Besuch ihrer Serie „montags und donnerstags“ bei Frau Meier eine Vertretung übernimmt
- **THEN** übernimmt die Vertretung nur den Besuch am 7. Januar, und der Besuch am 11. Januar bleibt bei Petra

### Requirement: Muster ab einem Datum ändern

Das Muster MUST sich wie die übrigen Felder einer Serie bearbeiten lassen, auch ab einem Datum. Eine Serie, die ab einem Datum geteilt wird, MUST ihr Muster behalten, solange die Änderung es nicht ändert; bei „jeden N. Tag“ zählt N im neuen Teil ab dem Datum der Änderung. Künftige, nicht einzeln geänderte Besuche SHALL nach dem neuen Muster neu entstehen; einzeln verschobene, vertretene oder begonnene Besuche MUST bleiben.

#### Scenario: Von Werktagen auf drei Tage umstellen

- **WHEN** Nicole die Serie „jeden Werktag“ von Frau Meier ab Montag, 1. Februar 2027 auf „wöchentlich Mo, Mi, Fr“ ändert und der Besuch am 2. Februar schon einzeln verschoben war
- **THEN** entfallen ab dem 1. Februar die künftigen Besuche dienstags und donnerstags, der verschobene Besuch vom 2. Februar bleibt, und die Besuche im Januar bleiben unverändert

### Requirement: Muster in der Oberfläche

Der Serien-Dialog MUST das Muster mit den Arten Wöchentlich, Täglich und Monatlich anbieten und darunter nur die Felder der gewählten Art zeigen. Er MUST vor dem Speichern die nächsten fünf Termine nach dem Muster zeigen. Der Dienstplan MUST an jeder Serie einen Kurztext des Musters zeigen: „wöchentlich Mo, Do“, „alle 14 Tage“ für jede 2. Woche, „jede 3. Woche Mi“, „täglich“, „jeden 3. Tag“, „werktags“, „sonn- und feiertags“, „Sa, So und feiertags“, „monatlich am 1. Mo“ oder „monatlich am letzten Fr“, mit dem Zusatz „ohne Feiertage“, wenn die Option gesetzt ist. Der Dialog MUST bei 320 px und 1280 px bedienbar sein.

#### Scenario: Vorschau der nächsten Termine

- **WHEN** Nicole im Serien-Dialog „Täglich“, „jeden Werktag“ und „Nicht an Feiertagen“ ab 25. März 2027 wählt
- **THEN** zeigt der Dialog als nächste Termine den 25. März, 30. März, 31. März, 1. April und 2. April 2027

#### Scenario: Kurztext im Dienstplan

- **WHEN** Nicole die Woche ab 29. März 2027 öffnet, in der Frau Meier eine Serie „wöchentlich Mo“ mit „Nicht an Feiertagen“ hat
- **THEN** steht an der Serie „wöchentlich Mo, ohne Feiertage“, und am Ostermontag steht kein Besuch
