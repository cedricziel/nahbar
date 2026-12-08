# Spec Delta

## Purpose

Der Import übernimmt Bestandsdaten auch aus Excel-Arbeitsmappen, ohne Umweg über eine CSV-Datei.

## ADDED Requirements

### Requirement: Excel-Arbeitsmappen importieren

Das System SHALL zusätzlich zu CSV-Dateien Arbeitsmappen im Format `.xlsx` importieren, für alle drei Arten mit denselben Regeln, Zuordnungen, Vorschau und Presets. Es MUST das erste sichtbare Blatt lesen; hat die Mappe mehrere sichtbare Blätter, MUST die Vorschau deren Namen nennen und die Person ein Blatt wählen lassen. Die erste nicht leere Zeile des Blatts ist die Kopfzeile. Zellen MUST ihre Bedeutung behalten: Datumszellen werden Daten, Zahlen Zahlen ohne Rundungsrauschen (14,5 bleibt 14,5), Text bleibt Text und leere Zellen bleiben leer.

#### Scenario: Excel-Datei hochladen

- **Story:** S19 AK1
- **WHEN** Matthias die Excel-Arbeitsmappe mit den Kunden hochlädt, in der das Geburtsdatum eine Datumszelle ist
- **THEN** zeigt die Vorschau dieselben Zeilen wie bei der gleichen Liste als CSV, mit Geburtsdatum als Datum, und der Import legt dieselben Kunden an

#### Scenario: Blatt der Arbeitsmappe wählen

- **Story:** S19 AK1
- **WHEN** Matthias eine Arbeitsmappe mit den Blättern „Kunden“, „Mitarbeiterinnen“ und „Hinweise“ hochlädt und das Blatt „Mitarbeiterinnen“ wählt
- **THEN** zeigt die Vorschau die Zeilen dieses Blatts, nennt alle drei Blattnamen, und das Blatt „Hinweise“ meldet fehlende Pflichtfelder statt Zeilen zu importieren

### Requirement: Grenzen für Excel-Arbeitsmappen

Das System MUST bei Arbeitsmappen 5 MB und 5.000 Datenzeilen einhalten und eine Mappe ablehnen, die entpackt mehr als 64 MB braucht. Das alte Format `.xls` MUST abgelehnt werden, mit dem Hinweis, als `.xlsx` oder CSV zu speichern.

#### Scenario: Zu große Arbeitsmappe

- **WHEN** Matthias eine Arbeitsmappe mit mehr als 5.000 Datenzeilen hochlädt
- **THEN** lehnt das System die Datei mit dem Hinweis auf die Zeilengrenze ab und legt nichts an
