# Protokollierung

**Protokollierung ist automatisch. `audit(...)` benennt nur.** Ein neues Feature braucht keinen eigenen Code, damit seine Änderungen, Vorgänge und Zugriffe protokolliert werden, und ein vergessener Aufruf lässt keine Lücke.

Es gibt drei Protokolle, die alle derselben Anfrage-ID folgen:

| Protokoll | Hält fest | Wie es entsteht |
| --- | --- | --- |
| `entity_changes` | Jede Änderung einer Zeile, mit Zustand davor und danach | Datenbank-Trigger, automatisch für jede Tabelle mit `tenant_id` |
| `audit_log` | Was fachlich geschah (der Vorgang) | Routing und `runTool`, `Server.audit` benennt den Vorgang |
| `access_log` | Wer was angefragt hat, auch Lesen, auch abgelehnt | Middleware `logAccess` und `runTool` |

## Datenänderungen: `entity_changes`

- Eine neue Tabelle mit Spalte `tenant_id` erhält ihren Trigger automatisch (Ereignis-Trigger `auto_track_entities`, Migration 040). Die Migration muss `track_entity(...)` nicht aufrufen.
- Der Trigger läuft bei `CREATE TABLE`, `CREATE TABLE AS`, `SELECT INTO` und `ALTER TABLE`.
- Diese Spalten bleiben außen vor, auch wenn sie später per `ALTER TABLE` hinzukommen: `bytea`-Spalten und Spalten, deren Name auf ein Geheimnis oder einen Standort hindeutet. Das sind `hash`, `secret`, `password`, `token` irgendwo im Namen, `api_key`, `private_key`, `signing_key`, `pin`, `otp`, `credential(s)` als Namensteil sowie `lat`, `latitude`, `lng`, `lon`, `longitude`, `accuracy` als Namensteil. Ein einzelnes `key` genügt nicht (`sort_key` bleibt im Verlauf). Datums-, Zeitstempel- und Wahrheitsspalten sind ausgenommen (`password_changed_at` bleibt im Verlauf).
- Eine ausgeschlossene Spalte bleibt ausgeschlossen, auch wenn sie in einen Namen ohne Treffer umbenannt wird (`history_excluded_columns` merkt sie sich nach Spaltennummer). Wer sie bewusst aufnehmen will: `DELETE FROM history_excluded_columns WHERE table_name = 't'; SELECT track_entity('t','entität','die,Spalten,die,draußen,bleiben');`.
- Eine Tabelle, die keinen Verlauf haben soll, steht mit Begründung in `history_exempt_tables`. Ohne Begründung nimmt die Datenbank den Eintrag nicht an. Der Abdeckungstest liest die Liste aus der Datenbank.
- Eine Tabelle, deren Werte nie in den Verlauf dürfen (Personalangaben `employee_personnel`), steht in `history_field_only_tables`. Ihr Trigger `record_entity_field_names` schreibt nur die Namen der geänderten Felder, `before` und `after` bleiben leer. Die automatische Erfassung lässt solche Tabellen aus.
- Die Tabelle braucht eine Spalte `id` vom Typ `uuid`, sonst schlägt das `CREATE TABLE` mit einer Meldung fehl, die auf `history_exempt_tables` hinweist.
- Der Name der Entität, die Ausschlüsse und die Berechtigung bleiben so, wie die Migration sie festlegt. Der Trigger ergänzt sie nur.
- Das Anlegen des Triggers braucht ein Superuser-Recht. Fehlt es, bricht die Migration laut ab, statt still ohne Verlauf weiterzulaufen.
- Chat-Räume: Wer in einem Raum nicht Mitglied ist, sieht im Änderungsprotokoll vom Raum nur Name, Art und Archivstatus, wer ihn angelegt oder übernommen hat und von seinen Nachrichten nur, dass jemand eine gelöscht hat (`internal/api/chat_history.go`). Was die Aufbewahrungsfrist löscht, fehlt für ihn. Änderungen am Raum, die keines der drei betreffen, fehlen für ihn ganz. Vorgänge von Chat-Routen ohne eigenen Namen, etwa das Stummschalten, und `viewedBy` eines Chat-Datensatzes zeigt der Verlauf niemandem. Ein neues Feld des Raums bleibt für Außenstehende verborgen, bis es dort freigegeben wird.
- Chat-Nachrichten: Text, Erwähnungen und Einsatzverweis stehen nicht im Verlauf (Migrationen 093 und 104). Läuft die Aufbewahrungsfrist einer Unterhaltung ab, steht das Löschen jeder Nachricht ohne Text dort, mit „Aufbewahrung“ als Akteur; das sehen nur Mitglieder des Raums.

