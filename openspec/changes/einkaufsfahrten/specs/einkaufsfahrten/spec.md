# Spec Delta

## Purpose

Die Kraft bekommt Kilometer erstattet, die sie mit dem Kunden im eigenen Auto fährt. Der Kunde zahlt dafür nichts.

## ADDED Requirements

### Requirement: Einkaufsfahrt erfassen

Die Feld-App SHALL am laufenden Einsatz und bis zur Freigabe in der Tagesprüfung die Eingabe von Einkaufsfahrten anbieten: gefahrene Kilometer und privates Auto oder Dienstwagen. Mehrere Fahrten je Einsatz MUST möglich sein. Kilometer MUST größer als 0 und höchstens 300 sein. Während der Fahrt MUST NOT ein Standort aufgezeichnet werden. Ohne Netz MUST die App die Eingabe vormerken und später senden.

#### Scenario: Petra trägt eine Einkaufsfahrt ein

- **WHEN** Petra im Einsatz bei Frau Meier „Einkaufsfahrt“ mit 6,4 km im privaten Auto einträgt
- **THEN** steht am Einsatz eine Einkaufsfahrt mit 6,4 km, und Nicole sieht sie in der Tagesprüfung

#### Scenario: Ungültige Kilometer

- **WHEN** Petra 0 km oder einen negativen Wert einträgt
- **THEN** speichert die App nicht und nennt das Feld in einer deutschen Meldung

#### Scenario: Zwei Fahrten an einem Einsatz

- **WHEN** Petra am selben Einsatz 6,4 km im privaten Auto und danach 3,1 km im Dienstwagen einträgt
- **THEN** stehen beide Einkaufsfahrten einzeln am Einsatz

#### Scenario: Einkaufsfahrt ohne Netz

- **WHEN** Petra ohne Verbindung 6,4 km einträgt, später wieder Netz hat und die App die Eingabe wegen einer verlorenen Antwort zweimal sendet
- **THEN** zeigt die App die Fahrt bis dahin als vorgemerkt, und am Einsatz steht genau eine Einkaufsfahrt mit 6,4 km

#### Scenario: Einsatz schon geprüft

- **WHEN** Nicole den Einsatz in der Tagesprüfung freigegeben hat und Petra danach eine Einkaufsfahrt einträgt
- **THEN** lehnt Nahbar die Eingabe mit `409` und einer deutschen Meldung ab

#### Scenario: Fremder Einsatz

- **WHEN** eine andere Kraft, ein Kundenzugang oder ein Zugang eines anderen Mandanten an Petras Einsatz eine Einkaufsfahrt einträgt
- **THEN** lehnt Nahbar die Eingabe ab, und am Einsatz steht keine Fahrt

### Requirement: Einkaufsfahrt berichtigen

Wer Fahrten korrigieren darf, SHALL die Kilometer einer Einkaufsfahrt mit Begründung ändern oder die Fahrt mit Begründung verwerfen können, solange ihre Abrechnung nicht eingereicht oder genehmigt ist. Eine verworfene Fahrt MUST NOT erstattet werden. Für geänderte Kilometer MUST dieselbe Grenze gelten wie bei der Eingabe.

#### Scenario: Doppelt erfasste Fahrt verwerfen

- **WHEN** Nicole eine doppelt erfasste Einkaufsfahrt mit der Begründung „doppelt erfasst“ verwirft
- **THEN** fehlt die Fahrt in Tagesprüfung und Abrechnung, und das Protokoll nennt Nicole und die Begründung

### Requirement: Erstattung an die Kraft

Einkaufsfahrten im privaten Auto SHALL mit dem am Tag gültigen Kilometersatz in der Fahrtkostenabrechnung der Kraft stehen, als eigene Zeile „Einkaufsfahrt“, und Genehmigung, Unterschrift und Lohnexport wie andere Fahrten durchlaufen. PDF und Einzel-CSV MUST die Zeile ebenso nennen. Die automatisch ermittelten Fahrten MUST unverändert bleiben. Fahrten mit dem Dienstwagen MUST dokumentiert, aber mit 0,00 € geführt werden.

#### Scenario: Einkaufsfahrt in der Monatsabrechnung

- **WHEN** Petra im April 2027 eine Einkaufsfahrt über 10,0 km im privaten Auto erfasst hat und der Satz 0,30 € beträgt
- **THEN** enthält ihre Abrechnung für April die Zeile „Einkaufsfahrt“ mit 10,0 km und 3,00 € zusätzlich zu An- und Rückfahrt

#### Scenario: Dienstwagen

- **WHEN** Petra eine Einkaufsfahrt mit dem Dienstwagen erfasst
- **THEN** steht die Fahrt mit ihren Kilometern und 0,00 € in der Abrechnung

### Requirement: Nachgereichte Fahrten

Eine eingereichte, genehmigte oder unterschriebene Fahrtkostenabrechnung MUST durch eine später erfasste Einkaufsfahrt unverändert bleiben; die Fahrt SHALL gespeichert werden und offen bleiben. Ist die Abrechnung des Monats noch ein Entwurf oder abgelehnt, MUST die Fahrt in diese Abrechnung kommen.

#### Scenario: Fahrt bei offenem Entwurf

- **WHEN** Petras Abrechnung für April noch ein Entwurf ist und eine Einkaufsfahrt über 10,0 km dazukommt
- **THEN** enthält der Entwurf die Fahrt, und seine Summe steigt um 3,00 €

### Requirement: Nachtragsabrechnung

Das Büro SHALL für einen Monat mit abgeschlossener Abrechnung eine Nachtragsabrechnung erstellen können. Sie MUST nur die offenen Fahrten enthalten, als „Nachtrag“ gekennzeichnet sein und Genehmigung, Unterschrift und Lohnexport wie jede Abrechnung durchlaufen. Ohne offene Fahrten MUST eine zweite Abrechnung abgelehnt werden. Die Fahrtkostenseite MUST die Kräfte mit nachgereichten Fahrten des Monats nennen.

#### Scenario: Fahrt nach der Unterschrift

- **WHEN** Petra ihre Abrechnung für April unterschrieben hat und danach eine Einkaufsfahrt vom 30. April über 10,0 km eintrifft
- **THEN** behält die unterschriebene Abrechnung Kilometer und Betrag, und eine neue Abrechnung für April enthält als „Nachtrag“ nur diese Fahrt mit 3,00 €

### Requirement: Keine Kosten für den Kunden

Einkaufsfahrten MUST NOT auf Leistungsnachweis, Kassenrechnung oder Privatrechnung erscheinen und MUST NOT ein Budget des Kunden belasten.

#### Scenario: Rechnung nach einer Einkaufsfahrt

- **WHEN** Petra bei Frau Meier im April eine Einkaufsfahrt erfasst hat und der April abgerechnet wird
- **THEN** nennen Leistungsnachweis und Rechnungen keine Kilometer, und ihr Budget sinkt nur um den Betrag des Einsatzes
