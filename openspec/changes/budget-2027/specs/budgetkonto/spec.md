# Spec Delta

## ADDED Requirements

### Requirement: Entlastungsbetrag je Quartal ab 2027

Das System SHALL den Entlastungsbetrag ab dem 01.01.2027 je Kalenderquartal gewähren. Der Quartalsbetrag MUST die Summe der Monatsbeträge der Vertragsmonate des Quartals sein, gesetzlich höchstens 393,00 €. Obwohl das Gesetz den Quartalsbetrag ab dem ersten Tag gewährt, MUST Nahbar ihn monatlich freigeben: Jeder Vertragsmonat gibt seinen Monatsbetrag frei, gesetzlich 131,00 €, und Ungenutztes MUST bis zum Quartalsende verfügbar bleiben. Prüfung beim Ausstellen und Warnungen MUST gegen den bis zum Leistungsmonat freigegebenen, noch nicht verbrauchten Betrag rechnen. Offene Einsätze früherer Quartale MUST das laufende Quartal nicht belasten. Jahre bis 2026 MUST unverändert monatlich rechnen.

#### Scenario: Monatliche Freigabe im Quartal

- **WHEN** Frau Meier im Januar 2027 von 131,00 € nur 100,00 € und im Februar nichts nutzt
- **THEN** sind im Februar 162,00 € und im März 293,00 € verfügbar, mit dem Verfallstag 31.03.2027

#### Scenario: Volles Quartal im letzten Monat

- **WHEN** Frau Meier im Januar und Februar 2027 nichts nutzt
- **THEN** sind im März 393,00 € verfügbar

#### Scenario: Januar über dem Monatsbetrag

- **WHEN** Frau Meier keinen Rest aus 2026 hat und eine Rechnung über 393,00 € für Januar 2027 ausgestellt werden soll
- **THEN** antwortet das System mit `409` und nennt 131,00 € gedeckt

#### Scenario: Quartalsrechnung 2027

- **WHEN** Einsätze von Januar bis März 2027 über je 131,00 € im Monat am 5. April noch nicht abgerechnet sind
- **THEN** zeigt das Dashboard keine Budgetwarnung
- **AND** das System stellt die Quartalsrechnung ohne Rückfrage aus

#### Scenario: Vertrag beginnt im Quartal

- **WHEN** Frau Meier ab dem 15.02.2027 betreut wird
- **THEN** sind im Februar 131,00 € und, wenn sie nichts nutzt, im März 262,00 € verfügbar

### Requirement: Verfall am Quartalsende ab 2027

Das System MUST den nicht genutzten Quartalsbetrag ab 2027 am Quartalsende verfallen lassen. Aus 2027 und späteren Jahren MUST NOT ein Übertrag ins Folgejahr entstehen, und das System MUST einen festgelegten Übertrag in ein solches Folgejahr ablehnen. Der Rest aus 2026 MUST als eigener Topf bis zum 30.06.2027 nutzbar bleiben, ohne monatliche Freigabe, und MUST je Kunde von Hand erfasst werden können. Verbraucht werden MUST zuerst, was zuerst verfällt; bei gleichem Verfallstag MUST der Rest aus 2026 vorgehen. Der Jahresüberblick MUST Betrag, Rest und Verfallstag des laufenden Quartals sowie das im Jahr Verfallene nennen.

#### Scenario: Verfall am Quartalsende

- **WHEN** Frau Meier keinen Rest aus 2026 hat, im ersten Quartal 2027 nur 100,00 € nutzt und für April eine Rechnung über 400,00 € ausgestellt werden soll
- **THEN** antwortet das System mit `409` und nennt 131,00 € gedeckt
- **AND** das Konto weist 293,00 € als verfallen aus

#### Scenario: Rest aus 2026 im ersten Halbjahr 2027

- **WHEN** aus 2026 noch 262,00 € übrig sind und für Februar 2027 eine Rechnung über 200,00 € ausgestellt wird
- **THEN** stammen die 200,00 € aus dem ersten Quartal, wenn der Januar ungenutzt war, weil es vor dem Rest aus 2026 verfällt
- **AND** es bleiben im Februar 62,00 € aus dem Quartal bis 31.03.2027 und 262,00 € Rest aus 2026 bis 30.06.2027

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
- **THEN** zeigt das Konto 420,00 € für das Quartal und 2.000,00 € Verhinderungspflege
- **AND** ein eigener Betrag des Kunden geht beiden vor

### Requirement: Budgettexte passend zum Jahr

Die App SHALL in Budgetsteuerung, Kundenseite und „Meine Betreuung“ die Regeln des angezeigten Jahres nennen. Ab 2027 MUST sie den heute verfügbaren Betrag, die monatliche Freigabe, den Quartalsbetrag und den Verfallstag zeigen, einen Rest aus 2026 getrennt mit seinem Verfallstag, und MUST NOT einen Übertrag ins Folgejahr oder den Gemeinsamen Jahresbetrag nennen.

#### Scenario: Budgettexte 2027

- **WHEN** Matthias im Februar 2027 die Budgetsteuerung und die Kundenseite von Frau Meier öffnet
- **THEN** sieht er den verfügbaren Betrag, „131,00 € je Monat, 393,00 € im Quartal“, „verfällt am 31.03.2027“ und den Höchstbetrag der Verhinderungspflege nach Pflegegrad
