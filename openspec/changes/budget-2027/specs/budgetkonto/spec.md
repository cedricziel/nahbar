# Spec Delta

## ADDED Requirements

### Requirement: Entlastungsbetrag sammelt sich ab 2027 im Quartal

Das System SHALL den Entlastungsbetrag ab dem 01.01.2027 weiter je Monat gutschreiben und innerhalb des Kalenderquartals ansparen, gesetzlich also 131,00 € je Monat und höchstens 393,00 € im Quartal. Mit jedem neuen Quartal MUST der angesparte Betrag neu beim Betrag des ersten Monats beginnen. Es zählen nur Monate ab dem Leistungsbeginn. Prüfung beim Ausstellen und Warnungen MUST gegen den bis dahin angesparten Betrag rechnen. Offene Einsätze früherer Quartale MUST das laufende Quartal nicht belasten. Jahre bis 2026 MUST unverändert monatlich rechnen.

#### Scenario: Monatsbeträge sammeln sich im Quartal

- **WHEN** Frau Meier seit Januar 2027 betreut wird und nichts nutzt
- **THEN** sind im Januar 131,00 € und im März 393,00 € verfügbar, mit dem Verfallstag 31.03.2027
- **AND** im April beginnt das Konto wieder bei 131,00 €, mit dem Verfallstag 30.06.2027

#### Scenario: Mehr als bis dahin angespart

- **WHEN** für Januar 2027 eine Rechnung über 200,00 € ausgestellt werden soll
- **THEN** antwortet das System mit `409` und nennt 131,00 € gedeckt

#### Scenario: Quartalsrechnung 2027

- **WHEN** Einsätze von Januar bis März 2027 über je 131,00 € im Monat am 5. April noch nicht abgerechnet sind
- **THEN** zeigt das Dashboard keine Budgetwarnung
- **AND** das System stellt die Quartalsrechnung ohne Rückfrage aus

#### Scenario: Vertrag beginnt im Quartal

- **WHEN** Frau Meier ab dem 15.02.2027 betreut wird
- **THEN** sind im Januar 0,00 €, im Februar 131,00 € und im März 262,00 € verfügbar

### Requirement: Verfall am Quartalsende ab 2027

Das System MUST den nicht genutzten Betrag des Quartals ab 2027 am Quartalsende verfallen lassen. Aus 2027 und späteren Jahren MUST NOT ein Übertrag ins Folgejahr entstehen, und das System MUST einen festgelegten Übertrag in ein solches Folgejahr ablehnen. Der Rest aus 2026 MUST bis zum 30.06.2027 nutzbar bleiben und zuerst verbraucht werden. Der Jahresüberblick MUST den angesparten Betrag, den Rest und Verfallstag des laufenden Quartals sowie das im Jahr Verfallene nennen.

#### Scenario: Verfall am Quartalsende

- **WHEN** Frau Meier im ersten Quartal 2027 nur 100,00 € nutzt und für April eine Rechnung über 400,00 € ausgestellt werden soll
- **THEN** antwortet das System mit `409` und nennt 131,00 € gedeckt
- **AND** das Konto weist 293,00 € als verfallen aus

#### Scenario: Rest aus 2026 im ersten Halbjahr 2027

- **WHEN** aus 2026 noch 262,00 € übrig sind und für Februar 2027 eine Rechnung über 200,00 € ausgestellt wird
- **THEN** stammen die 200,00 € aus dem Rest von 2026
- **AND** es bleiben 62,00 € Übertrag bis 30.06.2027 und 262,00 € für das Quartal

#### Scenario: Kein Übertrag nach 2028

- **WHEN** Frau Meier 2027 nichts nutzt
- **THEN** beginnt das Konto 2028 ohne Übertrag
- **AND** das System lehnt einen festgelegten Übertrag für 2028 mit einer deutschen Meldung ab

### Requirement: Verhinderungspflege nach Pflegegrad ab 2027

Das System SHALL für Verhinderungspflege ab 2027 je Kalenderjahr diese Höchstbeträge führen: Pflegegrad 2 1.100,00 €, Pflegegrad 3 1.650,00 €, Pflegegrad 4 2.375,00 €, Pflegegrad 5 3.000,00 €. Unter Pflegegrad 2 MUST der Betrag 0 sein. Eigene Beträge eines Mandanten ab 2027 und eigene Beträge eines Kunden MUST Vorrang haben.

#### Scenario: Höchstbetrag nach Pflegegrad ab 2027

- **WHEN** das Büro das Konto 2027 eines Kunden mit Pflegegrad 3 abruft
- **THEN** zeigt es 1.650,00 € Verhinderungspflege
- **AND** das Konto 2026 zeigt weiter 3.539,00 €

#### Scenario: Eigene Beträge ab 2027

- **WHEN** ein Mandant 140,00 € je Monat Entlastungsbetrag seit 2026 und 2.000,00 € Verhinderungspflege ab 01.01.2027 hinterlegt hat
- **THEN** zeigt das Konto im März 420,00 € für das Quartal und 2.000,00 € Verhinderungspflege
- **AND** ein eigener Betrag des Kunden geht beiden vor

### Requirement: Budgettexte passend zum Jahr

Die App SHALL in Budgetsteuerung, Kundenseite und „Meine Betreuung“ die Regeln des angezeigten Jahres nennen. Ab 2027 MUST sie den Monatsbetrag, den Rest des laufenden Quartals und den Verfallstag zeigen und MUST NOT einen Übertrag ins Folgejahr oder den Gemeinsamen Jahresbetrag nennen.

#### Scenario: Budgettexte 2027

- **WHEN** Matthias im Februar 2027 die Budgetsteuerung und die Kundenseite von Frau Meier öffnet
- **THEN** sieht er „131,00 € / Monat“, den Rest des Quartals mit „verfällt am 31.03.2027“ und den Höchstbetrag der Verhinderungspflege nach Pflegegrad
