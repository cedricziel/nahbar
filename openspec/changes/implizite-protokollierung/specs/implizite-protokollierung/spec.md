# Spec Delta

## Purpose

Protokollierung als Eigenschaft der Plattform: Jede Datenänderung, jeder Vorgang und jeder Zugriff wird erfasst, ohne dass ein Feature dafür eigenen Code braucht oder die Erfassung umgehen kann.

## ADDED Requirements

### Requirement: Neue Tabellen werden automatisch erfasst

Das System MUST jede neue Tabelle mit Mandantenbezug ab ihrer Anlage im Änderungsprotokoll erfassen, ohne dass ihre Migration dafür etwas tun muss. Spalten, deren Name auf Geheimnisse (Hash, Secret, Passwort, Token) oder Standortdaten (Breite, Länge, Genauigkeit) hinweist, MUST automatisch ausgeschlossen werden, auch wenn sie später hinzugefügt werden. Eine Tabelle SHALL nur ausgenommen sein, wenn sie mit Begründung in der Ausnahmeliste der Datenbank steht.

#### Scenario: Neue Tabelle ohne Zutun

- **WHEN** eine Migration eine Tabelle mit `tenant_id` anlegt und die Anwendung danach eine Zeile einfügt
- **THEN** entsteht ein Änderungseintrag, obwohl die Migration keine Erfassung aufruft

#### Scenario: Geheime Spalte nachträglich

- **WHEN** eine erfasste Tabelle eine Spalte `api_secret` erhält und diese befüllt wird
- **THEN** enthält kein Änderungseintrag den Wert dieser Spalte

#### Scenario: Ausnahme ohne Begründung

- **WHEN** eine Tabelle ohne Begründung in die Ausnahmeliste eingetragen werden soll
- **THEN** lehnt die Datenbank den Eintrag ab

### Requirement: Jede schreibende Anfrage erzeugt einen Vorgang

Das System MUST für jede erfolgreiche schreibende Anfrage an die API und jeden erfolgreichen schreibenden Werkzeugaufruf mindestens einen fachlichen Vorgang festhalten, in derselben Transaktion wie die Änderung. Nennt der Handler keinen eigenen Vorgang, MUST das System einen Standardvorgang mit Berechtigung, Methode, Route und Entitäts-ID schreiben. Bestehende Aktionsnamen MUST unverändert bleiben.

#### Scenario: Neuer Endpunkt ohne Protokollcode

- **WHEN** ein neuer schreibender Endpunkt ohne eigenen Protokollaufruf erfolgreich aufgerufen wird
- **THEN** steht im Änderungsprotokoll ein Vorgang mit der Berechtigung der Route, der handelnden Person und den Datenänderungen dieser Anfrage

#### Scenario: Eigener Vorgang bleibt

- **WHEN** eine Rechnung gestellt wird und der Handler den Vorgang `issue` nennt
- **THEN** steht genau dieser Vorgang im Protokoll und kein zusätzlicher Standardvorgang

#### Scenario: Fehlgeschlagene Anfrage

- **WHEN** eine schreibende Anfrage mit Status ab 400 endet
- **THEN** entsteht kein Vorgang, aber ein Eintrag im Zugriffsprotokoll mit dem Status

### Requirement: Keine Änderung ohne Urheber

Die Datenbank MUST eine Änderung einer erfassten Tabelle durch die Anwendung ablehnen, wenn die Sitzung keinen Kanal trägt. Hintergrundjobs MUST ihren Namen angeben, und das Änderungsprotokoll SHALL ihn als Akteur zeigen.

#### Scenario: Job ohne Akteur

- **WHEN** Anwendungscode ohne gesetzten Kanal eine Zeile einer erfassten Tabelle ändert
- **THEN** schlägt die Änderung fehl und nichts wird festgeschrieben

#### Scenario: Aufbewahrungslauf

- **WHEN** der Aufbewahrungslauf Koordinaten eines Einsatzes entfernt
- **THEN** nennt der Änderungseintrag den Kanal `system` und den Job „Aufbewahrung“

