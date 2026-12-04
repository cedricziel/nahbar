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
- Auflisten darf jede Rolle, und zwar alle Schlüssel des Mandanten. Die Liste enthält Name, Erstellung, Ablauf und Adressen, nie den Schlüssel selbst. Das Feld `lastUsedAt` ist vorhanden, wird aber noch nicht gepflegt und bleibt leer.
- Ein Schlüssel erbt Mandant und Rolle des Benutzers, der ihn erzeugt hat. Wer als `pdl` einen Schlüssel erzeugt, gibt dem Client alle `pdl`-Rechte.

## 3. Clients verbinden

Stand Dezember 2026. Die Oberflächen der Clients ändern sich, prüfe bei Abweichungen die verlinkten Quellen.

Der Server spricht MCP über Streamable HTTP, protocolVersion `2025-06-18`.

- Er antwortet nur mit JSON. Server-Sent Events gibt es nicht. `GET /mcp` liefert 405.
- Anmeldung nur mit `Authorization: Bearer nk_…` oder mit einem Benutzer-JWT. OAuth wird nicht unterstützt.
- Unterstützte Methoden: `initialize`, `ping`, `tools/list`, `tools/call`.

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

`whoami` liefert Name, Rolle, Mandant und Team des Schlüssel-Besitzers.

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
- Hinter einem Proxy ohne `CLIENT_IP_HEADER` erscheinen alle Clients mit der Adresse des Proxys.

### Hive

`deploy/hive/docker-compose.yml` setzt `CLIENT_IP_HEADER=X-Real-IP`. `deploy/hive/nginx.conf` vertraut `X-Forwarded-For` nur von `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` und `100.64.0.0/10` und reicht den Client als `X-Real-IP` an die API weiter.

Diese Kette über Pangolin ist auf der laufenden Instanz nicht geprüft. Teste einmal, bevor du dich auf die Liste verlässt:

1. Schlüssel mit `allowedCidrs` auf eine Adresse erzeugen, die du kontrollierst.
2. Von einer anderen Adresse `tools/call` mit `whoami` senden. Erwartet: 403.
3. Von der erlaubten Adresse dasselbe senden. Erwartet: 200.

## 6. LLM-Modus des Assistenten

Ohne Konfiguration beantwortet ein Schlüsselwort-Router die Fragen im Chat. Mit LLM-Modus entscheidet ein Sprachmodell, welche Tools laufen.

Der Modus betrifft nur `POST /api/v1/assistant/chat`, also den Chat in der App. `/mcp` bleibt unverändert.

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

Die Antwort des Chats enthält das Feld `mode`. Es ist `llm` oder `rules`.

### Verhalten

- Das Modell sieht nur die Tools der Rolle des Benutzers.
- Höchstens 5 Modellrunden pro Nachricht, höchstens 4 Tool-Aufrufe pro Runde. Weitere Aufrufe werden nicht ausgeführt und mit einem Fehler beantwortet.
- Das Modell bekommt Tool-Ergebnisse auf höchstens 8000 Bytes gekürzt.
- Vom Verlauf gehen die letzten 10 Nachrichten mit Rolle `user` oder `assistant` an das Modell. System-Nachrichten vom Client werden verworfen.
- Gesamtzeitlimit 20 Sekunden.
- Jeder Tool-Aufruf läuft durch dieselbe Rollenprüfung und schreibt dieselben `audit_log`-Einträge wie sonst, `assistant.tool` und `assistant.tool.error`.

Bei einem Fehler der LLM-Anfrage gilt:

- Lief noch kein Tool, antwortet der Schlüsselwort-Router, `mode` ist `rules`.
- Liefen schon Tools, sagt die Antwort, dass das Modell ausgefallen ist, und listet die ausgeführten Aktionen. Es gibt keinen zweiten Versuch.

Jede Chat-Anfrage hält eine Datenbank-Transaktion offen, solange das Modell antwortet, bis zu 20 Sekunden. Wähle einen Anbieter mit niedriger Latenz.

### Risiken

