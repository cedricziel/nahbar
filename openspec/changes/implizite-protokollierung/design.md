# Design

## Kontext

Auf `main` gibt es drei Protokollquellen: `entity_changes` (Trigger je Tabelle, Aufruf `track_entity` in der Migration), `audit_log` (Aufruf `Server.audit` im Handler) und nichts für Lesezugriffe. Alle Routen laufen über `moduleRouter.handle` (`routes.go`), das jede Route mit Methode, Muster, Modul und Berechtigung in `s.routes` registriert. Werkzeuge laufen über `runTool`. Hintergrundjobs (`retention`, `webhooks`, `erasure`, OAuth-Bereinigung) öffnen eigene Transaktionen.

Grundsatz dieser Änderung: Die Protokollierung sitzt an den wenigen Stellen, durch die alles hindurch muss (Datenbank-Trigger, Routing, Werkzeug-Dispatcher, Datenbanksitzung), und ein Feature kann sie anreichern, aber nicht weglassen.

## Entscheidungen

### 1. Neue Tabellen automatisch erfassen

Ein Ereignis-Trigger `auto_track_entities` (`ON ddl_command_end`, Tags `CREATE TABLE`, `ALTER TABLE`) prüft nach jeder solchen Anweisung alle Tabellen in `public` mit Spalte `tenant_id`:

- Steht die Tabelle in `history_exempt_tables` (`table_name`, `reason`, beide Pflicht), passiert nichts.
- Sonst ruft er `track_entity(tabelle, entität, ausschlüsse)` auf. Entität ist der Tabellenname, sofern die Tabelle nicht schon mit einem anderen Namen erfasst ist; bestehende Entitätsnamen bleiben, weil sie in Webhooks veröffentlicht sind.
- Ausschlüsse sind die bisherigen ausdrücklichen Ausschlüsse plus alle Spalten, deren Name einem Muster für Geheimnisse oder Standortdaten entspricht: `hash`, `secret`, `password`, `token` als Namensbestandteil sowie `lat`, `lng`, `accuracy`. Weil der Trigger auch bei `ALTER TABLE` läuft, wird eine später hinzugefügte Spalte `api_secret` sofort ausgeschlossen.

Die bisherigen Ausnahmen aus `untrackedTables` im Test wandern mit Begründung nach `history_exempt_tables`. Der Abdeckungstest bleibt als Sicherheitsnetz, liest die Ausnahmen aber aus der Datenbank.

Ereignis-Trigger brauchen Superuser-Rechte. Die Migration läuft auf Hive als `matthias`, den das Postgres-Image als Superuser anlegt. Hat der Migrationsbenutzer die Rechte nicht, bricht die Migration mit einer klaren Meldung ab, statt still auf die alte Pflicht zurückzufallen.

### 2. Ein Vorgang je schreibender Anfrage

`moduleRouter.handle` hängt an jede Route mit `POST`, `PUT`, `PATCH` oder `DELETE` eine Middleware `recordAction`:

- Vor dem Handler legt sie im Kontext einen leeren Vorgangspuffer an.
- `Server.audit(...)` behält seine Signatur, schreibt aber nicht mehr selbst, sondern legt den Vorgang in den Puffer. Die rund 70 bestehenden Aufrufe bleiben dadurch unverändert, ebenso ihre Aktionsnamen.
- Nach dem Handler schreibt die Middleware bei Status unter 400 alle gepufferten Vorgänge in `audit_log`, in derselben Transaktion. Ist der Puffer leer, schreibt sie einen Standardvorgang: Aktion = Berechtigungsschlüssel der Route (z. B. `klienten.bearbeiten`), Entität = Modul, Entitäts-ID = erster UUID-Pfadparameter, dazu Methode und Routenmuster.
- Bei Status ab 400 wird nichts in `audit_log` geschrieben; `tenantTx` rollt ohnehin zurück. Der Versuch steht im Zugriffsprotokoll.

`runTool` nutzt denselben Puffer: Ein schreibendes Werkzeug ohne eigenen Vorgang erhält den Standardvorgang `tool.<name>`. Der bestehende Vorgang je Werkzeugaufruf bleibt.

Weil jede schreibende Route nur über `handle` registriert werden kann, gibt es keinen Weg an der Middleware vorbei. Ein Test prüft über `s.routes`, dass jede schreibende Route einen Vorgang erzeugt, auch eine ohne `audit(...)`.

### 3. Pflicht-Akteur je Datenbanksitzung

`record_entity_change()` liest `app.channel`. Ist die Einstellung leer und die Sitzung läuft als `matthias_app`, bricht der Trigger mit einem Fehler ab: Eine Änderung ohne bekannten Urheber wird nicht festgeschrieben. Sitzungen mit Eigentümerrechten (Migrationen, Tests, manuelle Eingriffe) erhalten weiterhin den Kanal `system`, weil sie die Anwendungsregeln ohnehin umgehen können.

Neue Hilfsfunktion `db.WithActor(ctx, tx, Actor)` setzt `app.tenant_id`, `app.channel`, `app.user_id`, `app.api_key_id`, `app.request_id` und neu `app.job` (Name des Jobs) für die Transaktion. `tenantTx`, Retention, Webhook-Zustellung, Erasure, OAuth-Bereinigung, `cmd/migrate` und der Seed verwenden sie. Der Erfassungstrigger übernimmt `app.job` als `actor_name`, wenn keine Person handelt, z. B. „Aufbewahrung“ oder „Webhook-Zustellung“.

