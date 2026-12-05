# Spec Delta

## Purpose

Das Büro bringt Einsätze in Ordnung, die anders liefen als geplant, damit nur tatsächlich geleistete Einsätze abgerechnet werden und keiner verloren geht.

## ADDED Requirements

### Requirement: Nur berechtigte Zugänge korrigieren Einsätze

Das System MUST Absagen, Zeitkorrekturen und Nachträge nur Zugängen mit der Berechtigung `einsaetze.korrigieren` erlauben. Ein Zugang mit Team-Umfang MUST nur Einsätze von Mitarbeitenden des eigenen Teams korrigieren. Allen anderen MUST das System mit `403` antworten.

#### Scenario: Betreuungskraft darf nicht korrigieren

- **WHEN** eine Betreuungskraft die Zeiten ihres eigenen Einsatzes korrigieren will
- **THEN** antwortet das System mit `403` und der Einsatz bleibt unverändert

#### Scenario: Büro darf korrigieren

- **WHEN** das Büro die Zeiten eines Einsatzes mit Grund korrigiert
- **THEN** speichert das System die neuen Zeiten

### Requirement: Einsatz absagen oder als nicht stattgefunden markieren

Das System SHALL einen geplanten oder laufenden Einsatz auf `cancelled` (Absage durch den Kunden) oder `missed` (nicht stattgefunden) setzen. Ein Grund MUST angegeben sein; bei einer Absage MAY das Büro sie als kurzfristig kennzeichnen. Ein abgeschlossener, abgesagter oder nicht stattgefundener Einsatz MUST mit `409` abgelehnt werden. Abgesagte und nicht stattgefundene Einsätze MUST NOT abgerechnet werden.

#### Scenario: Kunde sagt ab

- **GIVEN** ein geplanter Einsatz
- **WHEN** das Büro ihn mit Grund „Arzttermin“ als kurzfristig abgesagt markiert
- **THEN** hat der Einsatz den Status `cancelled`, Grund und Kennzeichen sind gespeichert, und das Audit-Protokoll enthält die Absage mit Grund

#### Scenario: Ohne Grund

- **WHEN** das Büro einen Einsatz ohne Grund absagen will
- **THEN** antwortet das System mit `400` und einer deutschen Meldung

#### Scenario: Abgesagt wird nicht abgerechnet

- **WHEN** das Büro für den Zeitraum des abgesagten Einsatzes eine Rechnung erzeugt
- **THEN** enthält sie den Einsatz nicht

### Requirement: Tatsächliche Zeiten korrigieren

Das System SHALL die tatsächlichen Zeiten eines geplanten, laufenden oder abgeschlossenen Einsatzes auf Beginn und Ende setzen, die das Büro angibt, und den Einsatz dabei abschließen. Ein Grund MUST angegeben sein und wird am Einsatz und im Audit-Protokoll gespeichert. Ein abgesagter oder nicht stattgefundener Einsatz MUST mit `409` abgelehnt werden.

#### Scenario: Vergessener Check-out

- **GIVEN** ein Einsatz steht seit gestern auf `in_progress`
- **WHEN** das Büro Beginn 09:00 und Ende 10:30 mit Grund „Check-out vergessen“ einträgt
- **THEN** ist der Einsatz `completed` mit diesen Zeiten und erscheint in der Abrechnungsvorschau mit 90 Minuten

#### Scenario: Zeiten eines abgeschlossenen Einsatzes

- **WHEN** das Büro die Zeiten eines abgeschlossenen Einsatzes korrigiert
- **THEN** gelten die neuen Zeiten für Abrechnung und Leistungsnachweis, und der Änderungsverlauf zeigt alte und neue Zeiten

### Requirement: Einsatz nachtragen

Das System SHALL einen vergangenen Einsatz mit Kunde, Mitarbeiter:in, Leistung, Beginn, Ende und Grund anlegen. Er MUST sofort abgeschlossen, als nachgetragen gekennzeichnet und wie jeder abgeschlossene Einsatz abrechenbar sein.

#### Scenario: Nachtrag wird abgerechnet

- **WHEN** das Büro einen Einsatz von gestern 14:00 bis 15:00 nachträgt und danach die Rechnung für den Monat erzeugt
- **THEN** enthält die Rechnung 60 Minuten der gewählten Leistung

### Requirement: Plausible Zeiten

Das System MUST Korrekturen und Nachträge ablehnen, deren Ende nicht nach dem Beginn liegt, deren Ende in der Zukunft liegt oder die länger als 24 Stunden dauern, jeweils mit `400` und einer deutschen Meldung.

#### Scenario: Ende in der Zukunft

- **WHEN** das Büro ein Ende einträgt, das nach dem aktuellen Zeitpunkt liegt
- **THEN** antwortet das System mit `400` und der Einsatz bleibt unverändert

### Requirement: Abgerechnete Einsätze bleiben unverändert

Das System MUST Absage und Zeitkorrektur eines Einsatzes, der auf einer Rechnung oder einem Rechnungsentwurf steht, mit `409` und einer deutschen Meldung ablehnen.

#### Scenario: Einsatz auf ausgestellter Rechnung

- **GIVEN** ein Einsatz steht auf einer ausgestellten Rechnung
- **WHEN** das Büro seine Zeiten korrigieren will
- **THEN** antwortet das System mit `409` und der Meldung, dass der Einsatz bereits abgerechnet ist

### Requirement: Leistungsnachweis kennzeichnet Korrekturen

Der Leistungsnachweis MUST die korrigierten Zeiten zeigen und korrigierte sowie nachgetragene Einsätze als solche kennzeichnen.

#### Scenario: Nachgetragener Einsatz im Nachweis

- **WHEN** der Leistungsnachweis einen nachgetragenen Einsatz enthält
- **THEN** steht bei diesem Einsatz der Hinweis „nachgetragen“
