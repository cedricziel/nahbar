# Spec Delta

## Purpose

Mandanten ohne SQL in Betrieb nehmen, ausgesperrte Büro-Zugänge retten und Träger ihre eigenen Stammdaten pflegen lassen.

## ADDED Requirements

### Requirement: Mandant per Betriebsbefehl anlegen

Das System SHALL einen Betriebsbefehl bereitstellen, der einen Mandanten mit Name, optionalem Slug, Anschrift, Kontaktdaten, Steuernummer und IK-Nummer sowie einen ersten Zugang mit der Rolle Büro anlegt. Der Zugang MUST ohne Passwort entstehen. Der Befehl MUST einen einmaligen Link zum Festlegen des Passworts ausgeben, der 72 Stunden gilt. Ein Klartext-Passwort MUST NOT entstehen. Gibt es den Slug bereits, MUST der Befehl nichts ändern und auf das Zurücksetzen verweisen. Eine E-Mail-Adresse, die systemweit schon vergeben ist, MUST abgelehnt werden.

#### Scenario: Neuer Mandant

- **WHEN** der Betrieb einen Mandanten mit Name und Büro-Zugang anlegt
- **THEN** gibt der Befehl Slug und einen Link zum Festlegen des Passworts aus, und nach dem Festlegen kann sich der Zugang anmelden und hat die Rolle Büro

#### Scenario: Wiederholter Aufruf

- **WHEN** der Befehl für einen schon vorhandenen Slug noch einmal läuft
- **THEN** ändert er nichts, endet ohne Fehler und nennt das Zurücksetzen als nächsten Schritt

#### Scenario: Vergebene E-Mail-Adresse

- **WHEN** die E-Mail-Adresse des Büro-Zugangs bei einem anderen Mandanten vergeben ist
- **THEN** bricht der Befehl mit einem Fehler ab und legt weder Mandant noch Zugang an

### Requirement: Büro-Zugang retten

Das System SHALL dem Betrieb erlauben, für einen Zugang mit der Rolle Büro eines Mandanten einen neuen Link zum Festlegen des Passworts auszugeben. Das bisherige Passwort und offene Links MUST danach ungültig sein, und alle Sitzungen des Zugangs MUST enden. Ein gesperrter Zugang MUST dabei entsperrt werden. Zugänge ohne die Rolle Büro MUST abgelehnt werden; sie setzt das Büro in der App zurück.

#### Scenario: Passwort vergessen

- **WHEN** der Betrieb für den einzigen Büro-Zugang eines Mandanten einen neuen Link ausgibt
- **THEN** kann sich der Zugang mit dem alten Passwort nicht mehr anmelden, und nach dem Festlegen über den neuen Link wieder

#### Scenario: Gesperrter Zugang

- **WHEN** der Büro-Zugang gesperrt ist und der Betrieb einen neuen Link ausgibt
- **THEN** ist der Zugang wieder aktiv, und der Link funktioniert

### Requirement: Mandanten auflisten und ändern

Das System SHALL dem Betrieb erlauben, alle Mandanten mit Slug, Name und der Zahl aktiver Büro-Zugänge aufzulisten und Stammdaten eines Mandanten zu ändern, einschließlich des Slugs. Der Befehl MUST nur die angegebenen Felder ändern und ungültige Werte wie eine IK-Nummer ohne neun Ziffern ablehnen. Ohne Verbindungsangabe für den Betrieb MUST der Befehl abbrechen, ohne etwas zu tun.

#### Scenario: Slug ändern

- **WHEN** der Betrieb den Slug eines Mandanten ändert
- **THEN** listet der Befehl den Mandanten unter dem neuen Slug, und die übrigen Stammdaten sind unverändert

#### Scenario: Fehlende Verbindung

- **WHEN** der Befehl ohne Verbindungsangabe für den Betrieb startet
- **THEN** bricht er mit einer Fehlermeldung ab

### Requirement: Stammdaten des Trägers in der App

Das System SHALL Benutzern mit der Berechtigung `mandant.verwalten` erlauben, Name, Straße, PLZ, Ort, Telefon und E-Mail ihres Mandanten zu ändern. Der Name MUST angegeben sein, PLZ und E-Mail MUST gültig sein, wenn sie angegeben sind. Slug, Module und andere Mandanten MUST für diese Benutzer unveränderlich bleiben. Jede Änderung MUST im Änderungsprotokoll mit der handelnden Person stehen. Die Seite MUST bei 320 px und 1280 px Breite bedienbar sein.

#### Scenario: Anschrift ändern

- **WHEN** ein Benutzer mit `mandant.verwalten` die Anschrift des Trägers ändert
- **THEN** zeigen neue Rechnungen die neue Anschrift, und das Änderungsprotokoll nennt die Person und die geänderten Felder

#### Scenario: Ohne Berechtigung

- **WHEN** ein Benutzer ohne `mandant.verwalten` die Stammdaten ändern will
- **THEN** lehnt das System die Anfrage mit 403 ab, und die App zeigt die Felder nur lesend

#### Scenario: Leerer Name

- **WHEN** der Name leer gespeichert werden soll
- **THEN** lehnt das System die Anfrage mit einer deutschen Meldung am Feld ab
