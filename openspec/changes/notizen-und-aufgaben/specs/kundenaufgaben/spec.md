## ADDED Requirements

### Requirement: Aufgaben zu einem Kunden

Das System SHALL Aufgaben zu einem Kunden speichern: Titel bis 200 Zeichen, zuständige Person, Fälligkeit und optionale Beschreibung. Zuständig MUST ein aktiver Zugang sein, der Aufgaben lesen darf. Eine Aufgabe MUST offen oder erledigt sein; beim Erledigen MUST das System Person und Zeitpunkt festhalten.

#### Scenario: Aufgabe anlegen

- **WHEN** das Büro „Kostenvoranschlag an den Sohn senden“ mit Zuständigkeit und Fälligkeit 15.01.2027 anlegt
- **THEN** steht die Aufgabe offen beim Kunden und bei der zuständigen Person

#### Scenario: Aufgabe erledigen und wieder öffnen

- **WHEN** jemand die Aufgabe als erledigt markiert und das rückgängig macht
- **THEN** ist die Aufgabe wieder offen, mit derselben Zuständigkeit und Fälligkeit

#### Scenario: Zuständige Person ohne Leserecht

- **WHEN** eine Aufgabe einer Betreuungskraft ohne `kundenaufgaben.lesen` zugewiesen werden soll
- **THEN** lehnt das System die Zuweisung ab

### Requirement: Rechte für Aufgaben

Das System MUST das Lesen mit `kundenaufgaben.lesen` und das Anlegen, Ändern, Erledigen und Löschen mit `kundenaufgaben.bearbeiten` schützen, jeweils nur für Kunden, die der Zugang sehen darf. `buero`, `geschaeftsfuehrung`, `verwaltung`, `pdl` und `teamleitung` SHALL beide Berechtigungen haben, `betreuungskraft` und `kunde` keine. Eigene Rollen SHALL sie einzeln erhalten können.

#### Scenario: Aufgabe ohne Berechtigung ändern

- **WHEN** ein Zugang nur mit `kundenaufgaben.lesen` eine Aufgabe erledigen will
- **THEN** antwortet das System mit 403 und ändert nichts

### Requirement: An fällige Aufgaben erinnern

Das System SHALL der zuständigen Person einen Hinweis geben, wenn ihr jemand anderes eine Aufgabe zuweist, und einen weiteren am Tag der Fälligkeit, solange die Aufgabe offen ist. Je Aufgabe und Fälligkeit MUST höchstens ein Fälligkeitshinweis entstehen.

#### Scenario: Aufgabe wird fällig

- **WHEN** eine offene Aufgabe am 15.01.2027 fällig ist
- **THEN** erhält die zuständige Person an diesem Tag einen Hinweis, der zum Kunden führt

#### Scenario: Aufgabe vorher erledigt

- **WHEN** die Aufgabe am 14.01.2027 erledigt wurde
- **THEN** entsteht am 15.01.2027 kein Hinweis

### Requirement: Aufgaben sehen

Die Übersicht der Kundenseite SHALL die offenen Aufgaben nach Fälligkeit zeigen und überfällige hervorheben. Der Reiter „Verlauf & Aufgaben“ SHALL auch erledigte zeigen. Das Dashboard SHALL jeder Person ihre eigenen offenen Aufgaben zeigen.

#### Scenario: Überfällige Aufgabe

- **WHEN** eine offene Aufgabe gestern fällig war
- **THEN** steht sie in der Kachel des Kunden an erster Stelle und ist als überfällig gekennzeichnet

#### Scenario: Eigene Aufgaben im Dashboard

- **WHEN** eine Person mit Aufgaben bei drei Kunden das Dashboard öffnet
- **THEN** sieht sie diese Aufgaben nach Fälligkeit mit dem Namen des Kunden

### Requirement: Aufbewahrung von Aufgaben

Erledigte Aufgaben MUST der Frist „Schriftverkehr“ ab dem Ende des Kalenderjahres ihrer Erledigung folgen. Beim Archivieren des Kunden MUST das System offene Aufgaben löschen und die Zahl vorher nennen. Die Datenauskunft MUST alle Aufgaben des Kunden enthalten.

#### Scenario: Archivieren mit offenen Aufgaben

- **WHEN** ein Kunde mit zwei offenen Aufgaben archiviert werden soll
- **THEN** nennt die Vorschau die zwei Aufgaben, und nach der Bestätigung sind sie gelöscht

### Requirement: Aufgaben im Änderungsprotokoll schützen

Änderungsprotokoll, Versionen und Vergleiche MUST Inhalte einer Aufgabe nur zeigen, wenn der Zugang neben `aenderungen.lesen` auch `kundenaufgaben.lesen` hat und den Kunden sehen darf. Das MUST auch für den Assistenten und API-Schlüssel gelten.

#### Scenario: Protokoll ohne Recht auf Aufgaben

- **WHEN** ein Zugang mit `aenderungen.lesen`, aber ohne `kundenaufgaben.lesen`, die Versionen einer Aufgabe abruft
- **THEN** erhält er weder Titel noch Beschreibung
