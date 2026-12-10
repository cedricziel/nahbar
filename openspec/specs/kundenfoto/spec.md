# kundenfoto Specification

## Purpose

Büro und Betreuungskräfte erkennen eine Kundin an ihrem Foto.

## Requirements

### Requirement: Foto hochladen und pflegen

Ein Kunde SHALL höchstens ein Foto haben. Zugänge mit dem Recht, Kundendokumente hochzuladen, MUST ein Foto hochladen, ersetzen und entfernen können. Beim Hochladen MUST bestätigt werden, dass die Einwilligung der Kundin vorliegt; ohne Bestätigung MUST Nahbar mit `422` ablehnen. Erlaubt MUST nur JPEG oder PNG bis 5 MB sein, erkannt am Dateiinhalt; andere Dateien MUST mit `422` und einer deutschen Meldung abgelehnt werden. Hochladen, Ersetzen und Entfernen SHALL im Änderungsverlauf des Kunden stehen, ohne den Bildinhalt.

#### Scenario: Foto hochladen

- **WHEN** Matthias auf der Kundenseite von Frau Meier ein JPEG von 2 MB hochlädt und die Einwilligung bestätigt
- **THEN** zeigt ihre Kundenseite das Foto im Kopf, die Kundenliste zeigt es als Avatar, und der Änderungsverlauf nennt Matthias

#### Scenario: Foto ersetzen

- **WHEN** Matthias für Frau Meier ein neues Foto hochlädt
- **THEN** zeigt Nahbar nur noch das neue Foto

#### Scenario: Foto entfernen

- **WHEN** Matthias das Foto von Frau Meier entfernt
- **THEN** zeigen Kundenseite und Kundenliste wieder ihre Initialen, und der Abruf des Fotos antwortet mit `404`

#### Scenario: Ohne Einwilligung

- **WHEN** Matthias ein Foto hochlädt, ohne die Einwilligung zu bestätigen
- **THEN** antwortet Nahbar mit `422`, und Frau Meier hat kein Foto

#### Scenario: Falscher Dateityp

- **WHEN** Matthias eine PDF-Datei mit der Endung „.jpg“ als Foto hochlädt
- **THEN** antwortet Nahbar mit `422` und der Meldung, dass nur JPEG- oder PNG-Bilder erlaubt sind

#### Scenario: Zu großes Foto

- **WHEN** Matthias ein Foto von 6 MB hochlädt
- **THEN** antwortet Nahbar mit `422` und der Meldung, dass ein Foto höchstens 5 MB groß sein darf

#### Scenario: Ohne Foto bleiben Initialen

- **WHEN** Nicole die Kundenliste öffnet und ein Kunde kein Foto hat
- **THEN** zeigt sein Avatar seine Initialen

### Requirement: Foto in der Feld-App

Die Feld-App SHALL das Foto eines Kunden in der Einsatzkarte statt der Initialen zeigen, wenn die Feldkraft einen eigenen veröffentlichten Einsatz bei diesem Kunden hat. Feldkräfte ohne solchen Einsatz und Kundenzugänge MUST das Foto nicht abrufen können; Nahbar MUST ihnen mit `404` antworten.

#### Scenario: Petra erkennt Frau Meier

- **GIVEN** Frau Meier hat ein Foto, und Petra hat morgen einen veröffentlichten Einsatz bei ihr
- **WHEN** Petra den Einsatz im Tagesplan öffnet
- **THEN** zeigt die Einsatzkarte das Foto von Frau Meier

#### Scenario: Kein Foto für Fremde

- **WHEN** Petra das Foto eines Kunden abruft, bei dem sie keinen eigenen veröffentlichten Einsatz hat, oder Frau Meier (kunde@) ihr eigenes Foto abruft
- **THEN** antwortet Nahbar mit `404`

### Requirement: Foto im Datenschutz

Die Datenauskunft eines Kunden MUST sein Foto als Datei enthalten. Löschen oder Anonymisieren des Kunden MUST das Foto entfernen.

#### Scenario: Foto in Auskunft und Löschung

- **WHEN** das Büro für Frau Meier eine Datenauskunft erstellt und sie später löscht
- **THEN** enthält das ZIP der Auskunft ihr Foto, und nach der Löschung ist kein Foto von ihr mehr gespeichert
