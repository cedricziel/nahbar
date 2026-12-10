# Spec Delta

## Purpose

Was an einem Einsatz besonders ist, steht an einer Stelle: vorab vom Büro, danach von der Betreuungskraft. Die Teamleitung sieht es bei der Prüfung des Tages.

## ADDED Requirements

### Requirement: Besonderheit der Betreuungskraft erfassen

Das System SHALL der Betreuungskraft erlauben, an ihrem eigenen Einsatz eine Besonderheit (Freitext, höchstens 500 Zeichen) zu erfassen, zu ändern und zu leeren: am laufenden Einsatz, beim Check-out und danach. Das System MUST Autor und Zeitpunkt speichern und jede Änderung mit altem und neuem Text im Änderungsverlauf führen. Nur die Betreuungskraft des Einsatzes MUST sie schreiben dürfen; die Besonderheit vom Büro MUST dabei unverändert bleiben.

#### Scenario: Arztfahrt beim Check-out

- **GIVEN** Petra (feld@) hat heute ihren Einsatz bei Frau Meier gestartet
- **WHEN** Petra mit der Besonderheit „Arztfahrt“ auscheckt
- **THEN** ist der Einsatz abgeschlossen, trägt die Besonderheit „Arztfahrt“ mit Petra als Autorin und dem Zeitpunkt des Check-outs
- **Story:** S6 AK1

#### Scenario: Besonderheit während des Einsatzes

- **GIVEN** Petras Einsatz bei Frau Meier läuft
- **WHEN** Petra die Besonderheit „Einkauf erledigt“ speichert
- **THEN** trägt der laufende Einsatz die Besonderheit, und ein späterer Check-out ohne Text lässt sie stehen
- **Story:** S6 AK1

#### Scenario: Nachtrag nach dem Check-out

- **GIVEN** Petra hat gestern mit „Arztfahrt“ ausgecheckt, und Nicole (team@) hat den Einsatz noch nicht geprüft
- **WHEN** Petra die Besonderheit auf „Arztfahrt, Termin dauerte länger“ ändert
- **THEN** zeigt der Einsatz den neuen Text, und der Änderungsverlauf nennt Petra, „Arztfahrt“ als alten und „Arztfahrt, Termin dauerte länger“ als neuen Text

#### Scenario: Zu lange Besonderheit

- **WHEN** Petra eine Besonderheit mit 501 Zeichen speichert oder damit auscheckt
- **THEN** antwortet die API mit `422 Unprocessable Entity` und der deutschen Meldung zum Feld `notes`, und der Einsatz bleibt unverändert

#### Scenario: Büro schreibt keine Besonderheit der Betreuungskraft

- **WHEN** das Büro (demo@) die Besonderheit der Betreuungskraft an Petras Einsatz setzen will
- **THEN** antwortet die API mit `403 Forbidden`

#### Scenario: Besonderheit vom Büro ergänzen

- **GIVEN** Nicole hat an Petras Einsatz bei Frau Meier vorab die Besonderheit „Arztfahrt“ hinterlegt
- **WHEN** Petra beim Check-out „Arzttermin verschoben, nur Apotheke“ einträgt
- **THEN** trägt der Einsatz beide Besonderheiten: „Arztfahrt“ von Nicole und „Arzttermin verschoben, nur Apotheke“ von Petra
- **Story:** S6 AK1

### Requirement: Frist für die Besonderheit

Das System MUST eine Änderung der Besonderheit der Betreuungskraft ablehnen, solange der Einsatz geplant oder abgesagt ist und sobald er in der Tagesprüfung geprüft, sein Monat freigegeben oder er abgerechnet ist. Wird ein geprüfter Einsatz wieder ungeprüft, MUST die Änderung wieder möglich sein.

#### Scenario: Nach der Prüfung gesperrt

- **GIVEN** Nicole hat Petras Einsatz von gestern in der Tagesprüfung freigegeben
- **WHEN** Petra seine Besonderheit ändern will
- **THEN** antwortet die API mit `409 Conflict` und der deutschen Meldung „Der Einsatz ist bereits geprüft.“, und die Besonderheit bleibt unverändert

#### Scenario: Vor dem Start nicht möglich

- **WHEN** Petra an einem geplanten, noch nicht gestarteten Einsatz eine Besonderheit speichern will
- **THEN** antwortet die API mit `409 Conflict`, und der Einsatz bleibt ohne Besonderheit

### Requirement: Besonderheit offline

