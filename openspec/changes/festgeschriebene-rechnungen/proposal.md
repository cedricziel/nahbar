# Proposal

## Why

`GET /api/v1/invoices/{id}/pdf` baut das PDF bei jedem Abruf aus den aktuellen Stammdaten: Briefkopf und Bankverbindung des Mandanten, Anschrift der Kundin oder des Kostenträgers. Zieht eine Kundin um oder ändert sich das Konto, sieht jeder Nachdruck einer alten Rechnung anders aus. Der Leistungsnachweis einer stornierten Rechnung ist sogar leer, weil das Storno die Einsätze freigibt. Die GoBD verlangen, dass ein ausgestelltes Dokument unverändert bleibt.

## What Changes

- Beim Ausstellen speichert das System das Rechnungs-PDF und den Leistungsnachweis als unveränderliche Festschreibung mit SHA-256-Prüfsumme in der Datenbank (Tabelle `invoice_documents`, `bytea` wie Kundendokumente). Beim Storno wird das PDF der Stornorechnung ebenso festgeschrieben, beim Aufteilen über das Budget das PDF der privaten Restrechnung.
- `GET …/pdf` und `GET …/proof.pdf` einer ausgestellten, bezahlten oder stornierten Rechnung liefern die gespeicherten Bytes. Entwürfe werden weiter live erzeugt.
- Die Anwendungsrolle darf Festschreibungen nur anlegen und lesen. Ein Datenbank-Trigger verbietet Änderungen immer und Löschungen vor Ablauf der Aufbewahrungsfrist (Ende des Ausstellungsjahres plus `billing_record_retention_years`, mindestens acht Jahre). Danach löscht die Anonymisierung einer Kundin deren Festschreibungen.
- Beim Start erzeugt die API für bereits ausgestellte Rechnungen ohne Festschreibung nachträglich eine (`backfilled = true`, „nachträglich erzeugt“).
- Die Detailansicht einer Rechnung nennt die Festschreibungen mit Art, Prüfsumme, Größe, Zeitpunkt und Kennzeichen „nachträglich erzeugt“; das Audit-Ereignis `issue` bzw. `cancel` enthält die Prüfsumme.

Nicht-Ziele: der DATEV-/CSV-Export (unverändert), Mahnschreiben (eigene Dokumente), eine Anzeige in der App.

## Capabilities

### New Capabilities

- `festgeschriebene-rechnungen`: unveränderliche PDFs ausgestellter Rechnungen.

### Modified Capabilities

Keine.

## Impact

- **Datenbank:** Migration `043_invoice_documents.sql` (Tabelle, RLS, Trigger, Löschfunktion für die Anonymisierung).
- **Backend:** `internal/api` (Ausstellen, Storno, PDF-Abruf, Detail, Nachholen beim Start), `internal/erasure` (Anonymisierung).
- **Offene Frage:** Der festgeschriebene Leistungsnachweis enthält Unterschriften. Er folgt der Aufbewahrung der Rechnung (Standard acht Jahre), nicht der kürzeren Frist für Pflegedokumentation.
