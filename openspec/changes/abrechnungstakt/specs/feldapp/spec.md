# Spec Delta

## Purpose

Ende des Einsatzes in der Feld-App: Stopp per Tipp, Kommentar bei Abweichung von der Planzeit und freiwilliger Bericht.

## ADDED Requirements

### Requirement: Einsatz beenden

Das System SHALL beim Tipp auf „Einsatz beenden“ den laufenden Einsatz einer Feldkraft mit der Uhrzeit des Check-outs abschließen. Der Einsatz MUST danach den Status `completed` und ein tatsächliches Ende haben. Ein weiterer Check-out desselben Einsatzes MUST den abgeschlossenen Einsatz unverändert zurückgeben.

#### Scenario: Einsatz beenden

- **Story:** S5 AK1
- **GIVEN** Petra (feld@) hat den Einsatz bei Frau Meier gestartet
- **WHEN** Petra auf „Einsatz beenden“ tippt
- **THEN** hat der Einsatz den Status `completed` mit dem Ende des Check-outs, und ein zweiter Check-out liefert denselben Einsatz unverändert zurück

### Requirement: Kommentar bei Abweichung von der Planzeit

Das System SHALL beim Check-out einen Kommentar zur Abweichung verlangen, wenn die Ist-Dauer um mehr als 30 Minuten von der Plandauer abweicht, nach oben oder nach unten. Die Abweichung zählt in ganzen Minuten, angefangene Minuten zählen nicht mit; eine Abweichung von genau 30 Minuten MUST ohne Kommentar möglich sein. Ohne Kommentar MUST das System den Check-out mit `422 Unprocessable Entity` und einer deutschen Meldung zum Feld `deviationComment` ablehnen und den Einsatz unverändert lassen. Der Kommentar MUST getrennt vom freiwilligen Bericht gespeichert und für Teamleitung und Büro sichtbar sein. Die App MUST den Kommentar beim Stopp abfragen, bevor sie den Check-out in die Warteschlange legt. Der Pflichtkommentar bei Absage und Ausfall ist nicht Teil dieser Anforderung (siehe `einsatzkorrekturen`).

#### Scenario: Zu langer Einsatz braucht einen Kommentar

- **Story:** S5 AK4
- **GIVEN** der Einsatz bei Frau Meier war von 10:00 bis 11:00 geplant, Petra hat um 10:00 begonnen
- **WHEN** Petra um 11:40 ohne Kommentar auscheckt
- **THEN** antwortet die API mit `422 Unprocessable Entity` zum Feld `deviationComment`, und der Einsatz bleibt `in_progress`; mit dem Kommentar „Frau Meier wollte noch spazieren gehen“ gelingt derselbe Check-out und der Kommentar steht am Einsatz

#### Scenario: Zu kurzer Einsatz braucht einen Kommentar

- **Story:** S5 AK4
- **GIVEN** der Einsatz bei Frau Meier war von 10:00 bis 11:00 geplant, Petra hat um 10:00 begonnen
- **WHEN** Petra um 10:25 ohne Kommentar auscheckt
- **THEN** antwortet die API mit `422 Unprocessable Entity` zum Feld `deviationComment`, und der Einsatz bleibt `in_progress`

#### Scenario: Abweichung bis 30 Minuten

- **Story:** S5 AK4
- **GIVEN** der Einsatz bei Frau Meier war von 10:00 bis 11:00 geplant, Petra hat um 10:00 begonnen
- **WHEN** Petra um 11:30 oder um 10:30 ohne Kommentar auscheckt
- **THEN** gelingt der Check-out ohne Kommentar

#### Scenario: Kommentar in der App abfragen

- **Story:** S5 AK4
- **WHEN** Petra in der App einen Einsatz mit mehr als 30 Minuten Abweichung beendet
- **THEN** zeigt die App vor dem Check-out ein Pflichtfeld „Kommentar zur Abweichung“ mit der Abweichung in Minuten, und ohne Text bleibt „Einsatz beenden“ gesperrt, auch ohne Netzverbindung

### Requirement: Bericht zum Einsatz bleibt freiwillig

Das System SHALL beim Check-out einen kurzen Bericht zu Besonderheiten als Notiz oder Sprachmemo ermöglichen, ihn aber niemals verlangen. Ein Check-out ohne Notiz und ohne Sprachmemo MUST gelingen, sofern keine Abweichung über 30 Minuten einen Kommentar erfordert.

#### Scenario: Bericht ist optional

- **Story:** S6 AK1
- **GIVEN** Petra hat einen Einsatz bei Frau Meier gestartet und ist im Rahmen der Planzeit geblieben
- **WHEN** Petra ohne Notiz und ohne Sprachmemo auscheckt
- **THEN** ist der Einsatz `completed` und hat eine leere Notiz
