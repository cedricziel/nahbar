# Spec Delta

## Purpose

Mitarbeitende, Teamleitungen und Kundinnen erfahren in der App von Änderungen, die sie betreffen, ohne jeden Einsatz einzeln zu öffnen.

## ADDED Requirements

### Requirement: Eigene Hinweise lesen

Das System SHALL jedem Zugang seine eigenen Hinweise mit Text, Art, Zeitpunkt, Lesestatus und dem zugehörigen Einsatz liefern, neueste zuerst, und die Zahl der ungelesenen Hinweise. Ein Zugang MUST ausschließlich eigene Hinweise lesen und als gelesen markieren können. Gelesene Hinweise MUST nach 30 Tagen, ungelesene nach 90 Tagen verschwinden.

#### Scenario: Petra sieht nur ihre Hinweise

- **GIVEN** Petra und Nicole haben je einen Hinweis
- **WHEN** Petra ihre Hinweise abruft
- **THEN** enthält die Liste nur ihren Hinweis, und die Zahl der ungelesenen Hinweise ist 1

#### Scenario: Hinweis als gelesen markieren

- **WHEN** Petra ihren ungelesenen Hinweis als gelesen markiert
- **THEN** zeigt die Zahl der ungelesenen Hinweise 0 und der Hinweis bleibt in der Liste

#### Scenario: Fremden Hinweis markieren

- **WHEN** Petra versucht, den Hinweis von Nicole als gelesen zu markieren
- **THEN** antwortet das System mit `404`, und Nicoles Hinweis bleibt ungelesen

### Requirement: Hinweis bei Änderung eines veröffentlichten Einsatzes

Das System MUST der zugeordneten Betreuungskraft sofort einen Hinweis erzeugen, wenn ein veröffentlichter Einsatz Tag, Uhrzeit oder Mitarbeiter:in ändert. Der Hinweis nennt Kunde, bisherigen und neuen Tag und Uhrzeit. Bei einem Wechsel der Mitarbeiter:in MUST sowohl die bisherige als auch die neue Betreuungskraft einen Hinweis erhalten. Änderungen an Entwürfen MUST keinen Hinweis auslösen, weil die Betreuungskraft sie nicht sieht.

#### Scenario: Verschobener Einsatz

- **Story:** S1 AK4
- **GIVEN** der Einsatz von Petra bei Frau Meier am Dienstag um 09:00 Uhr ist veröffentlicht
- **WHEN** Nicole ihn auf 10:00 Uhr verschiebt
- **THEN** hat Petra sofort einen ungelesenen Hinweis „Einsatz bei Frau Meier am Dienstag verschoben: 09:00 Uhr auf 10:00 Uhr“

#### Scenario: Entwurf ändern

- **Story:** S1 AK4
- **GIVEN** ein Einsatz von Petra im Entwurf der Folgewoche
- **WHEN** Nicole ihn auf 10:00 Uhr verschiebt
- **THEN** erhält Petra keinen Hinweis

#### Scenario: Wechsel der Mitarbeiterin

- **Story:** S1 AK4
- **GIVEN** der veröffentlichte Einsatz von Petra bei Frau Meier am Dienstag
- **WHEN** Nicole ihn einer anderen Betreuungskraft zuweist
- **THEN** erhalten Petra („Einsatz entfällt“) und die neue Betreuungskraft („neuer Einsatz“) je einen Hinweis

### Requirement: Hinweise in der App anzeigen

Die App SHALL die Zahl ungelesener Hinweise an der Glocke zeigen, die Hinweise als Liste anbieten und beim Tippen auf einen Hinweis den zugehörigen Einsatz öffnen und den Hinweis als gelesen markieren. Ohne ungelesene Hinweise MUST die Glocke ohne Zahl erscheinen.

#### Scenario: Glocke zeigt ungelesene Hinweise

- **Story:** S1 AK4
- **GIVEN** Petra hat zwei ungelesene Hinweise
- **WHEN** sie die App öffnet
- **THEN** zeigt die Glocke die Zahl 2, und ein Tipp auf einen Hinweis öffnet den Einsatz und senkt die Zahl auf 1

#### Scenario: Keine Hinweise

- **WHEN** Petra keine ungelesenen Hinweise hat
- **THEN** zeigt die Glocke keine Zahl, und die Liste sagt „Keine neuen Benachrichtigungen“

### Requirement: Hinweise folgen den Betroffenenrechten

Das System MUST die Hinweise einer Person in ihre Datenauskunft aufnehmen (`hinweise.json`) und beim Löschen oder Archivieren einer Kundin oder Mitarbeiterin die Hinweise löschen, die an ihre Zugänge gingen oder, bei einer Kundin, von ihren Einsätzen handeln, weil der Text Kunde, Tag und Uhrzeit nennt.

#### Scenario: Kundin wird gelöscht

- **GIVEN** Petra hat einen Hinweis zur Absage eines Einsatzes von Frau Meier
- **WHEN** Frau Meier gelöscht oder archiviert wird
- **THEN** ist der Hinweis gelöscht, und Hinweise ohne Bezug zu Frau Meier bleiben

#### Scenario: Mitarbeiterin wird gelöscht

- **GIVEN** Petra hat Hinweise
- **WHEN** Petra gelöscht oder archiviert wird
- **THEN** sind ihre Hinweise gelöscht

#### Scenario: Datenauskunft nennt die Hinweise

- **WHEN** das Büro die Datenauskunft für Petra abruft
- **THEN** enthält sie `hinweise.json` mit ihren Hinweisen, aber nicht den Grund einer Absage
