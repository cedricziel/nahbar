# tagespruefung-zeitstrahl Specification

## Purpose

Nicole sieht in der Tagesprüfung je Betreuungskraft auf einen Blick, wie der Tag geplant war und wie er verlief, und vergleicht Plan und Ist je Einsatz in einer Tabelle.

## Requirements

### Requirement: Ansicht Zeitstrahl

Die Tagesprüfung SHALL zwischen den Ansichten „Liste“ und „Zeitstrahl“ umschalten lassen; Vorgabe MUST „Liste“ sein. Die gewählte Ansicht MUST im Pfad stehen (`view=zeitstrahl`) und beim Wechsel des Tages erhalten bleiben. Der Zeitstrahl MUST dieselben Einsätze zeigen wie die Liste, also nur Einsätze im Umfang der angemeldeten Person.

#### Scenario: Zeitstrahl öffnen

- **WHEN** Nicole in der Tagesprüfung für den 12. Januar 2027 „Zeitstrahl“ wählt
- **THEN** steht `/day-review?date=2027-01-12&view=zeitstrahl` im Pfad, und nach „Vortag“ zeigt die Seite den 11. Januar 2027 weiter als Zeitstrahl

#### Scenario: Direktlink auf den Zeitstrahl

- **WHEN** Nicole `/day-review?date=2027-01-12&view=zeitstrahl` öffnet
- **THEN** zeigt die Tagesprüfung den 12. Januar 2027 als Zeitstrahl mit den Einsätzen ihres Teams und ohne Einsätze anderer Teams

### Requirement: Zeile je Betreuungskraft

Der Zeitstrahl MUST je Betreuungskraft mit mindestens einem Einsatz oder einem erfassten Arbeitstag an diesem Tag eine Zeile zeigen, alphabetisch nach Nachname. Alle Zeilen MUST eine gemeinsame Stundenachse haben, die von 06:00 bis 20:00 Uhr reicht und auf volle Stunden erweitert wird, wenn ein Balken früher beginnt oder später endet. Jede Zeile MUST drei Spuren zeigen:

- **Arbeitstag:** den geplanten Arbeitstag vom ersten geplanten Beginn bis zum letzten geplanten Ende ihrer nicht abgesagten Einsätze und, sofern erfasst, den tatsächlichen Arbeitstag aus `arbeitszeit` als zweiten Balken;
- **Soll:** je geplantem Einsatz einen Balken von geplantem Beginn bis geplantem Ende mit dem Kundennamen;
- **Ist:** je Einsatz mit tatsächlichem Beginn einen Balken von tatsächlichem Beginn bis tatsächlichem Ende.

Ein Ist-Balken eines Einsatzes, dessen tatsächliche Dauer um mehr als 30 Minuten von der geplanten abweicht, MUST wie in der Liste als abweichend hervorgehoben sein. Ein Tipp auf einen Balken MUST den Einsatz mit Plan, Ist, Kommentar und den Aktionen „Freigeben“ und „Zeiten korrigieren“ öffnen, soweit die Tagesprüfung sie für diesen Einsatz anbietet.

#### Scenario: Petras Tag

- **GIVEN** Petra hatte am 12. Januar 2027 Einsätze bei Frau Meier geplant 09:00–10:00, tatsächlich 09:05–10:10, und bei Herrn Krause geplant 11:00–12:30, tatsächlich 11:00–13:15, und hat ihren Arbeitstag von 08:40 bis 13:30 erfasst
- **WHEN** Nicole den 12. Januar 2027 als Zeitstrahl öffnet
- **THEN** zeigt Petras Zeile einen geplanten Arbeitstag 09:00–12:30, einen tatsächlichen Arbeitstag 08:40–13:30, Soll-Balken 09:00–10:00 „Frau Meier“ und 11:00–12:30 „Herr Krause“, Ist-Balken 09:05–10:10 und 11:00–13:15, und nur der Ist-Balken bei Herrn Krause ist als abweichend hervorgehoben

#### Scenario: Ohne erfassten Arbeitstag

- **GIVEN** Sandra hat am 12. Januar 2027 einen Einsatz, aber keinen Arbeitstag erfasst
- **WHEN** Nicole den Zeitstrahl öffnet
- **THEN** zeigt Sandras Spur „Arbeitstag“ nur den geplanten Arbeitstag

#### Scenario: Frühe Einsätze erweitern die Achse

- **GIVEN** ein Einsatz am 12. Januar 2027 beginnt um 05:30
- **WHEN** Nicole den Zeitstrahl öffnet
- **THEN** beginnt die Stundenachse aller Zeilen um 05:00

#### Scenario: Balken antippen

- **WHEN** Nicole im Zeitstrahl auf den Ist-Balken bei Herrn Krause tippt und „Freigeben“ wählt
- **THEN** ist der Einsatz `geprüft` mit Nicole und dem Zeitpunkt, und der Balken trägt das Kennzeichen „Geprüft“

### Requirement: Sonderfälle im Zeitstrahl

Der Zeitstrahl MUST diese Fälle so zeigen:

- **Fehlender Check-out:** Der Ist-Balken MUST vom tatsächlichen Beginn bis zum geplanten Ende reichen, offen gezeichnet und mit „Ist offen“ beschriftet sein.
- **Abgesagt oder nicht stattgefunden:** Der Soll-Balken MUST ausgegraut mit „Abgesagt“ oder „Nicht stattgefunden“ erscheinen; ein Ist-Balken MUST fehlen. Diese Einsätze MUST nicht in den geplanten Arbeitstag zählen.
- **Doppelbesetzung:** Jede der beiden Kräfte MUST den Einsatz in ihrer eigenen Zeile haben, mit dem Kennzeichen „2 Kräfte“ und dem Vornamen der anderen Kraft.
- **Keine Einsätze:** Gibt es an dem Tag im Umfang keine Einsätze und keine Arbeitstage, MUST die Seite wie die Liste „Keine Einsätze“ zeigen.