Die Feld-App MUST eine Besonderheit ohne Netz annehmen und auf demselben Weg wie den Check-out in die Warteschlange legen, ob sie beim Check-out oder einzeln gespeichert wird. Lehnt der Server sie beim Nachsenden ab, MUST die App sie mit ihrem Text unter den Sync-Konflikten zeigen. Die App MUST die Eingabe auf 500 Zeichen begrenzen.

#### Scenario: Arztfahrt ohne Netz

- **GIVEN** Petra hat keine Verbindung
- **WHEN** sie mit der Besonderheit „Arztfahrt“ auscheckt und später wieder Netz hat
- **THEN** zeigt die App bis dahin „1 Erfassung wartet auf Verbindung“, und danach trägt der Einsatz auf dem Server die Besonderheit „Arztfahrt“
- **Story:** S6 AK1

### Requirement: Besonderheiten in der Feld-App

Die Feld-App MUST an einem Einsatz die Besonderheiten in dieser Reihenfolge zeigen: „Besonderheiten des Kunden“, „Besonderheit vom Büro“ mit Autor und Zeitpunkt, „Besonderheit von <Vorname>“ als Eingabefeld. Die ersten beiden MUST vor dem Start des Einsatzes oberhalb von „Einsatz starten“ stehen.

#### Scenario: Reihenfolge der Besonderheiten am Einsatz

- **GIVEN** für Frau Meier steht als Besonderheit des Kunden „Hund im Haus“, und Nicole hat am heutigen Einsatz „Arztfahrt“ hinterlegt
- **WHEN** Petra den noch nicht gestarteten Einsatz öffnet
- **THEN** stehen oberhalb von „Einsatz starten“ zuerst „Besonderheiten des Kunden: Hund im Haus“, dann „Besonderheit vom Büro: Arztfahrt“ mit „Nicole“ und Zeitpunkt, und darunter das Feld „Besonderheit von Petra“

### Requirement: Schnellwahl für Besonderheiten

Die Feld-App MUST Schnellwahl-Chips „Arztfahrt“, „Einkauf“ und „Begleitung“ anbieten, die nur ihren Text in das Feld einfügen und keine Kategorie speichern. Steht eine Besonderheit vom Büro am Einsatz, MUST zusätzlich der Chip „Wie vom Büro vermerkt“ erscheinen, der „Erledigt: “ und den Text des Büros einfügt.

#### Scenario: Schnellwahl Arztfahrt

- **GIVEN** Petras Einsatz läuft, und das Feld „Besonderheit von Petra“ enthält „Apotheke“
- **WHEN** Petra auf den Chip „Arztfahrt“ tippt
- **THEN** enthält das Feld „Apotheke, Arztfahrt“, und Petra kann den Text weiter bearbeiten
- **Story:** S6 AK1

### Requirement: Besonderheiten im Büro

Zugänge mit Leserecht auf einen Einsatz MUST im Einsatzdetail beide Besonderheiten getrennt sehen, beschriftet mit „Besonderheit vom Büro“ und „Besonderheit von <Vorname>“, jeweils mit Autor und Zeitpunkt. Eine Teamleitung MUST nur Einsätze ihres Teams sehen. Andere Betreuungskräfte MUST die Besonderheit nicht erhalten. Kundenzugänge MUST keine der beiden Besonderheiten erhalten. Leistungsnachweis und Rechnung MUST keine Besonderheit enthalten.

#### Scenario: Nicole sieht beide Besonderheiten

- **GIVEN** an Petras Einsatz stehen „Arztfahrt“ von Nicole und „Arzttermin verschoben, nur Apotheke“ von Petra
- **WHEN** Nicole das Einsatzdetail öffnet
- **THEN** zeigt es „Besonderheit vom Büro: Arztfahrt“ mit Nicole und „Besonderheit von Petra: Arzttermin verschoben, nur Apotheke“ mit Petra, jeweils mit Zeitpunkt

#### Scenario: Teamleitung eines anderen Teams

- **WHEN** eine Teamleitung eines anderen Teams Petras Einsatz mit Besonderheit abruft
- **THEN** antwortet die API mit `403 Forbidden` oder `404 Not Found` ohne Besonderheit

#### Scenario: Kollegin sieht keine Besonderheit

- **WHEN** eine andere Betreuungskraft Petras Einsatz mit Besonderheit abruft
- **THEN** antwortet die API mit `403 Forbidden` ohne Besonderheit, und ihre eigene Einsatzliste enthält Petras Einsatz nicht