**Schreibende Tools ohne Rückfrage.** `approve_absence`, `approve_travel_statement`, `plan_visit` und `create_client` kann das Modell ohne Bestätigungsschritt auslösen. Der System-Prompt verlangt, nur auf ausdrücklichen Wunsch zu handeln. Ein Prompt garantiert das nicht. Nimm ein Modell und einen Anbieter, denen du vertraust, und prüfe das [Audit-Log](#8-audit-und-fehlerbehebung) regelmäßig.

**Datenschutz.** Tool-Ergebnisse gehen an den konfigurierten Endpunkt. Dazu zählen Kundennamen, Budgets und Rechnungen. Bei Gesundheits- und Sozialdaten brauchst du einen Anbieter in der EU mit Auftragsverarbeitungsvertrag oder einen lokalen OpenAI-kompatiblen Server. Name und Mandant des Benutzers stehen nicht im System-Prompt, nur die Rolle.

## 7. Rollen und Tools

Quelle ist `allTools()` in `apps/api/internal/api/tools.go`.

| Tool                       | Zweck                                               | Rollen                               |
| -------------------------- | --------------------------------------------------- | ------------------------------------ |
| `whoami`                   | Rolle, Mandant und Team des Benutzers               | alle, auch `client`                  |
| `dashboard_summary`        | Kennzahlen, Rechnungen, Anträge, Budgetwarnungen    | `office`, `pdl`, `teamlead`          |
| `list_clients`             | Aktive Kunden mit Pflegegrad, Budget, Verbrauch     | `office`, `pdl`, `teamlead`          |
| `budget_warnings`          | Kunden ab 80 Prozent Budgetverbrauch                | `office`, `pdl`, `teamlead`          |
| `list_today_visits`        | Heutige Einsätze, `field` nur eigene                | `office`, `pdl`, `teamlead`, `field` |
| `list_pending_absences`    | Offene Urlaubs- und Abwesenheitsanträge             | `office`, `pdl`, `teamlead`          |
| `approve_absence`          | Urlaubsantrag genehmigen, schreibend                | `office`, `pdl`, `teamlead`          |
| `list_open_invoices`       | Offene Rechnungen mit Fälligkeit                    | `office`, `pdl`                      |
| `list_trips`               | Fahrtkosten des laufenden Monats                    | `office`, `pdl`, `teamlead`          |
| `approve_travel_statement` | Monatsabrechnung Fahrtkosten genehmigen, schreibend | `office`, `pdl`, `teamlead`          |
| `plan_visit`               | Wiederkehrenden Einsatz planen, schreibend          | `office`, `pdl`, `teamlead`          |
| `create_client`            | Kunden anlegen, schreibend                          | `office`, `pdl`                      |

Daraus folgt:

- `office` und `pdl` sehen alle 12 Tools.
- `teamlead` sieht 10, ohne `list_open_invoices` und `create_client`.
- `field` sieht `whoami` und `list_today_visits`.
- `client` sieht nur `whoami`.

## 8. Audit und Fehlerbehebung

Jeder Tool-Aufruf, über MCP wie über den Chat, schreibt eine Zeile in `audit_log`. Erfolg: Aktion `assistant.tool`. Fehler: `assistant.tool.error`. Die Zeile enthält Benutzer, Tool, Argumente (`before`) und Ergebnis oder Fehler (`after`).

Bekannte Lücke: Die Zeile enthält nicht die ID des API-Schlüssels. Du siehst den Benutzer, dem der Schlüssel gehört, aber nicht, welcher seiner Schlüssel den Aufruf gemacht hat. Das Anlegen und Widerrufen eines Schlüssels wird ebenfalls protokolliert, Aktion `create` bzw. `delete`, Entität `api_key`.

### Fehlercodes

| Antwort                | Ursache                                                                                                                               | Maßnahme                                                                                      |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| HTTP 401               | Header fehlt, Schlüssel oder Token ungültig, abgelaufen oder widerrufen. Auch ein Schlüssel an `/api/v1`.                             | Header `Authorization: Bearer nk_…` prüfen, Schlüssel in der Liste suchen, ggf. neu erzeugen. |
| HTTP 403               | Adresse des Clients steht nicht in `allowedCidrs`.                                                                                    | Adresse prüfen, neuen Schlüssel erzeugen. Siehe [IP-Allow-List](#5-ip-allow-list).            |
| HTTP 405               | `GET /mcp`. Der Server bietet keinen SSE-Stream.                                                                                      | `POST` verwenden.                                                                             |
| HTTP 429               | Rate-Limit überschritten.                                                                                                             | Den Header `Retry-After` abwarten oder `API_KEY_RATE_LIMIT_PER_MINUTE` erhöhen.               |
| JSON-RPC `-32601`      | Unbekannte Methode.                                                                                                                   | Nur `initialize`, `ping`, `tools/list`, `tools/call` verwenden.                               |
| `result.isError: true` | Das Tool ist gescheitert, z. B. unbekannter Name, fehlende Rolle oder kein passender Datensatz. Der Grund steht in `content[0].text`. | Tool-Name und Argumente prüfen.                                                               |

Tool-Fehler kommen als HTTP 200 mit `isError: true` zurück, nicht als HTTP-Fehler.
