# Spec Delta

## Purpose

Nicole erfasst im Voraus, wann ein Kunde nicht betreut werden kann, damit die betroffenen Einsätze entfallen und die Betreuungskräfte es wissen.

## ADDED Requirements

### Requirement: Kundenabwesenheit erfassen

Das System SHALL Zugängen mit dem Recht, den Dienstplan zu bearbeiten, erlauben, für einen Kunden ihres Umfangs eine Abwesenheit mit Beginn, Ende und Grund zu erfassen. Der Grund MUST aus Urlaub, Krankenhaus, Reha oder Kur und Sonstiges gewählt werden. Das Ende MUST am oder nach dem Beginn und nicht vor dem heutigen Tag liegen. Der Beginn darf in der Vergangenheit liegen, etwa bei einer Einlieferung am selben Tag. Zwei Abwesenheiten desselben Kunden MUST sich nicht überschneiden. Eine Abwesenheit MUST höchstens sechs Monate dauern, damit ein Tippfehler im Jahr nicht die Einsätze eines Kunden über Jahre aussetzt; das System antwortet sonst mit `422` und einer deutschen Meldung am Feld „Ende“.

#### Scenario: Frau Meier ist im Krankenhaus

- **Story:** S12 AK5
- **WHEN** Nicole für Frau Meier eine Abwesenheit vom 15. bis 28. Dezember mit Grund „Krankenhaus“ erfasst
- **THEN** speichert das System sie, und das Kundendetail zeigt „Abwesend 15.12. bis 28.12.“

#### Scenario: Ende vor Beginn

- **WHEN** Nicole als Ende den 10. Dezember und als Beginn den 15. Dezember eingibt
- **THEN** antwortet das System mit `422` und einer deutschen Meldung am Feld „Ende“

#### Scenario: Überschneidung

- **GIVEN** Frau Meier ist vom 15. bis 28. Dezember abwesend
- **WHEN** Nicole eine weitere Abwesenheit vom 24. Dezember bis 5. Januar erfasst
- **THEN** antwortet das System mit `409` und nennt die bestehende Abwesenheit

#### Scenario: Zu lange Abwesenheit

- **WHEN** Nicole eine Abwesenheit von mehr als sechs Monaten erfasst
- **THEN** antwortet das System mit `422` und der Meldung, dass eine Abwesenheit höchstens 6 Monate dauern darf, und nichts wird ausgesetzt

### Requirement: Einsätze der Abwesenheit werden ausgesetzt

Das System SHALL beim Erfassen alle geplanten Einsätze des Kunden im Zeitraum, die nach dem Ende des heutigen Tages beginnen, auf `cancelled` setzen und mit dem Hinweis „Kunde abwesend“ kennzeichnen. Ein ausgesetzter Einsatz MUST kein Ausfall sein und MUST NOT abgerechnet werden. Einsätze, die nach dem Erfassen im Zeitraum entstehen, MUST ebenso ausgesetzt werden. Einsätze, die heute oder früher beginnen, MUST unverändert bleiben und in der Antwort als „noch zu entscheiden“ erscheinen. Einsätze anderer Kunden MUST unberührt bleiben.

#### Scenario: Einsätze werden ausgesetzt

- **Story:** S12 AK5
- **GIVEN** Frau Meier hat im Zeitraum 15. bis 28. Dezember vier geplante Einsätze bei Petra und einen bei einer anderen Kundin
- **WHEN** Nicole die Abwesenheit „Krankenhaus“ erfasst
- **THEN** haben Frau Meiers vier Einsätze den Status `cancelled` mit „Kunde abwesend“, und der Einsatz der anderen Kundin bleibt `planned`
- **AND** die Antwort nennt die Zahl 4 der ausgesetzten Einsätze

#### Scenario: Ausgesetzte Einsätze werden nicht abgerechnet

- **Story:** S12 AK5
- **WHEN** das Büro für Frau Meier nach dem Aussetzen die Rechnung des Monats erzeugt
- **THEN** enthält sie keinen der ausgesetzten Einsätze, und keiner ist ein Ausfall

#### Scenario: Serie läuft in die Abwesenheit hinein

- **Story:** S12 AK5
- **GIVEN** Frau Meier ist vom 15. bis 28. Dezember abwesend, und ihre wöchentliche Serie erzeugt einen weiteren Einsatz am 22. Dezember
- **WHEN** das System den Einsatz anlegt
- **THEN** hat er sofort den Status `cancelled` mit „Kunde abwesend“

#### Scenario: Einsatz am Erfassungstag

- **GIVEN** Frau Meier hat heute um 14:00 Uhr einen geplanten Einsatz
- **WHEN** Nicole heute eine Abwesenheit ab heute erfasst
- **THEN** bleibt der Einsatz von heute `planned` und erscheint als „noch zu entscheiden“, und Nicole kann ihn als Absage erfassen

### Requirement: Betreuungskräfte werden informiert

Das System MUST jeder Betreuungskraft, deren veröffentlichter Einsatz ausgesetzt wurde, sofort einen Hinweis (Capability `hinweise`) mit Kunde, Zeitraum und Zahl der ausgesetzten Einsätze zustellen, einen je Betreuungskraft und Abwesenheit. Der Hinweis MUST den Grund nicht nennen. Für ausgesetzte Entwürfe MUST kein Hinweis entstehen. Ein ausgesetzter Einsatz MUST als geprüft gelten, weil ihn niemand prüfen muss und er sonst die Freigabe seines Monats blockierte.

#### Scenario: Petra erfährt von den ausgesetzten Einsätzen

