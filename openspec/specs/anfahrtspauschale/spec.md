# anfahrtspauschale Specification

## Purpose

Matthias rechnet zu jedem Einsatz „Unterstützung im Alltag“ eine Anfahrtspauschale ab, ohne sie von Hand auf jede Rechnung zu setzen.

## Requirements

### Requirement: Pauschale Leistungen im Katalog

Jede Leistung im Katalog SHALL eine Abrechnungsart haben: „nach Zeit“ oder „pauschal je Einsatz“. Bestehende Leistungen MUST „nach Zeit“ sein. Der Preis einer pauschalen Leistung MUST der Betrag je Einsatz sein und SHALL wie andere Preise mit Gültigkeitsdatum geändert werden können. Ein Einsatz mit einer pauschalen Leistung MUST unabhängig von seiner Dauer genau einmal zum Preis des Einsatztages abgerechnet werden. Nur das Büro MUST die Abrechnungsart ändern dürfen.

#### Scenario: Anfahrtspauschale anlegen

- **WHEN** Matthias im Katalog die Leistung „Anfahrtspauschale“ mit der Abrechnungsart „pauschal je Einsatz“ und dem Preis 5,00 € anlegt
- **THEN** zeigt der Katalog sie mit „5,00 € je Einsatz“, und bestehende Leistungen zeigen weiter ihren Preis je Stunde

#### Scenario: Pauschale unabhängig von der Dauer

- **WHEN** für Frau Meier im März ein Einsatz von 45 Minuten und einer von 3 Stunden mit der Leistung „Anfahrtspauschale“ zu 5,00 € abgeschlossen und abgerechnet werden
- **THEN** enthält die Rechnung die Position „Anfahrtspauschale“ mit Anzahl 2 und 10,00 €

### Requirement: Zusatzleistung automatisch abrechnen

Eine Leistung „nach Zeit“ SHALL eine aktive pauschale Leistung als Zusatzleistung nennen können. Eine pauschale Leistung MUST keine Zusatzleistung haben. Beim Erzeugen einer Rechnung MUST das System für jeden abgerechneten Einsatz der Hauptleistung die Zusatzleistung genau einmal berechnen, zum Preis, der am Einsatztag gilt, und je Preis eine Position mit Anzahl, Einzelpreis und Betrag bilden. Ein Einsatz in Doppelbesetzung MUST die Zusatzleistung einmal auslösen, nicht je Kraft. Ein Ausfall MUST keine Zusatzleistung auslösen. Wird die Rechnung storniert, MUST die Zusatzleistung mit den Einsätzen wieder frei werden und bei der nächsten Rechnung neu entstehen. Rechnungen, die vor dem Festlegen der Zusatzleistung erzeugt wurden, MUST unverändert bleiben.

#### Scenario: Anfahrtspauschale zu jedem Einsatz

- **WHEN** „Unterstützung im Alltag“ zu 30,00 € je Stunde die Zusatzleistung „Anfahrtspauschale“ zu 5,00 € nennt und für Frau Meier im März vier Einsätze zu je 90 Minuten abgerechnet werden
- **THEN** enthält die Rechnung die Position „Unterstützung im Alltag“ mit 6:00 Stunden und 180,00 € und die Position „Anfahrtspauschale“ mit Anzahl 4 und 20,00 €, zusammen 200,00 €

#### Scenario: Doppelbesetzung mit einer Pauschale

- **WHEN** Petra und eine Kollegin am 10. März gemeinsam einen Einsatz „Unterstützung im Alltag“ bei Frau Meier leisten und der März abgerechnet wird
- **THEN** enthält die Rechnung für diesen Tag eine Anfahrtspauschale, nicht zwei

#### Scenario: Ausfall ohne Pauschale

- **WHEN** Frau Meier im März einen Einsatz kurzfristig absagt und der Ausfall abgerechnet wird
- **THEN** enthält die Ausfallrechnung keine Anfahrtspauschale

