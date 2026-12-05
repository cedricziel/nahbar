# Proposal

## Why

Eine Rechnung im Status `draft` ist intern: Nummer, Bankverbindung und Positionen stehen noch nicht fest, und das Büro kann sie ändern oder verwerfen. Die Rolle `client` bekam sie trotzdem über `GET /api/v1/invoices`, die Detailansicht, das PDF und den Leistungsnachweis. Die App blendet Entwürfe in „Meine Betreuung“ nur in der Oberfläche aus; die API schützt sie nicht.

## What Changes

- Benutzer der Rolle `client` sehen nur Rechnungen der Status `issued`, `paid` und `cancelled` der eigenen Kundin oder des eigenen Kunden.
- Entwürfe sind für `client` in der Liste nicht enthalten, auch nicht mit `?status=draft`. Detail, PDF und Leistungsnachweis eines Entwurfs antworten mit `404`.
- Die übrigen Rollen sehen Entwürfe wie bisher.

Nicht-Ziele: Änderungen an der App (sie filtert Entwürfe bereits) und an Rechnungen anderer Mandanten oder Kunden (bereits `404`).

## Capabilities

### New Capabilities

- `rechnungsstellung-kundensicht`: was die Rolle `client` von Rechnungen sieht.

### Modified Capabilities

Keine.

## Impact

- **Backend:** `internal/api/handlers_invoice.go`, `handlers_proof.go`; Tests in `internal/api` und `internal/securitytest`.
- **Frontend, Deployment:** keine Änderung, keine Migration.
