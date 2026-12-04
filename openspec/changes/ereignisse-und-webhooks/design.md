# Design

## Kontext

`aenderungsprotokoll` schreibt per Trigger jede Zeilenänderung in Geschäftstabellen in `entity_changes` und erweitert `audit_log` für fachliche Vorgänge um Auslöserkontext, `seq` und `tx_id`. Webhooks bauen auf beiden auf und erfassen selbst nichts. Hintergrundjobs gibt es bereits (`retention.Schedule` in `cmd/server`).

## Entscheidungen

### Ereigniskatalog aus zwei Quellen

`aenderungsprotokoll` liefert zwei Tabellen mit gemeinsamer Nummernfolge `seq` und Transaktions-ID `tx_id`:

- `entity_changes`: Zeilenänderungen (Einfügung, Änderung, Löschung) mit Version, vorher/nachher und geänderten Feldern.
- `audit_log`: fachliche Vorgänge („Rechnung ausgestellt“, „Dienstplan veröffentlicht“) mit Auslöser.

Ein fester Katalog im Code bildet beide auf Webhook-Typen ab:

| Quelle | Typ | Beispiel |
| --- | --- | --- |
| `entity_changes` | `<entität>.created`, `.updated`, `.deleted` | `client.updated`, `absence.created` |
| `audit_log` | fachlicher Typ je Vorgang | `invoice.issued` (Aktion `issue`, Entität `invoice`), `visit.checked_in` (`checkin`), `schedule.published` (`publish`), `absence.approved` (`approve`) |

Ein Vorgangsereignis enthält als `object` den Zustand der Entität aus der Zeilenänderung derselben Transaktion (gleiche `tx_id`, gleiche Entität); gibt es keine, das `after` des Vorgangs. Tabellen und Vorgänge ohne Katalogeintrag (Benutzer, API-Schlüssel, Passwort-Links, Assistent, Fahrten, Fahrtkostenabrechnungen, Einstellungen) erzeugen nie Webhooks. Der Katalog ist über `GET /api/v1/webhooks/event-types` abrufbar.

### Verteiler (Outbox-Leser)

Ein Hintergrundprozess liest beide Tabellen in Stapeln und legt je Katalogtreffer und passendem aktivem Abonnement eine Zeile in `webhook_deliveries` an. `seq` folgt nicht der Commit-Reihenfolge; eine länger laufende Transaktion kann eine kleinere Nummer später sichtbar machen. Der Verteiler liest deshalb nur Zeilen abgeschlossener Transaktionen: `tx_id < pg_snapshot_xmin(pg_current_snapshot())`. Als Lesezeiger speichert er den xmin-Wert des letzten Durchlaufs und verarbeitet je Durchlauf alle Zeilen mit `letzter_xmin <= tx_id < aktueller_xmin`, sortiert nach `seq`. Ein eindeutiger Schlüssel `(source, source_id, subscription_id)` macht einen wiederholten Durchlauf nach einem Absturz unschädlich.

Ein Abonnement erhält nur Ereignisse, die nach seinem Anlegen und während es aktiv ist verteilt werden. Mehrere API-Instanzen sperren den Lesezeiger mit `FOR UPDATE SKIP LOCKED`; der Verteiler arbeitet mandantenweise mit gesetztem Mandantenkontext wie der Aufbewahrungsjob.

### Nutzlast

Nach „Standard Webhooks“:

```json
{
  "type": "visit.checked_in",
  "timestamp": "2026-12-04T09:15:02Z",
  "data": {
    "id": "<ereignis-id>", "seq": 4711, "tenantId": "…",
    "entity": "visit", "entityId": "…", "version": 7,
    "actor": {"userId": "…", "apiKeyId": null},
    "object": { "…Zustand nach der Änderung…" },
    "previous": { "…Zustand vorher, bei Änderungen…" },
    "changedFields": ["checked_in_at"]
  }
}
```

`object`, `previous` und `changedFields` stammen unverändert aus `entity_changes`; `id` ist die ID der Zeile in `entity_changes` bzw. `audit_log`. Standortdaten fehlen dort bereits (Regel aus `aenderungsprotokoll`); der Zusteller entfernt sie zusätzlich anhand einer Sperrliste, damit eine spätere Spalte sie nicht versehentlich überträgt.

