# Proposal

## Why

Externe Systeme eines Mandanten (Finanzbuchhaltung, Lohnabrechnung, Benachrichtigungen, eigene Auswertungen) erfahren heute nur durch Abfragen der API, dass sich etwas geändert hat. Die Änderung `aenderungsprotokoll` hält künftig jede Zeilenänderung an Geschäftsdaten in `entity_changes` und jeden fachlichen Vorgang in `audit_log` fest, jeweils in derselben Transaktion wie die Änderung. Beide Tabellen dienen Webhooks als Outbox: Aus ihren Einträgen werden Ereignisse, die signiert an die Systeme des Mandanten gehen.

## What Changes

- Ein fester Ereigniskatalog mit fachlichen Typen (`visit.checked_in`, `invoice.issued`, `absence.approved` …) für Einsätze, Rechnungen und Mahnungen, Stammdaten sowie Dienstplan und Abwesenheiten. Fachliche Vorgänge aus `audit_log` werden zu fachlichen Typen, Zeilenänderungen aus `entity_changes` zu `<entität>.created`, `.updated` und `.deleted`.
- Webhook-Abonnements je Mandant für `office`: Ziel-URL (HTTPS), gewählte Ereignistypen, aktiv/pausiert, ein vom Server erzeugtes Signaturgeheimnis.
- Ein Hintergrundprozess in der API liest neue Einträge abgeschlossener Transaktionen aus beiden Tabellen, ordnet sie Ereignistypen zu und stellt sie zu: mindestens einmal, signiert nach „Standard Webhooks“ (HMAC-SHA256), mit Wiederholung und Zustellprotokoll.
- Die Nutzlast enthält den vollständigen Zustand der Entität nach der Änderung, so wie `entity_changes` ihn speichert.
- App: Seite „Webhooks“ unter Einstellungen mit Abonnements, Zustellprotokoll, Testereignis und erneutem Senden.

Nicht-Ziele: eigene Ereigniserfassung neben `entity_changes` und `audit_log`, Änderungen am Audit-Trail oder an der Versionierung (beides gehört zu `aenderungsprotokoll`), abrufbarer Ereignis-Feed (`GET /events`), Webhooks für Benutzer, Passwörter, API-Schlüssel, Assistent sowie Fahrten und Fahrtkostenabrechnungen, garantierte Reihenfolge der Zustellung, eingehende Webhooks, Filter auf Feldinhalte, Zustellung per E-Mail oder Message-Broker.

## Capabilities

### New Capabilities

- `webhooks`: Ereigniskatalog über dem Änderungsprotokoll und signierte Zustellung an externe Systeme des Mandanten.

### Modified Capabilities

Keine.

## Abhängigkeiten

Setzt `aenderungsprotokoll` voraus: `entity_changes` (Zeilenänderungen mit Version, vorher/nachher, geänderten Feldern) und das erweiterte `audit_log`, beide mit Auslöser, gemeinsamer Nummernfolge `seq` und Transaktions-ID `tx_id`.

## Impact

- **Backend:** Migration für `webhook_subscriptions`, `webhook_deliveries` und den Lesezeiger des Verteilers, neues Paket für Katalog, Verteiler und Zustellung, Routen unter `/api/v1/webhooks`, Start des Hintergrundprozesses in `cmd/server`, Routentabelle der Sicherheitstests.
- **Frontend:** neue Seite „Webhooks“, `api_client.dart`, Navigation für `office`.
- **Deployment:** keine neuen Dienste im Hive-Stack. Neue optionale Umgebungsvariablen für den Zustellprozess. Ausgehende HTTPS-Verbindungen aus dem API-Container müssen erlaubt sein.
- **Datenschutz:** Webhooks übertragen Personendaten an ein vom Mandanten gewähltes System. Der Mandant ist dafür verantwortlich (Auftragsverarbeitung). Standortdaten stehen nie in der Nutzlast.
