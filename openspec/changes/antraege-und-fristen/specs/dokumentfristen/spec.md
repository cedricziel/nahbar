## ADDED Requirements

### Requirement: Ablaufdatum an Kundendokumenten

Ein Kundendokument SHALL ein optionales „gültig bis“ haben, das Zugänge mit `kundendokumente.hochladen` beim Hochladen setzen und später ändern können. Der Reiter „Dokumente & Anträge“ SHALL das Datum zeigen und abgelaufene Dokumente kennzeichnen. Ein abgelaufenes Dokument MUST erhalten bleiben.

#### Scenario: Betreuerausweis mit Ablaufdatum

- **WHEN** das Büro einen Betreuerausweis als „Sonstiges“ mit „gültig bis 31.03.2027“ hochlädt
- **THEN** zeigen Dokumentliste und Kachel der Übersicht dieses Datum

#### Scenario: Datum ohne Recht ändern

- **WHEN** ein Zugang ohne `kundendokumente.hochladen` das Datum ändern will
- **THEN** antwortet das System mit 403 und ändert nichts

### Requirement: An ablaufende Dokumente erinnern

Das System SHALL jedem Zugang mit `kundendokumente.hochladen`, der den Kunden sehen darf, 30 Tage vor dem Ablauf einen Hinweis geben. Je Dokument und Datum MUST höchstens ein Hinweis je Zugang entstehen. Für archivierte und beendete Kunden MUST kein Hinweis entstehen.

#### Scenario: Vollmacht läuft ab

- **WHEN** eine Vollmacht am 31.03.2027 abläuft
- **THEN** erhält die Verwaltung am 01.03.2027 einen Hinweis, der zum Kunden führt

#### Scenario: Neues Datum eingetragen

- **WHEN** das Büro das Datum nach dem Hinweis auf den 31.03.2029 ändert
- **THEN** entsteht der nächste Hinweis 30 Tage vor dem neuen Datum
