## ADDED Requirements

### Requirement: Automatische Kundennummer

Das System SHALL jedem neuen Kunden eine Kundennummer geben, die im Mandanten eindeutig ist. Eine vergebene Nummer MUST NOT geändert werden. Das System MUST NOT eine Nummer ein zweites Mal vergeben, auch nicht nach dem Löschen des Kunden. Bestehende Kunden MUST ihre Nummer in der Reihenfolge ihrer Anlage erhalten.

#### Scenario: Neuer Kunde erhält die nächste Nummer

- **WHEN** das Büro nach dem Kunden 10234 einen weiteren Kunden anlegt
- **THEN** hat der neue Kunde die Nummer 10235

#### Scenario: Zwei Kunden gleichzeitig

- **WHEN** zwei Personen im selben Moment je einen Kunden anlegen
- **THEN** haben beide Kunden verschiedene Nummern

#### Scenario: Nummer eines gelöschten Kunden

- **WHEN** der Kunde mit der höchsten Nummer gelöscht und danach ein neuer Kunde angelegt wird
- **THEN** erhält der neue Kunde eine höhere Nummer als der gelöschte

### Requirement: Format je Mandant

Das System SHALL Zugängen mit `mandant.verwalten` erlauben, Vorsatz, nächste Zahl und Mindeststellen der Kundennummer festzulegen. Der Vorsatz MUST höchstens 10 Zeichen haben und nicht mit einer Ziffer enden. Ohne Einstellung MUST die Zählung bei 10001 ohne Vorsatz beginnen. Eine Änderung MUST nur für neue Kunden gelten. Das System MUST eine nächste Zahl ablehnen, die nicht höher ist als die höchste bereits vergebene mit demselben Vorsatz.

#### Scenario: Vorsatz und Stellen festlegen

- **WHEN** die Geschäftsführung den Vorsatz „K-“, die nächste Zahl 500 und fünf Stellen festlegt
- **THEN** erhält der nächste Kunde die Nummer „K-00500“, und vorhandene Nummern bleiben gleich

#### Scenario: Zahl schon vergeben

- **WHEN** die höchste vergebene Zahl 10240 ist und die nächste Zahl auf 10100 gesetzt werden soll
- **THEN** lehnt das System die Einstellung ab und nennt 10241 als kleinsten Wert

#### Scenario: Format ohne Berechtigung

- **WHEN** ein Zugang ohne `mandant.verwalten` das Format ändern will
- **THEN** antwortet das System mit 403 und ändert nichts

### Requirement: Kundennummern importieren

Der CSV-Import der Kunden SHALL ein optionales Feld „Kundennummer“ annehmen, unabhängig von der Kennung. Eine Kundennummer MUST höchstens 30 Zeichen haben und nur aus Buchstaben, Ziffern und den Zeichen . / _ - bestehen. Eine leere Zelle MUST zu einer automatischen Nummer führen. Eine doppelte Nummer in der Datei oder im Bestand MUST als Fehler der Zeile gelten. Nach dem Import MUST die nächste Zahl höher sein als jede importierte Zahl im eingestellten Format.

#### Scenario: Nummern aus dem Altsystem

- **WHEN** das Büro Kunden mit den Nummern 20001 bis 20050 importiert
- **THEN** behalten sie diese Nummern, und der nächste neue Kunde erhält 20051

#### Scenario: Doppelte Nummer im Import

- **WHEN** zwei Zeilen der Datei dieselbe Kundennummer nennen
- **THEN** meldet die Vorschau beide Zeilen als fehlerhaft und der Import speichert nichts

### Requirement: Kundennummer finden und sehen

Kundenkopf, Kundenliste und Export SHALL die Kundennummer zeigen. Die Suche SHALL einen Kunden über seine Nummer finden.

#### Scenario: Kunde über die Nummer finden

- **WHEN** das Büro „10234“ in die Suche eingibt
- **THEN** steht der Kunde mit dieser Nummer an erster Stelle

#### Scenario: Nummer im Kundenkopf

- **WHEN** das Büro den Kunden öffnet
- **THEN** nennt der Kopf „Kd.-Nr. 10234“, auch auf schmalen Bildschirmen
