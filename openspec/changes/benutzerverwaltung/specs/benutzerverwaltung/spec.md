# Spec Delta

## Purpose

Zugänge für Mitarbeitende und Kundinnen und Kunden ohne Seed-Daten anlegen, Passwörter sicher setzen und Zugänge beim Austritt oder Missbrauch sofort beenden.

## ADDED Requirements

### Requirement: Zugänge anlegen und auflisten

Das System SHALL Benutzern der Rollen `office` und `pdl` erlauben, die Zugänge ihres Mandanten aufzulisten und neue Zugänge anzulegen. Ein Zugang der Rollen `office`, `pdl`, `teamlead` oder `field` MUST mit einer Mitarbeiterin oder einem Mitarbeiter des Mandanten verknüpft sein, ein Zugang der Rolle `client` mit einer Kundin oder einem Kunden des Mandanten. Name und Team MUST aus dem verknüpften Datensatz stammen. Eine E-Mail-Adresse MUST systemweit nur einmal vergeben sein, und ein Datensatz MUST höchstens einen Zugang haben. Ein neuer Zugang hat kein Passwort; das System MUST beim Anlegen einen Einladungslink ausgeben.

#### Scenario: Zugang für eine Mitarbeiterin

- **WHEN** ein Benutzer der Rolle `office` einen Zugang mit Rolle `field` für eine Mitarbeiterin seines Mandanten anlegt
- **THEN** erscheint der Zugang in der Liste mit Name und Team der Mitarbeiterin, und die Antwort enthält einen Einladungslink

#### Scenario: Rolle passt nicht zur Verknüpfung

- **WHEN** ein Zugang der Rolle `client` mit einer Mitarbeiterin statt einer Kundin verknüpft werden soll
- **THEN** lehnt das System die Anfrage ab und legt keinen Zugang an

#### Scenario: Doppelte E-Mail-Adresse

- **WHEN** die E-Mail-Adresse bereits zu einem Zugang gehört, auch bei einem anderen Mandanten
- **THEN** lehnt das System die Anfrage mit einem Konflikt ab

### Requirement: Rollengrenzen

Das System MUST verhindern, dass jemand mehr Rechte vergibt, als ihm zustehen. `office` darf jede Rolle vergeben und jeden Zugang des Mandanten verwalten. `pdl` darf nur die Rollen `teamlead`, `field` und `client` vergeben und nur Zugänge dieser Rollen verwalten. `teamlead`, `field` und `client` dürfen keine Zugänge verwalten. Niemand darf den eigenen Zugang sperren, die eigene Rolle ändern oder für sich selbst einen Reset-Link erzeugen. Ein Rollenwechsel zwischen Mitarbeitenden-Rollen und `client` MUST abgelehnt werden.

#### Scenario: PDL vergibt Büro-Rolle

- **WHEN** ein Benutzer der Rolle `pdl` einen Zugang mit Rolle `office` anlegt oder einen Zugang auf `office` hochstuft
- **THEN** lehnt das System die Anfrage mit 403 ab und ändert nichts

#### Scenario: PDL setzt Büro-Zugang zurück

- **WHEN** ein Benutzer der Rolle `pdl` für einen Zugang der Rolle `office` einen Reset-Link anfordert
- **THEN** lehnt das System die Anfrage mit 403 ab, damit niemand ein höher berechtigtes Konto übernehmen kann

#### Scenario: Feldkraft verwaltet Zugänge

- **WHEN** ein Benutzer der Rolle `field`, `teamlead` oder `client` eine Zugangs-Route aufruft
- **THEN** antwortet das System mit 403

### Requirement: Einladungs- und Reset-Links

Das System SHALL für Einladung und Zurücksetzen einen zufälligen, einmaligen Link erzeugen, der 72 Stunden gilt und nur in der Antwort auf die erzeugende Anfrage erscheint. Das System MUST nur einen Hash des Links speichern. Ein neuer Link MUST alle älteren, unbenutzten Links desselben Zugangs ungültig machen. Ein Reset-Link MUST das bisherige Passwort sofort ungültig machen, damit ein kompromittiertes Passwort nicht weiter genutzt werden kann. Über eine öffentliche Schnittstelle legt die Person mit dem Link ihr Passwort fest; danach ist der Link verbraucht. Unbekannte, abgelaufene und verbrauchte Links MUST dieselbe Antwort erhalten. Die öffentliche Schnittstelle MUST Fehlversuche je Client-Adresse begrenzen. Ein Link für einen gesperrten Zugang MUST wirkungslos sein.

#### Scenario: Passwort mit Einladungslink festlegen

- **WHEN** eine eingeladene Person innerhalb von 72 Stunden über den Link ein gültiges Passwort festlegt
- **THEN** kann sie sich mit E-Mail und diesem Passwort anmelden

#### Scenario: Zurücksetzen sperrt das alte Passwort

