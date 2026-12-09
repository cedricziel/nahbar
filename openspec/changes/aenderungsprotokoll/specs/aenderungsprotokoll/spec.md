# Spec Delta

## Purpose

Nachvollziehen, wer welchen Datensatz wann wie geändert hat, frühere Zustände einsehen und Änderungen als verlässliche Quelle für Webhooks bereitstellen.

## ADDED Requirements

### Requirement: Lückenlose Änderungserfassung

Das System MUST jede Anlage, Änderung und Löschung einer erfassten Fachentität in derselben Transaktion als Änderungseintrag festhalten. Ein Eintrag MUST Mandant, Entität, ID, Vorgang (`create`, `update`, `delete`), Version, Zustand vorher und nachher, geänderte Felder, Person oder API-Schlüssel, Kanal, Anfrage-ID und Zeitpunkt enthalten. Wird die Transaktion zurückgerollt, MUST auch der Eintrag entfallen. Eine Änderung ohne veränderten Wert SHALL keinen Eintrag erzeugen. Die Erfassung MUST unabhängig davon greifen, über welchen Endpunkt, Assistenten, MCP-Werkzeug oder Hintergrundjob die Änderung entsteht.

#### Scenario: Kunde geändert

- **WHEN** ein Benutzer der Rolle `office` die Telefonnummer einer Kundin ändert
- **THEN** entsteht ein Eintrag mit Vorgang `update`, Kanal `app`, der Person als Akteur, der alten und neuen Telefonnummer und `phone` als einzigem geänderten Feld

#### Scenario: Fehlgeschlagene Anfrage

- **WHEN** eine Anfrage einen Einsatz ändert und danach mit einem Status ab 400 antwortet
- **THEN** gibt es weder die Änderung noch einen Änderungseintrag

#### Scenario: Änderung über API-Schlüssel

- **WHEN** ein Einsatz über einen API-Schlüssel angelegt wird
- **THEN** nennt der Eintrag den Schlüssel und den Kanal `api`

#### Scenario: Unveränderter Wert

- **WHEN** ein Datensatz mit genau den bisherigen Werten gespeichert wird
- **THEN** entsteht kein Eintrag und die Version bleibt gleich

### Requirement: Unveränderliche Historie

Die Anwendung MUST Änderungseinträge weder ändern noch löschen können; nur der Aufbewahrungslauf darf Einträge nach Fristende löschen oder Bezeichnungen nach den Regeln der Aufbewahrung verallgemeinern.

#### Scenario: Manipulationsversuch

- **WHEN** die Anwendungsrolle versucht, einen Änderungseintrag zu ändern oder zu löschen
- **THEN** lehnt die Datenbank das ab

### Requirement: Versionen je Entität

Das System SHALL jeder Entität eine Versionsnummer geben, die mit der Anlage bei 1 beginnt und mit jedem Änderungseintrag um genau 1 steigt. Eine Versionsnummer MUST auch dann nie erneut vergeben werden, wenn ältere Einträge nach Fristablauf gelöscht wurden. Benutzer der Rollen `office` und `pdl` MUST die Versionen einer Entität auflisten, den Zustand einer Version abrufen und zwei Versionen feldweise vergleichen können. Eine gelöschte Entität MUST ihre Historie behalten. Für Datensätze, die vor Einführung der Erfassung entstanden, SHALL die Historie mit der ersten späteren Änderung beginnen und angeben, ab wann sie vorliegt.

#### Scenario: Versionen eines Einsatzes

- **WHEN** ein Einsatz angelegt, verschoben und dann abgesagt wird
- **THEN** zeigt sein Verlauf die Versionen 1, 2 und 3 mit Person, Zeitpunkt und geänderten Feldern

#### Scenario: Vergleich zweier Versionen

- **WHEN** ein Benutzer der Rolle `pdl` Version 1 und 3 eines Auftrags vergleicht
- **THEN** listet das System jedes Feld, das sich unterscheidet, mit Wert in Version 1 und Wert in Version 3

#### Scenario: Historie nach Fristablauf gelöscht

- **WHEN** die gesamte Historie eines Kostenträgers nach 10 Jahren gelöscht wurde und der Kostenträger danach geändert wird
- **THEN** erhält die Änderung die nächste Version nach der zuletzt vergebenen, nicht Version 1

#### Scenario: Gelöschter Datensatz

- **WHEN** ein Auftrag gelöscht wurde
- **THEN** bleibt sein Verlauf abrufbar und endet mit einer Version mit Vorgang `delete`

### Requirement: Änderungsprotokoll des Mandanten