### Requirement: Jeder Zugriff wird protokolliert

Das System MUST jede Anfrage an die API und jeden Werkzeugaufruf über MCP oder den Assistenten im Zugriffsprotokoll festhalten, lesend wie schreibend, erfolgreich, abgelehnt oder fehlgeschlagen, mit Akteur, Rolle, Kanal, Route, angesprochenen Entitäts-IDs, Status, Zeitpunkt und Anfrage-ID. Das Zugriffsprotokoll MUST keine Abfrageparameter, Suchbegriffe, Inhalte oder Namen enthalten. Ein abgelehnter oder zurückgerollter Zugriff MUST trotzdem erhalten bleiben. Ausgenommen sind erfolgreiche automatische Abfragen, mit denen die App einen geöffneten Raum oder die Zähler im Chat aktualisiert, und das Speichern des Lesestands (Change `chat`); das Öffnen eines Raums MUST protokolliert werden. Die Anwendung MUST Einträge weder ändern noch löschen können.

#### Scenario: Kundin geöffnet

- **WHEN** eine Einsatzkraft die Detailseite einer Kundin abruft
- **THEN** enthält das Zugriffsprotokoll einen Eintrag mit ihrer Person, der Route `GET /api/v1/clients/{id}`, der ID der Kundin und Status 200

#### Scenario: Verweigerter Zugriff

- **WHEN** eine Einsatzkraft den Verlauf einer Kundin abruft und 403 erhält
- **THEN** enthält das Zugriffsprotokoll diesen Versuch mit Status 403

#### Scenario: Suche

- **WHEN** jemand Kundinnen nach dem Namen „Müller“ sucht
- **THEN** enthält das Zugriffsprotokoll die Route, aber nicht den Suchbegriff

#### Scenario: Automatische Abfrage im Chat

- **WHEN** Petra einen Raum öffnet und die App ihn danach zehnmal automatisch aktualisiert
- **THEN** enthält das Zugriffsprotokoll genau einen Eintrag für das Öffnen, und eine abgelehnte Aktualisierung erzeugt einen eigenen Eintrag

#### Scenario: Werkzeug über MCP

- **WHEN** ein API-Schlüssel über MCP das Werkzeug `entity_history` für eine Kundin aufruft
- **THEN** enthält das Zugriffsprotokoll einen Eintrag mit Werkzeugname, Schlüssel und ID der Kundin

#### Scenario: Anmeldeversuch

- **WHEN** eine Anmeldung mit falschem Passwort scheitert
- **THEN** enthält das Zugriffsprotokoll den Versuch mit Status und IP-Adresse, aber nicht die E-Mail-Adresse

### Requirement: Einsicht in Zugriffe

Benutzer der Rollen `office` und `pdl` SHALL das Zugriffsprotokoll ihres Mandanten filtern und am Verlauf eines Datensatzes sehen können, wer ihn wann eingesehen hat. Andere Rollen MUST abgelehnt werden. Das Einsehen des Zugriffsprotokolls MUST selbst protokolliert werden.

#### Scenario: Wer hat die Kundin gesehen

- **WHEN** ein Benutzer der Rolle `pdl` den Verlauf einer Kundin öffnet
- **THEN** sieht er unter „Eingesehen von“ jede Person mit Anzahl und letztem Zugriff

### Requirement: Aufbewahrung des Zugriffsprotokolls

Das System SHALL Einträge des Zugriffsprotokolls 10 Jahre aufbewahren und danach löschen. Wird eine Person anonymisiert, MUST die Anzeige ihrer Zugriffe ihr Pseudonym statt ihres Namens zeigen.

#### Scenario: Anonymisierte Mitarbeiterin

- **WHEN** eine Mitarbeiterin anonymisiert wurde und jemand ihre früheren Zugriffe ansieht
- **THEN** erscheint ihr Pseudonym, nicht ihr Name
