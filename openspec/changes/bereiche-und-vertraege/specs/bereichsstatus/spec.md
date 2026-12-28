## ADDED Requirements

### Requirement: Status mit Datum und Grund

Jeder Wechsel des Status im Seniorenservice MUST einen ersten Tag haben. Bei „pausiert“ MUST ein Grund und ein voraussichtliches Ende stehen, bei „beendet“ ein Grund aus Kündigung, Umzug, Heimaufnahme, Tod oder Sonstiges. Bei Sonstiges MUST ein Text stehen. Nur Zugänge mit `klienten.bearbeiten` MUST den Status ändern können.

#### Scenario: Kunde pausiert

- **WHEN** das Büro einen Kunden ab dem 10.01.2027 wegen eines Krankenhausaufenthalts bis voraussichtlich 31.01.2027 pausiert
- **THEN** zeigt der Reiter „pausiert“ mit Beginn, Grund und voraussichtlichem Ende

#### Scenario: Beenden ohne Grund

- **WHEN** jemand den Status ohne Grund auf „beendet“ setzen will
- **THEN** lehnt das System die Änderung ab und nennt das fehlende Feld

#### Scenario: Pause mit geplanten Einsätzen

- **WHEN** im Zeitraum der Pause noch vier Einsätze geplant sind
- **THEN** nennt die App die vier Einsätze und bietet an, eine Abwesenheit zu erfassen, und sagt selbst keinen Einsatz ab

### Requirement: Statusverlauf

Das System SHALL alle Statuswechsel eines Kunden mit erstem Tag und Grund behalten. Der Status, der vor dieser Funktion galt, MUST als erster Eintrag ohne Datum und Grund stehen.

#### Scenario: Kunde kehrt zurück

- **WHEN** ein pausierter Kunde ab dem 01.02.2027 wieder aktiv ist
- **THEN** zeigt der Verlauf die Pause vom 10.01. bis 31.01.2027 mit ihrem Grund und darüber „aktiv seit 01.02.2027“

### Requirement: Reiter Bereiche & Verträge

Die Kundenseite SHALL den Reiter „Bereiche & Verträge“ mit Status, Vertrag, Einsatzbedarf zur Ansicht und Zahlungsweg des Seniorenservice zeigen. Abschnitte ohne Leserecht MUST fehlen. Bereiche, die Nahbar nicht führt, MUST NOT erscheinen. Der Status im Kundenkopf SHALL den Reiter öffnen und MUST NOT den Grund nennen.

#### Scenario: Status im Kopf öffnet den Reiter

- **WHEN** das Büro im Kundenkopf auf „Seniorenservice: Pausiert“ tippt
- **THEN** öffnet sich der Reiter „Bereiche & Verträge“, und die Adresse nennt ihn

#### Scenario: Teamleitung sieht den Vertrag ohne Bankdaten

- **WHEN** eine Teamleitung den Reiter öffnet
- **THEN** sieht sie Status, Vertrag und Einsatzbedarf ohne Bearbeiten und keinen Abschnitt „Zahlungsweg“
