# Spec Delta

## Purpose

Ausgestellte Rechnungen und Stornos eines Zeitraums für die Buchhaltung exportieren, als CSV oder als DATEV-Buchungsstapel.

## ADDED Requirements

### Requirement: Rechnungsexport für einen Zeitraum

Das System SHALL für `office` und `pdl` alle nummerierten Rechnungen exportieren, deren Rechnungsdatum im gewählten Zeitraum liegt. Entwürfe MUST fehlen. Eine stornierte Rechnung MUST mit ihrem ursprünglichen Betrag enthalten bleiben; ihre Stornorechnung erscheint mit negativem Betrag an ihrem eigenen Datum. Der Export MUST nur Rechnungen des eigenen Mandanten enthalten und im Audit-Trail festgehalten werden.

#### Scenario: Zeitraum mit Storno

- **WHEN** `office` den März exportiert und im März eine Rechnung ausgestellt und später storniert wurde
- **THEN** enthält der Export die Rechnung und die Stornorechnung, aber keine Entwürfe und keine Rechnungen aus April

#### Scenario: Unberechtigte Rolle

- **WHEN** ein Benutzer der Rolle `teamlead` oder `client` den Export abruft
- **THEN** lehnt das System die Anfrage ab

#### Scenario: Anderer Mandant

- **WHEN** zwei Mandanten im selben Zeitraum Rechnungen haben
- **THEN** enthält der Export jedes Mandanten nur dessen eigene Rechnungen

### Requirement: CSV für die Tabellenkalkulation

Das System SHALL die CSV-Datei mit Semikolon als Trennzeichen, UTF-8 mit BOM und Dezimalkomma liefern. Je Rechnung MUST eine Zeile mit Nummer, Rechnungsdatum, Fälligkeit, Empfänger (Kostenträger oder „Privat“), IK, Kunde, Netto, Brutto, Status, Zahlungsdatum und bei Stornos der stornierten Rechnungsnummer erscheinen.

#### Scenario: Private Rechnung

- **WHEN** eine Rechnung ohne Kostenträger bezahlt wurde
- **THEN** zeigt ihre Zeile „Privat“ als Empfänger und das Zahlungsdatum

### Requirement: DATEV-Buchungsstapel

Das System SHALL einen DATEV-Buchungsstapel im EXTF-Format mit Kopfzeile, Spaltenüberschriften und einer Buchung je Rechnung liefern. Beraternummer, Mandantennummer, Erlöskonto und Debitorenkonto MUST aus den Einstellungen des Mandanten stammen; ohne Einstellung gelten 1001, 1, 8100 und 10000. Eine Rechnung MUST im Soll des Debitorenkontos gegen das Erlöskonto gebucht werden, eine Stornorechnung im Haben mit der Nummer der stornierten Rechnung als Belegfeld 1.

#### Scenario: Storno als Gegenbuchung

- **WHEN** eine Rechnung über 30 EUR storniert wurde
- **THEN** enthält der Stapel 30,00 im Soll für die Rechnung und 30,00 im Haben für die Stornorechnung mit derselben Belegnummer

### Requirement: DATEV-Stapel innerhalb eines Jahres

Das System SHALL einen DATEV-Export über einen Jahreswechsel ablehnen, weil das Belegdatum im Buchungsstapel keine Jahreszahl trägt.

#### Scenario: Jahreswechsel

- **WHEN** der Zeitraum vom 1. Dezember bis 31. Januar reicht
- **THEN** lehnt das System den DATEV-Export ab

### Requirement: DATEV-Einstellungen

Das System SHALL `office` und `pdl` die DATEV-Einstellungen lesen und nur `office` sie ändern lassen. Ungültige Werte (Beraternummer außerhalb 1001–9999999, Mandantennummer außerhalb 1–99999, Erlöskonto nicht vierstellig, Debitorenkonto nicht fünfstellig) MUST abgelehnt werden. Jede Änderung MUST im Audit-Trail stehen.

#### Scenario: Pflegedienstleitung ändert Einstellungen

- **WHEN** ein Benutzer der Rolle `pdl` die DATEV-Einstellungen ändern will
- **THEN** lehnt das System die Anfrage ab und die Werte bleiben unverändert

### Requirement: DATEV-Einstellungen in der App

Die App SHALL die DATEV-Einstellungen im Reiter „Buchhaltung" der Einstellungen zeigen. Benutzer mit der Berechtigung `buchhaltung.einstellen` MUST Beraternummer, Mandantennummer, Erlöskonto und Debitorenkonto dort ändern können; ungültige Werte MUST die App mit einer deutschen Meldung am Feld ablehnen, ohne sie zu senden. Andere Benutzer sehen die Werte ohne Eingabemöglichkeit.

#### Scenario: Beraternummer ändern

- **WHEN** ein Benutzer der Rolle `office` die Beraternummer 1234567 speichert
- **THEN** sendet die App sie an die API, zeigt „DATEV-Einstellungen gespeichert." und der nächste DATEV-Export trägt die neue Beraternummer

#### Scenario: Ungültige Mandantennummer

- **WHEN** die Mandantennummer 0 gespeichert werden soll
- **THEN** zeigt die App „Bitte eine Zahl zwischen 1 und 99999 angeben." und sendet nichts
