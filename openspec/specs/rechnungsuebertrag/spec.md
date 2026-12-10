# rechnungsuebertrag Specification

## Purpose

Zahlt Frau Meier eine Rechnung nur zum Teil, setzt Matthias den Rest auf ihre nächste Rechnung, statt ihn zu mahnen.

## Requirements

### Requirement: Rest auf die Folgerechnung übertragen

Zugänge mit `zahlungen.erfassen` SHALL den offenen Betrag einer ausgestellten, nicht stornierten Rechnung mit offenem Betrag größer null als Übertrag buchen können. Der Übertrag MUST den gesamten offenen Betrag schließen; die Rechnung MUST danach den Zahlungsstand „übertragen“ haben, nicht überfällig sein und sich nicht mahnen lassen. Der Übertrag ist offen, bis eine Rechnung ihn trägt.

#### Scenario: Teilzahlung und Übertrag

- **WHEN** Frau Meier auf ihre Rechnung über 262,00 EUR 200,00 EUR zahlt und Matthias den Rest überträgt
- **THEN** hat die Rechnung den Zahlungsstand „übertragen“ mit offenem Betrag 0, und ein offener Übertrag über 62,00 EUR steht bei Frau Meier

#### Scenario: Bezahlte Rechnung übertragen

- **WHEN** Matthias eine vollständig bezahlte Rechnung übertragen will
- **THEN** antwortet die API mit `409`, und es entsteht keine Buchung

### Requirement: Übertrag in der nächsten Rechnung

Die nächste Rechnung, die das System für denselben Kunden und denselben Empfänger erzeugt (derselbe Kostenträger oder beide privat), MUST jeden offenen Übertrag als eigene Position „Übertrag aus Rechnung <Nummer>“ mit dem übertragenen Betrag enthalten. Die Position MUST keine Einsätze und keine Leistungsart haben. Wird der Entwurf verworfen oder die Rechnung storniert, MUST der Übertrag wieder offen sein und in die darauffolgende Rechnung gehen. Eine Rechnung an einen anderen Empfänger MUST den Übertrag nicht enthalten.

#### Scenario: Übertrag in der Januarrechnung

- **WHEN** Matthias nach dem Übertrag von 62,00 EUR die Rechnung für Januar 2027 an Frau Meier erzeugt
- **THEN** enthält sie die Einsätze des Januars und die Position „Übertrag aus Rechnung R-2026-0042“ über 62,00 EUR, und ihre Summe ist um 62,00 EUR höher

#### Scenario: Storno der Folgerechnung

- **WHEN** Matthias die Januarrechnung mit dem Übertrag storniert und eine neue Januarrechnung erzeugt
- **THEN** enthält die neue Rechnung den Übertrag wieder genau einmal

#### Scenario: Anderer Empfänger

- **WHEN** Frau Meier eine private Rechnung mit Übertrag hat und Matthias eine Rechnung an ihre Pflegekasse erzeugt
- **THEN** enthält die Kassenrechnung keinen Übertrag, und er bleibt offen für die nächste private Rechnung

### Requirement: Übertrag ohne Budget und ohne neuen Erlös

Übertragspositionen MUST nicht als Verbrauch im Budgetkonto zählen, nicht in die Budgetprüfung beim Ausstellen eingehen und nicht in die Aufteilung bei Überschreitung. Der Buchhaltungsexport MUST eine Rechnung mit ihrer Summe ohne Übertragspositionen als Erlös buchen.

#### Scenario: Budget bleibt unberührt

- **WHEN** die Januarrechnung an Frau Meier einen Übertrag von 62,00 EUR enthält
- **THEN** zählt das Budgetkonto für Januar nur die Einsätze des Januars

#### Scenario: Buchhaltungsexport ohne doppelten Erlös

- **WHEN** Matthias den Buchhaltungsexport für Januar 2027 mit dieser Rechnung herunterlädt
- **THEN** bucht der Export für sie den Betrag ohne die 62,00 EUR als Erlös

### Requirement: Übertrag zurücknehmen

Zugänge mit `zahlungen.erfassen` SHALL eine Übertragsbuchung löschen können, solange keine ausgestellte Rechnung den Übertrag trägt. Eine Übertragsposition in einem Entwurf MUST dabei mit entfernt werden. Danach MUST der Rest auf der alten Rechnung wieder offen und mahnbar sein. Trägt eine ausgestellte Rechnung den Übertrag, MUST das Löschen mit `409` abgelehnt werden. Eine Rechnung mit Übertragsbuchung MUST sich erst stornieren lassen, wenn der Übertrag gelöscht ist.

#### Scenario: Übertrag vor dem Ausstellen zurücknehmen

- **WHEN** Matthias den Übertrag von 62,00 EUR löscht, während die Januarrechnung noch Entwurf ist
- **THEN** fehlt die Übertragsposition im Entwurf, und die alte Rechnung hat wieder 62,00 EUR offen

#### Scenario: Übertrag nach dem Ausstellen

- **WHEN** Matthias den Übertrag löschen will, nachdem die Januarrechnung ausgestellt ist
- **THEN** antwortet die API mit `409`, und beide Rechnungen bleiben unverändert

#### Scenario: Storno der alten Rechnung

- **WHEN** Matthias die Rechnung mit dem Übertrag stornieren will
- **THEN** lehnt Nahbar mit dem Hinweis ab, zuerst den Übertrag zurückzunehmen
