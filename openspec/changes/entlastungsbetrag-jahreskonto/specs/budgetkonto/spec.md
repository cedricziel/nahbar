# Spec Delta

## Purpose

Büro, PDL und Kunden sehen je Kalenderjahr, wie viel Entlastungsbetrag und Verhinderungspflege zur Verfügung steht, was verbraucht ist und wann ein Übertrag verfällt. Rechnungen werden gegen den tatsächlich verfügbaren Betrag geprüft.

## ADDED Requirements

### Requirement: Jahreskonto für den Entlastungsbetrag

Das System SHALL je Kunde und Kalenderjahr ein Konto für den Entlastungsbetrag führen. Für jeden Monat ab Leistungsbeginn bis Vertragsende MUST der Monatsbetrag gutgeschrieben werden. Verbrauch MUST der Betrag der Einsätze auf ausgestellten oder bezahlten Rechnungen an einen Kostenträger sein, zugeordnet nach Leistungsmonat. Privatrechnungen und stornierte Rechnungen MUST NOT Budget verbrauchen.

#### Scenario: Ansparen im Jahr

- **WHEN** ein Kunde seit Januar 2026 betreut wird, Monatsbetrag 131,00 €, und erst im April eine Rechnung über 400,00 € für April an die Pflegekasse ausgestellt wird
- **THEN** zeigt das Konto für April 524,00 € Anspruch, 400,00 € Verbrauch und 124,00 € verfügbar
- **AND** die Rechnung gilt nicht als Überschreitung

#### Scenario: Leistungsbeginn im Jahr

- **WHEN** ein Kunde ab 15.03.2026 betreut wird
- **THEN** beginnt die Gutschrift mit dem März 2026 und das Konto für 2026 weist zum Jahresende 10 × 131,00 € = 1.310,00 € Anspruch aus

### Requirement: Übertrag bis zum 30.06. des Folgejahres

Das System SHALL den Rest des Entlastungsbetrags am Jahresende als Übertrag ins Folgejahr führen. Verbrauch in den Leistungsmonaten Januar bis Juni MUST zuerst aus dem Übertrag gedeckt werden. Nach dem 30.06. MUST der Rest des Übertrags verfallen. Das Konto MUST Übertrag, verbrauchten Übertrag, verfallenen Übertrag und das Verfallsdatum ausweisen.

#### Scenario: Ältestes Geld zuerst

- **WHEN** aus 2025 ein Übertrag von 300,00 € besteht und für Februar 2026 eine Rechnung über 200,00 € ausgestellt wird
- **THEN** stammen die 200,00 € aus dem Übertrag
- **AND** der Anspruch aus 2026 bleibt unberührt

#### Scenario: Verfall am 30.06.

- **WHEN** aus 2025 ein Übertrag von 300,00 € besteht und bis Juni 2026 nur 100,00 € verbraucht werden
- **THEN** verfallen 200,00 € mit Ablauf des 30.06.2026
- **AND** eine Rechnung für Juli 2026 kann nur den Anspruch aus 2026 nutzen

#### Scenario: Jahreswechsel

- **WHEN** ein Kunde 2025 Anspruch auf 1.572,00 € hatte und 1.272,00 € verbraucht hat
- **THEN** beginnt das Konto 2026 mit einem Übertrag von 300,00 €, Verfall am 30.06.2026

### Requirement: Verhinderungspflege gegen den Jahresbetrag

Das System SHALL Einsätze der Kategorie Verhinderungspflege gegen den Jahresbetrag der Verhinderungspflege verrechnen und nicht gegen den Entlastungsbetrag. Maßgeblich MUST der am 31.12. des Jahres gültige Jahresbetrag sein. Für Kunden unter Pflegegrad 2 MUST der Jahresbetrag 0 sein. Ein Übertrag ins Folgejahr MUST NOT entstehen.

#### Scenario: Gemeinsamer Jahresbetrag

- **WHEN** für einen Kunden mit Pflegegrad 3 im Jahr 2026 Verhinderungspflege über 1.000,00 € abgerechnet ist
- **THEN** zeigt das Konto 3.539,00 € Jahresbetrag und 2.539,00 € verfügbar
- **AND** der Entlastungsbetrag des Kunden ist unverändert

