# Spec Delta

## Purpose

Auslastung je Mitarbeiter transparent machen: vertragliches Soll, geplante Einsätze und tatsächlich erbrachte Stunden im Monatsvergleich.

## ADDED Requirements

### Requirement: Soll-Stunden

Das System SHALL je Mitarbeiter aus den vertraglichen Wochenstunden einen Monats-Sollwert ableiten. Der Berechnungsfaktor MUST konfigurierbar sein und standardmäßig 4,33 betragen.

#### Scenario: Soll-Stunden für Teilzeit

- **WHEN** ein Mitarbeiter 25 Wochenstunden hat
- **THEN** zeigt das System 108,25 Soll-Stunden für einen vollen Monat

#### Scenario: Soll-Stunden bei Eintritt im Monat

- **WHEN** ein Mitarbeiter am 15. eines Monats eintritt
- **THEN** wird der Monats-Sollwert anteilig für die verbleibenden Tage berechnet

### Requirement: Plan- und Ist-Stunden

Das System SHALL je Mitarbeiter die geplanten Stunden aus veröffentlichten Einsätzen und die tatsächlichen Stunden aus abgeschlossenen Einsätzen berechnen. Beide Werte MUST getrennt ausgewiesen werden.

#### Scenario: Plan und Ist nebeneinander

- **WHEN** ein Mitarbeiter 120 Soll-, 110 Plan- und 104 Ist-Stunden hat
- **THEN** zeigt die Auslastungsansicht alle drei Werte und die Differenzen

### Requirement: Auslastungsgrad

Das System SHALL den Auslastungsgrad als Verhältnis von Ist-Stunden zu Soll-Stunden sowie von Plan-Stunden zu Soll-Stunden berechnen und als Prozentwert darstellen. Werte unter 70 % MUST als Unterauslastung, Werte über 100 % MUST als Überauslastung markiert werden.

#### Scenario: Unterauslastung

- **WHEN** ein Mitarbeiter 60 Ist-Stunden bei 100 Soll-Stunden hat
- **THEN** markiert das System ihn mit 60 % als unterausgelastet

#### Scenario: Überauslastung

- **WHEN** ein Mitarbeiter 105 Ist-Stunden bei 100 Soll-Stunden hat
- **THEN** markiert das System ihn mit 105 % als überausgelastet

### Requirement: Überstunden und Unterstunden

Das System SHALL die Differenz zwischen Ist- und Soll-Stunden als Über- oder Unterstunden je Monat ausweisen. Der Wert MUST auch als Summe über mehrere Monate filterbar sein.

#### Scenario: Überstunden im Monat

- **WHEN** ein Mitarbeiter 108 Ist-Stunden bei 100 Soll-Stunden hat
- **THEN** zeigt das System +8 Überstunden

#### Scenario: Jahresübersicht

- **WHEN** ein Benutzer den Zeitraum Januar bis Juni wählt
- **THEN** summiert das System die monatlichen Differenzen

### Requirement: Filter und Drilldown

Das System SHALL die Auslastung nach Monat, Team, Standort und Mandant filtern. Ein Klick auf einen Mitarbeiter MUST dessen Einsätze und Abwesenheiten im gewählten Zeitraum anzeigen.

#### Scenario: Team filtern

- **WHEN** eine Teamleitung ihr Team auswählt
- **THEN** sieht sie ausschließlich die Auslastung der eigenen Mitarbeiter

#### Scenario: Drilldown

- **WHEN** ein Benutzer auf einen Mitarbeiter mit 62 % Auslastung klickt
- **THEN** öffnet sich die Liste der Einsätze und Abwesenheiten dieses Monats

### Requirement: Aktualität der Kennzahlen

Das System SHALL Auslastungswerte nach Änderungen an Einsätzen, Abwesenheiten oder Vertragsstunden neu berechnen. Kennzahlen MUST mit dem Zeitpunkt der letzten Berechnung gekennzeichnet sein.

#### Scenario: Einsatzänderung wirkt sofort

- **WHEN** ein Einsatz um zwei Stunden verlängert wird
- **THEN** ändern sich Plan- und Auslastungswert des Mitarbeiters ohne manuellen Neuberechnungsschritt
