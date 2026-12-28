# Spec Delta

## Purpose

Der Kunde unterschreibt die Abtretungserklärung einmal digital. Solange sie in den Stammdaten gültig ist, steht der Abtretungstext automatisch auf jedem Leistungsnachweis.

## ADDED Requirements

### Requirement: Abtretungserklärung je Budget

Das System MUST je Kunde und Budget (Entlastungsbetrag, Verhinderungspflege, Umwandlungsanspruch) eine Abtretungserklärung mit „gültig ab“ und optional „gültig bis“ führen. Nur wer Kunden bearbeiten darf, MUST sie anlegen und widerrufen können; ein Widerruf MUST „gültig bis“ setzen. Jede Änderung MUST protokolliert werden.

#### Scenario: Widerruf in den Stammdaten

- **WHEN** Nicole die Abtretung für den Entlastungsbetrag von Frau Meier zum 31. März widerruft
- **THEN** ist sie für März gültig und für April nicht, und der Widerruf steht im Protokoll

### Requirement: Abtretungserklärung digital unterschreiben

Der Kunde MUST die Abtretungserklärung in Nahbar unterschreiben können. Das System MUST Text, Budget, Unterschrift und Datum unveränderlich speichern und als PDF zum Ausdrucken liefern. Eine auf Papier unterschriebene Erklärung MUST weiter hochgeladen werden können.

#### Scenario: Digital unterschreiben und ausdrucken

- **WHEN** Frau Meier die Abtretung für den Entlastungsbetrag unterschreibt und die Pflegekasse sie bei Nicole anfordert
- **THEN** lädt Nicole ein PDF mit Text, Unterschrift und Datum

### Requirement: Abtretung auf dem Leistungsnachweis

Der Leistungsnachweis MUST für jedes vom Kunden genutzte Budget, dessen Abtretungserklärung an mindestens einem Tag des Monats gültig ist, diesen Text tragen: „Ich beauftrage die Pflegekasse, die mir zustehenden Leistungen nach § 45b SGB XI für den o. g. Zeitraum an die <Firma> zu zahlen.“ Bei Verhinderungspflege MUST „§ 39 SGB XI“, beim Umwandlungsanspruch „§ 45a SGB XI“ stehen. <Firma> MUST der Name aus den Betriebsdaten sein. Ohne gültige Erklärung MUST der Text fehlen. Bei der Monatsunterschrift MUST NOT eine Auswahl der Abtretung erscheinen. Festgeschriebene Nachweise MUST unverändert bleiben.

#### Scenario: Text aus den Stammdaten

- **WHEN** Frau Meier gültige Erklärungen für Entlastungsbetrag und Verhinderungspflege hat, beide Budgets nutzt und die Betriebsdaten „T.i.G. Tag in Gemeinschaft GmbH“ nennen
- **THEN** steht der Text einmal mit „§ 45b SGB XI“ und einmal mit „§ 39 SGB XI“ auf dem Nachweis, je mit „T.i.G. Tag in Gemeinschaft GmbH“

#### Scenario: Keine Erklärung hinterlegt

- **WHEN** für Frau Meier keine Abtretungserklärung hinterlegt ist
- **THEN** enthält der Leistungsnachweis keinen Abtretungstext

#### Scenario: Keine Auswahl beim Unterschreiben

- **WHEN** Frau Meier den Monat unterschreibt
- **THEN** zeigt der Dialog keine Auswahl zur Abtretung
