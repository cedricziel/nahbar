# Spec Delta

## Purpose

Die Datenbank automatisch, verschlüsselt und überwachbar sichern und aus einer Sicherung wiederherstellen.

## ADDED Requirements

### Requirement: Nächtliche verschlüsselte Sicherung

Das System SHALL die gesamte Datenbank aller Mandanten einmal täglich zur eingestellten Uhrzeit (Standard 02:30 Europe/Berlin) sichern. Jede Sicherung MUST mit dem konfigurierten öffentlichen Schlüssel verschlüsselt sein, bevor sie auf eine Platte geschrieben wird. Ist kein öffentlicher Schlüssel konfiguriert, MUST das System keine Sicherung schreiben und einen eindeutigen Fehler protokollieren. Der Sicherungsdienst MUST NOT den Start der Anwendung verzögern.

#### Scenario: Sicherung zur eingestellten Zeit

- **Story:** S21 AK1
- **WHEN** die eingestellte Uhrzeit erreicht ist und ein öffentlicher Schlüssel konfiguriert ist
- **THEN** liegt danach eine neue verschlüsselte Sicherung im Sicherungsverzeichnis, die ohne privaten Schlüssel nicht lesbar ist

#### Scenario: Kein Schlüssel konfiguriert

- **WHEN** eine Sicherung ohne konfigurierten öffentlichen Schlüssel ansteht
- **THEN** entsteht keine Datei, und das Protokoll nennt den fehlenden Schlüssel

#### Scenario: Abgebrochene Sicherung

- **WHEN** die Datenbank während einer Sicherung nicht erreichbar ist
- **THEN** bleibt keine unvollständige Sicherungsdatei zurück, und der Status der letzten erfolgreichen Sicherung ändert sich nicht

### Requirement: Aufbewahrung der Sicherungen

Das System SHALL je Tag die neueste Sicherung der letzten 14 Tage und je Monat die neueste Sicherung der letzten 12 Monate behalten und ältere eigene Sicherungen löschen. Beide Zahlen MUST einstellbar sein. Dateien im Sicherungsverzeichnis, die das System nicht selbst angelegt hat, MUST NOT gelöscht werden.

#### Scenario: Ältere Tagessicherung

- **WHEN** 15 Tagessicherungen aus 15 Tagen desselben Monats vorliegen
- **THEN** wird die älteste gelöscht, es sei denn, sie ist die neueste ihres Monats

#### Scenario: Manuelle Sicherung

- **WHEN** im Verzeichnis eine von Hand gezogene Sicherung mit anderem Namen liegt
- **THEN** bleibt sie unverändert erhalten

### Requirement: Kopie auf ein externes Ziel

Das System SHALL jede Sicherung zusätzlich auf ein externes Ziel hochladen, wenn eines konfiguriert ist. Hochgeladen MUST nur die verschlüsselte Datei werden. Das Ziel MUST in der EU liegen: Das System MUST nur hochladen, wenn der Betreiber den EU-Standort des Ziels ausdrücklich bestätigt hat. Schlägt der Upload fehl, MUST die Sicherung als fehlgeschlagen gelten.

#### Scenario: S3-Ziel konfiguriert

- **Story:** S21 AK1
- **WHEN** ein S3-kompatibles Ziel in der EU konfiguriert und bestätigt ist und eine Sicherung gelingt
- **THEN** liegt dieselbe verschlüsselte Datei auch auf dem Ziel

#### Scenario: Ziel ohne EU-Bestätigung

- **Story:** S21 AK1
- **WHEN** ein S3-kompatibles Ziel konfiguriert ist, der Betreiber den EU-Standort aber nicht bestätigt hat
- **THEN** lädt das System nichts hoch, die Sicherung gilt als fehlgeschlagen, und das Protokoll nennt die fehlende Bestätigung

### Requirement: Wiederherstellung

Das System SHALL einen Befehl bereitstellen, der eine Sicherung mit dem beim Aufruf übergebenen privaten Schlüssel entschlüsselt und in eine neue, leere Datenbank einspielt. Eine vorhandene Datenbank MUST NOT überschrieben werden.

#### Scenario: Wiederherstellung in eine neue Datenbank

- **Story:** S21 AK2
- **WHEN** der Betreiber eine Sicherung mit dem passenden privaten Schlüssel wiederherstellt
- **THEN** enthält die neue Datenbank in jeder Tabelle dieselbe Zeilenzahl wie die gesicherte

#### Scenario: Wiederherstellbarkeit nachgewiesen

- **Story:** S21 AK2
- **WHEN** die Continuous Integration den Stack sichert und die Sicherung in eine neue Datenbank einspielt
- **THEN** stimmen die Zeilenzahlen aller Tabellen überein, und bei einer Abweichung scheitert der Lauf

#### Scenario: Zieldatenbank existiert

- **WHEN** die angegebene Zieldatenbank bereits existiert
- **THEN** bricht der Befehl ab, ohne sie zu ändern

### Requirement: Überwachung der Sicherung

Das System SHALL über einen unauthentifizierten Prüfpfad melden, ob die letzte erfolgreiche Sicherung höchstens 26 Stunden (einstellbar) alt ist. Die Antwort MUST NOT Dateinamen, Größen oder Inhalte der Sicherung nennen. Die bestehende Bereitschaftsprüfung ohne diesen Zusatz MUST unverändert bleiben.

#### Scenario: Aktuelle Sicherung

- **WHEN** die letzte erfolgreiche Sicherung 3 Stunden alt ist und ein Monitor die Sicherung prüft
- **THEN** antwortet das System mit Erfolg und dem Zeitpunkt der Sicherung

#### Scenario: Veraltete oder fehlende Sicherung

- **WHEN** die letzte erfolgreiche Sicherung 27 Stunden alt ist oder nie eine gelang
- **THEN** antwortet das System mit einem Fehlerstatus, den ein Uptime-Monitor als Ausfall erkennt

#### Scenario: Bereitschaftsprüfung ohne Zusatz

- **WHEN** die Sicherung veraltet ist und ein Proxy die Bereitschaft ohne Zusatz prüft
- **THEN** meldet das System bereit, solange die Datenbank erreichbar ist