### 4. Zugriffsprotokoll

Neue Tabelle `access_log`, monatlich nach `at` partitioniert:

| Spalte | Inhalt |
|---|---|
| `id`, `at` | Kennung, Zeitpunkt |
| `tenant_id` | Mandant; leer bei Anfragen ohne Anmeldung |
| `user_id`, `api_key_id`, `role`, `channel` | Akteur; keine Namen, die löst die Anzeige auf |
| `method`, `route` | z. B. `GET /api/v1/clients/{id}`; nie die rohe URL |
| `entity`, `entity_ids` | Modul und alle UUID-Werte aus Pfadparametern bzw. Werkzeugargumenten |
| `tool` | Werkzeugname bei MCP/Assistent |
| `status`, `duration_ms`, `request_id`, `client_ip` | Ergebnis und Herkunft |

Nicht gespeichert werden Abfrageparameter, Suchbegriffe, Anfrage- und Antwortinhalte und Nicht-UUID-Argumente von Werkzeugen, weil sie Namen und Gesundheitsdaten enthalten können.

- **Erfassung:** Eine Middleware ganz außen am `/api/v1`-Router erfasst jede Anfrage nach der Antwort, auch 401, 403, 404 und 5xx, und auch Anmeldeversuche (ohne E-Mail-Adresse, mit Ergebnis). `/healthz`, `/readyz` und statische Dateien sind ausgenommen. `runTool` erfasst jeden Werkzeugaufruf als eigenen Eintrag mit `tool`.
- **Schreiben:** Nicht in der Anfragetransaktion, damit abgelehnte und zurückgerollte Anfragen erhalten bleiben. Ein gepufferter Schreiber sammelt Einträge und schreibt sie spätestens jede Sekunde oder alle 200 Einträge gesammelt per `COPY`. Ist der Puffer voll, schreibt die Anfrage synchron, statt Einträge zu verwerfen. Beim Herunterfahren wird der Puffer geleert. Bei einem Absturz des Prozesses können Einträge der letzten Sekunde fehlen; das ist bewusst in Kauf genommen und dokumentiert.
- **Rechte:** `matthias_app` darf nur einfügen und mandantengebunden lesen; Ändern und Löschen ist verboten. Die Aufbewahrung löscht ganze Partitionen über eine `SECURITY DEFINER`-Funktion.
- **Lesen:** `GET /api/v1/access` mit Filtern Zeitraum, Person, Entitäts-ID, Route, Status; `GET /api/v1/history/{entity}/{id}` erhält `viewedBy` (Person, Anzahl, letzter Zugriff). MCP-Werkzeug `list_access`. Nur `office` und `pdl`. Diese Lesezugriffe landen selbst im Zugriffsprotokoll.

Abgrenzung zu `audit_log`: `audit_log` hält fest, was fachlich geschehen ist; `access_log` hält fest, wer was angefragt hat, unabhängig vom Ergebnis. Eine erfolgreiche Änderung steht in beiden, verbunden über die Anfrage-ID.

### 5. App

Das Änderungsprotokoll erhält einen Filter „Zugriffe“ (Anfragen statt Vorgänge). Der Verlauf eines Datensatzes erhält den Abschnitt „Eingesehen von“.

## Datenschutz und Aufbewahrung

- Das Zugriffsprotokoll ist personenbezogen (wer hat wann welchen Datensatz geöffnet). Es enthält keine Inhalte, keine Suchbegriffe und keine Namen; Namen werden beim Anzeigen aufgelöst. Wird eine Person anonymisiert, zeigt die Anzeige deshalb automatisch das Pseudonym.
- Aufbewahrung 10 Jahre, wie das übrige Änderungsprotokoll (Entscheidung des Auftraggebers). Gelöscht wird je Monatspartition.
- Die IP-Adresse wird gespeichert, weil sie bei Missbrauch eines Zugangs der wichtigste Hinweis ist. Sie ist nur für `office` und `pdl` sichtbar.
- Das Verzeichnis der Verarbeitungstätigkeiten erhält einen Eintrag für das Zugriffsprotokoll.

## Deployment

Die Migration legt Ereignis-Trigger, Ausnahmetabelle, `access_log` mit Partitionen für den laufenden und den nächsten Monat und die Definer-Funktionen an. Der Aufbewahrungslauf legt künftig die Partition des Folgemonats an. Keine neuen Dienste und keine Compose-Änderung. Speicherbedarf: etwa 200 Byte je Anfrage.

## Risiken

- **Superuser für Ereignis-Trigger:** siehe oben; die Migration scheitert laut statt still.
- **Pflicht-Kanal bricht vergessene Jobs:** gewollt. Ein Test lässt jeden Job einmal gegen eine Datenbank laufen.
- **Last:** Der Zugriffsschreiber blockiert Anfragen nicht. Ein Leistungstest prüft, dass die Endpunkte im Budget von 100 ms bleiben.
- **Doppelte Vorgänge:** Handler, die heute mehrmals `audit(...)` aufrufen, erzeugen weiterhin mehrere Vorgänge. Das ist gewollt; der Standardvorgang entsteht nur, wenn keiner gepuffert ist.
