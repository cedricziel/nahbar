# Spec Delta

## Purpose

Was in der App wie eine Schaltfläche aussieht, tut etwas, und jede Schaltfläche hat einen Namen, den ein Screenreader vorlesen kann.

## ADDED Requirements

### Requirement: Keine Schaltflächen ohne Funktion

Die App SHALL nur Schaltflächen zeigen, die eine Aktion ausführen. Eine Funktion, die es noch nicht gibt, MUST ausgeblendet sein statt als wirkungslose Schaltfläche zu erscheinen.

#### Scenario: Einsatz für einen Kunden planen

- **WHEN** eine Bürokraft in der Kundenansicht „Einsatz planen“ wählt
- **THEN** öffnet die App den Dienstplan, gefiltert auf diesen Kunden

#### Scenario: Urlaub für eine Person eintragen

- **WHEN** eine Bürokraft in der Ansicht einer Mitarbeiter:in „Urlaub eintragen“ wählt
- **THEN** öffnet die App das Abwesenheitsformular mit dieser Person vorbelegt

### Requirement: Kopfzeilen-Suche

Die App SHALL in der Kopfzeile eine Suche anbieten, die Kunden und Mitarbeitende nach Namen und Rechnungen nach Nummer oder Kunde findet. Die Suche MUST auf den Mandanten begrenzt sein und nur Bereiche zeigen, die die Rolle öffnen darf.

#### Scenario: Rechnung nach Nummer finden

- **WHEN** eine Bürokraft eine Rechnungsnummer in die Suche eingibt und den Treffer wählt
- **THEN** öffnet die App diese Rechnung

#### Scenario: Teamleitung sucht eine Rechnungsnummer

- **WHEN** eine Teamleitung eine Rechnungsnummer eingibt
- **THEN** zeigt die Suche keine Rechnung

### Requirement: Beschriftete Icon-Buttons

Jeder Icon-Button SHALL einen deutschen Tooltip tragen, den Screenreader als Namen vorlesen, etwa „Zurück“, „Passwort anzeigen“ oder „Nächste Woche“.

#### Scenario: Woche im Dienstplan wechseln

- **WHEN** ein Screenreader den Pfeil rechts neben „Heute“ im Dienstplan erreicht
- **THEN** liest er „Nächste Woche“

### Requirement: Wischgesten auf Touch-Geräten

Auf Touch-Geräten SHALL ein seitliches Wischen zwischen benachbarten Ansichten wechseln: in der Feld-App zwischen „Heute“, „Woche“ und „Profil“, im Dienstplan auf schmalen Bildschirmen zwischen den Tagen. Ein senkrechtes Wischen MUST die Seite weiter scrollen, auch wenn es auf einem verschiebbaren Einsatz im Dienstplan beginnt; auf Touch-Geräten wird ein Einsatz erst nach langem Drücken verschoben.

#### Scenario: Tab in der Feld-App wechseln

- **WHEN** eine Feldkraft auf „Heute“ nach links wischt
- **THEN** zeigt die Feld-App „Woche“

#### Scenario: Dienstplan auf dem Tablet scrollen

- **WHEN** die Teamleitung auf einem Tablet über einem Einsatz nach oben wischt
- **THEN** scrollt der Dienstplan, und der Einsatz bleibt, wo er war
