# Spec Delta

## Purpose

Was in der App wie eine Schaltfläche aussieht, tut etwas, und jede Schaltfläche hat einen Namen, den ein Screenreader vorlesen kann.

## ADDED Requirements

### Requirement: Keine Schaltflächen ohne Funktion

Jede Schaltfläche der App SHALL eine Aktion ausführen. Darf die Rolle die Aktion nicht nutzen oder gibt es nichts zu tun, MUST die Schaltfläche deaktiviert sein, statt wirkungslos zu bleiben.

#### Scenario: Einsatz für einen Kunden planen

- **WHEN** eine Bürokraft in der Kundenansicht „Einsatz planen“ wählt
- **THEN** öffnet die App den Dienstplan, gefiltert auf diesen Kunden

#### Scenario: Urlaub für eine Person eintragen

- **WHEN** eine Bürokraft in der Ansicht einer Mitarbeiter:in „Urlaub eintragen“ wählt
- **THEN** öffnet die App das Abwesenheitsformular mit dieser Person vorbelegt

### Requirement: CSV-Export der Listen

Die Seiten Kunden, Mitarbeitende, Budgets, Termine und Mahnwesen sowie die Übersicht SHALL ihre Liste als CSV-Datei speichern. Die Datei MUST genau die Zeilen enthalten, die die Seite mit ihren Filtern und der Rolle der Person zeigt. Das Format SHALL Semikolon als Trenner, UTF-8 mit BOM, deutsche Kopfzeilen sowie deutsche Zahlen und Daten verwenden; Text, der wie eine Formel beginnt, MUST entschärft sein. Der Dateiname SHALL aus Bereich und Datum bestehen, etwa `kunden-2026-12-04.csv`. Ist die Liste leer, MUST die Schaltfläche deaktiviert sein.

#### Scenario: Gefilterte Kundenliste exportieren

- **WHEN** eine Bürokraft in der Kundenliste nach einem Namen sucht und „Export“ wählt
- **THEN** enthält die Datei nur die gefundenen Kunden

#### Scenario: Teamleitung exportiert den Bericht

- **WHEN** eine Teamleitung auf der Übersicht „Bericht“ wählt
- **THEN** enthält die Datei keine Rechnungszahlen

### Requirement: Einsätze öffnen

Der Link „Alle anzeigen“ unter den letzten Einsätzen eines Kunden SHALL die Terminliste auf diesen Kunden filtern. „Details“ an einer Einsatzkarte der Feld-App und der Pfeil einer Zeile in der Terminliste SHALL den Einsatz öffnen.

#### Scenario: Alle Einsätze eines Kunden

- **WHEN** eine Bürokraft in der Kundenansicht „Alle anzeigen“ wählt
- **THEN** zeigt die Terminliste nur Einsätze dieses Kunden und nennt den Filter

### Requirement: Konflikte im Dienstplan

Der Dienstplan SHALL Konflikte aus den Daten des Mandanten berechnen: Krankmeldungen sowie genehmigte und beantragte Abwesenheiten von Mitarbeitenden, die in der angezeigten Woche Einsätze haben. Ohne Konflikte MUST der Hinweis fehlen. Zu einem offenen Antrag SHALL „Antrag prüfen“ die Urlaubsseite öffnen, zu jedem betroffenen Einsatz „Vertretung vorschlagen“ den Vertretungsdialog.

#### Scenario: Krankmeldung über geplanten Einsätzen

- **WHEN** eine Mitarbeiterin krankgemeldet ist und in der Woche einen Einsatz hat
- **THEN** nennt der Hinweis ihren Namen und bietet für den Einsatz „Vertretung vorschlagen“ an

#### Scenario: Vertretung gefunden

- **WHEN** die Planerin den Einsatz einer Kollegin zuweist
- **THEN** verschwindet der Konflikt

#### Scenario: Keine betroffenen Einsätze

- **WHEN** keine Abwesenheit auf geplante Einsätze der Woche fällt
- **THEN** zeigt der Dienstplan keinen Konflikthinweis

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

Auf Touch-Geräten SHALL ein seitliches Wischen zwischen benachbarten Ansichten wechseln: in der Feld-App zwischen „Heute“, „Woche“, „Chat“ (wenn das Modul aktiv ist) und „Profil“, im Dienstplan auf schmalen Bildschirmen zwischen den Tagen. Ein senkrechtes Wischen MUST die Seite weiter scrollen, auch wenn es auf einem verschiebbaren Einsatz im Dienstplan beginnt; auf Touch-Geräten wird ein Einsatz erst nach langem Drücken verschoben.

#### Scenario: Tab in der Feld-App wechseln

- **WHEN** eine Feldkraft auf „Heute“ nach links wischt
- **THEN** zeigt die Feld-App „Woche“

#### Scenario: Dienstplan auf dem Tablet scrollen

- **WHEN** die Teamleitung auf einem Tablet über einem Einsatz nach oben wischt
- **THEN** scrollt der Dienstplan, und der Einsatz bleibt, wo er war
