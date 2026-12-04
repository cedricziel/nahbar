# Proposal

## Why

Ausgangsrechnungen und Stornos landen heute von Hand in der Finanzbuchhaltung oder bei der Steuerberatung. Der Button „Export“ auf der Rechnungsseite hat keine Funktion, und die API bietet keinen Rechnungsexport. Die meisten Kanzleien erwarten den DATEV-Buchungsstapel (EXTF) (Issue #138).

## What Changes

- Endpunkt `GET /api/v1/invoices/export?from=&to=&format=csv|datev` für `office` und `pdl`.
- CSV: Semikolon, UTF-8 mit BOM, deutsches Dezimalkomma, eine Zeile je ausgestellter Rechnung.
- DATEV: EXTF-Buchungsstapel (Version 700, Kategorie 21, Formatversion 13) in Windows-1252.
- DATEV-Einstellungen je Mandant (`GET`/`PUT /api/v1/invoices/export/settings`): Beraternummer, Mandantennummer, Erlöskonto, Debitorenkonto. Standard: 1001, 1, 8100 (SKR 03, steuerfreie Umsätze), 10000.
- Eine Stornorechnung speichert, welche Rechnung sie storniert.
- Die Rechnungsseite der App öffnet über „Export“ einen Dialog mit Zeitraum und Format und lädt die Datei herunter.

Nicht-Ziele: Zahlungseingänge als eigene Buchungen, Debitorenkonto je Kostenträger oder Kunde, Stammdatenexport (Debitoren/Kreditoren), Übertragung per DATEVconnect oder Buchungsdatenservice, Wirtschaftsjahre abweichend vom Kalenderjahr, Bearbeitung der DATEV-Einstellungen in der App.

## Capabilities

### New Capabilities

- `buchhaltungsexport`: Rechnungsexport als CSV und DATEV-Buchungsstapel mit mandantenspezifischen Konten.

### Modified Capabilities

Keine.

## Impact

- **Backend:** `internal/api/handlers_invoice_export.go`, Migrationen `014_datev_export_settings.sql` und `015_credit_note_reference.sql` (Stornorechnung verweist auf die stornierte Rechnung, bestehende Stornos werden über ihre Notiz verknüpft), drei neue Routen in `server.go`, Routentabelle der Sicherheitstests.
- **Frontend:** `screens/invoices.dart`, Export-Dialog, `api_client.dart`.
- **Deployment:** Die Migration läuft beim Start des Hive-Stacks mit; keine neuen Umgebungsvariablen.
- **Datenschutz/Aufbewahrung:** Der Export enthält Rechnungsnummer, Datum, Kunde, Kostenträger samt IK und Beträge. Er verlässt das System nur durch Download einer berechtigten Person; jeder Export steht im Audit-Trail. Rechnungen werden weiterhin nicht gelöscht.
