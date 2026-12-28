# Spec Delta

## Purpose

Die Arbeitszeit einer Betreuungskraft beginnt vor dem ersten Einsatz und läuft über Fahrten zwischen den Kunden weiter. Der Arbeitstag hält Start, Startort und Ende fest, macht Nachträge sichtbar und lässt Korrekturen nachvollziehbar zu.

## ADDED Requirements

### Requirement: Arbeitstag starten und beenden

Das System SHALL einer Betreuungskraft ermöglichen, ihren Arbeitstag mit einem einzigen Tipp zu starten und am Ende zu beenden. Je Mitarbeiter:in MUST es höchstens einen offenen Arbeitstag geben. Das System MUST Start und Ende mit der Uhrzeit des Servers festhalten, es sei denn, ein offline erfasster Zeitpunkt desselben Tages liegt vor: beim Start der heutige Tag, beim Ende der Tag des Starts. Eine Betreuungskraft MUST nur ihren eigenen Arbeitstag starten und beenden können.

#### Scenario: Arbeitstag mit einem Tipp starten

- **Story:** S3 AK1
- **WHEN** Petra (feld@) ihren Arbeitstag startet und „Zuhause“ als Startort angibt
- **THEN** antwortet die API mit `201 Created` und einem offenen Arbeitstag für Petra mit Startzeit und Startort, und der Arbeitstag ist nicht als nachgetragen gekennzeichnet

#### Scenario: Arbeitstag in der App starten

- **Story:** S3 AK1
- **WHEN** Petra den Tagesplan öffnet, bevor sie ihren Arbeitstag gestartet hat
- **THEN** zeigt die App „Von zu Hause starten“ und „Vom Büro starten“ als je eine Schaltfläche, und ein Tipp darauf startet den Arbeitstag ohne weitere Eingabe; danach zeigt der Tagesplan die laufende Arbeitszeit und „Arbeitstag beenden“

#### Scenario: Zweiter offener Arbeitstag

- **WHEN** Petra ihren Arbeitstag startet, obwohl bereits ein Arbeitstag von ihr offen ist
- **THEN** antwortet die API mit `409 Conflict` und dem Grund `already_started`, und der offene Arbeitstag bleibt unverändert

#### Scenario: Arbeitstag beenden

- **WHEN** Petra nach ihrem letzten Einsatz „Arbeitstag beenden“ wählt
- **THEN** hat der Arbeitstag die Endzeit des Servers und ist geschlossen; ein weiteres Beenden ändert ihn nicht

#### Scenario: Fremder Arbeitstag

- **WHEN** Petra versucht, den Arbeitstag einer Kollegin zu beenden
- **THEN** antwortet die API mit `403 Forbidden`

### Requirement: Startort erfassen

Das System SHALL beim Start eines Arbeitstags den Startort „Zuhause“ oder „Büro“ erfassen und am Arbeitstag speichern. Ohne gültigen Startort MUST das System den Start ablehnen. Das System MUST für den Startort keine Geoposition erheben.

#### Scenario: Startort Zuhause

- **Story:** S3 AK2
- **WHEN** Petra ihren Arbeitstag mit dem Startort „Zuhause“ startet
- **THEN** steht der Startort „Zuhause“ am Arbeitstag, und Nicole (team@) sieht ihn in der Liste der Arbeitstage ihres Teams

#### Scenario: Startort Büro

- **Story:** S3 AK2
- **WHEN** Petra ihren Arbeitstag mit dem Startort „Büro“ startet
- **THEN** steht der Startort „Büro“ am Arbeitstag

#### Scenario: Ungültiger Startort

- **WHEN** ein Arbeitstag ohne Startort oder mit dem Startort „Auto“ gestartet wird
- **THEN** antwortet die API mit `422 Unprocessable Entity` und einer deutschen Meldung zum Feld `startOrt`, und es entsteht kein Arbeitstag

### Requirement: Arbeitszeit läuft über Einsätze und Fahrten

Das System SHALL den Arbeitstag nicht beenden, wenn ein Einsatz endet. Die Zeit zwischen dem Ende eines Einsatzes und dem Beginn des nächsten, also die Fahrt zum nächsten Kunden, MUST als Arbeitszeit des Arbeitstags zählen.

#### Scenario: Fahrt zum nächsten Kunden zählt als Arbeitszeit

- **Story:** S5 AK3
- **WHEN** Petra ihren Arbeitstag um 08:00 startet, den Einsatz bei Frau Meier um 10:00 beendet und den nächsten Einsatz um 10:20 beginnt
- **THEN** bleibt der Arbeitstag nach dem Stopp um 10:00 offen, und die Arbeitszeit des Arbeitstags enthält die 20 Minuten zwischen den Einsätzen

### Requirement: Vergessenen Start nachtragen

Das System SHALL einer Betreuungskraft erlauben, einen vergessenen Start des eigenen Arbeitstags mit Uhrzeit und Startort nachzutragen. Der Arbeitstag MUST als „nachgetragen“ gekennzeichnet sein. Die Startzeit eines Nachtrags MUST in der Vergangenheit, höchstens sieben Tage zurück und nicht nach dem Check-in des ersten Einsatzes ihres Tages liegen, und für diesen Tag MUST noch kein Arbeitstag erfasst sein. Die Teamleitung MUST das Kennzeichen in der Liste der Arbeitstage ihres Teams sehen.