## Akteur

Die App-Rolle (`matthias_app`) darf keine Zeile ändern, ohne zu sagen, in wessen Namen. `record_entity_change()` verweigert die Änderung, wenn `app.channel` fehlt. Jede Transaktion der Anwendung setzt den Akteur mit `db.WithActor(ctx, tx, db.Actor{...})`:

- Anfragen: `tenantTx` setzt Mandant, Kanal (`app`, `api`, `mcp`, `assistant`), Person, API-Schlüssel und Anfrage-ID.
- Hintergrundjobs setzen Kanal `system` und einen Jobnamen (`Job`), der als Akteurname im Verlauf steht, etwa „Aufbewahrung“ oder „Webhook-Zustellung“.
- Sitzungen des Besitzers (Migrationen, Tests, Reparaturen von Hand) brauchen keinen Kanal und erscheinen als `system`.

## Vorgänge: `audit_log`

- Jede schreibende Route (`POST`, `PUT`, `PATCH`, `DELETE`) hinterlässt mindestens einen Vorgang. Nennt der Handler keinen, schreibt das Routing den Standardvorgang: Aktion = Berechtigung der Route (sonst `<Modul>.<methode>`), Entität = Modul, ID = erste UUID des Pfads.
- Ein Handler ruft `s.audit(r, aktion, entität, id, davor, danach)` nur, um dem Vorgang einen sprechenden Namen und Daten zu geben. Die Aktionsnamen und Entitäten sind Teil der Webhooks und dürfen sich nicht ändern.
- `audit` schreibt nicht sofort. Das Routing schreibt die gesammelten Vorgänge in der Anfragetransaktion, kurz bevor die Antwort rausgeht. Schlägt das Schreiben fehl, wird die Antwort ein 500 und die Transaktion rollt zurück. Bei Status ab 400 entsteht kein Vorgang.
- Werkzeuge: `runTool` schreibt `assistant.tool` und für ein schreibendes Werkzeug ohne eigenen Vorgang `tool.<name>`.
- Chat, Suche für den Datenschutz: Eine erfolgreiche Suche schreibt `search` auf `privacy_search` mit Anlass und Trefferzahl, das Löschen eines Treffers `delete_hit` mit Anlass (`internal/api/chat_privacy.go`). Dazu kommt wie bei jeder gelöschten Nachricht `delete` auf `chat_message`. `delete_hit` nennt weder Nachricht noch Raum, weil den Vorgang alle mit `aenderungen.lesen` sehen, auch wer nicht Mitglied des Raums ist.
- Der Suchbegriff steht in keinem Protokoll. Er kommt im Anfragetext, und die API vergleicht ihn selbst, statt ihn an die Datenbank zu geben. Enthält der Anlass den Suchbegriff, lehnt die API die Suche mit 422 ab. Beim Löschen kennt sie den Suchbegriff nicht und prüft das nicht; die App schickt dort den Anlass der Suche.
- Chat, übrige Vorgänge zum Datenschutz: Die Aufbewahrungsfrist schreibt `update` auf `retention_settings` mit altem und neuem Wert, das Anonymisieren eines Zugangs `anonymize` auf `user` ohne Daten.
- `TestEveryWritingRouteRecordsAnAction` ersetzt alle Handler und prüft über `s.routes`, dass jede schreibende Route genau einen Vorgang hinterlässt.

## Zugriffe: `access_log`

