# Spec Delta

## MODIFIED Requirements

### Requirement: Tabelle Soll und Ist

Unter dem Zeitstrahl MUST eine Tabelle je Einsatz die Spalten Betreuungskraft, Kunde, Soll Beginn, Soll Ende, Soll Dauer, Ist Beginn, Ist Ende, Ist Dauer, km, Abweichung (Minuten, mit Vorzeichen, Ist-Dauer minus Soll-Dauer) und Besonderheit zeigen. Die Tabelle MUST nach Betreuungskraft und Soll Beginn vorsortiert sein und sich nach jeder Spalte sortieren lassen. km MUST die Summe der erfassten Fahrten mit Verweis auf diesen Einsatz sein, mit einer Nachkommastelle, und leer bleiben, wenn keine erfasst ist. Besonderheit MUST die Besonderheit vom Büro und die der Betreuungskraft zeigen, durch „ · “ getrennt, und leer bleiben, wenn keine gefüllt ist. Bei fehlendem Check-out MUST Ist Ende „offen“ zeigen und Ist Dauer und Abweichung leer bleiben; bei abgesagten und nicht stattgefundenen Einsätzen MUST die Ist-Spalten „–“ und die Abweichung leer zeigen. Abweichungen über 30 Minuten MUST hervorgehoben sein. Eine Summenzeile MUST über die gefilterten Zeilen die Zahl der Einsätze, Soll Dauer, Ist Dauer, km, die Summe der Abweichungen und die Zahl der Einsätze mit Besonderheit zeigen; leere Werte zählen nicht. Die Spalte Betreuungskraft MUST einen Filter haben, und der Export MUST die gefilterten und sortierten Zeilen als CSV liefern.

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
- **THEN** enthält die CSV-Datei nur Petras Einsätze in dieser Reihenfolge mit denselben Spalten, einschließlich Besonderheit

#### Scenario: Spalte Besonderheit

- **GIVEN** an Petras Einsatz bei Frau Meier steht „Arztfahrt“ vom Büro und „Arzttermin verschoben, nur Apotheke“ von Petra, ihr Einsatz bei Herrn Krause hat keine Besonderheit
- **WHEN** Nicole die Tabelle ansieht
- **THEN** zeigt die Zeile Frau Meier in der Spalte Besonderheit „Arztfahrt · Arzttermin verschoben, nur Apotheke“, die Zeile Herr Krause ist dort leer, und die Summenzeile nennt 1 Einsatz mit Besonderheit
- **Story:** S6 AK1
