# Spec Delta

## Purpose

Der Arbeitgeber entscheidet, auf welchen Geräten Mitarbeitende die App nutzen, und beim Gerätewechsel verliert das alte Gerät seinen Zugang.

## ADDED Requirements

### Requirement: Anmeldung auf neuem Gerät nur nach Freigabe

Das System SHALL, wenn das Büro die Freigabepflicht für den Mandanten eingeschaltet hat, die Anmeldung eines Zugangs der Art `personal` nur auf einem freigegebenen Gerät zulassen. Die App MUST bei der Anmeldung eine Geräte-Kennung und einen Gerätenamen übergeben; eine Anmeldung ohne Kennung MUST abgelehnt werden. Meldet sich ein Zugang auf einem unbekannten Gerät mit richtigen Zugangsdaten an, MUST das System die Anmeldung mit einem Hinweis auf die ausstehende Freigabe ablehnen, keine Sitzung ausgeben und eine Freigabeanfrage anlegen. Eine wiederholte Anmeldung desselben Geräts MUST dieselbe Anfrage zeigen und keine neue anlegen. Das Gerät, auf dem die Person ihr Passwort über den Einladungslink festlegt, MUST ohne weitere Freigabe zugelassen sein. Freigeben und Ablehnen dürfen Benutzer, die den Zugang verwalten dürfen. Ist die Freigabepflicht ausgeschaltet, MUST sich nichts ändern.

#### Scenario: Petra meldet sich auf einem neuen Telefon an

- **Story:** S18 AK1
- **WHEN** Petra sich mit richtigem Passwort auf einem neuen Telefon anmeldet, das für ihren Zugang unbekannt ist
- **THEN** lehnt das System die Anmeldung mit dem Hinweis „Gerät wartet auf Freigabe“ ab, und Nicole sieht eine offene Anfrage mit Petras Namen und dem Gerätenamen

#### Scenario: Freigabe durch die Teamleitung

- **Story:** S18 AK1
- **WHEN** Nicole die offene Anfrage für Petras neues Telefon freigibt
- **THEN** kann sich Petra auf diesem Telefon anmelden

#### Scenario: Ablehnen

- **Story:** S18 AK1
- **WHEN** Nicole die Anfrage ablehnt
- **THEN** bleibt die Anmeldung auf diesem Gerät abgelehnt, und eine erneute Anmeldung legt keine neue Anfrage an

#### Scenario: Erstes Gerät bei der Einladung

- **Story:** S18 AK1
- **WHEN** Petra ihr Passwort über den Einladungslink auf ihrem Telefon festlegt und sich dort anmeldet
- **THEN** ist keine Freigabe nötig

#### Scenario: Anmeldung ohne Geräte-Kennung

- **Story:** S18 AK1
- **WHEN** ein Zugang der Art `personal` sich bei eingeschalteter Freigabepflicht ohne Geräte-Kennung anmeldet
- **THEN** lehnt das System die Anmeldung ab

### Requirement: Freigegebene Geräte sichtbar

Das System SHALL Benutzern, die den Zugang verwalten dürfen, je Zugang die freigegebenen Geräte und offenen Anfragen anzeigen, mit Gerätename, Datum der Freigabe, freigebender Person und Zeitpunkt der letzten Anmeldung. Die Person selbst MUST ihre eigenen Geräte sehen können. Die Geräteliste eines Zugangs MUST nur Benutzern erscheinen, die den Zugang verwalten dürfen, und für Zugänge anderer Mandanten MUST sie nicht abrufbar sein. Freigaben, Ablehnungen und Abmeldungen MUST im Audit-Trail stehen.

#### Scenario: Nicole sieht Petras Geräte

- **Story:** S18 AK2
- **WHEN** Nicole die Geräte von Petras Zugang abruft, der zwei freigegebene Geräte hat
- **THEN** liefert das System beide Geräte mit Namen, Freigabedatum und letzter Anmeldung

#### Scenario: Fremder Zugang

- **Story:** S18 AK2
- **WHEN** Nicole die Geräteliste eines Zugangs aus einem Team abruft, das sie nicht leitet
- **THEN** antwortet das System mit 403, und bei einem Zugang eines anderen Mandanten mit 404

### Requirement: Altes Gerät abmelden

Das System SHALL bei der Freigabe eines neuen Geräts anbieten, ein bisheriges Gerät desselben Zugangs abzumelden, und ein Gerät auch ohne neue Freigabe entfernen lassen. Ein abgemeldetes Gerät MUST sofort alle seine Sitzungen verlieren, sich nicht mehr anmelden können und aus der Liste der freigegebenen Geräte verschwinden. Sitzungen anderer Geräte desselben Zugangs MUST davon unberührt bleiben.

#### Scenario: Gerätewechsel

- **Story:** S18 AK3
- **WHEN** Nicole Petras neues Telefon freigibt und dabei das alte abmeldet
- **THEN** wird die nächste Anfrage des alten Telefons mit 401 abgelehnt, und das neue Telefon arbeitet weiter

#### Scenario: Gerät entfernen

- **Story:** S18 AK3
- **WHEN** Nicole Petras verlorenes Telefon aus der Geräteliste entfernt
- **THEN** wird dessen Sitzung sofort mit 401 abgelehnt, und eine Anmeldung von dort löst wieder eine Freigabeanfrage aus

### Requirement: Freigabepflicht je Mandant

Das System SHALL Benutzern mit der Berechtigung `mandant.verwalten` erlauben, die Freigabepflicht für ihren Mandanten ein- und auszuschalten. Neue und bestehende Mandanten MUST die Pflicht zunächst ausgeschaltet haben. Beim Einschalten MUST das System die Geräte, auf denen aktive Zugänge bereits angemeldet sind, nicht abmelden, sondern bei der nächsten Anmeldung eine Freigabe verlangen.

#### Scenario: Pflicht ausgeschaltet

- **WHEN** die Freigabepflicht ausgeschaltet ist und Petra sich auf einem neuen Telefon anmeldet
- **THEN** meldet das System sie wie bisher an, ohne Freigabeanfrage
