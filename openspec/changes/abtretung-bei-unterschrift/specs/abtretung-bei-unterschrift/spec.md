# Spec Delta

## Purpose

Der Kunde unterschreibt die Abtretungserklärung einmal je Budget. Solange sie in den Stammdaten gültig ist, steht der Abtretungstext automatisch auf jedem Leistungsnachweis.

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

### Requirement: Abtretungserklärung digital unterschreiben

Der Kunde MUST eine von der Verwaltung vorbereitete Abtretungserklärung im eigenen Zugang oder auf einem Gerät der Verwaltung unterschreiben können. Das System MUST Text, Budget, Unterschrift, Datum und Ort der Unterschrift unveränderlich speichern und als PDF zum Ausdrucken liefern. Der Text MUST „Ich beauftrage die Pflegekasse, die mir zustehenden Leistungen nach § 45b SGB XI ab dem <Datum> bis auf Widerruf an die <Firma> zu zahlen.“ lauten, mit dem Paragrafen des Budgets. Ohne Unterschrift MUST NOT die Erklärung gelten. Nur der Kunde und wer Kunden bearbeiten darf, MUST das Dokument öffnen können. Eine auf Papier unterschriebene Erklärung MUST weiter hochgeladen werden können.

#### Scenario: Digital unterschreiben und ausdrucken

- **WHEN** Frau Meier die Abtretung für den Entlastungsbetrag in ihrem Zugang unterschreibt und die Pflegekasse sie bei Nicole anfordert
- **THEN** lädt Nicole ein PDF mit Text, Unterschrift, Datum und dem Vermerk „Digital unterschrieben im eigenen Zugang“

#### Scenario: Auf einem Gerät der Verwaltung unterschreiben

- **WHEN** Frau Meier auf Nicoles Tablet unterschreibt
- **THEN** hält das System „auf einem Gerät des Betreuungsdienstes“ als Ort fest; Teamleitung und Betreuungskraft können die Unterschrift nicht aufnehmen und das Dokument nicht öffnen

#### Scenario: Unterschriebene Erklärung bleibt unverändert

- **WHEN** Nicole Beginn, Unterschrift oder Dokument einer unterschriebenen Erklärung ändern oder die Erklärung löschen will
- **THEN** lehnt das System das ab; einen Widerruf nimmt es an

#### Scenario: Nicht unterschriebene Erklärung zählt nicht

- **WHEN** Nicole eine Erklärung vorbereitet und Frau Meier sie nicht unterschreibt
- **THEN** gilt keine Abtretung, und Nicole kann die Erklärung löschen, aber nicht widerrufen

### Requirement: Abtretungserklärung in der Kundenansicht

In „Meine Betreuung“ MUST der Kunde eine vorbereitete Erklärung mit ihrem vollen Text lesen, unterschreiben und danach herunterladen können.

#### Scenario: Kunde unterschreibt in der Kundenansicht

- **WHEN** Nicole eine Erklärung für Frau Meier vorbereitet hat und Frau Meier „Meine Betreuung“ öffnet
- **THEN** liest Frau Meier den vollen Text, unterschreibt und kann das PDF herunterladen

### Requirement: Abtretungserklärungen in der Kundenakte

Die Kundenseite MUST je Budget Art, Gültigkeit und fehlendes Dokument jeder Abtretungserklärung zeigen. Wer Kunden bearbeiten darf, MUST dort Erklärungen anlegen, unterschreiben lassen, hochladen und widerrufen können; allen anderen MUST NOT diese Aktionen angeboten werden.

#### Scenario: Übersicht je Budget

- **WHEN** Frau Meier eine Papiererklärung für den Entlastungsbetrag ohne Dokument und eine digital unterschriebene für die Verhinderungspflege hat
- **THEN** zeigt die Kundenseite beide mit Gültigkeit, bei der ersten „Dokument fehlt“ und beim Umwandlungsanspruch „Keine Erklärung hinterlegt.“

#### Scenario: Teamleitung sieht die Erklärungen nur

- **WHEN** die Teamleitung die Kundenseite von Frau Meier öffnet
- **THEN** sieht sie die Gültigkeit der Erklärungen, aber keine Aktionen

#### Scenario: Widerruf auf der Kundenseite

- **WHEN** Nicole „Widerrufen“ wählt und den letzten gültigen Tag speichert
- **THEN** zeigt die Kundenseite den Zeitraum mit diesem Ende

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
