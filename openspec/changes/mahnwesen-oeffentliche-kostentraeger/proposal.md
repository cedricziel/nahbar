# Proposal

## Why

Die Mahnliste behandelt jede überfällige Rechnung gleich. Rechnungen an eine Pflegekasse oder das Sozialamt erhalten dieselben Mahnstufen und Gebühren (0 EUR, 5 EUR, 10 EUR) wie Rechnungen an private Zahler. Von öffentlichen Kostenträgern lässt sich keine Mahngebühr verlangen, und ein Schreiben mit der Überschrift „Mahnung“ ist gegenüber einer Kasse oder Behörde unangemessen.

## What Changes

- Rechnungen an öffentliche Kostenträger (Typ `pflegekasse`, `social_welfare`, `municipality`) durchlaufen weiter drei Stufen, aber ohne Gebühr. Die Mahnliste kennzeichnet sie mit `publicPayer`.
- Ihre Schreiben heißen „Zahlungserinnerung“, „2. Zahlungserinnerung“ und „3. Zahlungserinnerung“, nennen keine Mahngebühren und drohen keine weiteren Schritte an.
- Die App zeigt bei diesen Rechnungen „ohne Gebühren“, beschriftet die Stufen als Erinnerungen und erstellt im Dialog eine Zahlungserinnerung statt einer Mahnung.

Nicht-Ziele: eine Mandanteneinstellung, die öffentliche Kostenträger ganz aus der Mahnliste ausnimmt, und offene Beträge nach Teilzahlungen.

## Capabilities

### New Capabilities

Keine.

### Modified Capabilities

- `mahnwesen`: Gebühren und Schreiben hängen vom Typ des Kostenträgers ab.

## Impact

- **Backend:** `internal/api/handlers_dunning.go`, `internal/pdf/dunning.go`; keine Migration.
- **Frontend:** `lib/screens/dunning.dart`, `lib/models.dart`, `lib/api_mapping.dart`.
