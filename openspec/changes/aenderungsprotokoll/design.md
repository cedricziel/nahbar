# Design

## Kontext

Jede authentifizierte Anfrage läuft in einer Transaktion, die `tenantTx` öffnet und `app.tenant_id` setzt. Handler schreiben SQL direkt; ein zentraler Repository-Layer fehlt. `audit_log` wird an rund 55 Stellen über `Server.audit` beschrieben und von den Fahrtkorrekturen gelesen. Fehler beim Schreiben ignoriert `Server.audit` bisher.

## Entscheidungen

### Zwei Ebenen, eine Reihenfolge

- `entity_changes` hält jede Zeilenänderung fest (Anlage, Änderung, Löschung) mit vollständigem Zustand vorher und nachher. Daraus entstehen Versionen und Unterschiede.
- `audit_log` bleibt das Protokoll fachlicher Vorgänge mit Begründung („Rechnung gestellt“, „Fahrt verworfen, weil …“).
- Beide Tabellen erhalten `seq BIGINT` aus einer gemeinsamen Sequenz `change_seq` und `tx_id xid8 DEFAULT pg_current_xact_id()`. Über `tx_id` gruppiert die Oberfläche einen Vorgang mit den Datenänderungen, die er ausgelöst hat.

Verworfen: nur Handler-Aufrufe (55 Stellen, Lücken bei jeder neuen Stelle); nur Trigger (fachliche Bedeutung und Begründung fehlen).

### Erfassung per Trigger

Eine Funktion `record_entity_change()` läuft als `AFTER INSERT OR UPDATE OR DELETE FOR EACH ROW` auf jeder erfassten Tabelle. Sie ist `SECURITY DEFINER` und gehört dem Migrationseigentümer. Die Anwendungsrolle `matthias_app` erhält auf `entity_changes` nur `SELECT`; die Historie ist für die Anwendung unveränderlich. Zeilensicherheit filtert nach `tenant_id` wie bei allen Fachtabellen.

Je Tabelle übergibt der Trigger über `TG_ARGV` den Entitätsnamen und die ausgeschlossenen Spalten. Das ist der einzige Weg, eine Tabelle zu erfassen oder Spalten auszuschließen: Eine neue Tabelle wird erfasst, indem ihre Migration den Trigger mit ihren auszuschließenden Spalten anlegt, oder sie wird in die Liste der bewusst ausgenommenen Tabellen aufgenommen. Spätere Änderungen tun das in ihrer eigenen Migration, etwa `webhook_subscriptions` mit ausgeschlossener Spalte `secret`. Eine Änderung, die nur ausgeschlossene Spalten oder gar nichts verändert, erzeugt keinen Eintrag.

Erfasste Tabellen: `tenants` (Mandant = `id`), `users`, `api_keys`, `payers`, `service_types`, `service_price_versions`, `employees`, `clients`, `assignments`, `visits`, `visit_attachments`, `absences`, `invoices`, `invoice_lines`, `dunning_entries`, `trips`, `travel_statements`, `mileage_rates`, `client_documents`.

Nicht erfasst: `audit_log`, `entity_changes`, `idempotency_keys`, `assistant_pending_actions`, `password_tokens` (technische Zwischenzustände ohne fachlichen Wert, teils mit Geheimnissen).

Immer ausgeschlossene Spalten: Passwort-, Schlüssel- und Token-Hashes, `visits.start_lat/lng/accuracy`, `visits.end_lat/lng/accuracy`, `trips.from_lat/lng`, `trips.to_lat/lng`. Dateiinhalte von Anhängen und Dokumenten liegen nicht in der Zeile und werden nur mit ihren Metadaten erfasst.

### Version je Entität

`version` = höchste Version für (`tenant_id`, `entity`, `entity_id`) + 1, berechnet im Trigger. Parallele Änderungen derselben Zeile sind durch die Zeilensperre serialisiert; ein eindeutiger Index auf (`tenant_id`, `entity`, `entity_id`, `version`) fängt verbleibende Kollisionen ab und lässt die spätere Transaktion scheitern statt eine Version doppelt zu vergeben. Eine Löschung erhält die nächste Version mit leerem Zustand nachher.

### Akteur und Kanal

`tenantTx` setzt neben `app.tenant_id` die lokalen Einstellungen `app.user_id`, `app.api_key_id`, `app.channel` und `app.request_id`. Kanäle: `app` (JWT), `api` (API-Schlüssel), `mcp`, `assistant` (bestätigte Assistentenaktion), `system` (Hintergrundjobs wie Aufbewahrung), `public` (öffentliche Endpunkte wie „Passwort festlegen“). Der Trigger übernimmt die Werte und zusätzlich den Anzeigenamen der Person (`actor_name`), damit die Historie lesbar bleibt, wenn der Zugang gesperrt wird. Fehlt der Kontext (Migration, manueller Eingriff mit Eigentümerrechten), ist der Kanal `system` ohne Person.

