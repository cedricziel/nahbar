# Spec Delta

## Purpose

Nicole plant den Wochenplan als Entwurf und veröffentlicht ihn bis Donnerstag; Petra sieht ab dann ihren verbindlichen Plan der Folgewoche in der App und nur ihre eigenen Einsätze.

## ADDED Requirements

### Requirement: Entwurf bleibt für Mitarbeitende unsichtbar

Das System SHALL Einsätze, die noch nicht veröffentlicht sind, für Betreuungskräfte in keiner Abfrage liefern, bis die Woche veröffentlicht wird. Die Teamleitung MUST Entwürfe ändern können, ohne dass die Betreuungskraft etwas davon sieht.

#### Scenario: Entwurf bleibt für Mitarbeitende unsichtbar

- **Story:** S2 AK1
- **GIVEN** Nicole hat für Petra einen Einsatz bei Frau Meier in der Folgewoche geplant, noch nicht veröffentlicht
- **WHEN** Nicole ihn von 08:00 auf 08:30 Uhr verschiebt und Petra ihre Einsätze der Woche abruft
- **THEN** hat der Einsatz bei Nicole den Stand `draft` und fehlt in Petras Liste
- **AND** nach dem Veröffentlichen der Woche erscheint er bei Petra mit 08:30 Uhr

### Requirement: Nach Veröffentlichung sehen Mitarbeitende nur eigene Einsätze

Das System MUST einer Betreuungskraft ausschließlich veröffentlichte Einsätze zeigen, die ihr selbst zugeordnet sind. Einsätze anderer Mitarbeitender MUST für sie unsichtbar bleiben, auch wenn sie veröffentlicht sind. Ausgenommen sind Tag, Uhrzeit und Leistung eines Einsatzes, den jemand im Chat verknüpft hat (Change `chat`).

#### Scenario: Mitarbeitende sehen nur eigene Einsätze

- **Story:** S2 AK4
- **GIVEN** die Woche ist veröffentlicht und enthält Einsätze von Petra und von anderen Betreuungskräften
- **WHEN** Petra die Einsätze der Woche abruft
- **THEN** gehört jeder gelieferte Einsatz ihr, und kein Einsatz einer anderen Betreuungskraft ist enthalten
- **AND** Nicole sieht in derselben Woche auch die Einsätze der anderen

### Requirement: Einsatzangaben im veröffentlichten Plan

Das System SHALL je veröffentlichtem Einsatz Tag, Beginn, Ende, Kunde und Adresse des Kunden liefern, aus denen die Dauer folgt. Die Feld-App MUST sie je Einsatz anzeigen.

#### Scenario: Einsatzangaben im veröffentlichten Plan

- **Story:** S1 AK3
- **GIVEN** der veröffentlichte Einsatz von Petra bei Frau Meier am Dienstag von 09:00 bis 10:30 Uhr
- **WHEN** Petra ihre Einsätze der Woche abruft
- **THEN** enthält der Einsatz den Dienstag, Beginn 09:00 Uhr, Ende 10:30 Uhr (also 90 Minuten), den Namen von Frau Meier sowie Straße, Postleitzahl und Ort

#### Scenario: Einsatzkarte zeigt alle Angaben

- **Story:** S1 AK3
- **GIVEN** der veröffentlichte Einsatz von Petra bei Frau Meier am Dienstag von 09:00 bis 10:30 Uhr
- **WHEN** Petra die Wochenübersicht öffnet
- **THEN** zeigt die Einsatzkarte Dienstag, 09:00 bis 10:30 Uhr, „90 Min.“, Frau Meier und ihre Adresse

### Requirement: Verbindlicher Plan erkennbar

Die Feld-App SHALL eine Woche mit veröffentlichten Einsätzen als „Verbindlicher Plan“ mit dem Zeitpunkt der Veröffentlichung kennzeichnen und einen seit der Veröffentlichung geänderten Einsatz als „Geändert“. Eine Woche ohne veröffentlichten Plan MUST „Plan noch nicht veröffentlicht“ zeigen und nicht als leere Liste erscheinen. Entwürfe MUST nie als verbindlich gekennzeichnet sein.

#### Scenario: Verbindlicher Plan erkennbar

- **Story:** S1 AK2
- **GIVEN** Nicole hat die Folgewoche am Donnerstag um 14:20 Uhr veröffentlicht
- **WHEN** Petra die Wochenübersicht der Folgewoche öffnet
- **THEN** steht dort „Verbindlicher Plan, veröffentlicht am Donnerstag, 14:20 Uhr“

#### Scenario: Plan noch nicht veröffentlicht

- **Story:** S1 AK2
- **GIVEN** die Folgewoche besteht nur aus Entwürfen
- **WHEN** Petra die Wochenübersicht der Folgewoche öffnet
- **THEN** steht dort „Plan noch nicht veröffentlicht“ statt einer leeren Liste

### Requirement: Veröffentlichungsfrist der Folgewoche

Das System SHALL für jede Woche die Veröffentlichung bis zum Ende des Donnerstags der Vorwoche vorsehen, in der Zeitzone, in der der Dienst betrieben wird (`TZ`). Ab Mittwoch 00:00 Uhr der Vorwoche MUST es Zugängen mit dem Recht, den Dienstplan zu bearbeiten, die Zahl der Einsätze der Folgewoche zeigen, die in ihrem Umfang (Team oder alle) noch Entwürfe sind, und einen Hinweis (Capability `hinweise`) erzeugen. Nach Ablauf der Frist MUST die Anzeige „überfällig“ lauten. Sind alle Einsätze veröffentlicht, MUST die Erinnerung entfallen. Betreuungskräfte und Kunden MUST keine Erinnerung erhalten.

#### Scenario: Erinnerung vor der Frist

- **Story:** S1 AK1
- **GIVEN** es ist Mittwoch, und in der Folgewoche sind 3 Einsätze von Team A noch Entwürfe
- **WHEN** Nicole die Wochenansicht der Folgewoche öffnet
- **THEN** steht dort „3 Einsätze noch im Entwurf, Frist: Donnerstag“
- **AND** Nicole hat einen ungelesenen Hinweis mit derselben Aussage

#### Scenario: Frist überschritten

- **Story:** S1 AK1
- **GIVEN** es ist Freitag, und ein Einsatz der Folgewoche ist noch ein Entwurf
- **WHEN** Nicole die Wochenansicht der Folgewoche öffnet
- **THEN** steht dort „1 Einsatz noch im Entwurf, überfällig seit Donnerstag“

#### Scenario: Alles veröffentlicht

- **Story:** S1 AK1
- **GIVEN** es ist Donnerstag, und Nicole hat die Folgewoche veröffentlicht
- **WHEN** sie die Wochenansicht öffnet
- **THEN** zeigt sie keine Erinnerung, und es entsteht kein neuer Hinweis

#### Scenario: Betreuungskräfte erhalten keine Erinnerung

- **Story:** S1 AK1
- **GIVEN** es ist Mittwoch, und die Folgewoche enthält Entwürfe
- **WHEN** Petra ihre Hinweise abruft
- **THEN** enthält die Liste keine Erinnerung an die Veröffentlichung
