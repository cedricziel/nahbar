## ADDED Requirements

### Requirement: Notizen zu einem Kunden

Das System SHALL Notizen zu einem Kunden speichern: Datum, Art (Telefonat, Gespräch, Schriftverkehr, Sonstiges), Gesprächspartner als optionale Angabe und Text bis 2.000 Zeichen. Es MUST die schreibende Person festhalten. Ein Datum in der Zukunft MUST abgelehnt werden.

#### Scenario: Telefonat festhalten

- **WHEN** das Büro ein Telefonat mit dem Sohn vom 10.01.2027 notiert
- **THEN** steht die Notiz mit Datum, Art, Gesprächspartner, Text und schreibender Person im Verlauf des Kunden

#### Scenario: Notiz ohne Text

- **WHEN** jemand eine Notiz ohne Text speichern will
- **THEN** lehnt das System sie ab und nennt das fehlende Feld

### Requirement: Rechte für Notizen

Das System MUST das Lesen mit `kundennotizen.lesen` und das Schreiben mit `kundennotizen.schreiben` schützen, jeweils nur für Kunden, die der Zugang sehen darf. `buero`, `geschaeftsfuehrung`, `verwaltung`, `pdl` und `teamleitung` SHALL beide Berechtigungen haben, `betreuungskraft` und `kunde` keine. Eigene Rollen SHALL sie einzeln erhalten können.

#### Scenario: Betreuungskraft fragt Notizen ab

- **WHEN** eine Betreuungskraft die Notizen eines Kunden abruft
- **THEN** antwortet das System mit 403 und liefert keinen Text

#### Scenario: Eigene Rolle darf nur lesen

- **WHEN** ein Zugang mit einer eigenen Rolle nur `kundennotizen.lesen` hat
- **THEN** sieht er die Notizen, und die App bietet kein „Notiz“ zum Anlegen an

### Requirement: Notizen berichtigen und löschen

Eine Notiz SHALL nur von der schreibenden Person geändert oder gelöscht werden können. Zugänge mit `datenschutz.verwalten` SHALL jede Notiz löschen können. Das Änderungsprotokoll MUST jede Änderung und Löschung festhalten.

#### Scenario: Eigene Notiz berichtigen

- **WHEN** die schreibende Person ihren Text ändert
- **THEN** zeigt der Verlauf den neuen Text mit dem Vermerk „bearbeitet“, und das Änderungsprotokoll kennt den alten

#### Scenario: Fremde Notiz ändern

- **WHEN** eine andere Person die Notiz ändern will
- **THEN** antwortet das System mit 403 und ändert nichts

### Requirement: Notizen in der Kundenakte

Der Reiter „Verlauf & Aufgaben“ SHALL die Notizen zeigen, neueste zuerst, und darunter die Änderungshistorie für Zugänge mit `aenderungen.lesen`. Er MUST fehlen, wenn der Zugang weder Notizen noch Aufgaben noch Historie lesen darf. Die Übersicht SHALL die letzten drei Notizen zeigen. Bestehende Links auf den Reiter MUST weiter funktionieren.

#### Scenario: Letzte Notizen in der Übersicht

- **WHEN** das Büro einen Kunden mit fünf Notizen öffnet
- **THEN** zeigt die Übersicht die drei neuesten und einen Weg zum Reiter „Verlauf & Aufgaben“

#### Scenario: Teamleitung ohne Historie

- **WHEN** eine Teamleitung den Reiter öffnet
- **THEN** sieht sie Notizen und Aufgaben, aber keine Änderungshistorie

### Requirement: Aufbewahrung von Notizen

Das System SHALL je Mandant eine Frist „Schriftverkehr“ von 1 bis 30 Jahren führen, Standard 6 Jahre, änderbar mit derselben Berechtigung wie die übrigen Fristen. Nach Ablauf MUST der Löschjob Notizen samt ihren Kopien im Änderungsprotokoll löschen. Die Frist MUST am Ende des Kalenderjahres der Notiz beginnen und auch bei laufenden Kunden gelten. Beim Archivieren MUST Notizen bis zum Ende der Frist bleiben. Die Datenauskunft MUST sie enthalten.

#### Scenario: Frist einer Notiz abgelaufen

- **WHEN** eine Notiz vom 10.01.2027 stammt und der Löschjob am 01.01.2034 läuft
- **THEN** ist die Notiz gelöscht, und jüngere Notizen des Kunden bleiben

#### Scenario: Archivierter Kunde mit Notizen

- **WHEN** ein Kunde mit Rechnung archiviert wird
- **THEN** bleiben seine Notizen lesbar, bis ihre Frist abläuft, und niemand kann neue anlegen

### Requirement: Notizen im Änderungsprotokoll schützen

Änderungsprotokoll, Versionen und Vergleiche MUST Inhalte einer Notiz nur zeigen, wenn der Zugang neben `aenderungen.lesen` auch `kundennotizen.lesen` hat und den Kunden sehen darf. Das MUST auch für den Assistenten und API-Schlüssel gelten.

#### Scenario: Protokoll ohne Recht auf Notizen

- **WHEN** ein Zugang mit einer eigenen Rolle `aenderungen.lesen`, aber nicht `kundennotizen.lesen` hat und die Versionen einer Notiz abruft
- **THEN** erhält er weder den heutigen noch einen früheren Text und auch keinen Gesprächspartner

#### Scenario: Notiz eines fremden Kunden im Protokoll

- **WHEN** ein Zugang mit beiden Rechten, aber `klienten.lesen:eigene`, die Versionen einer Notiz zu einem nicht zugeordneten Kunden abruft
- **THEN** erhält er keinen Inhalt der Notiz