Das System SHALL Benutzern der Rollen `office` und `pdl` ein mandantenweites Protokoll bereitstellen, das fachliche Vorgänge und Datenänderungen absteigend nach Zeit zeigt und nach Zeitraum, Entität, Person, Vorgang und Kanal filtert. Datenänderungen, die in derselben Transaktion wie ein fachlicher Vorgang entstanden, MUST diesem Vorgang zugeordnet sein. Das Protokoll MUST nur Einträge des eigenen Mandanten zeigen.

#### Scenario: Rechnung gestellt

- **WHEN** ein Benutzer der Rolle `office` eine Rechnung stellt
- **THEN** zeigt das Protokoll den Vorgang „Rechnung gestellt“ und darunter die Änderungen an der Rechnung und ihren Rechnungsdokumenten (Rechnungs-PDF und Leistungsnachweis) aus derselben Transaktion
- **AND** die Rechnungspositionen stehen nicht darunter, weil sie schon mit dem Entwurf entstanden sind

#### Scenario: Fremder Mandant

- **WHEN** ein Benutzer das Protokoll abruft
- **THEN** enthält es keinen Eintrag eines anderen Mandanten, auch nicht über Filter auf eine fremde Entitäts-ID

### Requirement: Zugriff auf die Historie

Nur Benutzer der Rollen `office` und `pdl` und API-Schlüssel dieser Rollen MUST Änderungsprotokoll und Versionen lesen dürfen. Andere Rollen MUST eine Ablehnung erhalten.

#### Scenario: Einsatzkraft fragt Verlauf ab

- **WHEN** ein Benutzer der Rolle `field` den Verlauf eines eigenen Einsatzes abruft
- **THEN** lehnt das System die Anfrage mit 403 ab

### Requirement: Keine Geheimnisse und Standortdaten in der Historie

Die Historie MUST keine Passwort-, Schlüssel- oder Token-Hashes und keine Standortkoordinaten oder Genauigkeiten von Check-in, Check-out und Fahrten enthalten. Eine Änderung, die nur solche Felder betrifft, SHALL keinen Eintrag erzeugen.

#### Scenario: Check-in mit Geotag

- **WHEN** eine Einsatzkraft einen Einsatz mit Standort eincheckt
- **THEN** enthält der Eintrag den neuen Status und die Check-in-Zeit, aber keine Koordinaten und keine Genauigkeit

#### Scenario: Passwort geändert

- **WHEN** ein Benutzer sein Passwort ändert
- **THEN** enthält kein Eintrag den alten oder neuen Passwort-Hash

### Requirement: Aufbewahrung der Historie

Das System SHALL Änderungseinträge und fachliche Vorgänge 10 Jahre aufbewahren und danach löschen. Die Historie MUST keine Daten länger halten als der Datensatz selbst: Werden Daten eines Datensatzes gelöscht, archiviert oder anonymisiert, MUST dieselbe Transaktion diese Werte aus allen Historieneinträgen des Datensatzes entfernen. Verallgemeinert der Aufbewahrungslauf die Bezeichnungen einer Fahrt, MUST er sie in allen Historieneinträgen dieser Fahrt ebenso verallgemeinern.

#### Scenario: Frist abgelaufen

- **WHEN** der Aufbewahrungslauf läuft und ein Eintrag älter als 10 Jahre ist
- **THEN** ist der Eintrag danach gelöscht, jüngere Einträge bleiben

#### Scenario: Kundin anonymisiert

- **WHEN** eine Kundin nach Ablauf ihrer Fristen anonymisiert wird
- **THEN** enthält kein Historieneintrag dieser Kundin mehr ihren Namen, ihre Anschrift oder andere entfernte Werte, auch nicht der Eintrag der Anonymisierung selbst

#### Scenario: Fahrtbezeichnung verallgemeinert

- **WHEN** der Aufbewahrungslauf die Bezeichnung einer Fahrt zu „Kunde“ verallgemeinert
- **THEN** enthält auch kein Historieneintrag dieser Fahrt mehr die ursprüngliche Adresse

### Requirement: Geordnete Ausgabe für Folgeverarbeitung

Jeder Änderungseintrag und jeder fachliche Vorgang MUST eine systemweit eindeutige, steigende Sequenznummer und die Kennung seiner Transaktion tragen, damit nachgelagerte Verarbeitung wie Webhooks jeden festgeschriebenen Eintrag genau einmal und ohne Lücke lesen kann.

#### Scenario: Paralleler Commit

- **WHEN** zwei Transaktionen gleichzeitig Einträge schreiben und die mit der kleineren Sequenznummer später festgeschrieben wird
- **THEN** liest ein Leser, der als Cursor die älteste noch laufende Transaktion verwendet, beide Einträge genau einmal, ohne einen zu überspringen