#### Scenario: Preisänderung im Monat

- **WHEN** die Anfahrtspauschale bis 14. März 5,00 € und ab 15. März 6,00 € kostet und Frau Meier je zwei Einsätze vor und nach dem 15. März hat
- **THEN** enthält die Märzrechnung zwei Positionen „Anfahrtspauschale“: Anzahl 2 zu 5,00 € und Anzahl 2 zu 6,00 €

#### Scenario: Storno gibt die Pauschale frei

- **WHEN** Nicole die Märzrechnung von Frau Meier storniert und neu erzeugt
- **THEN** enthält die neue Rechnung die Anfahrtspauschale wieder mit derselben Anzahl, und keine Pauschale ist doppelt berechnet

#### Scenario: Unzulässige Zusatzleistung

- **WHEN** Matthias der „Anfahrtspauschale“ selbst eine Zusatzleistung geben oder einer Leistung eine zeitbasierte Leistung als Zusatzleistung zuordnen will
- **THEN** lehnt das System die Änderung mit `422` und einer deutschen Meldung am Feld „Zusatzleistung“ ab

### Requirement: Pauschale im Budget

Die Zusatzleistung SHALL wie die Hauptleistung Budget verbrauchen: im Budgetkonto im Leistungsmonat des Einsatzes, in der Budgetprüfung beim Ausstellen, in der Aufteilung bei Überschreitung und in den Budgetwarnungen. Erbrachte, noch nicht abgerechnete Einsätze MUST ihre künftige Pauschale bereits mitzählen.

#### Scenario: Pauschale verbraucht das Budget

- **WHEN** Frau Meier im März 131,00 € verfügbar hat und ihre Rechnung an die Pflegekasse 120,00 € Betreuung und 20,00 € Anfahrtspauschale enthält
- **THEN** meldet die Budgetprüfung beim Ausstellen eine Überschreitung um 9,00 €

### Requirement: Anfahrtspauschale ist kein Kilometergeld

Kilometergeld und Fahrtkosten der Mitarbeitenden MUST weiterhin nie auf einer Kunden- oder Kostenträgerrechnung erscheinen. Eine Anfahrtspauschale MUST nur über eine Leistung des Katalogs auf eine Rechnung kommen und MUST NOT aus erfassten Fahrten oder Kilometern berechnet werden.

#### Scenario: Fahrten ohne Pauschale

- **WHEN** Petra im März für Frau Meier Fahrten über 8,4 km erfasst und die Leistung des Einsatzes keine Zusatzleistung nennt
- **THEN** enthält die Rechnung nur die Betreuungsposition und weder „Fahrtkosten“ noch „Kilometer“ noch eine Anfahrtspauschale

### Requirement: Pauschalen in der App

Der Katalogdialog SHALL die Abrechnungsart und, bei Leistungen nach Zeit, eine Auswahl der Zusatzleistung unter den aktiven pauschalen Leistungen anbieten. Rechnungsdetail und Rechnungs-PDF MUST bei pauschalen Positionen „Anzahl“ statt einer Dauer zeigen. Der Dialog MUST bei 320 px und 1280 px bedienbar sein.

#### Scenario: Zusatzleistung wählen

- **WHEN** Matthias „Unterstützung im Alltag“ bearbeitet und als Zusatzleistung „Anfahrtspauschale“ wählt
- **THEN** zeigt der Katalog bei „Unterstützung im Alltag“ den Hinweis „+ Anfahrtspauschale je Einsatz“

#### Scenario: Pauschale im Rechnungs-PDF

- **WHEN** Nicole das PDF einer Rechnung mit vier Anfahrtspauschalen zu 5,00 € öffnet
- **THEN** steht dort „Anfahrtspauschale“, „4 Einsätze“, „5,00 €“ und „20,00 €“, und keine Stundenangabe für diese Position