### Zustellung

- Ein zweiter Durchlauf holt fällige Zustellungen (`pending`, `next_attempt_at <= now()`) mit `FOR UPDATE SKIP LOCKED`.
- Header: `webhook-id` (Ereignis-ID), `webhook-timestamp`, `webhook-signature: v1,<base64(HMAC-SHA256(secret, id.timestamp.body))>`, `Content-Type: application/json`, `User-Agent: Nahbar-Webhooks/1`.
- 2xx gilt als zugestellt. Sonst Wiederholung nach 1 min, 5 min, 30 min, 2 h, 6 h, 12 h und 24 h (acht Versuche), danach `failed`. Eine erfolgreiche Zustellung setzt den Fehlerzähler des Abonnements zurück; nach 50 aufeinanderfolgenden endgültig fehlgeschlagenen Zustellungen wird das Abonnement pausiert.
- Zeitlimit 10 s, keine Weiterleitungen, die Antwort wird auf 2 KB gekürzt gespeichert.
- Zustellung mindestens einmal, ohne Reihenfolgegarantie; Empfänger nutzen `webhook-id` zur Duplikaterkennung und `seq` bzw. `version` zur Ordnung.
- Erneutes Senden setzt eine Zustellung auf `pending` zurück; ID und Nutzlast bleiben gleich. Ein Testereignis `webhook.test` ist eine Zustellung ohne Quelle.

### Schutz vor SSRF

Ziel-URLs müssen `https` sein. Vor jedem Verbindungsaufbau prüft ein eigener Dialer die aufgelöste IP; Loopback-, private, Link-Local-, CGNAT- und Multicast-Adressen werden abgelehnt. `WEBHOOK_ALLOW_PRIVATE_TARGETS=true` hebt beides nur für Tests und lokale Entwicklung auf.

### Geheimnis

Das Signaturgeheimnis (`whsec_` + 32 Zufallsbytes, Base64) wird beim Anlegen und beim Rotieren genau einmal angezeigt. Es wird im Klartext gespeichert, weil der Server damit signieren muss; RLS beschränkt den Zugriff auf den Mandanten, und keine Listenantwort enthält es. Änderungen an Abonnements erscheinen über `entity_changes` im Audit-Trail; die Geheimnisspalte muss dort ausgeschlossen sein.

## Datenschutz und Aufbewahrung

- Webhooks übertragen vollständige Entitäten, also auch Gesundheits- und Sozialdaten von Kunden. Das Anlegen eines Abonnements erfordert die Rolle `office`; die App weist darauf hin, dass der Empfänger ein Auftragsverarbeiter des Mandanten ist.
- Standortdaten erscheinen nie in der Nutzlast.
- Zustellprotokolle speichern keine Nutzlast, sondern nur Quelle, Ereignis-ID, Typ, Status, Versuche, HTTP-Status und eine gekürzte Antwort; der Aufbewahrungsjob löscht sie nach 30 Tagen. Die Nutzlast wird bei jedem Versuch aus der Quelle neu gebaut.

## Deployment (Hive)

Keine neuen Container; der Prozess läuft im API-Container. Neue optionale Variablen in `deploy/hive`: `WEBHOOK_WORKER_ENABLED` (Standard `true`), `WEBHOOK_POLL_INTERVAL` (Standard `5s`), `WEBHOOK_ALLOW_PRIVATE_TARGETS` (Standard `false`). Die Migration legt nur neue Tabellen an. Beim ersten Start steht der Lesezeiger auf dem aktuellen xmin, damit ältere Änderungen nicht zugestellt werden.

## Risiken

- Vorgangstypen hängen an den Aktionsnamen in `audit_log`. Wird eine Aktion umbenannt, greift die Regel stillschweigend nicht mehr. Gegenmittel: ein Integrationstest je Vorgangstyp, der die echte API-Aktion ausführt und den Typ erwartet.
- Der Lesezeiger hängt an der ältesten offenen Transaktion. Eine hängende Transaktion verzögert alle Webhooks; die Verzögerung wird als Metrik exportiert.
- Massenaktionen wie das Veröffentlichen eines Dienstplans erzeugen viele Zustellungen. Für die erwarteten Mandantengrößen ist das unkritisch; der Prozess arbeitet in Stapeln.