- **WHEN** das Büro für einen Zugang einen Reset-Link erzeugt
- **THEN** schlägt die Anmeldung mit dem bisherigen Passwort fehl, bis die Person über den Link ein neues festlegt

#### Scenario: Link zweimal verwenden

- **WHEN** derselbe Link ein zweites Mal verwendet wird
- **THEN** lehnt das System die Anfrage ab, und das Passwort bleibt unverändert

#### Scenario: Abgelaufener Link

- **WHEN** ein Link nach mehr als 72 Stunden verwendet wird
- **THEN** lehnt das System die Anfrage mit derselben Meldung wie bei einem unbekannten Link ab

#### Scenario: Zu viele Fehlversuche

- **WHEN** von einer Adresse wiederholt ungültige Links eingereicht werden
- **THEN** antwortet das System nach Erreichen der Grenze mit 429 und einem `Retry-After`-Header

### Requirement: Passwortregeln

Das System MUST jedes neue Passwort ablehnen, das kürzer als 10 Zeichen oder länger als 72 Byte ist oder auf einer Liste häufiger Passwörter steht, unabhängig von Groß- und Kleinschreibung. Passwörter MUST nur als Hash gespeichert werden.

#### Scenario: Häufiges Passwort

- **WHEN** jemand „Passwort123“ als neues Passwort wählt
- **THEN** lehnt das System das Passwort mit einem Hinweis auf die Regeln ab

### Requirement: Eigenes Passwort ändern

Das System SHALL angemeldeten Benutzern jeder Rolle erlauben, ihr Passwort zu ändern. Die Änderung MUST das bisherige Passwort verlangen und Fehlversuche begrenzen. Nach der Änderung MUST das System alle anderen Sitzungen beenden und der anfragenden Sitzung ein neues Token geben.

#### Scenario: Falsches bisheriges Passwort

- **WHEN** ein Benutzer ein falsches bisheriges Passwort angibt
- **THEN** lehnt das System die Änderung ab, und das alte Passwort bleibt gültig

#### Scenario: Erfolgreiche Änderung

- **WHEN** ein Benutzer sein Passwort mit dem richtigen bisherigen Passwort ändert
- **THEN** gilt nur noch das neue Passwort, und ein vorher ausgestelltes Token wird abgelehnt

### Requirement: Sperren und Sitzungsende

Das System SHALL Zugänge sperren und entsperren lassen. Gesperrte Benutzer und Mitarbeitende, deren Austrittsdatum vor dem heutigen Tag liegt, MUST sich nicht anmelden können; ihre bestehenden Tokens und API-Schlüssel MUST abgelehnt werden. Sperren, Rollenwechsel, ein neuer Reset-Link und das Festlegen oder Ändern des Passworts MUST alle zuvor ausgestellten Tokens des Zugangs ungültig machen.

#### Scenario: Zugang sperren

- **WHEN** das Büro einen Zugang sperrt, während die Person angemeldet ist
- **THEN** wird ihre nächste Anfrage mit 401 abgelehnt, und eine neue Anmeldung schlägt fehl

#### Scenario: Austrittsdatum überschritten

- **WHEN** das Austrittsdatum einer Mitarbeiterin gestern war
- **THEN** kann sie sich nicht mehr anmelden, und ihr Token wird abgelehnt

#### Scenario: Rollenwechsel

- **WHEN** das Büro die Rolle eines angemeldeten Zugangs ändert
- **THEN** wird das alte Token mit der alten Rolle abgelehnt

### Requirement: Mandantentrennung und Audit-Trail

Das System MUST Zugänge, Links und Audit-Einträge nach Mandant trennen; ein Benutzer darf Zugänge anderer Mandanten weder sehen noch ändern noch mit Datensätzen anderer Mandanten verknüpfen. Jede Änderung an einem Zugang, jede Ausgabe eines Links und jedes Festlegen oder Ändern eines Passworts MUST im Audit-Trail stehen. Passwörter, Passwort-Hashes und Links MUST NOT im Audit-Trail oder in Logs erscheinen.

#### Scenario: Fremder Zugang

- **WHEN** ein Benutzer der Rolle `office` einen Zugang eines anderen Mandanten sperren will
- **THEN** antwortet das System mit 404, und der Zugang bleibt aktiv

#### Scenario: Verknüpfung mit fremder Mitarbeiterin

- **WHEN** ein Benutzer der Rolle `office` einen Zugang für eine Mitarbeiterin eines anderen Mandanten anlegt
- **THEN** lehnt das System die Anfrage ab und legt keinen Zugang an

#### Scenario: Audit ohne Geheimnisse

- **WHEN** das Büro einen Reset-Link erzeugt
- **THEN** steht ein Audit-Eintrag mit handelnder Person und Zugang im Trail, der weder Link noch Passwort enthält
