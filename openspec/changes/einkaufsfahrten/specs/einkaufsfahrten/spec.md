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

### Requirement: Erstattung an die Kraft

Einkaufsfahrten im privaten Auto SHALL mit dem am Tag gültigen Kilometersatz in der Fahrtkostenabrechnung der Kraft stehen, als eigene Zeile „Einkaufsfahrt“, und Genehmigung, Unterschrift und Lohnexport wie andere Fahrten durchlaufen. Die automatisch ermittelten Fahrten MUST unverändert bleiben. Fahrten mit dem Dienstwagen MUST dokumentiert, aber mit 0,00 € geführt werden.

#### Scenario: Einkaufsfahrt in der Monatsabrechnung

- **WHEN** Petra im April 2027 eine Einkaufsfahrt über 10,0 km im privaten Auto erfasst hat und der Satz 0,30 € beträgt
- **THEN** enthält ihre Abrechnung für April die Zeile „Einkaufsfahrt“ mit 10,0 km und 3,00 € zusätzlich zu An- und Rückfahrt

#### Scenario: Dienstwagen

- **WHEN** Petra eine Einkaufsfahrt mit dem Dienstwagen erfasst
- **THEN** steht die Fahrt mit ihren Kilometern und 0,00 € in der Abrechnung

### Requirement: Keine Kosten für den Kunden

Einkaufsfahrten MUST NOT auf Leistungsnachweis, Kassenrechnung oder Privatrechnung erscheinen und MUST NOT ein Budget des Kunden belasten.

#### Scenario: Rechnung nach einer Einkaufsfahrt

- **WHEN** Petra bei Frau Meier im April eine Einkaufsfahrt erfasst hat und der April abgerechnet wird
- **THEN** nennen Leistungsnachweis und Rechnungen keine Kilometer, und ihr Budget sinkt nur um den Betrag des Einsatzes
