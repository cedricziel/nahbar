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

### Requirement: Voreinstellung der Abtretung je Kunde

Das System MUST je Kunde eine Voreinstellung für „Abtretung Entlastungsleistung (§ 45b)“ und „Abtretung Verhinderungspflege“ führen. Solange die Verwaltung für § 45b nichts gesetzt hat, MUST die Voreinstellung gesetzt sein, wenn die Abtretungserklärung unterschrieben und an mindestens einem Tag des Monats gültig ist. Verhinderungspflege MUST ohne Einstellung nicht gesetzt sein.

#### Scenario: Vorauswahl aus der Abtretungserklärung

- **WHEN** Frau Meier eine Abtretungserklärung hat, die am 1. November endet, und sie den Leistungsnachweis für November und für Dezember öffnet
- **THEN** ist § 45b für November vorausgewählt und für Dezember nicht, und Verhinderungspflege in keinem der Monate

### Requirement: Verwaltung ändert die Voreinstellung

Nur wer Kunden bearbeiten darf, MUST die Voreinstellung dauerhaft setzen können. Die Änderung MUST protokolliert werden und MUST NOT die Abtretungserklärung oder die Abrechnungsart ändern.

#### Scenario: Verwaltung setzt die Voreinstellung

- **WHEN** Nicole für Frau Meier § 45b herausnimmt und Verhinderungspflege setzt
- **THEN** gilt diese Vorauswahl für Frau Meiers nächste Monatsunterschrift, die Änderung steht im Protokoll, und Abtretungserklärung und Abrechnungsart bleiben gleich

#### Scenario: Voreinstellung auf der Seite Unterschriften

- **WHEN** Nicole auf der Seite „Unterschriften“ „Abtretung voreinstellen“ öffnet, eine Kundin wählt und nur Verhinderungspflege setzt
- **THEN** speichert das System Verhinderungspflege, und § 45b folgt weiter der Abtretungserklärung

### Requirement: Auswahl bei der Monatsunterschrift

Das System MUST der Kundin bei der Monatsunterschrift beide Abtretungen zur Auswahl anbieten, vorbelegt aus der Voreinstellung, und MUST ihre Auswahl mit der Unterschrift speichern. Eine spätere Änderung der Voreinstellung MUST NOT die gespeicherte Auswahl ändern. In einem gesperrten Monat MUST die Auswahl unveränderlich sein. Eine Unterschrift ohne Auswahl MUST weiter möglich sein und als „nicht gefragt“ gespeichert werden, unterscheidbar von „nein“.

#### Scenario: Auswahl im Unterschriftsdialog

- **WHEN** Frau Meier den Monat unterschreibt, § 45b vorausgewählt ist und sie § 45b herausnimmt und Verhinderungspflege setzt
- **THEN** geht die Unterschrift mit genau dieser Auswahl an das System

#### Scenario: Kundin ändert die Auswahl beim Unterschreiben

- **WHEN** Frau Meier mit „nein“ zu § 45b und „ja“ zu Verhinderungspflege unterschreibt und Nicole danach die Voreinstellung ändert
- **THEN** bleibt am Leistungsnachweis die Auswahl von Frau Meier, sie steht im Protokoll, und nach der Monatsfreigabe lehnt das System eine andere Auswahl ab

#### Scenario: Ältere App fragt nicht

- **WHEN** Frau Meier den Monat mit einer älteren App unterschreibt, die keine Auswahl anbietet
- **THEN** nimmt das System die Unterschrift an und speichert zur Abtretung „nicht gefragt“

### Requirement: Abtretung auf dem Leistungsnachweis

Der Leistungsnachweis MUST unten die mit der Monatsunterschrift gewählten Abtretungen nennen und MUST NOT andere nennen. Ohne Monatsunterschrift, ohne gewählte Abtretung und bei „nicht gefragt“ MUST NOT eine solche Zeile erscheinen.

#### Scenario: Gewählte Abtretung auf dem Nachweis

- **WHEN** Frau Meier mit § 45b und ohne Verhinderungspflege unterschreibt und Nicole den Leistungsnachweis öffnet
- **THEN** steht dort „Abtretung: Entlastungsbetrag (§ 45b SGB XI)“ und keine Abtretung der Verhinderungspflege; vor der Unterschrift und nach einer Unterschrift ohne Auswahl steht dort keine Abtretung

#### Scenario: Nur Gewähltes wird gedruckt

- **WHEN** der Leistungsnachweis mit keiner, einer oder beiden Abtretungen gedruckt wird
- **THEN** nennt er genau die gewählten, und ohne Auswahl fehlt die Zeile

### Requirement: Hinweis bei herausgenommener Abtretung

Das System MUST der Verwaltung auf der Seite „Unterschriften“ für den Monat die Kundinnen nennen, die § 45b bei der Unterschrift nicht gewählt haben, obwohl an ihre Pflegekasse abgerechnet wird. Die Auswahl MUST NOT ändern, an wen abgerechnet wird.

#### Scenario: Hinweis bei herausgenommener Abtretung

- **WHEN** Frau Meier, deren Rechnungen an die Pflegekasse gehen, ohne § 45b unterschreibt
- **THEN** nennt die Seite „Unterschriften“ sie mit einem Hinweis, und ihre Abrechnungsart bleibt gleich; eine Kundin, die nicht gefragt wurde, erscheint dort nicht
