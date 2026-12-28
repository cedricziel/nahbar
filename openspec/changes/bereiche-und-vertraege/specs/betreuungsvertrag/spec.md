## ADDED Requirements

### Requirement: Vertragsdaten

Das System SHALL je Kunde Art (unbefristet oder befristet), Beginn, Ende und Kündigung des Betreuungsvertrags führen. Ein befristeter Vertrag MUST ein Ende haben. Ein Ende vor dem Beginn MUST abgelehnt werden. Eine Kündigung MUST Eingangsdatum, kündigende Seite und Vertragsende haben.

#### Scenario: Vertrag erfassen

- **WHEN** das Büro einen unbefristeten Vertrag mit Beginn 01.03.2025 erfasst
- **THEN** zeigt der Reiter Art und Beginn, und die Übersicht nennt „seit 03/2025“

#### Scenario: Befristeter Vertrag ohne Ende

- **WHEN** jemand einen befristeten Vertrag ohne Ende speichern will
- **THEN** lehnt das System ihn ab und nennt das fehlende Feld

#### Scenario: Kündigung erfassen

- **WHEN** das Büro eine Kündigung des Kunden vom 15.01.2027 zum 31.03.2027 erfasst
- **THEN** steht das Vertragsende im Reiter und in den Fristen, und die App zeigt vor dem Speichern die Folgen für den Dienstplan

### Requirement: Rechte für Verträge

Das System MUST das Lesen mit `vertraege.lesen` und das Ändern mit `vertraege.bearbeiten` schützen, jeweils nur für Kunden, die der Zugang sehen darf. `buero`, `geschaeftsfuehrung`, `verwaltung` und `pdl` SHALL beide Berechtigungen haben, `teamleitung` nur das Lesen, `betreuungskraft` und `kunde` keine. Eigene Rollen SHALL sie einzeln erhalten können.

#### Scenario: Teamleitung ändert den Vertrag

- **WHEN** eine Teamleitung das Vertragsende ändern will
- **THEN** antwortet das System mit 403 und ändert nichts

### Requirement: Aufbewahrung von Vertrag und Status

Vertragsdaten und Statusverlauf MUST beim Archivieren erhalten bleiben und mit der Anonymisierung gelöscht werden. Die Datenauskunft MUST beide enthalten.

#### Scenario: Auskunft mit Vertrag

- **WHEN** die Datenauskunft eines Kunden mit Vertrag und zwei Statuswechseln abgerufen wird
- **THEN** enthält sie die Vertragsdaten und beide Wechsel mit Grund

### Requirement: Vertrag und Status im Änderungsprotokoll schützen

Änderungsprotokoll, Versionen und Vergleiche MUST Vertragsdaten nur mit `vertraege.lesen` und Gründe eines Statuswechsels nur mit `klienten.lesen` zeigen, jeweils zusätzlich zu `aenderungen.lesen` und nur für Kunden, die der Zugang sehen darf. Das MUST auch für den Assistenten und API-Schlüssel gelten.

#### Scenario: Protokoll ohne Recht auf Verträge

- **WHEN** ein Zugang mit `aenderungen.lesen`, aber ohne `vertraege.lesen`, die Versionen eines Vertrags abruft
- **THEN** erhält er weder Vertragsdaten noch Angaben zur Kündigung

#### Scenario: Statusgrund eines fremden Kunden

- **WHEN** ein Zugang mit `aenderungen.lesen` und `klienten.lesen:eigene` die Statuswechsel eines nicht zugeordneten Kunden im Protokoll abruft
- **THEN** erhält er keinen Grund