#### Scenario: Check-out vergessen

- **GIVEN** Petra hat bei Frau Meier um 09:05 eingecheckt, geplant bis 10:00, und nicht ausgecheckt
- **WHEN** Nicole den Zeitstrahl öffnet
- **THEN** reicht Petras Ist-Balken offen von 09:05 bis 10:00 und trägt „Ist offen“

#### Scenario: Abgesagter Einsatz

- **GIVEN** Frau Meier hat ihren Einsatz um 14:00 abgesagt, Petras übrige Einsätze enden um 12:30
- **WHEN** Nicole den Zeitstrahl öffnet
- **THEN** steht der Soll-Balken um 14:00 ausgegraut mit „Abgesagt“ ohne Ist-Balken, und Petras geplanter Arbeitstag endet um 12:30

#### Scenario: Doppelbesetzung im Zeitstrahl

- **GIVEN** Petra und Sandra waren am 12. Januar 2027 von 10:00 bis 12:00 gemeinsam bei Herrn Krause
- **WHEN** Nicole den Zeitstrahl öffnet
- **THEN** steht der Einsatz in Petras Zeile mit „2 Kräfte · Sandra“ und in Sandras Zeile mit „2 Kräfte · Petra“

#### Scenario: Tag ohne Einsätze

- **WHEN** Nicole einen Sonntag ohne Einsätze und ohne Arbeitstage als Zeitstrahl öffnet
- **THEN** zeigt die Seite „Keine Einsätze“

### Requirement: Tabelle Soll und Ist

Unter dem Zeitstrahl MUST eine Tabelle je Einsatz die Spalten Betreuungskraft, Kunde, Soll Beginn, Soll Ende, Soll Dauer, Ist Beginn, Ist Ende, Ist Dauer, km und Abweichung (Minuten, mit Vorzeichen, Ist-Dauer minus Soll-Dauer) zeigen. Die Tabelle MUST nach Betreuungskraft und Soll Beginn vorsortiert sein und sich nach jeder Spalte sortieren lassen. km MUST die Summe der erfassten Fahrten mit Verweis auf diesen Einsatz sein, mit einer Nachkommastelle, und leer bleiben, wenn keine erfasst ist. Bei fehlendem Check-out MUST Ist Ende „offen“ zeigen und Ist Dauer und Abweichung leer bleiben; bei abgesagten und nicht stattgefundenen Einsätzen MUST die Ist-Spalten „–“ und die Abweichung leer zeigen. Abweichungen über 30 Minuten MUST hervorgehoben sein. Eine Summenzeile MUST über die gefilterten Zeilen die Zahl der Einsätze, Soll Dauer, Ist Dauer, km und die Summe der Abweichungen zeigen; leere Werte zählen nicht. Die Spalte Betreuungskraft MUST einen Filter haben, und der Export MUST die gefilterten und sortierten Zeilen als CSV liefern.

#### Scenario: Tabelle zu Petras Tag

- **GIVEN** Petras Tag wie in „Petras Tag“, und zu Frau Meier sind 4,2 km und zu Herrn Krause 6,0 km erfasst
- **WHEN** Nicole die Tabelle unter dem Zeitstrahl ansieht
- **THEN** zeigt die Zeile Frau Meier Soll 09:00–10:00 (1:00), Ist 09:05–10:10 (1:05), 4,2 km, Abweichung +5, die Zeile Herr Krause Soll 11:00–12:30 (1:30), Ist 11:00–13:15 (2:15), 6,0 km, Abweichung +45 hervorgehoben, und die Summenzeile 2 Einsätze, Soll 2:30, Ist 3:20, 10,2 km, +50

#### Scenario: Offene und abgesagte Einsätze in der Tabelle

- **GIVEN** ein Einsatz ohne Check-out und ein abgesagter Einsatz am selben Tag
- **WHEN** Nicole die Tabelle ansieht
- **THEN** zeigt der erste Ist Ende „offen“ ohne Ist Dauer und Abweichung, der zweite „–“ in den Ist-Spalten, und keiner von beiden ändert die Summen von Ist Dauer und Abweichung

#### Scenario: Gefilterter Export

- **WHEN** Nicole die Tabelle auf Petra filtert, nach Abweichung absteigend sortiert und exportiert
- **THEN** enthält die CSV-Datei nur Petras Einsätze in dieser Reihenfolge mit denselben Spalten

### Requirement: Zeitstrahl auf schmalen Bildschirmen

Bei 320 px Breite MUST der Zeitstrahl ohne waagrechtes Scrollen der Seite bedienbar sein: Der Name der Betreuungskraft MUST über ihrer Zeile stehen, und die Stundenachse MUST innerhalb der Karte waagrecht scrollen. Die Tabelle MUST auf schmalen Bildschirmen wie jede gemeinsame Tabelle als Karten erscheinen, mit Summe und Export.

#### Scenario: Zeitstrahl auf dem Handy

- **WHEN** Nicole den Zeitstrahl bei 320 px Breite öffnet
- **THEN** steht Petras Name über ihrer Zeile, die Seite scrollt nicht waagrecht, die Achse lässt sich in der Karte bis 20:00 scrollen, und die Tabelle zeigt Karten mit Summe und Export
