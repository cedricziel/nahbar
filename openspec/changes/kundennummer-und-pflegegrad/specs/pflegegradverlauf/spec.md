## ADDED Requirements

### Requirement: Pflegegrad mit Beginn

Das System SHALL je Kunde einen Verlauf der Pflegegrade führen, jeder Eintrag mit Pflegegrad und erstem Tag. Heute gilt der Eintrag mit dem spätesten Beginn, der nicht in der Zukunft liegt. „Pflegegrad seit“ MUST der Beginn dieses Eintrags sein. Zwei Einträge MUST NOT am selben Tag beginnen. Ein bekannter Pflegegrad ohne Datum MUST als Eintrag ohne Beginn erhalten bleiben.

#### Scenario: Höherstufung erfassen

- **WHEN** das Büro bei einem Kunden mit Pflegegrad 3 seit dem 01.05.2024 Pflegegrad 4 ab dem 01.02.2027 einträgt
- **THEN** gilt bis zum 31.01.2027 Pflegegrad 3 und ab dem 01.02.2027 Pflegegrad 4, und beide Einträge bleiben sichtbar

#### Scenario: Zwei Einträge am selben Tag

- **WHEN** das Büro einen zweiten Eintrag mit demselben Beginn speichern will
- **THEN** lehnt das System die Eingabe ab und nennt den vorhandenen Eintrag

#### Scenario: Falschen Eintrag berichtigen

- **WHEN** das Büro Beginn oder Pflegegrad eines Eintrags ändert
- **THEN** richtet sich der heutige Pflegegrad nach dem berichtigten Verlauf, und das Änderungsprotokoll nennt den alten und den neuen Wert

### Requirement: Verlauf anzeigen und ändern

Der Kundenkopf SHALL den Pflegegrad mit Monat und Jahr des Beginns nennen. Der Reiter Stammdaten SHALL den Verlauf zeigen, neueste zuerst. Nur Zugänge mit `klienten.bearbeiten` MUST ihn ändern können.

#### Scenario: Pflegegrad seit im Kopf

- **WHEN** ein Kunde seit dem 01.05.2024 Pflegegrad 3 hat
- **THEN** steht im Kopf „Pflegegrad 3 (seit 05/2024)“

#### Scenario: Beginn unbekannt

- **WHEN** der Beginn des Pflegegrads nicht erfasst ist
- **THEN** nennt der Kopf nur den Pflegegrad, und der Verlauf bietet an, das Datum nachzutragen

#### Scenario: Verlauf ohne Recht zum Bearbeiten

- **WHEN** eine Teamleitung den Reiter Stammdaten öffnet
- **THEN** sieht sie den Verlauf ohne Schaltflächen zum Ändern

### Requirement: Verlauf und Betroffenenrechte

Die Datenauskunft MUST den Verlauf und die Kundennummer enthalten. Die Anonymisierung MUST beide entfernen.

#### Scenario: Anonymisierter Kunde

- **WHEN** alle Fristen eines archivierten Kunden abgelaufen sind
- **THEN** enthält der Datensatz weder Kundennummer noch Pflegegradverlauf
