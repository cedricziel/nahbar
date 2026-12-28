# Spec Delta

## Purpose

Die Kundin entscheidet beim Unterschreiben des Monats, welche Abtretung sie gibt. Die Verwaltung gibt die Vorauswahl vor, und der Leistungsnachweis nennt, was gewählt wurde.

## ADDED Requirements

### Requirement: Abtretungserklärung je Budget

Das System MUST je Kunde und Budget (Entlastungsbetrag, Verhinderungspflege, Umwandlungsanspruch) eine Abtretungserklärung mit „gültig ab“ und optional „gültig bis“ führen. Nur wer Kunden bearbeiten darf, MUST sie anlegen und widerrufen können; ein Widerruf MUST „gültig bis“ setzen. Zeiträume desselben Budgets MUST NOT sich überschneiden. Jede Änderung MUST protokolliert werden.

#### Scenario: Widerruf in den Stammdaten

- **WHEN** Nicole die Abtretung für den Entlastungsbetrag von Frau Meier zum 31. März widerruft
- **THEN** ist sie für März gültig und für April nicht, und der Widerruf steht im Protokoll

#### Scenario: Überschneidende Erklärungen

- **WHEN** für Frau Meier eine Abtretung des Entlastungsbetrags bis zum 31. März gilt und Nicole eine weitere ab dem 31. März anlegt
- **THEN** lehnt das System sie ab; ab dem 1. April nimmt es sie an, und beide zusammen decken einen Zeitraum über den Wechsel hinweg

#### Scenario: Papiererklärung hochladen

- **WHEN** Nicole die auf Papier unterschriebene Erklärung zu Frau Meiers Abtretung hochlädt
- **THEN** gehört das Dokument zu dieser Abtretung, und an der Abtretung einer anderen Kundin lehnt das System es ab

#### Scenario: Abtretung im Kundenformular

- **WHEN** Nicole im Kundenformular „Abtretungserklärung liegt unterschrieben vor“ ohne „gültig ab“ speichert und danach mit dem 1. Mai
- **THEN** fordert das System zuerst den Beginn an und führt danach eine Papiererklärung für den Entlastungsbetrag ab dem 1. Mai

#### Scenario: Bestehende Abtretungen bleiben erhalten

- **WHEN** Frau Meier vor der Umstellung mit unterschriebener Abtretungserklärung an die Pflegekasse abgerechnet wurde und Herr Schulz privat
- **THEN** hat Frau Meier danach eine Papiererklärung für den Entlastungsbetrag mit derselben Gültigkeit und ihrem hochgeladenen Dokument, und Herr Schulz hat keine

### Requirement: Abtretung auf dem Leistungsnachweis

Der Leistungsnachweis MUST für jedes vom Kunden genutzte Budget, dessen Abtretungserklärung an mindestens einem Tag des Monats gültig ist, diesen Text tragen: „Ich beauftrage die Pflegekasse, die mir zustehenden Leistungen nach § 45b SGB XI für den o. g. Zeitraum an die <Firma> zu zahlen.“ Bei Verhinderungspflege MUST „§ 39 SGB XI“, beim Umwandlungsanspruch „§ 45a SGB XI“ stehen. <Firma> MUST der Name aus den Betriebsdaten sein. Ohne gültige Erklärung und bei Abrechnungsart „Privatrechnung“ MUST der Text fehlen. Bei der Monatsunterschrift MUST NOT eine Auswahl der Abtretung erscheinen.

#### Scenario: Text aus den Stammdaten

- **WHEN** Frau Meier gültige Erklärungen für Entlastungsbetrag und Verhinderungspflege hat, beide Budgets nutzt und die Betriebsdaten „T.i.G. Tag in Gemeinschaft GmbH“ nennen
- **THEN** steht der Text einmal mit „§ 45b SGB XI“ und einmal mit „§ 39 SGB XI“ auf dem Nachweis, je mit „T.i.G. Tag in Gemeinschaft GmbH“

#### Scenario: Keine Erklärung hinterlegt

- **WHEN** für Frau Meier keine Abtretungserklärung hinterlegt ist
- **THEN** enthält der Leistungsnachweis keinen Abtretungstext

#### Scenario: Erklärung gilt nur einen Teil des Monats

- **WHEN** Frau Meiers Erklärung am 1. März endet oder erst am 10. März beginnt
- **THEN** steht der Text auf dem Nachweis für März; endet sie am 28. Februar oder beginnt sie am 1. April, fehlt er

#### Scenario: Kein Text bei Privatrechnung

- **WHEN** Frau Meier eine gültige Erklärung hat und ihre Abrechnungsart „Privatrechnung“ ist
- **THEN** enthält der Leistungsnachweis keinen Abtretungstext

#### Scenario: Keine Auswahl beim Unterschreiben

- **WHEN** Frau Meier den Monat unterschreibt
- **THEN** zeigt der Dialog keine Auswahl zur Abtretung

#### Scenario: Ältere App schickt noch eine Auswahl

- **WHEN** Frau Meier den Monat mit einer älteren App unterschreibt, die noch eine Auswahl zur Abtretung mitschickt
- **THEN** nimmt das System die Unterschrift an, und der Text richtet sich allein nach den Stammdaten

### Requirement: Festgeschriebener Abtretungstext

Das System MUST den Abtretungstext eines Monats mit der Monatsunterschrift festschreiben, ohne Monatsunterschrift mit der Monatsfreigabe. Danach MUST NOT eine Änderung der Stammdaten den Text ändern. Unterschreibt der Kunde einen nicht freigegebenen Monat erneut, MUST der dann gültige Text gelten. Nachweise, die vor dieser Regel unterschrieben oder freigegeben wurden, MUST ihre bisherige Zeile behalten.

#### Scenario: Unterschriebener Monat behält seinen Text

- **WHEN** Frau Meier den März unterschreibt und Nicole danach ihre Abtretungserklärung ändert
- **THEN** bleibt der Text auf dem Nachweis für März gleich, bis Frau Meier den noch nicht freigegebenen Monat erneut unterschreibt

#### Scenario: Freigabe hält den Text fest

- **WHEN** Frau Meiers Unterschrift für März auf Papier vorliegt, der Monat freigegeben wird und Nicole danach die Abtretungserklärung ändert
- **THEN** bleibt der Text auf dem Nachweis für März gleich

#### Scenario: Frühere Nachweise behalten ihre Zeile

- **WHEN** Frau Meier vor der Umstellung einen Monat mit § 45b und Verhinderungspflege unterschrieben hat
- **THEN** steht auf diesem Nachweis weiter „Abtretung: Entlastungsbetrag (§ 45b SGB XI), Verhinderungspflege (§ 39 SGB XI)“
