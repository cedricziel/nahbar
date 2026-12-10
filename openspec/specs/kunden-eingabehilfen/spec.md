# kunden-eingabehilfen Specification

## Purpose

Matthias legt Kunden im Erstgespräch schnell an: Er tippt das Geburtsdatum ab und bekommt den Ort zur Postleitzahl vorgeschlagen.

## Requirements

### Requirement: Geburtsdatum tippen

Der Dialog zum Anlegen und Bearbeiten eines Kunden SHALL das Geburtsdatum als Tippeingabe annehmen. Er MUST acht Ziffern ohne Trennzeichen als Tag, Monat und vierstelliges Jahr lesen und die Schreibweise mit Punkten (`TT.MM.JJJJ`, Tag und Monat auch einstellig) annehmen. Nach der Übernahme MUST das Feld das Datum als `TT.MM.JJJJ` zeigen. Ein Datum, das es nicht gibt, oder eine andere Eingabe MUST mit der Meldung „Bitte ein gültiges Datum eingeben, z. B. 12011936“ am Feld abgelehnt werden. Ein Datum vor dem 01.01.1900 MUST wie ein ungültiges Datum abgelehnt werden. Ein Datum nach dem heutigen Tag MUST mit der Meldung „Das Geburtsdatum darf nicht in der Zukunft liegen“ abgelehnt werden, im Dialog und in der API; die API-Antwort MUST diese Meldung am Feld nennen. Der Kalender MUST als Alternative bleiben und bei leerem Feld im Jahr 1940 öffnen.

#### Scenario: Geburtsdatum ohne Trennzeichen

- **WHEN** Matthias beim Anlegen von Frau Meier im Feld „Geburtsdatum“ `12011936` tippt und das Feld verlässt
- **THEN** zeigt das Feld „12.01.1936“, und nach dem Speichern hat Frau Meier dieses Geburtsdatum

#### Scenario: Geburtsdatum mit Punkten

- **WHEN** Matthias `3.7.1941` tippt
- **THEN** zeigt das Feld „03.07.1941“

#### Scenario: Unmögliches Datum

- **WHEN** Matthias `31021936`, `120136` oder `31121899` tippt
- **THEN** zeigt das Feld die Meldung „Bitte ein gültiges Datum eingeben, z. B. 12011936“, und der Dialog speichert nicht

#### Scenario: Geburtsdatum in der Zukunft

- **WHEN** Matthias ein Geburtsdatum nach dem heutigen Tag eingibt oder ein solches Datum direkt an die API sendet
- **THEN** lehnt der Dialog es mit „Das Geburtsdatum darf nicht in der Zukunft liegen“ ab, und die API antwortet beim Anlegen und beim Ändern mit `422` und der Meldung „Das Geburtsdatum darf nicht in der Zukunft liegen“ am Feld „birthDate“

#### Scenario: Kalender öffnet 1940

- **WHEN** Matthias bei leerem Geburtsdatum das Kalender-Symbol antippt
- **THEN** öffnet der Kalender im Jahr 1940, und ein gewählter Tag erscheint als `TT.MM.JJJJ` im Feld

### Requirement: Ort aus der Postleitzahl

Nahbar SHALL zu einer deutschen Postleitzahl die zugehörigen Orte kennen, ohne zur Laufzeit einen externen Dienst zu fragen. Sobald im Kundendialog eine fünfstellige Postleitzahl steht, MUST der Dialog bei genau einem Ort das leere Feld „Ort“ damit füllen und bei mehreren Orten eine Auswahl anbieten. Ein bereits eingetragener Ort MUST NOT überschrieben werden; passt er nicht, SHALL der Dialog den Ort zur Postleitzahl als Vorschlag zeigen. Eine unbekannte Postleitzahl MUST das Feld „Ort“ frei lassen, ohne Fehlermeldung, und das Speichern nicht verhindern. Die Abfrage MUST nur Zugängen offenstehen, MUST die Postleitzahl nicht in Adresse oder Protokollen von Webserver und API hinterlassen, die Kunden bearbeiten dürfen, und eine Eingabe, die nicht aus fünf Ziffern besteht, mit `422` ablehnen.

#### Scenario: Ort wird gefüllt

- **WHEN** Matthias beim Anlegen von Frau Meier als Postleitzahl `40210` eingibt und „Ort“ leer ist
- **THEN** steht im Feld „Ort“ „Düsseldorf“

#### Scenario: Eindeutige Postleitzahl

- **WHEN** das Büro die Orte zur Postleitzahl `40210` abfragt
- **THEN** antwortet Nahbar mit genau einem Ort „Düsseldorf“

#### Scenario: Postleitzahl mit mehreren Orten

- **WHEN** Matthias eine Postleitzahl eingibt, zu der mehrere Orte gehören
- **THEN** bietet der Dialog alle Orte zur Auswahl an, und der gewählte Ort steht danach im Feld „Ort“

#### Scenario: Unbekannte Postleitzahl

- **WHEN** Matthias `00000` als Postleitzahl eingibt
- **THEN** bleibt „Ort“ leer und frei eingebbar, der Dialog zeigt keinen Fehler, und die Abfrage antwortet mit einer leeren Liste

#### Scenario: Ort bereits eingetragen

- **WHEN** Matthias erst „Neuss“ als Ort und dann `40210` als Postleitzahl eingibt
- **THEN** bleibt „Neuss“ stehen, und der Dialog zeigt den Vorschlag „Zur Postleitzahl gehört: Düsseldorf“

#### Scenario: Ungültige Postleitzahl

- **WHEN** ein Büro-Zugang die Orte zur Postleitzahl `4021A` abfragt
- **THEN** antwortet Nahbar mit `422`
