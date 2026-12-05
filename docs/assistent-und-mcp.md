# Assistent und MCP-Zugang

Anleitung für Träger-Admins (Büro, PDL) und für die IT, die KI-Assistenten mit Nahbar verbindet.

Der MCP-Endpunkt `https://nahbar.58lab.org/mcp` ist erst erreichbar, sobald auf Hive deployt ist. Die Beispiele gelten ab dann.

## 1. Überblick

Nahbar hat zwei Wege, Werkzeuge (Tools) aufzurufen.

- **Eingebauter Assistent.** Chat in der App unter `Assistent`, API `POST /api/v1/assistant/chat`.
- **MCP-Endpunkt.** `POST /mcp`, für externe Assistenten wie Claude.

Beide nutzen dieselbe Tool-Registry in `apps/api/internal/api/tools.go`. Jeder Aufruf läuft mit den Rechten des Benutzers, dessen Anmeldung oder Schlüssel verwendet wird. Ein Tool, das die Rolle nicht freigibt, taucht weder in `tools/list` auf noch lässt es sich aufrufen.

## 2. API-Schlüssel

MCP-Clients melden sich mit einem API-Schlüssel an. Er beginnt mit `nk_`.

### Schlüssel in der App erzeugen

1. `Assistent` öffnen, in der Karte `MCP-Zugang` auf `API-Schlüssel verwalten` klicken.
2. Unter `Name des neuen Schlüssels` einen Namen eintragen, etwa `Claude Desktop Büro`.
3. Optional unter `Erlaubte IP-Adressen` Adressen oder Netze kommagetrennt eintragen, z. B. `203.0.113.0/24`. Leer heißt: jede Adresse. Siehe [IP-Allow-List](#5-ip-allow-list).
4. `API-Schlüssel erzeugen` klicken und den Schlüssel sofort kopieren.

Der Klartext erscheint genau einmal. Nahbar speichert nur den SHA-256-Hash. Ein verlorener Schlüssel lässt sich nicht wiederherstellen.

Die App erzeugt Schlüssel ohne Ablaufdatum.

### Schlüssel per API erzeugen

```bash
curl -X POST https://nahbar.58lab.org/api/v1/api-keys \
  -H "Authorization: Bearer <JWT>" -H "Content-Type: application/json" \
  -d '{"name":"Claude Desktop","expiresInDays":90,"allowedCidrs":["203.0.113.0/24"]}'
```

`expiresInDays` gibt es nur über die API. Ohne den Wert läuft der Schlüssel nie ab. Die Antwort enthält `id`, `name`, `key` und `allowedCidrs`.

### Auflisten, widerrufen, erneuern

| Aufgabe    | App                                   | API                            |
| ---------- | ------------------------------------- | ------------------------------ |
| Auflisten  | Dialog `MCP-Zugang`                   | `GET /api/v1/api-keys`         |
| Widerrufen | Papierkorb-Symbol neben dem Schlüssel | `DELETE /api/v1/api-keys/{id}` |

Widerrufen löscht den Schlüssel. Clients mit diesem Schlüssel bekommen sofort 401.

Einen Endpunkt zum Rotieren gibt es nicht. So erneuerst du einen Schlüssel:

1. Neuen Schlüssel erzeugen.
2. In allen Clients den neuen Schlüssel eintragen.
3. Den alten Schlüssel widerrufen.

### Wer darf was

- Erzeugen und widerrufen dürfen nur die Rollen `office` und `pdl`. Die App blendet die Bedienelemente für andere Rollen aus.
- Auflisten dürfen ebenfalls nur `office` und `pdl`, und zwar alle Schlüssel des Mandanten. Die Liste enthält Name, Erstellung, Ablauf und Adressen, nie den Schlüssel selbst. Das Feld `lastUsedAt` zeigt, wann sich ein Client zuletzt mit dem Schlüssel angemeldet hat. Der Server aktualisiert es höchstens einmal pro Minute, die Angabe kann also bis zu einer Minute zurückliegen. Schlägt das Schreiben fehl, protokolliert der Server eine Warnung und lässt die Anfrage trotzdem durch; der Zeitpunkt bleibt dann bis zum nächsten erfolgreichen Aufruf veraltet. Die App zeigt „Zuletzt genutzt: …“ oder „Noch nie genutzt“.
- Ein Schlüssel erbt Mandant und Rolle des Benutzers, der ihn erzeugt hat. Wer als `pdl` einen Schlüssel erzeugt, gibt dem Client alle `pdl`-Rechte.

## 3. Clients verbinden

Stand Dezember 2026. Die Oberflächen der Clients ändern sich, prüfe bei Abweichungen die verlinkten Quellen.

Der Server spricht MCP über Streamable HTTP, protocolVersion `2025-06-18`.

- Er antwortet nur mit JSON. Server-Sent Events gibt es nicht. `GET /mcp` liefert 405.
- Anmeldung nur mit `Authorization: Bearer nk_…` oder mit einem Benutzer-JWT. OAuth wird nicht unterstützt.
- Unterstützte Methoden: `initialize`, `ping`, `tools/list`, `tools/call`.

#### Tool-Metadaten und Ergebnisse

`tools/list` liefert je Tool `name`, `description`, `inputSchema` und `annotations`:

| Feld              | Bedeutung                                                                                                                        |
| ----------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `title`           | Deutscher Anzeigename, z. B. `Urlaubsantrag genehmigen`.                                                                         |
| `readOnlyHint`    | `true` bei lesenden Tools, `false` bei den acht schreibenden.                                                                    |
| `destructiveHint` | Immer `false`. Kein Tool löscht Daten.                                                                                           |
| `idempotentHint`  | `true` bei lesenden Tools, den Genehmigungen und den Rechnungs- und Einsatz-Tools, `false` bei `plan_visit` und `create_client`. |
| `openWorldHint`   | Immer `false`. Die Tools berühren nur Daten des eigenen Mandanten.                                                               |

Clients nutzen die Hinweise, um Aufrufe darzustellen oder Bestätigungen anzufordern. Der Server erzwingt sie nicht. Verbindlich bleiben Rollen- und Team-Prüfung.

`tools/call` liefert bei Erfolg das Ergebnis zweimal: als JSON-Objekt in `structuredContent` und als eingerückten JSON-Text in `content[0].text`. Ist ein Ergebnis kein Objekt, steht es in `structuredContent.result`. Bei `isError: true` fehlt `structuredContent`, der Grund steht in `content[0].text`.

Nahbar veröffentlicht kein `outputSchema`. Ein Schema müsste für jedes Ergebnis gelten, auch bei leeren Feldern und künftigen Zusätzen, und das ist nicht für alle Tools abgesichert. `serverInfo.version` ist der feste Wert `0.1.0`. Die API kennt keine Build-Version, die sie dort eintragen könnte.

### Claude Code

```bash
claude mcp add --transport http nahbar https://nahbar.58lab.org/mcp \
  --header "Authorization: Bearer <SCHLÜSSEL>"
claude mcp list
```

`claude mcp list` zeigt `nahbar` mit dem Verbindungsstatus.

### Claude Desktop

Claude Desktop erreicht den Server über den Adapter `mcp-remote`. Node.js muss installiert sein. Datei bearbeiten, auf macOS `~/Library/Application Support/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "nahbar": {
      "command": "npx",
      "args": [
        "-y",
        "mcp-remote",
        "https://nahbar.58lab.org/mcp",
        "--header",
        "Authorization:${AUTH_HEADER}"
      ],
      "env": {
        "AUTH_HEADER": "Bearer <SCHLÜSSEL>"
      }
    }
  }
}
```

`Authorization:${AUTH_HEADER}` ohne Leerzeichen nach dem Doppelpunkt ist der dokumentierte Workaround für Windows. Das Leerzeichen steckt im Wert von `AUTH_HEADER`.

Der Schlüssel steht im Klartext in dieser Datei. Lege sie nicht in ein geteiltes Verzeichnis und nicht ins Repository. Claude Desktop danach neu starten.

### ChatGPT

ChatGPT kann sich heute nicht gegen diesen Server anmelden. Die Connectors im Developer Mode bieten laut Dokumentation OAuth, keine Authentifizierung oder eine Mischform. Einen statischen Bearer-Schlüssel gibt es dort nicht. Ohne Authentifizierung lehnt Nahbar mit 401 ab. Die Option bringt also nichts.

### Andere MCP-Clients

Jeder Client, der bei Streamable HTTP einen eigenen `Authorization`-Header senden kann, funktioniert.

### Verbindung per curl prüfen

```bash
curl -X POST https://nahbar.58lab.org/mcp \
  -H "Authorization: Bearer <SCHLÜSSEL>" -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}'

curl -X POST https://nahbar.58lab.org/mcp \
  -H "Authorization: Bearer <SCHLÜSSEL>" -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"whoami","arguments":{}}}'
```

`whoami` liefert Benutzer-ID, ID der Mitarbeiter:in (falls zugeordnet), Name, Rolle, Mandant und Team des Schlüssel-Besitzers.

### Quellen

- [Claude Code, MCP](https://code.claude.com/docs/en/mcp)
- [mcp-remote](https://github.com/geelen/mcp-remote)
- [OpenAI, Developer Mode](https://developers.openai.com/api/docs/guides/developer-mode)

## 4. Rate-Limit

Das Limit gilt nur für Anfragen an `/mcp`, die ein `nk_`-Schlüssel authentifiziert.

- Anfragen mit JWT und alle Anfragen an `/api/v1` sind nicht begrenzt. API-Schlüssel funktionieren an `/api/v1` gar nicht und liefern dort 401.
- Pro Schlüssel gibt es einen Token-Bucket im Arbeitsspeicher der API.
- `API_KEY_RATE_LIMIT_PER_MINUTE` setzt das Limit. Standard 60. Der Wert ist auch die Burst-Größe, ein leerer Bucket füllt sich in einer Minute wieder. `0` schaltet das Limit ab.
- Der Zähler gilt je Schlüssel und je API-Prozess. Ein Neustart setzt ihn zurück.

Bei Überschreitung antwortet die API mit HTTP 429, dem Body `{"error":"rate limit exceeded"}` und dem Header `Retry-After` in Sekunden.

## 5. IP-Allow-List

Ein Schlüssel kann auf Adressen beschränkt werden.

- Feld `allowedCidrs`, ein JSON-Array in `POST /api/v1/api-keys`. In der App heißt das Feld `Erlaubte IP-Adressen`.
- Einträge sind CIDR-Netze oder einzelne Adressen. Eine einzelne Adresse wird zu `/32` bzw. `/128`.
- Ein ungültiger Eintrag ergibt 400.
- Leer heißt: jede Adresse.
- Die Liste lässt sich nur beim Erzeugen setzen. Zum Ändern einen neuen Schlüssel erzeugen und den alten widerrufen.

Eine nicht erlaubte Adresse bekommt 403 mit `{"error":"address not allowed for this API key"}`. Die Prüfung läuft vor dem Rate-Limit, ein Fremder kann also das Kontingent nicht aufbrauchen. Nahbar protokolliert jede Ablehnung serverseitig mit Schlüssel-ID und Adresse, nie mit dem Schlüssel.

### Welche Adresse geprüft wird

- Standard ist die Adresse der TCP-Verbindung.
- Mit `CLIENT_IP_HEADER`, z. B. `X-Real-IP`, zählt der letzte Eintrag dieses Headers. Setze die Variable nur, wenn der Reverse-Proxy den Header selbst überschreibt. Sonst kann ein Client die Adresse fälschen.
- Fehlt der Header trotz `CLIENT_IP_HEADER` oder enthält er keine gültige Adresse, ist die Adresse unbekannt. Schlüssel mit Allow-List bekommen dann 403, Schlüssel ohne Allow-List funktionieren weiter. Ein neuer Schlüssel behebt das nicht: Prüfe zuerst, ob der Proxy den Header setzt (siehe [Hive](#hive)), und rotiere erst danach Schlüssel.
- Hinter einem Proxy ohne `CLIENT_IP_HEADER` erscheinen alle Clients mit der Adresse des Proxys.

### Hive

`deploy/hive/docker-compose.yml` setzt `CLIENT_IP_HEADER=X-Real-IP`. nginx (`deploy/hive/nginx.conf`) überschreibt `X-Real-IP` bei jeder Anfrage mit der Client-Adresse. Welche Adresse das ist, hängt von `TRUSTED_PROXY_CIDR` ab.

- Nur der Peer in `TRUSTED_PROXY_CIDR` darf die Client-Adresse über `X-Forwarded-For` setzen. Das ist die Adresse, mit der Pangolin (newt) nginx erreicht. Trage eine einzelne Adresse oder das kleinste Netz ein, das nur den Proxy enthält.
- Jeder andere Peer zählt mit seiner TCP-Adresse, auch ein LAN-Host, der Port `8088` direkt anspricht. Er kann die Adresse nicht über `X-Forwarded-For` fälschen.
- Der Standard `127.0.0.1/32` vertraut niemandem. Dann sieht die API die Adresse des Proxys, und ein Schlüssel mit Allow-List funktioniert über Pangolin nur, wenn diese Adresse erlaubt ist. Setze `TRUSTED_PROXY_CIDR` in der `.env`, bevor du Allow-Lists nutzt.
- Trage nie das ganze LAN (`192.168.0.0/16` o. ä.) ein. Jeder Host darin könnte sonst eine erlaubte Adresse vortäuschen.
- `WEB_BIND_ADDRESS` (Standard `0.0.0.0`) legt fest, auf welcher Schnittstelle Port `8088` lauscht. Läuft der Proxy auf Hive selbst, kann `127.0.0.1` den Port vom LAN abschirmen.

Pangolin muss dem Header `X-Forwarded-For` die Adresse des Aufrufers anhängen. Das ist auf der laufenden Instanz nicht geprüft. Teste einmal, bevor du dich auf die Liste verlässt:

1. Schlüssel mit `allowedCidrs` auf eine Adresse erzeugen, die du kontrollierst.
2. Von einer anderen Adresse über die öffentliche URL `tools/call` mit `whoami` senden. Erwartet: 403.
3. Von einem LAN-Host direkt `http://<hive>:8088/mcp` mit `-H "X-Forwarded-For: <erlaubte Adresse>"` aufrufen. Erwartet: 403. Antwortet der Server mit 200, ist `TRUSTED_PROXY_CIDR` zu weit gefasst.
4. Von der erlaubten Adresse über die öffentliche URL dasselbe senden. Erwartet: 200.

`deploy/hive/test/nginx-trust.sh` prüft das nginx-Verhalten gegen einen echten nginx-Container und läuft in der CI.

## 6. LLM-Modus des Assistenten

Ohne Konfiguration beantwortet ein Schlüsselwort-Router die Fragen im Chat. Mit LLM-Modus entscheidet ein Sprachmodell, welche Tools laufen.

Der Modus betrifft nur `POST /api/v1/assistant/chat` und `POST /api/v1/assistant/confirm`, also den Chat in der App. `/mcp` bleibt unverändert.

### Einrichten

| Variable                 | Bedeutung                                                                                             |
| ------------------------ | ----------------------------------------------------------------------------------------------------- |
| `ASSISTANT_LLM_BASE_URL` | Basis-URL einer OpenAI-kompatiblen API, z. B. `https://host/v1`. Nahbar hängt `/chat/completions` an. |
| `ASSISTANT_LLM_MODEL`    | Modellname.                                                                                           |
| `ASSISTANT_LLM_API_KEY`  | Optional. Wird als `Bearer` gesendet.                                                                 |

Der Modus ist nur aktiv, wenn `ASSISTANT_LLM_BASE_URL` und `ASSISTANT_LLM_MODEL` beide gesetzt sind.

Auf Hive die drei Variablen in die `.env` neben `docker-compose.yml` eintragen und die API neu starten:

```bash
docker compose up -d api
```

Die Antwort des Chats enthält das Feld `mode`. Es ist `llm` oder `rules`. `GET /api/v1/assistant/capabilities` liefert `mode` und die Tools der eigenen Rolle, ohne eine Nachricht zu senden. Die App zeigt damit vor dem ersten Chat, ob ein Sprachmodell eingerichtet ist.

### Verhalten

- Das Modell sieht nur die Tools der Rolle des Benutzers.
- Lesende Tools führt der Server direkt aus. Schreibende Tools führt das Modell nie selbst aus, siehe [Bestätigung](#schreibende-tools-brauchen-eine-bestätigung).
- Höchstens 5 Modellrunden pro Nachricht, höchstens 4 Tool-Aufrufe pro Runde. Weitere Aufrufe werden nicht ausgeführt und mit einem Fehler beantwortet.
- Das Modell bekommt Tool-Ergebnisse auf höchstens 8000 Bytes gekürzt.
- Vom Verlauf gehen die letzten 10 Nachrichten mit Rolle `user` oder `assistant` an das Modell. System-Nachrichten vom Client werden verworfen.
- Gesamtzeitlimit 20 Sekunden.
- Jeder Tool-Aufruf läuft durch dieselbe Rollenprüfung und schreibt dieselben `audit_log`-Einträge wie sonst, `assistant.tool` und `assistant.tool.error`.

Bei einem Fehler der LLM-Anfrage gilt:

- Lief noch kein Tool, antwortet der Schlüsselwort-Router, `mode` ist `rules`.
- Liefen schon Tools, sagt die Antwort, dass das Modell ausgefallen ist, und listet die ausgeführten Aktionen. Es gibt keinen zweiten Versuch.

### Schreibende Tools brauchen eine Bestätigung

`approve_absence`, `reject_absence`, `cancel_absence`, `request_absence`, `approve_travel_statement`, `reject_travel_statement`, `submit_travel_statement`, `plan_visit`, `create_client`, `issue_invoice`, `mark_invoice_paid`, `reschedule_visit` und `substitute_visit` ändern Daten. Ruft das Modell eines davon auf, führt der Server nichts aus. Er speichert den Aufruf als ausstehende Aktion und meldet dem Modell, dass sie auf den Benutzer wartet.

1. Die Chat-Antwort enthält `pendingActions`, je Eintrag `id`, `tool`, `arguments` und `expiresAt`. Die App zeigt jede Aktion als Karte mit `Bestätigen` und `Verwerfen`.
2. `Bestätigen` ruft `POST /api/v1/assistant/confirm` mit `{"id":"…"}` auf. Der Server führt die Aktion mit den Rechten des Benutzers aus (Rollenprüfung, Audit-Trail) und antwortet mit `reply` und `toolCall`.
3. Die ID gilt zehn Minuten, nur für den Benutzer und Mandanten, in dessen Chat sie entstanden ist, und genau einmal. Ein zweiter Aufruf, eine fremde oder abgelaufene ID ergeben 404, eine ungültige ID 400. Auch eine fehlgeschlagene Aktion verbraucht die ID.
4. Pro Chat-Anfrage merkt der Server höchstens 5 Aktionen vor.

Die Karte zeigt die Argumente des Modells. Prüfe sie, bevor du bestätigst: Das Modell kann sie aus Tool-Ergebnissen übernommen haben, in denen auch Text von Kollegen steht, etwa ein Kundenname. Die Tools zum Genehmigen, Ablehnen, Stornieren und Einreichen verlangen eine ID oder den Namen der Mitarbeiter:in und ändern nie einen beliebigen Datensatz. Passt ein Name auf mehrere Datensätze, schlägt der Aufruf fehl, siehe [Name oder ID](#name-oder-id).

Der Schlüsselwort-Router (`mode` = `rules`) braucht keine Bestätigung. Dort löst nur dein eigener Satz, etwa „Genehmige den Urlaub von Sabine Vogt“, die Aktion aus.

Jede Chat-Anfrage hält eine Datenbank-Transaktion offen, solange das Modell antwortet, bis zu 20 Sekunden. Wähle einen Anbieter mit niedriger Latenz.

### Risiken

**Manipulierte Vorschläge.** Das Modell liest Tool-Ergebnisse, und diese enthalten Namen und Texte, die andere Benutzer des Mandanten setzen können. Schreibende Aktionen laufen deshalb erst nach deiner Bestätigung. Bestätige nur, was du so verlangt hast, und prüfe das [Audit-Log](#8-audit-und-fehlerbehebung) regelmäßig.

**Datenschutz.** Tool-Ergebnisse gehen an den konfigurierten Endpunkt. Dazu zählen Kundennamen, Budgets und Rechnungen. Bei Gesundheits- und Sozialdaten brauchst du einen Anbieter in der EU mit Auftragsverarbeitungsvertrag oder einen lokalen OpenAI-kompatiblen Server. Name und Mandant des Benutzers stehen nicht im System-Prompt, nur die Rolle.

## 7. Rollen und Tools

Quelle ist `allTools()` in `apps/api/internal/api/tools.go`. Die lesenden Tools für Zeiträume, Abrechnungen, Abwesenheiten und Kunden stehen in `tools_read.go`.

| Tool                       | Zweck                                                       | Rollen                               |
| -------------------------- | ----------------------------------------------------------- | ------------------------------------ |
| `whoami`                   | Rolle, Mandant und Team des Benutzers                       | alle, auch `client`                  |
| `dashboard_summary`        | Kennzahlen, Rechnungen, Anträge, Budgetwarnungen            | `office`, `pdl`, `teamlead`          |
| `list_clients`             | Aktive Kunden mit Pflegegrad, Budget, Verbrauch             | `office`, `pdl`, `teamlead`          |
| `budget_warnings`          | Kunden ab 80 Prozent Budgetverbrauch                        | `office`, `pdl`, `teamlead`          |
| `list_today_visits`        | Heutige Einsätze, `field` nur eigene                        | `office`, `pdl`, `teamlead`, `field` |
| `list_visits`              | Einsätze eines Zeitraums (höchstens 31 Tage)                | `office`, `pdl`, `teamlead`, `field` |
| `list_travel_statements`   | Fahrtkostenabrechnungen mit ID, nach Monat, Status          | `office`, `pdl`, `teamlead`, `field` |
| `list_absences`            | Abwesenheiten aller Status, nach Zeitraum, Person           | `office`, `pdl`, `teamlead`, `field` |
| `absence_balance`          | Urlaubskonto: Anspruch, Übertrag, Resturlaub                | `office`, `pdl`, `teamlead`, `field` |
| `list_my_invoices`         | Eigene Rechnungen ohne Entwürfe                             | `client`                             |
| `list_my_visits`           | Eigene veröffentlichte Einsätze                             | `client`                             |
| `list_pending_absences`    | Offene Urlaubs- und Abwesenheitsanträge                     | `office`, `pdl`, `teamlead`          |
| `approve_absence`          | Urlaubsantrag genehmigen, schreibend, Name oder ID          | `office`, `pdl`, `teamlead`          |
| `reject_absence`           | Offenen Antrag ablehnen, optional mit Grund, schreibend     | `office`, `pdl`, `teamlead`          |
| `request_absence`          | Urlaub, Krankheit oder Sonstiges beantragen, schreibend     | `office`, `pdl`, `teamlead`, `field` |
| `cancel_absence`           | Antrag zurückziehen oder Abwesenheit stornieren, schreibend | `office`, `pdl`, `teamlead`, `field` |
| `list_open_invoices`       | Offene Rechnungen mit Fälligkeit                            | `office`, `pdl`                      |
| `list_draft_invoices`      | Rechnungsentwürfe mit ID, Kunde, Zeitraum, Betrag           | `office`, `pdl`                      |
| `issue_invoice`            | Rechnungsentwurf ausstellen, schreibend                     | `office`, `pdl`                      |
| `mark_invoice_paid`        | Rechnung als bezahlt markieren, schreibend                  | `office`, `pdl`                      |
| `reschedule_visit`         | Einsatz verschieben, schreibend                             | `office`, `pdl`, `teamlead`          |
| `substitute_visit`         | Einsatz an Vertretung übergeben, schreibend, Name oder ID   | `office`, `pdl`, `teamlead`          |
| `list_trips`               | Fahrtkosten eines Monats, Standard laufender Monat          | `office`, `pdl`, `teamlead`          |
| `approve_travel_statement` | Monatsabrechnung Fahrtkosten genehmigen, schreibend         | `office`, `pdl`, `teamlead`          |
| `reject_travel_statement`  | Monatsabrechnung mit Grund ablehnen, schreibend             | `office`, `pdl`, `teamlead`          |
| `submit_travel_statement`  | Entwurf oder abgelehnte Abrechnung einreichen, schreibend   | `office`, `pdl`, `teamlead`, `field` |
| `plan_visit`               | Wiederkehrenden Einsatz planen, schreibend                  | `office`, `pdl`, `teamlead`          |
| `create_client`            | Kunden anlegen, schreibend                                  | `office`, `pdl`                      |
| `list_changes`             | Änderungsprotokoll: Vorgänge mit ihren Datenänderungen      | `office`, `pdl`                      |
| `entity_history`           | Versionen eines Datensatzes                                 | `office`, `pdl`                      |
| `entity_version`           | Zustand einer Version, mit `compare` die Unterschiede       | `office`, `pdl`                      |

Im LLM-Modus laufen die dreizehn schreibenden Tools nur nach Bestätigung. Über MCP laufen sie direkt. Der Schlüsselwort-Router ruft von ihnen nur `approve_absence` auf.

`teamlead` arbeitet in allen Tools wie in der REST-API nur mit Mitarbeitenden des eigenen Teams: `list_pending_absences`, `list_trips`, `list_today_visits`, `list_visits`, `list_travel_statements`, `list_absences`, `absence_balance` und die Mitarbeiter-, Antrags- und Stundenzahlen in `dashboard_summary` zeigen nur das eigene Team. `approve_absence`, `reject_absence`, `cancel_absence`, `approve_travel_statement`, `reject_travel_statement`, `submit_travel_statement`, `plan_visit` und `substitute_visit` finden Mitarbeitende anderer Teams nicht und melden einen Fehler, und `request_absence` legt für sie nichts an. `field` erreicht mit `cancel_absence` und `submit_travel_statement` nur die eigenen Datensätze, und `request_absence` beantragt immer für die eigene Mitarbeiter:in, auch wenn `employeeId` oder `employeeName` eine andere nennen. `reschedule_visit` und `substitute_visit` verweigern Einsätze eines anderen Teams. Das gilt auch beim Bestätigen im LLM-Modus. Kunden, Budgets und Rechnungen sind wie in der REST-API mandantenweit sichtbar. `list_today_visits`, `list_visits`, `list_travel_statements` und `absence_balance` verweigern `field`-Benutzern ohne Mitarbeiterzuordnung die Antwort, `list_my_invoices` und `list_my_visits` Kundenbenutzern ohne Kundenzuordnung.

### Name oder ID

Die schreibenden Tools nehmen Personen und Datensätze wahlweise per Name oder per ID entgegen. Im Eingabe-Schema sind alle diese Felder optional, denn Claude und OpenAI lehnen Schemas mit `anyOf`, `oneOf` oder `allOf` auf oberster Ebene ab. Die Beschreibungen sagen „Name oder ID angeben“. Fehlt jede Angabe, antwortet das Tool mit `isError: true` und nennt die Felder, etwa `employeeId oder employeeName ist erforderlich`.

| Tool                       | Angaben                                                                                                                                              |
| -------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| `approve_absence`          | `absenceId`, `employeeId` oder `employeeName`                                                                                                        |
| `reject_absence`           | `absenceId`, `employeeId` oder `employeeName`, optional `reason`                                                                                     |
| `cancel_absence`           | `absenceId`, `employeeId`, `employeeName` oder `startDate` (`YYYY-MM-DD`)                                                                            |
| `request_absence`          | Pflicht: `type` (`vacation`, `sick`, `other`), `from`, `to`. Optional `note`, für `office`, `pdl`, `teamlead` auch `employeeId` oder `employeeName`. |
| `approve_travel_statement` | `statementId`, `employeeId` oder `employeeName`                                                                                                      |
| `reject_travel_statement`  | `statementId`, `employeeId` oder `employeeName`, Pflicht: `reason`                                                                                   |
| `submit_travel_statement`  | `statementId`, `employeeId`, `employeeName` oder `month` (`YYYY-MM`)                                                                                 |
| `plan_visit`               | Kunde: `clientId` oder `clientName`. Mitarbeiter:in: `employeeId` oder `employeeName`.                                                               |
| `substitute_visit`         | Einsatz: `visitId`. Vertretung: `employeeId` oder `employeeName`.                                                                                    |
| `create_client`            | Optional `payerId` oder `payerName`.                                                                                                                 |

Namen werden ohne Beachtung der Groß- und Kleinschreibung als Teilstring gesucht. Passt ein Name auf mehrere Datensätze, ändert das Tool nichts. Es antwortet mit `isError: true` und listet die Kandidaten mit IDs, etwa:

```text
Mitarbeiter:in ist nicht eindeutig. Bitte mit employeeId erneut aufrufen:
- Erika Muster (Team A), employeeId: 6f1c…
- Erika Mustermann (Team A), employeeId: 9a02…
```

Ein Name, der genau einen Datensatz vollständig trifft, gilt als eindeutig, auch wenn ein längerer Name ihn enthält. Mehrere offene Anträge derselben Person sind ebenfalls mehrdeutig; dann nennt die Liste die `absenceId` je Antrag. Bei `create_client` bricht ein unbekannter oder mehrdeutiger Kostenträger den Aufruf ab, statt den Kunden ohne Kostenträger anzulegen.

Eine ID unterliegt denselben Grenzen wie ein Name. Für `teamlead` bleiben Mitarbeitende und Anträge eines anderen Teams unauffindbar, auch mit ID, und die Kandidatenliste zeigt nur das eigene Team.

### Abwesenheiten und Fahrtkostenabrechnungen

`reject_absence`, `request_absence`, `cancel_absence`, `reject_travel_statement` und `submit_travel_statement` führen denselben Programmcode aus wie die REST-Aktionen `POST /absences`, `/absences/{id}/reject`, `/absences/{id}/cancel`, `/travel-statements/{id}/reject` und `/travel-statements/{id}/submit`. Prüfungen, Statuswechsel, Urlaubssaldo und Audit-Einträge (`create`, `reject`, `cancel`, `submit`, Entität `absence` bzw. `travel_statement`) sind identisch, zusätzlich zum Eintrag `assistant.tool`. Ein Statuswechsel, den die REST-API mit `409` verweigert, etwa das Ablehnen eines schon genehmigten Antrags, kommt als `isError: true` zurück.

Wiederholt ein Client den Aufruf, ändert sich nichts mehr: Das Ablehnen, Stornieren und Einreichen scheitert am Status, und ein zweites `request_absence` scheitert an der Überschneidungsprüfung. Die MCP-Annotation `idempotentHint` ist trotzdem nur für `request_absence` `false`, denn das Tool legt einen neuen Datensatz an.

Ohne ID suchen die Tools nur unter den Datensätzen im passenden Status, etwa `reject_absence` unter offenen Anträgen und `cancel_absence` unter noch nicht beendeten, offenen oder genehmigten Abwesenheiten. Die IDs liefern `list_pending_absences`, `list_absences` und `list_travel_statements`.

### Rechnungen und Einsätze

`issue_invoice`, `mark_invoice_paid`, `reschedule_visit` und `substitute_visit` führen dieselbe Aktion aus wie die REST-Routen `POST /invoices/{id}/issue`, `POST /invoices/{id}/pay`, `PUT /visits/{id}/reschedule` und `POST /visits/{id}/substitute`. Prüfungen, Wirkung und `audit_log`-Einträge (`issue`, `pay`, `reschedule`, `substitute`) sind identisch. Zusätzlich schreibt der Tool-Aufruf wie jeder andere `assistant.tool`.

- `issue_invoice` (`invoiceId`) stellt einen Entwurf aus und vergibt die Rechnungsnummer. Danach ist die Rechnung unveränderlich. Die ID steht in `list_draft_invoices`. Der Aufruf bricht ab, wenn die Rechnung keine Positionen hat, die Bankverbindung oder die Versichertennummer fehlt oder die Rechnung nicht im Entwurf ist. Drei Rückfragen verlangen eine ausdrückliche Bestätigung als Argument, wie die REST-Route: `confirmUnsigned` für Einsätze ohne Unterschrift, `confirmAssignment`, wenn die Abtretungserklärung den Rechnungszeitraum nicht abdeckt, und `overrideBudget` mit `overrideReason`, wenn die Rechnung das Budget übersteigt. Die Fehlermeldung nennt das Argument. Der Aufrufer setzt es erst, nachdem die Nutzer:in die Rückfrage bestätigt hat. Die Überschreibung steht im Audit-Eintrag.
- `mark_invoice_paid` (`invoiceId`, optional `paidOn` als `YYYY-MM-DD`, sonst heute) setzt eine ausgestellte Rechnung auf bezahlt. Eine bezahlte Rechnung bleibt unverändert, ein Entwurf wird abgelehnt.
- `reschedule_visit` (`visitId`, `date`, `startTime`, `endTime`) verschiebt einen geplanten Einsatz innerhalb der Woche seiner Serie. Überschneidungen und genehmigte Abwesenheiten brechen ab. Weiche Konflikte wie ein offener Antrag, eine fehlende Qualifikation oder zu viele Wochenstunden stehen im Ergebnisfeld `warnings`. Ein veröffentlichter Einsatz gilt danach als geändert.
- `substitute_visit` (`visitId` und `employeeId` oder `employeeName`) übergibt einen geplanten Einsatz an eine aktive Mitarbeiter:in. Die Konfliktregeln sind dieselben wie beim Verschieben. Die ersetzte Mitarbeiter:in bleibt als Original am Einsatz vermerkt.

Alle vier gelten als idempotent: Ein zweiter Aufruf mit denselben Argumenten ändert nichts mehr, er wird abgelehnt oder hat keine Wirkung.

Die Einsatz-ID für `reschedule_visit` und `substitute_visit` liefern `list_today_visits` und `list_visits`. Mit `list_visits` findest du sie auch für Einsätze anderer Tage, ohne vorher in der App nachzusehen.

Die lesenden Tools liefern die IDs für den nächsten Aufruf mit: `id` bei `list_clients`, `budget_warnings`, `list_open_invoices` und `list_draft_invoices` (bei den Rechnungen zusätzlich `clientId`), `id`, `clientId` und `employeeId` bei `list_today_visits` und `list_visits`, `employeeId` neben `id` bei `list_pending_absences`, `list_absences` und `list_travel_statements`, `userId` und `employeeId` bei `whoami`. Die `id` aus `list_travel_statements` ist die `statementId` für `approve_travel_statement`.

### Zeiträume und Filter der lesenden Tools

| Tool                     | Eingaben                                                                                                           |
| ------------------------ | ------------------------------------------------------------------------------------------------------------------ |
| `list_visits`            | `from`, `to` (JJJJ-MM-TT, Standard heute, höchstens 31 Tage), `employeeId`/`employeeName`, `clientId`/`clientName` |
| `list_trips`             | `month` (JJJJ-MM, Standard laufender Monat)                                                                        |
| `list_travel_statements` | `month` (JJJJ-MM), `status` (`draft`, `submitted`, `approved`, `rejected`, `all`)                                  |
| `list_absences`          | `status` (`requested`, `approved`, `rejected`, `cancelled`, `all`), `from`, `to` (höchstens 366 Tage), Person      |
| `absence_balance`        | Person, `year` (Standard laufendes Jahr)                                                                           |
| `list_my_invoices`       | `status` (`issued`, `paid`, `cancelled`, `all`)                                                                    |
| `list_my_visits`         | `from`, `to` (ohne Angabe die nächsten 30 Tage, höchstens 31 Tage)                                                 |

Mit nur `from` listet `list_visits` einen einzelnen Tag, mit nur `to` bis zu diesem Tag. Bei `list_absences` zählt jede Abwesenheit, die den Zeitraum berührt. Ein ungültiges Datum, ein Ende vor dem Beginn, ein zu langer Zeitraum und ein unbekannter Status melden `isError: true`. Listen enden nach 200 Einträgen und setzen dann `truncated: true`; ein engerer Zeitraum oder Filter liefert den Rest.

`field` sieht in diesen Tools immer nur die eigenen Daten. Eine fremde `employeeId` ändert daran nichts. `teamlead` findet Mitarbeitende anderer Teams nicht, auch nicht per ID. `list_my_invoices` blendet Entwürfe aus, und `list_my_visits` zeigt nur veröffentlichte Einsätze des eigenen Kunden, die Betreuungskraft nur mit Vornamen.

Daraus folgt:

- `office` und `pdl` sehen 29 Tools: alle außer `list_my_invoices` und `list_my_visits`.
- `teamlead` sieht 21, ohne `list_open_invoices`, `list_draft_invoices`, `issue_invoice`, `mark_invoice_paid`, `create_client` und die drei Protokoll-Tools.
- `field` sieht 9: `whoami`, `list_today_visits`, `list_visits`, `list_travel_statements`, `list_absences`, `absence_balance`, `request_absence`, `cancel_absence` und `submit_travel_statement`.
- `client` sieht `whoami`, `list_my_invoices` und `list_my_visits`.

## 8. Audit und Fehlerbehebung

Jeder Tool-Aufruf, über MCP wie über den Chat, schreibt eine Zeile in `audit_log`. Erfolg: Aktion `assistant.tool`. Fehler: `assistant.tool.error`. Die Zeile enthält Benutzer, Rolle (Spalte `role`), Tool, Argumente (`before`) und Ergebnis oder Fehler (`after`). Bei einem Aufruf mit API-Schlüssel steht dessen ID in der Spalte `api_key_id`; bei einem Aufruf mit Benutzer-JWT, etwa im Chat, ist sie leer. Im LLM-Modus kommen zwei Aktionen hinzu: `assistant.propose` beim Vormerken (Entität `pending_action`) und `assistant.confirm` bei der Bestätigung. Ein Vorschlag ohne `assistant.confirm` wurde nie ausgeführt.

`api_key_id` verweist nicht per Fremdschlüssel auf die Schlüsseltabelle. Nach dem Widerruf eines Schlüssels nennt die Zeile ihn weiterhin. Das Anlegen und Widerrufen eines Schlüssels wird ebenfalls protokolliert, Aktion `create` bzw. `delete`, Entität `api_key`.

### Fehlercodes

| Antwort                | Ursache                                                                                                                                                      | Maßnahme                                                                                               |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ |
| HTTP 401               | Header fehlt, Schlüssel oder Token ungültig, abgelaufen oder widerrufen. Auch ein Schlüssel an `/api/v1`.                                                    | Header `Authorization: Bearer nk_…` prüfen, Schlüssel in der Liste suchen, ggf. neu erzeugen.          |
| HTTP 403               | Adresse des Clients steht nicht in `allowedCidrs`, oder die Adresse ist unbekannt, weil `CLIENT_IP_HEADER` fehlt oder ungültig ist.                          | Zuerst den Proxy-Header prüfen, dann erst Schlüssel rotieren. Siehe [IP-Allow-List](#5-ip-allow-list). |
| HTTP 404 bei `confirm` | ID unbekannt, abgelaufen, schon bestätigt oder von einem anderen Benutzer.                                                                                   | Die Anfrage im Chat neu stellen.                                                                       |
| HTTP 405               | `GET /mcp`. Der Server bietet keinen SSE-Stream.                                                                                                             | `POST` verwenden.                                                                                      |
| HTTP 429               | Rate-Limit überschritten.                                                                                                                                    | Den Header `Retry-After` abwarten oder `API_KEY_RATE_LIMIT_PER_MINUTE` erhöhen.                        |
| JSON-RPC `-32601`      | Unbekannte Methode.                                                                                                                                          | Nur `initialize`, `ping`, `tools/list`, `tools/call` verwenden.                                        |
| `result.isError: true` | Das Tool ist gescheitert, z. B. unbekannter Name, fehlende Rolle, kein passender Datensatz oder ein mehrdeutiger Name. Der Grund steht in `content[0].text`. | Tool-Name und Argumente prüfen. Bei einem mehrdeutigen Namen die ID aus der Kandidatenliste verwenden. |

Tool-Fehler kommen als HTTP 200 mit `isError: true` zurück, nicht als HTTP-Fehler.
