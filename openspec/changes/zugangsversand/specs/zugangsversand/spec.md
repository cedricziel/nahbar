# Spec Delta

## Purpose

Einladungen und Passwort-Links gelangen ohne Weitergabe durch das Büro zur Person, und sie kann ihr Passwort selbst zurücksetzen.

## ADDED Requirements

### Requirement: Einladung über alle vorhandenen Kanäle

Das System SHALL beim Anlegen eines Zugangs den Einladungslink gleichzeitig über alle Kanäle versenden, die im Datensatz der Person hinterlegt sind: per E-Mail an die E-Mail-Adresse und per SMS an die Mobilnummer. Das System MUST dem Büro je Kanal das Ergebnis „gesendet“ oder „fehlgeschlagen“ nennen. Ist kein Kanal hinterlegt oder schlägt jeder Versand fehl, MUST das System den Link einmalig in der Antwort an das Büro ausgeben. Wurde mindestens ein Kanal erreicht, MUST der Link aus der Antwort wegbleiben. Der Versand MUST NOT Link, Adresse oder Nummer in Audit-Trail oder Logs schreiben.

#### Scenario: Petra hat E-Mail und Mobilnummer

- **Story:** S16 AK2
- **WHEN** das Büro einen Zugang für Petra anlegt, deren Datensatz E-Mail-Adresse und Mobilnummer enthält
- **THEN** erhalten E-Mail und SMS denselben Einladungslink, die Antwort nennt beide Kanäle als „gesendet“ und enthält den Link nicht

#### Scenario: Nur E-Mail hinterlegt

- **Story:** S16 AK2
- **WHEN** das Büro einen Zugang für eine Mitarbeiterin ohne Mobilnummer anlegt
- **THEN** geht die Einladung nur per E-Mail hinaus, und die Antwort nennt keinen SMS-Versuch

#### Scenario: Kein Kanal erreichbar

- **Story:** S16 AK2
- **WHEN** der E-Mail-Versand fehlschlägt und keine Mobilnummer hinterlegt ist
- **THEN** meldet die Antwort den Kanal als „fehlgeschlagen“ und gibt den Link einmalig an das Büro aus, damit es ihn weitergeben kann

### Requirement: Einladung erneut senden

Das System SHALL Benutzern, die Zugänge verwalten dürfen (Büro, PDL, Teamleitung für Mitarbeitende ihrer Teams), erlauben, die Einladung für einen Zugang ohne Passwort erneut zu senden. Das System MUST dabei einen neuen Link erzeugen, alle älteren unbenutzten Links des Zugangs ungültig machen und den Versand wie beim Anlegen durchführen. Für einen gesperrten Zugang MUST das System die Anfrage ablehnen. Für einen Zugang mit Passwort MUST es auf das Zurücksetzen verweisen.

#### Scenario: Nicole sendet die Einladung erneut

- **Story:** S16 AK5
- **WHEN** Petra ihre Einladung nicht findet und Nicole (Teamleitung) sie erneut sendet
- **THEN** erhält Petra eine neue Nachricht mit neuem Link, und der erste Link wird abgelehnt

#### Scenario: Gesperrter Zugang

- **Story:** S16 AK5
- **WHEN** Nicole die Einladung für einen gesperrten Zugang erneut senden will
- **THEN** lehnt das System mit einem Konflikt ab, und es geht keine Nachricht hinaus

### Requirement: Passwort selbst zurücksetzen

Das System SHALL der Person erlauben, ohne Anmeldung einen Link anzufordern. Sie gibt ihre E-Mail-Adresse an und wählt E-Mail oder SMS. Für SMS kann sie ihren Zugang auch über eine eindeutig zugeordnete Mobilnummer angeben.

Die Antwort MUST für bekannte, unbekannte und gesperrte Kontaktdaten gleich lauten. Für unbekannte und gesperrte Zugänge MUST das System nichts versenden.

Der Link gilt einmalig und 72 Stunden. Ein neuer Link macht ältere Links ungültig. Das bisherige Passwort MUST bis zum Festlegen des neuen gültig bleiben. Das Festlegen MUST alle bestehenden Sitzungen beenden.

Das System MUST Anforderungen je Client-Adresse und je angegebenem Kontakt begrenzen und danach mit 429 und `Retry-After` antworten. Der Versand je Zugang MUST auch über mehrere Kontaktdaten zusammen begrenzt sein. Die Antwort MUST dabei gleich bleiben, damit sie keine Zuordnung von E-Mail-Adresse und Mobilnummer verrät.

#### Scenario: Petra setzt ihr Passwort selbst zurück

- **Story:** S16 AK4
- **WHEN** Petra ohne Anmeldung für ihre E-Mail-Adresse einen Link per SMS anfordert
- **THEN** erhält sie eine SMS mit einem Link, über den sie ein neues Passwort festlegt, und danach meldet sie sich damit an

#### Scenario: Unbekannte Adresse

- **Story:** S16 AK4
- **WHEN** jemand „Passwort vergessen“ für eine Adresse ausfüllt, die zu keinem Zugang gehört
- **THEN** lautet die Antwort wie bei einer bekannten Adresse, und es wird nichts versendet

#### Scenario: Altes Passwort bleibt gültig

- **Story:** S16 AK4
- **WHEN** jemand für Petras Adresse einen Link anfordert, Petra ihn aber nicht benutzt
- **THEN** kann sich Petra weiter mit ihrem bisherigen Passwort anmelden

#### Scenario: Zu viele Anforderungen

- **Story:** S16 AK4
- **WHEN** von einer Adresse wiederholt Links angefordert werden
- **THEN** antwortet das System nach Erreichen der Grenze mit 429 und einem `Retry-After`-Header
