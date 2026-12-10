## ADDED Requirements

### Requirement: Entscheidungsfrage vor dem Vertragsende

Ab vier Kalendermonaten vor dem Ende einer Befristung SHALL Nahbar jedem Zugang mit `mitarbeitende.bearbeiten` die Frage „übernehmen, verlängern oder auslaufen lassen?“ stellen: in der Übersicht unter „Befristungen entscheiden“ und einmal je Zugang als Hinweis. Die Frage MUST offen bleiben, bis über dieses Vertragsende entschieden ist. Bei einem Austritt am oder vor dem Vertragsende MUST keine Frage entstehen. Andere Zugänge MUST weder Liste noch Hinweis erhalten.

#### Scenario: Frage vier Monate vorher

- **WHEN** Sandra befristet bis 31.01.2027 ist und Matthias die Übersicht am 29.09.2026 und am 30.09.2026 öffnet
- **THEN** fehlt Sandra am 29.09.2026 unter „Befristungen entscheiden“, am 30.09.2026 steht sie dort, und Matthias hat an der Glocke den Hinweis „Befristung von Sandra endet am 31.01.2027: übernehmen, verlängern oder auslaufen lassen?“

#### Scenario: Hinweis nur einmal

- **WHEN** Matthias den Hinweis zu Sandras Befristung gelesen hat und die App am nächsten Tag wieder öffnet
- **THEN** bekommt er keinen zweiten Hinweis, und Sandra steht weiter unter „Befristungen entscheiden“

#### Scenario: Teamleitung bekommt keine Frage

- **WHEN** Nicole als Teamleitung ohne `mitarbeitende.bearbeiten` am 30.09.2026 die Übersicht und ihre Hinweise öffnet
- **THEN** sieht sie keinen Abschnitt „Befristungen entscheiden“ und keinen Hinweis zu Sandras Befristung

#### Scenario: Austritt vor dem Vertragsende

- **WHEN** Melanie befristet bis 31.03.2027 ist, ihr Austritt am 31.12.2026 eingetragen ist und Matthias am 01.12.2026 die Übersicht öffnet
- **THEN** steht Melanie nicht unter „Befristungen entscheiden“

### Requirement: Entscheidung über die Befristung festhalten

Ein Zugang mit `mitarbeitende.bearbeiten` SHALL eine offene Frage mit „Übernehmen“, „Verlängern“ oder „Auslaufen lassen“ beantworten. „Übernehmen“ MUST die Befristung aufheben, „Verlängern“ MUST ein späteres Vertragsende setzen, „Auslaufen lassen“ MUST das Vertragsende als Austrittsdatum eintragen wie ein Austritt von Hand. Die Entscheidung MUST mit Person, Zeitpunkt und bisherigem Vertragsende auf der Mitarbeiterseite und im Änderungsverlauf stehen; die Frage MUST damit verschwinden.

#### Scenario: Übernehmen

- **WHEN** Matthias Sandras offene Frage mit „Übernehmen“ beantwortet
- **THEN** ist Sandra unbefristet, verschwindet aus „Befristungen entscheiden“, und ihre Mitarbeiterseite zeigt „Befristung bis 31.01.2027: übernommen“ mit Matthias und Datum

#### Scenario: Verlängern

- **WHEN** Matthias Sandras offene Frage mit „Verlängern“ bis 31.01.2028 beantwortet
- **THEN** ist Sandra befristet bis 31.01.2028, die Frage verschwindet und erscheint am 30.09.2027 wieder

#### Scenario: Verlängern ohne späteres Ende

- **WHEN** Matthias Sandras Befristung bis 31.01.2027 auf den 31.12.2026 „verlängern“ will
- **THEN** lehnt Nahbar mit dem Hinweis „Die Verlängerung muss nach dem bisherigen Vertragsende liegen“ ab, und die Frage bleibt offen

#### Scenario: Auslaufen lassen

- **WHEN** Matthias Sandras offene Frage mit „Auslaufen lassen“ beantwortet und Sandra eine wöchentliche Serie ohne Ende hat
- **THEN** ist Sandras Austrittsdatum der 31.01.2027, ihre Einsätze nach dem 31.01.2027 entfallen wie bei einem Austritt von Hand, und die Frage verschwindet

#### Scenario: Entscheiden ohne Recht

- **WHEN** Nicole als Teamleitung Sandras Befristung über die API mit „Übernehmen“ beantworten will
- **THEN** antwortet die API mit 403, und die Frage bleibt offen