- Die Middleware `logAccess` steht außen an `/api/v1` und `/mcp` und schreibt nach der Antwort einen Eintrag, auch bei 401, 403, 404, 5xx, Panik und fehlgeschlagener Anmeldung. `/healthz`, `/readyz` und das Relay der App-Telemetrie fehlen.
- Der Eintrag enthält: Mandant, Person, API-Schlüssel, Rolle, Kanal, Methode, **Routenmuster** (`/api/v1/clients/{id}`, nie die rohe URL), Modul, **UUIDs** aus Pfadparametern, Status, Dauer, Anfrage-ID und Adresse. Er enthält **keine** Abfrageparameter, Suchbegriffe, Inhalte, E-Mail-Adressen oder Namen. Wer Felder ergänzt, muss das beibehalten.
- Chat: Erfolgreiche automatische Abfragen stehen nicht im Zugriffsprotokoll, also `GET /chat/counters`, `?poll=true` an den Nachrichten eines Raums und `POST /chat/rooms/{id}/read`. Ein `?poll=true` bleibt nur draußen, wenn es Neues holt (ohne `before` und `from`) und die Person den Raum, bei Antworten die Unterhaltung, in den letzten 24 Stunden geöffnet hat; das Öffnen selbst steht im Protokoll. Abgelehnte und fehlgeschlagene Abfragen stehen immer dort.
- Chat: Beim Lesen nennt das Zugriffsprotokoll Raum und Nachrichten nur Mitgliedern des Raums, bei ausgeschaltetem Modul niemandem (`internal/api/chat_access_log.go`). Das gilt für `GET /api/v1/access` und `list_access`; nach einer verborgenen Kennung zu filtern findet die Chat-Einträge nicht. Auch eine durch die Aufbewahrungsfrist gelöschte Nachricht bleibt so verborgen, weil das Änderungsprotokoll noch ihren Raum kennt. Die Kennung einer Nachricht wählt das sendende Gerät: Eine, die auch einen anderen Datensatz bezeichnet, wird beim Senden abgelehnt und blendet im Protokoll nichts aus.
- Chat, Suche für den Datenschutz: Suche und Löschen stehen auch im Zugriffsprotokoll, ebenso abgelehnte Versuche, aber ohne Anlass und Suchbegriff. Die Kennung der gelöschten Nachricht sehen nur Mitglieder ihres Raums.
- Jeder Werkzeugaufruf erhält einen eigenen Eintrag mit `tool` und den UUIDs unter den Argumenten. Unbekannte Werkzeugnamen stehen als `(unknown)` dort. Die Einträge der Werkzeugaufrufe werden zusammen mit dem der Anfrage geschrieben, nachdem deren Transaktion beendet ist, damit ein voller Puffer keine zweite Datenbankverbindung braucht, während die Transaktion eine hält.
- Auch `/oauth/*` steht im Zugriffsprotokoll: Route, Status und, nach einer erfolgreichen Anmeldung oder Freigabe, die Person. Formularfelder (E-Mail, Passwort, Codes) werden nie gespeichert. Der Token-Endpunkt kennt keine Person und steht als `public`.
- Läuft die Anfrage in die Zeitbegrenzung, ohne etwas zu antworten, steht der Eintrag mit 504, und die Transaktion wird zurückgerollt.
- Geschrieben wird nicht in der Anfragetransaktion, damit abgelehnte und zurückgerollte Anfragen erhalten bleiben. `accesslog.Writer` sammelt Einträge und schreibt sie je Sekunde oder je 200 Einträge per `COPY`. Ist der Puffer voll, schreibt die Anfrage selbst. `Server.Close` leert den Puffer beim Herunterfahren und bekommt dafür eine eigene Frist; der Pool wird erst danach geschlossen. Ein Eintrag nach `Close` wird sofort synchron geschrieben und geht bei geschlossenem Pool mit einer Fehlermeldung verloren, ohne Absturz. Bei einem Absturz fehlen die Einträge der letzten Sekunde.
- Die App-Rolle darf nur einfügen und über die Sicht `access_log_visible` den eigenen Mandanten lesen. `access_log` hat keine Zeilensicherheit, weil `COPY` sie nicht verträgt; die Sicht filtert nach `app.tenant_id`.
- Partitionen sind monatlich. Der Aufbewahrungslauf legt die nächste an und löscht ganze Monate nach zehn Jahren über `SECURITY DEFINER`-Funktionen.
- Lesen: `GET /api/v1/access`, das Werkzeug `list_access` und `viewedBy` im Verlauf eines Datensatzes (`GET /api/v1/history/{entity}/{id}`). Die Berechtigung ist `aenderungen.lesen`, also `office` und `pdl`. Das Lesen steht selbst im Zugriffsprotokoll, zählt aber nicht als Einsicht: `viewedBy` ignoriert Anfragen und Werkzeuge, die Berechtigung `aenderungen.lesen` verlangen (`/changes`, `/access`, `/history/...`, `list_changes`, `list_access`, `entity_history`, `entity_version`). Namen löst die Anzeige beim Lesen auf, deshalb zeigt ein anonymisierter Zugang sein Pseudonym.

## Wenn etwas fehlt

- Neue Tabelle ohne Verlauf: Hat sie `tenant_id` und eine `uuid`-Spalte `id`? Steht sie in `history_exempt_tables`?
- Änderung in einem Job schlägt mit „channel“ fehl: Die Transaktion braucht `db.WithActor` mit einem `Job`.
- Neue Route ohne Vorgang im Test: `TestEveryWritingRouteRecordsAnAction` nennt sie. Registriere die Route über `moduleRouter` (`get`, `post`, `put`, `patch`, `delete`), nicht direkt am Router.
- Lesezugriff fehlt im Zugriffsprotokoll: Liegt die Route unter `/api/v1` oder `/mcp`?