### Requirement: Beträge mit Gültigkeitsdatum

Das System SHALL Entlastungsbetrag und Jahresbetrag der Verhinderungspflege als Daten mit Gültigkeitsdatum führen. Gesetzliche Standardbeträge MUST für alle Mandanten gelten; ein Mandant MUST eigene Beträge ab einem Datum hinterlegen können; ein Kunde MAY einen eigenen Monatsbetrag haben. Es gilt der jüngste Betrag, dessen Gültigkeitsdatum am Stichtag erreicht ist.

#### Scenario: Erhöhung zum Jahreswechsel

- **WHEN** der Entlastungsbetrag bis 31.12.2024 125,00 € und ab 01.01.2025 131,00 € beträgt
- **THEN** schreibt das Konto für Dezember 2024 125,00 € und für Januar 2025 131,00 € gut

#### Scenario: Eigener Betrag des Mandanten

- **WHEN** ein Mandant ab 01.01.2027 einen Entlastungsbetrag von 140,00 € hinterlegt
- **THEN** schreibt das Konto ab Januar 2027 140,00 € je Monat gut und davor den gesetzlichen Betrag

### Requirement: Jahresüberblick abrufen

Das System SHALL unter `GET /clients/{id}/budget-account?year=` den Jahresüberblick liefern: Monatsverlauf mit Anspruch, Verbrauch, Verbrauch aus Übertrag, nicht gedecktem Betrag und verfügbarem Betrag; dazu Übertrag mit Verfallsdatum und den Stand der Verhinderungspflege. Ohne `year` MUST das laufende Jahr gelten. Büro, PDL und Teamleitung MUST jedes Konto des Mandanten lesen dürfen; ein Kunde MUST nur sein eigenes Konto lesen dürfen; Betreuungskräfte MUST NOT Konten lesen.

#### Scenario: Kunde liest fremdes Konto

- **WHEN** ein Kunde das Konto eines anderen Kunden abruft
- **THEN** antwortet das System mit `403`

### Requirement: Budgetprüfung beim Ausstellen

Das System SHALL beim Ausstellen einer Rechnung an einen Kostenträger prüfen, ob die Einsätze der Rechnung in ihren Leistungsmonaten durch das verfügbare Konto gedeckt sind. Ist ein Teil nicht gedeckt, MUST das System mit `409`, dem Grund `budget_exceeded`, Rechnungssumme, gedecktem Betrag und einer deutschen Meldung antworten. Mit `overrideBudget` und Begründung MUST die Rechnung ausgestellt und die Freigabe im Audit-Log festgehalten werden.

#### Scenario: Quartalsrechnung im Rahmen

- **WHEN** für einen seit Januar betreuten Kunden eine Rechnung über 393,00 € für Januar bis März ausgestellt wird
- **THEN** stellt das System die Rechnung ohne Rückfrage aus

#### Scenario: Überschreitung mit Freigabe

- **WHEN** eine Rechnung 50,00 € mehr enthält als in ihren Leistungsmonaten verfügbar ist
- **THEN** antwortet das System mit `409` und `budget_exceeded`
- **AND** mit `overrideBudget` und Begründung wird die Rechnung ausgestellt

### Requirement: Warnungen gegen den verfügbaren Betrag

Das System SHALL Budgetwarnungen im Dashboard und auf der Budgetseite gegen den aktuell verfügbaren Betrag berechnen: Gewarnt wird, wenn erbrachte, noch nicht abgerechnete Einsätze an Kostenträger 80 % des verfügbaren Entlastungsbetrags erreichen. Die Kundendetailseite MUST einen Hinweis auf einen noch nicht verfallenen Übertrag zeigen.

#### Scenario: Kein Verbrauch im Vormonat

- **WHEN** ein Kunde im Oktober nichts genutzt hat und im November Einsätze über 200,00 € erbracht sind
- **THEN** zeigt das System keine Warnung, solange mindestens 250,00 € verfügbar sind

#### Scenario: Hinweis auf verfallenden Übertrag

- **WHEN** am 10.03.2026 aus 2025 noch 87,00 € Übertrag übrig sind
- **THEN** zeigt die Kundendetailseite „87,00 € Übertrag aus 2025 verfallen am 30.06.2026“