#### Scenario: Vergessenen Start nachtragen

- **Story:** S3 AK4
- **GIVEN** Petra hat um 09:30 den Einsatz bei Frau Meier begonnen, ohne ihren Arbeitstag zu starten
- **WHEN** Petra den Start um 08:45 mit dem Startort „Zuhause“ nachträgt
- **THEN** gibt es für diesen Tag einen Arbeitstag ab 08:45 mit dem Kennzeichen „nachgetragen“

#### Scenario: Nachtrag ist für die Teamleitung markiert

- **Story:** S3 AK4
- **GIVEN** Petra hat ihren Start nachgetragen
- **WHEN** Nicole die Arbeitstage ihres Teams für diesen Tag öffnet
- **THEN** steht bei Petras Arbeitstag das Kennzeichen „nachgetragen“, und ein regulär gestarteter Arbeitstag trägt es nicht

#### Scenario: Unplausibler Nachtrag

- **WHEN** Petra einen Start nachträgt, der nach dem Check-in ihres ersten Einsatzes oder in der Zukunft liegt
- **THEN** antwortet die API mit `422 Unprocessable Entity` und einer deutschen Meldung zum Feld `startedAt`, und es entsteht kein Arbeitstag

### Requirement: Arbeitstage korrigieren

Das System SHALL Zugängen mit der Berechtigung `arbeitszeit.korrigieren` erlauben, Start, Ende und Startort eines Arbeitstags zu korrigieren. Ein Zugang mit Team-Umfang MUST nur Arbeitstage von Mitarbeitenden des eigenen Teams korrigieren. Ein Grund MUST angegeben sein. Jede Korrektur MUST mit altem und neuem Wert, Person, Zeitpunkt und Grund im Audit-Protokoll und im Änderungsverlauf stehen, und der Arbeitstag MUST als „korrigiert“ gekennzeichnet sein. Allen anderen Zugängen, auch den Betreuungskräften selbst, MUST das System mit `403` antworten.

#### Scenario: Teamleitung korrigiert Arbeitszeit

- **Story:** S3 AK5
- **GIVEN** Petra hat ihren Arbeitstag um 08:00 gestartet und um 16:00 beendet
- **WHEN** Nicole (team@) den Start mit dem Grund „Start vergessen, tatsächlich 07:30“ auf 07:30 korrigiert
- **THEN** zeigt der Arbeitstag den Start 07:30 und das Kennzeichen „korrigiert“, und die Dauer beträgt 8,5 Stunden

#### Scenario: Korrektur im Audit-Protokoll

- **Story:** S3 AK5
- **WHEN** Nicole den Start eines Arbeitstags von 08:00 auf 07:30 korrigiert
- **THEN** enthält das Audit-Protokoll einen Eintrag mit Nicole als Person, dem alten Wert 08:00, dem neuen Wert 07:30 und dem Grund, und der Änderungsverlauf des Arbeitstags nennt dieselbe Änderung

#### Scenario: Korrektur ohne Grund

- **WHEN** Nicole einen Arbeitstag ohne Grund korrigiert
- **THEN** antwortet die API mit `422 Unprocessable Entity`, und der Arbeitstag bleibt unverändert

#### Scenario: Betreuungskraft darf nicht korrigieren

- **WHEN** Petra den Start ihres eigenen Arbeitstags über die Korrekturschnittstelle ändern will
- **THEN** antwortet die API mit `403 Forbidden`, und der Arbeitstag bleibt unverändert

#### Scenario: Fremdes Team

- **WHEN** eine Teamleitung die Arbeitszeit einer Mitarbeiterin aus einem anderen Team korrigieren will
- **THEN** antwortet die API mit `403 Forbidden`, und der Arbeitstag bleibt unverändert

### Requirement: Arbeitszeit in der App vollständig bedienbar

Die App SHALL Petra „Start nachtragen“ mit Uhrzeit und Startort und Nicole „Korrigieren“ mit Pflichtgrund anbieten. Start und Ende MUST auch ohne Netz erfassbar sein und mit dem Zeitpunkt des Tippens genau einmal übertragen werden, sobald wieder Netz besteht.

#### Scenario: Start in der App nachtragen

- **WHEN** Petra den Tagesplan öffnet, ohne ihren Arbeitstag gestartet zu haben, und „Start nachtragen“ mit 08:45 und „Zuhause“ speichert
- **THEN** läuft ihr Arbeitstag seit 08:45 mit dem Kennzeichen „nachgetragen“

#### Scenario: Arbeitszeit in der App korrigieren

- **WHEN** Nicole in der Tagesprüfung bei Petra „Korrigieren“ wählt, 07:30 und einen Grund eingibt
- **THEN** zeigt die Tagesprüfung den Start 07:30 mit „korrigiert“

#### Scenario: Start ohne Netz

- **WHEN** Petra um 08:00 ohne Netz startet, die App schließt und um 09:00 mit Netz wieder öffnet
- **THEN** beginnt ihr Arbeitstag um 08:00, und es gibt ihn genau einmal