#### Scenario: Kundin sieht keine Besonderheit

- **GIVEN** an Petras Einsatz bei Frau Meier stehen eine Besonderheit vom Büro und eine von Petra
- **WHEN** Frau Meier (kunde@) ihre Einsätze abruft und ihren Leistungsnachweis des Monats herunterlädt
- **THEN** enthält keine der Antworten den Text einer Besonderheit

### Requirement: Besonderheiten in der Tagesprüfung

Die Tagesprüfung MUST einen Einsatz als „mit Besonderheit“ zählen, wenn die Besonderheit vom Büro oder die der Betreuungskraft gefüllt ist. In der Liste MUST ein solcher Einsatz das Kennzeichen „Besonderheit“ mit den Texten tragen. Im Zeitstrahl MUST sein Balken ein Symbol mit den Texten als Tooltip tragen. Der Schalter „Nur mit Besonderheit“ MUST Liste, Zeitstrahl und Tabelle auf diese Einsätze filtern und im Pfad stehen (`besonderheit=1`).

#### Scenario: Arztfahrt in der Tagesprüfung

- **GIVEN** Petra hat gestern bei Frau Meier mit der Besonderheit „Arztfahrt“ ausgecheckt
- **WHEN** Nicole die Tagesprüfung für gestern öffnet
- **THEN** trägt Petras Einsatz bei Frau Meier das Kennzeichen „Besonderheit“ mit „Arztfahrt“ und Petras Namen
- **Story:** S6 AK1

#### Scenario: Nur Einsätze mit Besonderheit

- **GIVEN** gestern hatte Petra drei Einsätze: einer mit Besonderheit von Petra, einer nur mit Besonderheit vom Büro, einer ohne
- **WHEN** Nicole „Nur mit Besonderheit“ wählt
- **THEN** zeigen Liste und Tabelle genau die ersten beiden Einsätze, und der Pfad enthält `besonderheit=1`

#### Scenario: Markierung im Zeitstrahl

- **GIVEN** Petras Einsatz bei Frau Meier von gestern trägt die Besonderheit „Arztfahrt“
- **WHEN** Nicole den Zeitstrahl öffnet und auf das Symbol am Ist-Balken zeigt
- **THEN** zeigt der Tooltip „Besonderheit von Petra: Arztfahrt“

### Requirement: Benennung der Besonderheiten

Die Oberfläche MUST das Kundenfeld für dauerhafte Hinweise überall „Besonderheiten des Kunden“ nennen (Kundenmaske, Kundenakte, Feld-App, Änderungsverlauf), den Hinweis am Einsatz „Besonderheit vom Büro“ (Dienstplan, Einsatzdetail, Feld-App, Änderungsverlauf) und die Aktion im Dienstplan „Besonderheit bearbeiten“. Die Kundenakte MUST die Besonderheiten des Kunden als Lesefeld zeigen.

#### Scenario: Besonderheiten des Kunden in der Kundenmaske

- **WHEN** das Büro die Kundenmaske von Frau Meier öffnet
- **THEN** heißt das Feld für „Hund im Haus“ „Besonderheiten des Kunden“, und die Kundenakte zeigt „Besonderheiten des Kunden: Hund im Haus“

#### Scenario: Besonderheit im Dienstplan bearbeiten

- **WHEN** Nicole im Dienstplan an Petras Einsatz „Besonderheit bearbeiten“ wählt und „Arztfahrt“ speichert
- **THEN** zeigt der Änderungsverlauf des Einsatzes „Besonderheit vom Büro“ mit „Arztfahrt“ und Nicole

### Requirement: Besonderheit als Betreuungsdokumentation

Das System MUST die Besonderheit der Betreuungskraft wie die übrige Betreuungsdokumentation behandeln, weil sie Gesundheitsdaten enthalten kann: Sie MUST mit der Betreuungsdokumentation des Kunden gelöscht werden, samt Autor und Zeitpunkt, und MUST im Datenexport der Mitarbeiterin fehlen.

#### Scenario: Löschung mit der Betreuungsdokumentation

- **GIVEN** Petras Einsatz bei Frau Meier trägt die Besonderheit „Arztfahrt“
- **WHEN** das Büro nach Ablauf der Aufbewahrungsfrist die Betreuungsdokumentation von Frau Meier löscht
- **THEN** trägt der Einsatz keine Besonderheit mehr, weder Text noch Autor noch Zeitpunkt