### Outbox für Webhooks

Sequenznummern geben nicht die Commit-Reihenfolge wieder. Ein Leser darf nur Zeilen verarbeiten, deren `tx_id` kleiner ist als `pg_snapshot_xmin(pg_current_snapshot())`, und merkt sich die zuletzt verarbeitete Sequenz. Beide Tabellen erhalten Indizes auf `seq` und auf `tx_id`, weil der Leser Bereiche von Transaktionskennungen abfragt.

Die Aktionsnamen in `audit_log` (`issue`, `pay`, `publish`, `checkin`, `approve` …) werden über Webhooks Teil eines öffentlichen Vertrags. Sie werden nicht umbenannt; eine neue Bedeutung erhält einen neuen Namen. Abonnements und Zustellung gehören zur Webhook-Änderung.

### Schnittstelle

- `GET /api/v1/changes`: mandantenweites Protokoll, Vorgänge und Datenänderungen gemeinsam, absteigend nach Zeit, mit Filtern `from`, `to`, `entity`, `entityId`, `actorUserId`, `op`, `channel` und Cursor-Paginierung über `seq`.
- `GET /api/v1/history/{entity}/{id}`: Versionen einer Entität mit Akteur, Zeitpunkt und geänderten Feldern.
- `GET /api/v1/history/{entity}/{id}/{version}`: Zustand einer Version; mit `?compare=<version>` die Feldunterschiede.
- Rollen `office` und `pdl`. MCP-Werkzeuge spiegeln die drei Endpunkte für API-Schlüssel dieser Rollen.
- Die Fahrtkorrekturen lesen weiter `audit_log`; keine Änderung nötig.

### Oberfläche

- Seite „Änderungsprotokoll“ im Verwaltungsbereich mit Filtern; ein Eintrag zeigt Vorgang, Person, Kanal, Zeit und darunter die Datenänderungen derselben Transaktion.
- Reiter „Verlauf“ an Kunde, Mitarbeitende, Auftrag, Einsatz, Rechnung, Kostenträger und Leistungsart: Versionsliste und Unterschiedsansicht (Feld, vorher, nachher). Feldnamen erscheinen mit deutschen Bezeichnungen; unbekannte Felder mit ihrem technischen Namen.

## Datenschutz und Aufbewahrung

- Die Historie enthält Personen- und Gesundheitsdaten. Sie ist nur für `office` und `pdl` lesbar und unterliegt der Zeilensicherheit des Mandanten.
- Aufbewahrung 10 Jahre ab Eintrag, wie Rechnungen (§ 147 AO). Der Aufbewahrungslauf löscht ältere Einträge aus `entity_changes` und `audit_log` über eine `SECURITY DEFINER`-Funktion, weil die Anwendungsrolle dort nicht löschen darf.
- Standortkoordinaten werden nie in die Historie übernommen, damit die bestehende Löschfrist für Geodaten nicht unterlaufen wird.
- Wenn der Aufbewahrungslauf Fahrtbezeichnungen verallgemeinert, verallgemeinert dieselbe Transaktion die Bezeichnungen in allen Historieneinträgen dieser Fahrt, auch im gerade entstandenen.
- Die Löschung eines Datensatzes entfernt seine Historie nicht; sie bleibt als Nachweis bis zum Ende der Frist. Eine Löschung nach Art. 17 DSGVO vor Fristende ist nicht Teil dieser Änderung.

## Deployment

Migration `020_entity_changes.sql` läuft beim nächsten Start des Migrationsdienstes im Hive-Compose-Stack. Sie legt Tabelle, Sequenz, Funktionen und Trigger an und ergänzt `audit_log` um Spalten mit Standardwerten; bestehende Zeilen erhalten Sequenznummern in Zeitreihenfolge. Bestehende Datensätze erhalten keine nachträgliche Version 1; ihre Historie beginnt mit der ersten Änderung nach dem Deploy, und die Oberfläche zeigt „Verlauf beginnt am …“. Jede schreibende Anfrage schreibt zusätzliche Zeilen; bei der aktuellen Größe ist kein zusätzlicher Speicher im Stack einzuplanen.

## Risiken

- Massenänderungen (Serienbearbeitung, Rechnungslauf) erzeugen viele Einträge. Gegenmaßnahme: Leistungstest mit einer Serienbearbeitung über 200 Einsätze, Grenze 20 % mehr Laufzeit.
- Neue Tabellen ohne Trigger fallen aus der Historie. Gegenmaßnahme: Test, der alle Tabellen mit `tenant_id` gegen die Liste der erfassten und bewusst ausgenommenen Tabellen prüft.
