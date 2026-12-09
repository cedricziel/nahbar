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
- **THEN** wird der Monats-Sollwert anteilig für die verbleibenden Arbeitstage berechnet

#### Scenario: Anteilige Berechnung nach Arbeitstagen

- **WHEN** ein Mitarbeiter mit 25 Wochenstunden am 15. Februar 2027 eintritt und der Februar 20 Arbeitstage hat, von denen 10 auf den Zeitraum ab Eintritt fallen
- **THEN** zeigt das System 54,13 Soll-Stunden

#### Scenario: Soll-Stunden in der Mitarbeiterliste

- **WHEN** ein Mitarbeiter im laufenden Monat ausscheidet oder genehmigten Urlaub hat und das Büro die Mitarbeiterliste öffnet
- **THEN** zeigt die Liste für den laufenden Monat dieselben anteiligen Soll-Stunden und dieselbe Auslastung wie die Auslastungsansicht

#### Scenario: Soll-Stunden bei Austritt im Monat

- **WHEN** ein Mitarbeiter mit 25 Wochenstunden mit Ablauf des 12. Februar 2027 ausscheidet und 10 der 20 Februar-Arbeitstage bis einschließlich zum Austrittstag liegen
- **THEN** zeigt das System 54,13 Soll-Stunden

#### Scenario: Monat nach dem Austritt

- **WHEN** ein Benutzer die Auslastung oder das Dashboard für März 2027 öffnet und ein Mitarbeiter am 12. Februar 2027 ausgeschieden ist
- **THEN** erscheint der Mitarbeiter nicht in der Auslastungsliste und zählt weder zu den aktiven Mitarbeitern noch zum Soll der durchschnittlichen Auslastung

#### Scenario: Genehmigter Urlaub mindert das Soll

- **WHEN** ein Mitarbeiter mit 20 Wochenstunden im Februar 2027 (20 Arbeitstage) vom 8. bis 12. Februar genehmigten Urlaub und am 15. Februar eine genehmigte Krankmeldung hat
- **THEN** zeigt das System 60,62 Soll-Stunden (86,6 × 14 / 20), und die durchschnittliche Auslastung im Dashboard rechnet mit diesem geminderten Soll

#### Scenario: Nur genehmigte Abwesenheiten an Arbeitstagen zählen

- **WHEN** für einen Mitarbeiter im Monat ein noch offener Urlaubsantrag, eine genehmigte Abwesenheit der Art „Sonstiges" und eine genehmigte Krankmeldung über ein Wochenende oder einen Feiertag vorliegen
- **THEN** bleibt sein Monats-Sollwert unverändert

#### Scenario: Abwesenheit über den Monatswechsel

- **WHEN** ein genehmigter Urlaub vom 25. Februar bis 5. März 2027 dauert
- **THEN** mindert er das Februar-Soll nur um die zwei Arbeitstage 25. und 26. Februar

Arbeitstage sind Montag bis Freitag ohne gesetzliche Feiertage in Nordrhein-Westfalen. Eintritts- und Austrittstag zählen mit. Genehmigter Urlaub und genehmigte Krankheit mindern das Soll um den Anteil ihrer Arbeitstage im Beschäftigungszeitraum des Monats; offene, abgelehnte oder stornierte Anträge und Abwesenheiten der Art „Sonstiges" mindern es nicht. Tritt ein Mitarbeiter erst nach dem Monat ein, hat er in diesem Monat kein Soll und wird als „ohne Soll" ausgewiesen.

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

Das System SHALL die Auslastung nach Monat, Team, Beschäftigungsart und Standort filtern; der Mandant ergibt sich aus der Anmeldung. Ein Klick auf einen Mitarbeiter MUST dessen Einsätze und die beantragten oder genehmigten Abwesenheiten im gewählten Monat anzeigen. Die Auslastung steht nur Büro, PDL und Teamleitung zur Verfügung.

#### Scenario: Team filtern

- **WHEN** eine Teamleitung ein Team auswählt, auch ein fremdes
- **THEN** sieht sie die Auslastung der Mitarbeitenden dieses Teams

#### Scenario: Filteroptionen ohne ausgeschiedene Mitarbeitende

- **WHEN** ein Benutzer die Auslastung oder das Dashboard für März 2027 öffnet und das Team B oder der Standort Bonn nur Mitarbeitende hat, die am 20. Februar 2027 ausgeschieden sind
- **THEN** bieten die Team- und Standortfilter Team B und Bonn für März nicht mehr an, für Februar aber weiterhin

#### Scenario: Filter nach Beschäftigungsart

- **WHEN** ein Benutzer die Beschäftigungsart „Teilzeit" wählt
- **THEN** zeigt die Auslastungsansicht ausschließlich Mitarbeitende in Teilzeit

#### Scenario: Feldkraft ruft die Auslastung auf

- **WHEN** eine Feldkraft die Auslastung abruft
- **THEN** lehnt das System die Anfrage ab

#### Scenario: Drilldown

- **WHEN** ein Benutzer auf einen Mitarbeiter mit 62 % Auslastung klickt
- **THEN** öffnet sich die Liste der Einsätze und Abwesenheiten dieses Monats

### Requirement: Aktualität der Kennzahlen

Das System SHALL Auslastungswerte nach Änderungen an Einsätzen, Abwesenheiten oder Vertragsstunden neu berechnen. Kennzahlen MUST mit dem Zeitpunkt der letzten Berechnung gekennzeichnet sein.

#### Scenario: Einsatzänderung wirkt sofort

- **WHEN** ein Einsatz um zwei Stunden verlängert wird
- **THEN** ändern sich Plan- und Auslastungswert des Mitarbeiters ohne manuellen Neuberechnungsschritt
