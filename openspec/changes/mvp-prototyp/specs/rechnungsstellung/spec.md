# Spec Delta

## Purpose

Rechnungen für erbrachte Betreuungsleistungen je Kostenträger erstellen: aus abgeschlossenen Einsätzen, mit fortlaufender Nummer, PDF und nachvollziehbarem Storno.

## ADDED Requirements

### Requirement: Rechnung je Kostenträger

Das System SHALL Rechnungen für einen Kunden, einen Kostenträger und einen Abrechnungszeitraum erstellen. Bei mehreren Kostenträgern MUST je Kostenträger eine eigene Rechnung entstehen; eine automatische Aufteilung auf mehrere Empfänger erfolgt nicht.

#### Scenario: Rechnung an Pflegekasse

- **WHEN** ein Benutzer für einen Kunden mit Abtretung eine Rechnung für den Vormonat erstellt
- **THEN** wird die Pflegekasse als Rechnungsempfänger verwendet

#### Scenario: Rechnung an Selbstzahler

- **WHEN** ein Kunde die Abrechnungsart `private` hat
- **THEN** wird der Kunde als Rechnungsempfänger verwendet

### Requirement: Positionen aus Einsätzen

Das System SHALL abgeschlossene, noch nicht abgerechnete Einsätze des Zeitraums nach Leistungsart gruppieren und als Rechnungspositionen übernehmen. Menge MUST in Stunden mit zwei Nachkommastellen, Preis als damals gültiger Stundensatz und Betrag als gerundete Summe ausgewiesen werden.

#### Scenario: Zwei Leistungsarten abrechnen

- **WHEN** im Zeitraum Einzelbetreuung und Hauswirtschaft abgeschlossen wurden
- **THEN** enthält die Rechnung zwei Positionen mit getrennten Mengen und Preisen

#### Scenario: Bereits abgerechneter Einsatz

- **WHEN** ein Einsatz bereits in einer Rechnung enthalten ist
- **THEN** wird er bei einer neuen Rechnung nicht erneut berücksichtigt

### Requirement: Nummernkreis und Unveränderlichkeit

Das System SHALL je Mandant und Kalenderjahr einen lückenlosen, fortlaufenden Rechnungsnummernkreis führen. Eine ausgestellte Rechnung MUST unveränderbar sein; Korrekturen MUST ausschließlich über Storno und neue Rechnung erfolgen.

#### Scenario: Erste Rechnung im Jahr

- **WHEN** im Jahr 2026 die erste Rechnung ausgestellt wird
- **THEN** lautet die Nummer `RE-2026-0001`

#### Scenario: Ausgestellte Rechnung ändern

- **WHEN** ein Benutzer eine ausgestellte Rechnung bearbeiten will
- **THEN** bietet das System nur Storno und Neuausstellung an

### Requirement: PDF-Pflichtangaben

Das System SHALL zu jeder Rechnung ein PDF mit Name und Anschrift des Leistungserbringers, Rechnungsempfänger, Steuernummer, IK-Nummer, Rechnungsnummer, Rechnungsdatum, Leistungszeitraum, Positionen, Gesamtbetrag, Zahlungsziel, Bankverbindung und Hinweis auf die Umsatzsteuerfreiheit nach § 4 Nr. 16g UStG erzeugen.

#### Scenario: PDF herunterladen

- **WHEN** ein Benutzer eine ausgestellte Rechnung als PDF herunterlädt
- **THEN** enthält das PDF alle Pflichtangaben und die Positionen des Abrechnungszeitraums

### Requirement: Rechnungsstatus

Das System SHALL die Status `draft`, `issued`, `paid` und `cancelled` führen. Der Übergang nach `issued` MUST die Rechnungsnummer vergeben und das PDF erzeugen; `paid` MUST Zahlungsdatum und Zahlungsart erfassen.

#### Scenario: Rechnung ausstellen

- **WHEN** ein Benutzer eine Rechnung freigibt
- **THEN** erhält sie eine fortlaufende Nummer, ein PDF und den Status `issued`

#### Scenario: Zahlung erfassen

- **WHEN** das Büro den Zahlungseingang erfasst
- **THEN** wechselt der Status auf `paid` und das Zahlungsdatum wird gespeichert

### Requirement: Storno

Das System SHALL ausgestellte Rechnungen stornieren können, ohne sie zu löschen. Ein Storno MUST eine Gegenrechnung mit Bezug auf die Originalrechnung erzeugen und den Grund protokollieren.

#### Scenario: Rechnung stornieren

- **WHEN** eine Rechnung wegen falscher Leistungsart storniert wird
- **THEN** entsteht eine Stornorechnung mit negativem Betrag und Verweis auf die Originalrechnung

### Requirement: Budgetprüfung vor Rechnung

Das System SHALL vor dem Ausstellen prüfen, ob der Rechnungsbetrag das Monatsbudget des Kunden überschreitet. Bei Überschreitung MUST eine Warnung mit Freigabeoption erscheinen.

#### Scenario: Budgetüberschreitung in Rechnung

- **WHEN** der Rechnungsbetrag das Monatsbudget um 12,00 € überschreitet
- **THEN** zeigt das System eine Warnung und verlangt eine Freigabe durch PDL oder Büro

### Requirement: Export

Das System SHALL Rechnungslisten und einzelne Rechnungen als CSV sowie PDF exportieren. Der Export MUST den aktiven Mandanten und die gewählten Filter respektieren.

#### Scenario: Monatsliste exportieren

- **WHEN** das Büro die Rechnungsliste eines Monats als CSV exportiert
- **THEN** enthält die Datei ausschließlich Rechnungen des aktiven Mandanten und Monats

### Requirement: Lesezugriff auf Rechnungen

Das System SHALL Rechnungsliste, Rechnungsdetails und Rechnungs-PDF nur den Rollen `office` und `pdl` sowie dem jeweiligen Kunden für seine eigenen Rechnungen freigeben. Alle anderen Rollen, auch `teamlead` und `field`, MUST `403 Forbidden` erhalten. Das gilt ebenso für die Werkzeuge des Assistenten und der MCP-Schnittstelle.

#### Scenario: Teamleitung ruft Rechnungs-PDF ab

- **WHEN** eine Teamleitung das PDF einer Rechnung ihres Mandanten abruft
- **THEN** antwortet die API mit `403 Forbidden`

#### Scenario: Kunde ruft eigene Rechnung ab

- **WHEN** ein Kundenbenutzer eine eigene Rechnung oder deren PDF abruft
- **THEN** liefert die API die Rechnung
