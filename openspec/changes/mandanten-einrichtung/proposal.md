# Proposal

## Why

Ein neuer Mandant und sein erster Büro-Zugang entstehen bisher nur per SQL mit einem von Hand erzeugten bcrypt-Hash (Betriebshandbuch, Abschnitt 4). Vergisst der einzige Büro-Zugang sein Passwort oder wird er gesperrt, kann niemand ohne SQL helfen. Name, Anschrift und Kontaktdaten des Trägers stehen auf Rechnungen und Mahnschreiben, lassen sich in der App aber nicht ändern.

## What Changes

- Neuer Befehl `/app/tenant` im API-Image, neben `/app/migrate`, `/app/seed` und `/app/retention`, mit den Unterbefehlen `create`, `list`, `admin-reset` und `edit`.
  - `create` legt Mandant und ersten Büro-Zugang an und gibt einen einmaligen Link zum Festlegen des Passworts aus. Es entsteht kein Klartext-Passwort, und es wird keine E-Mail verschickt.
  - `list` zeigt alle Mandanten mit Slug, Name und Zahl der aktiven Büro-Zugänge.
  - `admin-reset` gibt für einen bestehenden Büro-Zugang einen neuen Link aus und entsperrt ihn bei Bedarf.
  - `edit` ändert Stammdaten eines Mandanten, auch den Slug, den nur der Betrieb ändern darf.
  - Der Befehl verbindet sich über `MIGRATE_DATABASE_URL` und bricht ohne diese Variable ab.
- In der App bearbeitet, wer `mandant.verwalten` hat, unter Einstellungen die Stammdaten des Trägers: Name, Straße, PLZ, Ort, Telefon und E-Mail. Steuernummer und IK-Nummer bleiben bei den Rechnungsdaten. Jede Änderung steht im Änderungsprotokoll.
- Betriebshandbuch und Hive-README beschreiben den Befehl statt des SQL-Rezepts.

Nicht-Ziele: Mandanten löschen oder archivieren, E-Mail-Versand der Links, eine Betreiber-Oberfläche im Web, Selbstregistrierung neuer Mandanten, Ändern von Logo, Bürostandort für Fahrtwege oder Modulen über den Befehl. Ein Aktenzeichen der Anerkennung nach AnFöVO gibt es im Datenmodell noch nicht; es folgt bei Bedarf separat.

## Capabilities

### New Capabilities

- `mandanten-einrichtung`: Mandanten per Betriebsbefehl anlegen, auflisten und ändern, Büro-Zugänge retten, Stammdaten des Trägers in der App pflegen.

### Modified Capabilities

Keine.

## Impact

- **Backend:** neuer Befehl `cmd/tenant`; neuer Endpunkt `PUT /api/v1/tenant/profile` mit der Berechtigung `mandant.verwalten`; Migration, die der App-Rolle das Ändern von Name, Anschrift, Telefon und E-Mail des eigenen Mandanten erlaubt.
- **Frontend:** Karte „Stammdaten des Trägers“ in den Einstellungen.
- **Deployment:** Der Befehl läuft als `docker compose run --rm migrate /app/tenant …`, weil nur der Dienst `migrate` die Owner-Verbindung hat. Der Dienst erhält zusätzlich `PUBLIC_BASE_URL`, damit der Link auf die öffentliche Adresse zeigt.
- **Datenschutz:** Links werden wie bei der Benutzerverwaltung nur als Hash gespeichert und gelten 72 Stunden. Der Befehl schreibt Ausgabe nur auf das Terminal des Betriebs.