- **Story:** S12 AK5
- **GIVEN** vier veröffentlichte Einsätze von Petra bei Frau Meier liegen im Zeitraum
- **WHEN** Nicole die Abwesenheit erfasst
- **THEN** hat Petra einen ungelesenen Hinweis „Frau Meier ist vom 15.12. bis 28.12. abwesend, 4 Einsätze entfallen“
- **AND** der Hinweis nennt „Krankenhaus“ nicht

#### Scenario: Ausgesetzter Entwurf

- **GIVEN** der Einsatz von Petra bei Frau Meier im Zeitraum ist noch ein Entwurf
- **WHEN** Nicole die Abwesenheit erfasst
- **THEN** wird der Einsatz ausgesetzt, und Petra erhält keinen Hinweis

### Requirement: Abwesenheit verkürzen oder aufheben

Das System SHALL beim Verkürzen oder Aufheben einer Kundenabwesenheit die dadurch ausgesetzten Einsätze, die außerhalb des neuen Zeitraums liegen und noch nicht begonnen haben, wieder auf `planned` setzen und die betroffenen Betreuungskräfte erneut informieren. Einsätze, die vor der Abwesenheit schon abgesagt waren oder die eine andere Abwesenheit aussetzt, MUST abgesagt bleiben. Ein Einsatz, der schon begonnen hat oder in einem zur Abrechnung freigegebenen Monat liegt, MUST abgesagt bleiben. Pro Betreuungskraft MUST ein Hinweis entstehen. Das Ändern des Zeitraums MUST die Einsätze, die der neue Zeitraum zusätzlich umfasst, wie beim Erfassen aussetzen, und Zeitraum und Grund MUST denselben Regeln folgen wie beim Erfassen; ein Ende vor heute ist beim Ändern erlaubt, weil der Kunde früher zurück sein kann.

#### Scenario: Frau Meier ist früher zurück

- **GIVEN** Frau Meier ist vom 15. bis 28. Dezember abwesend, vier Einsätze sind ausgesetzt, und ein Einsatz war schon vorher abgesagt
- **WHEN** Nicole die Abwesenheit auf den 18. Dezember verkürzt
- **THEN** sind die ausgesetzten Einsätze nach dem 18. Dezember wieder `planned`, der vorher abgesagte bleibt `cancelled`
- **AND** Petra erhält einen Hinweis, dass die Einsätze wieder stattfinden

#### Scenario: Abwesenheit aufheben

- **GIVEN** Frau Meier ist vom 15. bis 28. Dezember abwesend, und zwei Einsätze sind ausgesetzt
- **WHEN** Nicole die Abwesenheit aufhebt
- **THEN** sind beide Einsätze wieder `planned` ohne Absagegrund und Absagezeitpunkt, die Abwesenheit steht nicht mehr in der Liste, und das Audit-Protokoll enthält das Aufheben

#### Scenario: Begonnener Einsatz und freigegebener Monat

- **GIVEN** ein ausgesetzter Einsatz hat schon begonnen, ein anderer liegt in einem freigegebenen Monat
- **WHEN** Nicole die Abwesenheit aufhebt
- **THEN** bleiben beide `cancelled`

#### Scenario: Abwesenheit verlängern

- **GIVEN** Frau Meier ist vom 15. bis 18. Dezember abwesend und hat am 26. Dezember einen geplanten Einsatz
- **WHEN** Nicole die Abwesenheit bis zum 28. Dezember verlängert
- **THEN** ist der Einsatz vom 26. Dezember ausgesetzt, und Petra erhält einen Hinweis darüber

#### Scenario: Ausgesetzter Einsatz blockiert die Monatsfreigabe nicht

- **GIVEN** ein ausgesetzter Einsatz liegt im vergangenen Monat
- **WHEN** die Teamleitung die Übersicht der Monatsfreigabe öffnet
- **THEN** steht der ausgesetzte Einsatz nicht unter den offenen Einsätzen

#### Scenario: Serie wartet auf eine Abwesenheit, die gerade erfasst wird

- **GIVEN** das Büro erfasst gerade eine Abwesenheit, und ihr Zeitraum ist noch nicht gespeichert
- **WHEN** zur selben Zeit die Serie des Kunden neue Einsätze im Zeitraum anlegt
- **THEN** wartet sie auf die Abwesenheit, und die neuen Einsätze sind ausgesetzt

### Requirement: Kundenabwesenheiten folgen den Betroffenenrechten

Das System MUST die Abwesenheiten eines Kunden in seine Datenauskunft aufnehmen (`abwesenheiten.json`, die Audit-Einträge der Abwesenheiten, auch der aufgehobenen, in `protokoll.json`). Beim Löschen oder Archivieren des Kunden MUST das System seine Abwesenheiten, deren Änderungsverlauf und die Datenkopien in den Audit-Einträgen löschen, weil der Grund einer Abwesenheit, etwa ein Krankenhausaufenthalt, ein Gesundheitsdatum ist.

#### Scenario: Kunde wird gelöscht oder archiviert

- **GIVEN** Frau Meier hat eine Abwesenheit „Krankenhaus“ und hatte eine aufgehobene
- **WHEN** sie gelöscht oder archiviert wird
- **THEN** sind ihre Abwesenheiten, deren Änderungsverlauf und die Datenkopien ihrer Audit-Einträge gelöscht

#### Scenario: Datenauskunft nennt die Abwesenheiten

- **WHEN** das Büro die Datenauskunft für Frau Meier abruft
- **THEN** enthält sie `abwesenheiten.json` mit ihren Abwesenheiten und in `protokoll.json` die Audit-Einträge dazu
