# Spec Delta

## Purpose

Die Einsatzzeit geht je angefangene Viertelstunde in die Abrechnung, während die tatsächliche Zeit unverändert gespeichert bleibt.

## ADDED Requirements

### Requirement: Abrechnung je angefangene Viertelstunde

Das System SHALL die abrechenbare Dauer eines abgeschlossenen Einsatzes aus der Ist-Dauer (Check-out minus Check-in) auf volle 15 Minuten aufrunden. Der Takt MUST je Einsatz gelten, nicht erst über die Summe mehrerer Einsätze. Eine Ist-Dauer, die ein Vielfaches von 15 Minuten ist, MUST unverändert bleiben. Der Betrag MUST sich aus den abrechenbaren Minuten und dem Stundensatz der Leistung ergeben. Der Takt MUST auch für Einsätze mit korrigierten Zeiten und für nachgetragene Einsätze gelten.

#### Scenario: Angefangene Viertelstunde wird berechnet

- **Story:** S5 AK2
- **GIVEN** Petra (feld@) hat bei Frau Meier um 10:02 ein- und um 10:40 ausgecheckt, die Leistung kostet 30,00 € je Stunde
- **WHEN** das Büro (demo@) die Abrechnungsvorschau für Frau Meier öffnet
- **THEN** weist die Vorschau für diesen Einsatz 45 abrechenbare Minuten und 22,50 € aus

#### Scenario: Volle Viertelstunde bleibt unverändert

- **Story:** S5 AK2
- **GIVEN** Petra hat bei Frau Meier um 10:00 ein- und um 10:45 ausgecheckt
- **WHEN** das Büro die Abrechnungsvorschau öffnet
- **THEN** weist die Vorschau für diesen Einsatz 45 abrechenbare Minuten aus

#### Scenario: Aufrunden je Einsatz

- **Story:** S5 AK2
- **GIVEN** Petra hat bei Frau Meier zwei Einsätze von je 20 Minuten Ist-Dauer am selben Tag abgeschlossen
- **WHEN** das Büro die Abrechnungsvorschau öffnet
- **THEN** weist die Vorschau 60 abrechenbare Minuten aus, nicht 45 für die Summe von 40 Minuten

#### Scenario: Ist-Zeit bleibt gespeichert

- **Story:** S5 AK2
- **GIVEN** Petra hat bei Frau Meier um 10:02 ein- und um 10:40 ausgecheckt und das Büro hat die Rechnung erzeugt
- **WHEN** Nicole (team@) den Einsatz öffnet und das Büro den Leistungsnachweis abruft
- **THEN** zeigen beide Beginn 10:02, Ende 10:40 und eine Dauer von 38 Minuten, während die Rechnung 45 Minuten nennt
