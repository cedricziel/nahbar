# Design

## Betriebsbefehl

`/app/tenant` nutzt die Owner-Verbindung aus `MIGRATE_DATABASE_URL`, weil Mandanten über Zeilensicherheit hinweg angelegt und gefunden werden müssen. Ohne die Variable bricht er ab, statt auf eine lokale Standard-URL auszuweichen.

Der Link zum Festlegen des Passworts nutzt dieselbe Tabelle `password_tokens` und dieselbe öffentliche Seite `/passwort-festlegen` wie die Benutzerverwaltung. Nur der Hash wird gespeichert, der Link gilt 72 Stunden. Die Basisadresse kommt aus `--base-url` oder `PUBLIC_BASE_URL`.

`create` ist wiederholbar: Gibt es den Slug schon, ändert der Befehl nichts und verweist auf `admin-reset`. `admin-reset` macht offene Links ungültig, löscht das Passwort und entsperrt den Zugang. So beendet er auch alle Sitzungen.

Änderungen laufen mit dem Kanal `system` ins Änderungsprotokoll, weil keine angemeldete Person handelt. Die Ausstellung eines Links steht im Audit-Trail.

## Hive-Compose-Stack

Der Dienst `api` hat keine Owner-Verbindung und soll sie nicht bekommen. Der Befehl läuft deshalb im Dienst `migrate`: `docker compose -p ix-matthias run --rm migrate /app/tenant list` in `/mnt/hive/apps/matthias`. Der Dienst bekommt `PUBLIC_BASE_URL` aus der `.env`.

## Stammdaten in der App

Ein eigener Endpunkt `PUT /tenant/profile` ändert nur Name, Straße, PLZ, Ort, Telefon und E-Mail. Der bestehende Endpunkt für die Rechnungsdaten bleibt unverändert. Slug, Module und Bürostandort bleiben für die App-Rolle gesperrt. Die Migration gewährt der App-Rolle nur diese Spalten. Das Änderungsprotokoll erfasst `tenants` bereits.
