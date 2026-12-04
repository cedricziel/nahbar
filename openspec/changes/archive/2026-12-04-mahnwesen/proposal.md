# Proposal

## Why

Die Mahnwesen-Seite der App zeigt überfällige Rechnungen, Mahnstufen und Gebühren, rechnet aber nur mit lokalen Demo-Daten. Die API kennt keine Mahnungen: Stufen gehen beim Neuladen verloren, und es gibt keinen Nachweis, wann welche Mahnung ausgelöst wurde.

## What Changes

- Neue Tabelle `dunning_entries` (Migration `004_dunning.sql`) mit Rechnung, Stufe 1–3, Gebühr, Zeitpunkt, Notiz und Mandant; Row-Level-Security wie bei den übrigen Tabellen.
- Mandantenspezifische Gebühren je Stufe (`tenants.dunning_fee1_cents` … `dunning_fee3_cents`), Standard 0 / 5 / 10 EUR.
- Endpunkte `GET /api/v1/dunning`, `POST /api/v1/invoices/{id}/dunning` und `GET /api/v1/invoices/{id}/dunning`.
- Mahnwesen-Seite der App liest und schreibt über die API; der Demo-Modus bleibt als Fallback erhalten.

Nicht-Ziele: PDF-Mahnschreiben, E-Mail-Versand, automatischer Mahnlauf nach Fristen, Bearbeitung der Gebühren in der Oberfläche, Inkasso-Übergabe.

## Capabilities

### New Capabilities

- `mahnwesen`: Überfälligkeit, Mahnstufen 1–3 mit Gebühren, Verlauf je Rechnung und Rollenprüfung.

### Modified Capabilities

Keine.

## Impact

- **Backend:** `internal/api/handlers_dunning.go`, Migration `004_dunning.sql`, drei neue Routen in `server.go`.
- **Frontend:** `screens/dunning.dart`, `app_state.dart`, `api_client.dart`, `api_mapping.dart`.
- **Datenschutz/Aufbewahrung:** Mahneinträge hängen an der Rechnung und werden wie diese aufbewahrt; sie werden bei Zahlung nicht gelöscht, damit der Verlauf nachvollziehbar bleibt. Jede Mahnung steht zusätzlich im Audit-Trail.
