# Assistent und MCP-Zugang

Anleitung für Träger-Admins (Büro, PDL) und für die IT, die KI-Assistenten mit Nahbar verbindet.

Der MCP-Endpunkt `https://nahbar.58lab.org/mcp` ist erst erreichbar, sobald auf Hive deployt ist. Die Beispiele gelten ab dann.

## 1. Überblick

Nahbar hat zwei Wege, Werkzeuge (Tools) aufzurufen.

- **Eingebauter Assistent.** Chat in der App unter `Assistent`, API `POST /api/v1/assistant/chat`.
- **MCP-Endpunkt.** `POST /mcp`, für externe Assistenten wie Claude oder ChatGPT.

Externe Assistenten verbinden sich auf zwei Wegen:

- **API-Schlüssel.** Ein `nk_`-Schlüssel, den das Büro erzeugt und im Client einträgt. Siehe [API-Schlüssel](#2-api-schlüssel).
- **OAuth.** Neu. Die Nutzerin meldet sich im Browser bei Nahbar an und erlaubt der App den Zugriff. Nahbar ist dafür selbst der Autorisierungsserver. Siehe [OAuth](#4-oauth-apps-verbinden-und-trennen).

Beide Wege und der Chat nutzen dieselbe Tool-Registry in `apps/api/internal/api/tools.go`. Jeder Aufruf läuft mit den Rechten des Benutzers, dessen Anmeldung, Schlüssel oder OAuth-Verbindung verwendet wird. Ein Tool, das die Rolle nicht freigibt, taucht weder in `tools/list` auf noch lässt es sich aufrufen.

## 2. API-Schlüssel

Clients, die kein OAuth können oder sollen, melden sich mit einem API-Schlüssel an. Er beginnt mit `nk_`.

### Schlüssel in der App erzeugen

1. `Assistent` öffnen, in der Karte `MCP-Zugang` auf `API-Schlüssel verwalten` klicken.
2. Unter `Name des neuen Schlüssels` einen Namen eintragen, etwa `Claude Desktop Büro`.
3. Optional unter `Erlaubte IP-Adressen` Adressen oder Netze kommagetrennt eintragen, z. B. `203.0.113.0/24`. Leer heißt: jede Adresse. Siehe [IP-Allow-List](#6-ip-allow-list).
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
- Anmeldung mit `Authorization: Bearer nk_…` (API-Schlüssel), mit einem OAuth-Zugriffstoken (`nat_…`) oder mit einem Benutzer-JWT.
- Ohne gültiges Token antwortet `POST /mcp` mit 401 und einem `WWW-Authenticate`-Header, der auf die OAuth-Metadaten zeigt. So finden OAuth-Clients den Autorisierungsserver.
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

Die Schritte der Clients stammen aus der Dokumentation der Anbieter (siehe [Quellen](#quellen)), nicht aus einem Test gegen diesen Server.

### Claude Code

**Mit OAuth.** Ohne Header eintragen:

```bash
claude mcp add --transport http nahbar https://nahbar.58lab.org/mcp
```

Dann in einer Sitzung `/mcp` eingeben, `nahbar` wählen und die Anmeldung im Browser abschließen. Alternativ im Terminal `claude mcp login nahbar`. Mit `--no-browser` öffnet der Befehl keinen Browser. Schlägt die Weiterleitung auf `localhost` fehl, kannst du laut Dokumentation die Adresse aus der Browserzeile in die Eingabeaufforderung von Claude Code einfügen.

`claude mcp logout nahbar` löscht die Zugangsdaten lokal. Laut Dokumentation widerruft Claude Code die Token dabei nicht beim Server. Trenne die Verbindung zusätzlich in Nahbar, siehe [Verbundene Apps ansehen und trennen](#verbundene-apps-ansehen-und-trennen).

Nicht geprüft: Welche Weiterleitungsadresse Claude Code bei der Registrierung nennt. Nahbar bietet kein Client-ID-Metadatendokument und vergleicht die Adresse beim Anmelden exakt mit der registrierten, auch den Port. Schlägt die Anmeldung mit „Die Weiterleitungsadresse ist für diese Anwendung nicht registriert.“ fehl, siehe [Fehlerbehebung](#fehlercodes).

**Mit API-Schlüssel.**

```bash
claude mcp add --transport http nahbar https://nahbar.58lab.org/mcp \
  --header "Authorization: Bearer <SCHLÜSSEL>"
claude mcp list
```

`claude mcp list` zeigt `nahbar` mit dem Verbindungsstatus. Ein `Authorization`-Header in der Konfiguration schaltet die OAuth-Anmeldung für diesen Server ab.

### claude.ai (Web)

Eigene Connectoren richtest du im Claude-Konto ein. Der Server muss dafür aus dem Internet erreichbar sein, denn die Verbindung geht von Servern von Anthropic aus, nicht von deinem Rechner.

1. `Customize` > `Connectors` öffnen.
2. `Add` und dann `Add custom connector` wählen.
3. `https://nahbar.58lab.org/mcp` eintragen, `Continue` klicken.
4. Als Anmeldung OAuth wählen und mit der Client-Option dynamische Registrierung (DCR) fortfahren, dann `Add`.
5. `Connect` klicken und im Browser bei Nahbar anmelden.

Weitere Hinweise laut Dokumentation:

- Pläne Free, Pro, Max und Ultra: Free erlaubt einen eigenen Connector.
- Pläne Team und Enterprise: Ein Owner legt den Connector unter `Organization settings` > `Connectors` an (Typ `Web`). Mitglieder klicken danach unter `Customize` > `Connectors` auf `Connect`.
- Entfernen: im Menü (drei Punkte) des Connectors `Remove`, oder `Disconnect`, um nur abzumelden. Die Anmeldeeinstellungen lassen sich nicht ändern. Entferne den Connector und lege ihn neu an.
- Die Rückkehradresse ist laut Dokumentation `https://claude.ai/api/mcp/auth_callback`. Eine Variante mit `claude.com` ist nur aus Drittquellen belegt, nicht geprüft. Nahbar nimmt jede Adresse an, die der Client registriert.
- Nicht geprüft: Ob Claude beim Entfernen die Token bei Nahbar widerruft. Prüfe danach die Liste der [verbundenen Apps](#verbundene-apps-ansehen-und-trennen).

### Claude Desktop

**Mit OAuth.** Entfernte Connectoren legst du wie bei [claude.ai](#claudeai-web) im Claude-Konto an, unter `Customize` > `Connectors`. Sie laufen über Server von Anthropic und brauchen weder `mcp-remote` noch einen Header. Die Anmeldeseite öffnet sich im Browser.

**Mit API-Schlüssel.** Lokale Einträge in `claude_desktop_config.json` sind ein eigener Mechanismus und verbinden von deinem Rechner aus. Dort erreicht Claude Desktop den Server über den Adapter `mcp-remote`. Node.js muss installiert sein. Datei bearbeiten, auf macOS `~/Library/Application Support/Claude/claude_desktop_config.json`:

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

ChatGPT verbindet sich per OAuth. Einen statischen Bearer-Schlüssel gibt es dort nicht. Laut Dokumentation von OpenAI (Weboberfläche, nicht mobil):

1. `chatgpt.com/plugins` öffnen.
2. Auf das Plus klicken und `Add custom MCP server` wählen.
3. Einen Namen und optional eine Beschreibung eintragen.
4. Unter `Connection` die Adresse `https://nahbar.58lab.org/mcp` eintragen. Der Pfad `/mcp` gehört dazu.
5. Als Authentifizierung `OAuth` wählen.
6. `I understand and want to continue` ankreuzen.
7. `Create as a plugin` klicken und die gefundenen Tools prüfen.
8. Das Plugin installieren, einen neuen Chat starten und es mit `@` nennen. Beim ersten Mal erscheint die Anmeldeseite von Nahbar.

Den Developer Mode brauchst du dafür laut Dokumentation nicht mehr. Ändern sich die Tools, öffne die Detailseite des Plugins und wähle `Refresh`.

Einschränkungen laut Hilfeartikel von OpenAI, Stand der Recherche Dezember 2026:

- Volle MCP-Unterstützung haben nur Business- und Enterprise/Edu-Konten. Pro kann eigene MCP-Server nur lesend (read/fetch) nutzen. Die genaue Plan-Zuordnung ist nicht geprüft, Drittquellen widersprechen sich.
- Admins brauchen die Berechtigung `Create plugins with MCPs`.
- Trennen: unter `Settings` > `Plugins` die Verbindung lösen. Das teilt Nahbar laut Dokumentation nicht mit. Trenne die Verbindung zusätzlich in Nahbar. Wie sich der Eintrag des eigenen MCP-Servers löschen lässt, ist nicht dokumentiert.
- Nicht geprüft: Mit welchen Angaben ChatGPT sich registriert. Nahbar bietet nur `token_endpoint_auth_method: none`. Eine Microsoft-Dokumentation nennt für ChatGPT `client_secret_post`. Zeigt ChatGPT „Failed to resolve OAuth client“ oder `invalid_client`, siehe [Fehlerbehebung](#fehlercodes).

Die Plugin-Oberfläche hieß früher „Apps“ (`Settings` > `Apps` > `Create`). Ältere Anleitungen nennen diesen Weg.

### Andere MCP-Clients

Jeder Client, der bei Streamable HTTP einen eigenen `Authorization`-Header senden kann, funktioniert mit einem API-Schlüssel. Clients, die MCP-OAuth (Metadaten nach RFC 9728 und RFC 8414, dynamische Registrierung nach RFC 7591, PKCE) sprechen, verbinden sich ohne Schlüssel. Details unter [Unterstützte Angaben](#unterstützte-angaben).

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
- [Anthropic, Authentication for connectors](https://claude.com/docs/connectors/building/authentication)
- [Anthropic, Troubleshooting für Connectoren](https://claude.com/docs/connectors/building/troubleshooting)
- [Anthropic, Add an unlisted connector](https://claude.com/docs/connectors/custom/add-unlisted)
- [Anthropic, Getting started mit Connectoren](https://claude.com/docs/connectors/getting-started)
- [Claude-Hilfe, Custom Connectors mit Remote MCP](https://support.claude.com/en/articles/11175166-get-started-with-custom-connectors-using-remote-mcp)
- [OpenAI, Developer Mode (Guide)](https://developers.openai.com/api/docs/guides/developer-mode)
- [OpenAI, Apps SDK: Authentication](https://developers.openai.com/apps-sdk/build/auth)
- [OpenAI, Connect from ChatGPT](https://developers.openai.com/apps-sdk/deploy/connect-chatgpt)
- [OpenAI-Hilfe, Developer Mode, Apps und volle MCP-Connectors](https://help.openai.com/en/articles/12584461-developer-mode-apps-and-full-mcp-connectors-in-chatgpt-beta)
- [OpenAI-Hilfe, Connectors in ChatGPT](https://help.openai.com/en/articles/11487775-connectors-in-chatgpt)
- [MCP-Spezifikation 2025-06-18, Authorization](https://modelcontextprotocol.io/specification/2025-06-18/basic/authorization)
- Drittquellen, nicht offiziell: [Microsoft Learn, MCP Server for Enterprise](https://learn.microsoft.com/en-us/graph/mcp-server/get-started) (`client_secret_post` bei ChatGPT), [OpenAI Community, Fehler „Failed to resolve OAuth client“](https://community.openai.com/t/resolved-trouble-with-chatgpt-connector-oauth-detailed/1359112) (Reverse-Proxy).

## 4. OAuth: Apps verbinden und trennen

Nahbar ist sein eigener OAuth-Autorisierungsserver für `/mcp`. Ein Client findet ihn über die Metadaten, registriert sich selbst (dynamische Client-Registrierung) und öffnet eine Anmeldeseite von Nahbar im Browser. Niemand muss einen Schlüssel erzeugen oder kopieren.

### Was die Nutzerin sieht

1. **Anmeldeseite** „Bei Nahbar anmelden“. Sie nennt den Namen der App und den Host, an den der Browser danach zurückkehrt, mit dem Hinweis, dass der Name nicht geprüft ist. E-Mail-Adresse und Passwort wie in der App, mit denselben Regeln und derselben Sperre nach zu vielen Fehlversuchen (`LOGIN_MAX_FAILURES`). Nahbar nutzt keine bestehende Sitzung aus der App: Jede Verbindung verlangt die Anmeldung neu.
2. **Einwilligungsseite** „Zugriff auf Nahbar erlauben?“. Sie zeigt:
   - den Namen der App, markiert als von der App selbst angegeben und nicht geprüft,
   - den Host, an den der Browser danach zurückkehrt,
   - deine Rolle und den Mandanten,
   - den Hinweis, dass die App alles kann, was die Werkzeuge für deine Rolle erlauben, auch Daten ändern, und personenbezogene Daten des Mandanten sieht.
3. **Entscheidung.** `Zugriff erlauben` legt die Verbindung an und leitet zur App zurück. `Abbrechen` leitet mit `access_denied` zurück und legt nichts an.

Zwischen Anmeldung und Klick dürfen höchstens fünf Minuten liegen, sonst beginnt der Ablauf von vorn.

Jeder kann eine App unter jedem Namen registrieren. Vertraue dem Host, nicht dem Namen, und prüfe ihn Zeichen für Zeichen: Ein Host kann einem echten zum Verwechseln ähneln, etwa `chаtgpt.com` mit kyrillischem „а“. Nahbar zeigt solche Hosts deshalb in Punycode an (`xn--chtgpt-4nf.com`). Alles, was mit `xn--` beginnt, ist nicht der erwartete Host der genannten Anbieter. Brich dann ab. Laut Dokumentation der Anbieter erwartest du bei ChatGPT `chatgpt.com`, bei claude.ai und Claude Desktop `claude.ai` und bei Claude Code `localhost` oder `127.0.0.1`. Brich bei einem anderen Host ab.

### Was die App bekommt

- Ein Zugriffstoken (`nat_…`), eine Stunde gültig.
- Ein Refresh-Token (`nrt_…`), 30 Tage gültig ab Ausgabe. Bei jedem Refresh gibt Nahbar ein neues Zugriffs- und ein neues Refresh-Token aus und verbraucht das alte. Die 30 Tage beginnen also bei jedem Refresh neu, enden aber spätestens 90 Tage nach der Einwilligung. Kein Token überdauert diese Grenze, auch wenn die App ständig erneuert. Danach antwortet Nahbar beim Refresh mit `invalid_grant`, und die Nutzerin muss die App neu verbinden. Eine App, die 30 Tage nicht aktiv war, muss ebenfalls neu verbunden werden.
- Hat sich die App ohne `refresh_token` unter `grant_types` registriert, bekommt sie kein Refresh-Token und muss nach einer Stunde neu verbunden werden.
- Die Token gelten nur an `/mcp`. Eine App kann nie `/api/v1` aufrufen, dort antwortet die API mit 401.
- Die Token sind an Benutzer, Mandant, Client und die Zielgruppe `<PUBLIC_BASE_URL>/mcp` gebunden.
- Die App hat immer die vollen Rechte deiner Rolle, und zwar die aktuelle: Nahbar liest die Rolle bei jeder Anfrage aus der Datenbank. Ein Rollenwechsel wirkt sofort, ohne neues Token. `tools/list` zeigt dann die Werkzeuge der neuen Rolle.
- Die Scopes `mcp` und `offline_access` stehen in den Metadaten. Der Scope schränkt nichts ein, auch wenn ein Client nur `mcp` anfragt.

### Wer verbinden darf

Standard: jede Rolle. Die Werkzeugliste ist ohnehin je Rolle gefiltert, siehe [Rollen und Tools](#8-rollen-und-tools). `OAUTH_ALLOWED_ROLES` schränkt das ein, siehe [Einstellungen für den Betrieb](#einstellungen-für-den-betrieb). Die Prüfung läuft bei der Anmeldung, beim Refresh und bei jeder Anfrage an `/mcp`. Eine spätere Einschränkung trennt bestehende Verbindungen also sofort: Die API liest `OAUTH_ALLOWED_ROLES` allerdings nur beim Start. Nach einer Änderung in `.env` muss die API neu starten (in Hive `docker compose up -d api`, das erzeugt den Container mit der neuen Einstellung neu). Danach lehnt `/mcp` die Token der ausgeschlossenen Rollen mit 401 ab, und ihr Refresh antwortet mit `invalid_grant`. Das sperrt die Verbindungen nur, es widerruft sie nicht: Steht die Rolle wieder in der Liste, funktioniert ein noch gültiger Refresh-Token ohne neue Einwilligung weiter. Wer den Zugriff dauerhaft beenden will, trennt die Verbindungen unter „Verbundene Apps“ (Bereich „MCP-Zugang“ im Assistenten) oder über `DELETE /api/v1/oauth/grants/{id}`.

### Verbundene Apps ansehen und trennen

In der App: `Assistent` > Karte `MCP-Zugang` > `Verbundene Apps`.

- Jede Zeile zeigt den Namen der App, den Host, „Verbunden am …“ und „Zuletzt genutzt: …“ oder „Noch nie genutzt“.
- Das Symbol mit der durchgestrichenen Kette (Hinweistext `App trennen`) trennt die App nach einer Rückfrage. Der Zugriff endet sofort.
- Jede Nutzerin sieht ihre eigenen Apps.
- `office` und `pdl` sehen alle Apps des Mandanten, zusätzlich mit Name und Rolle des Besitzers, und dürfen jede trennen.

Eine Verbindung, deren Code die App nie eingelöst hat, und eine Verbindung, die älter als 90 Tage ist, erscheinen nicht in der Liste.

Über die REST-API, mit dem JWT einer angemeldeten Nutzerin:

- `GET /api/v1/oauth/grants` listet die eigenen Verbindungen. Mit `?scope=tenant` listet es alle des Mandanten, nur für `office` und `pdl`, sonst 403. Felder: `id`, `clientId`, `clientName`, `redirectHost`, `userId`, `userName`, `userRole`, `connectedAt`, `lastUsedAt`, `expiresAt`.
- `DELETE /api/v1/oauth/grants/{id}` trennt eine Verbindung, Antwort 204. Eine unbekannte oder fremde ID ergibt 404.

Trenne die Verbindung auch in Nahbar, wenn du sie im Client entfernst. Nicht jeder Client widerruft die Token beim Server.

### Was den Zugriff sonst beendet

- Der Benutzer ist gesperrt, ausgetreten oder inaktiv: `/mcp` lehnt seine Token mit 401 ab. Beim Refresh antwortet Nahbar mit `invalid_grant`. Die Verbindung selbst bleibt als Eintrag bestehen.
- Die Rolle ist nicht mehr in `OAUTH_ALLOWED_ROLES`: gleiches Verhalten.
- Das Passwort des Benutzers ändert sich, sei es durch ihn selbst, durch einen Rücksetzlink von `office` oder `pdl` oder durch das Einlösen eines solchen Links. Eine Datenbank-Regel widerruft dann alle Verbindungen des Benutzers (Grund `password_changed`) und löscht ihre Token und Codes. Der Benutzer verbindet seine Apps neu. Ein Rollenwechsel widerruft nichts, er gilt sofort für bestehende Verbindungen.
- Die Verbindung ist 90 Tage alt, gerechnet ab der Einwilligung. Die Grenze gilt, egal wie oft die App erneuert. Danach antwortet der Refresh mit `invalid_grant`, und die Nutzerin verbindet die App neu.
- Die App spielt einen verbrauchten Refresh-Token oder einen verbrauchten Code erneut ein. Nahbar nimmt an, dass er gestohlen wurde, und widerruft die ganze Verbindung samt aller Token. Das trifft auch eine App, die einen Refresh nach einem Netzwerkfehler wiederholt oder zwei Refreshes gleichzeitig sendet: Beide nutzen denselben Token, der zweite zählt als Wiederverwendung (RFC 9700). Die Nutzerin muss die App dann neu verbinden.
- Die App ruft den Widerrufsendpunkt `POST /oauth/revoke` (RFC 7009) auf. Das beendet die ganze Verbindung, egal ob sie ein Zugriffs- oder ein Refresh-Token nennt. Unbekannte Token beantwortet der Endpunkt ebenfalls mit 200.

### Rate-Limit

Für jede Verbindung gilt dasselbe Limit wie für API-Schlüssel, `API_KEY_RATE_LIMIT_PER_MINUTE`, siehe [Rate-Limit](#5-rate-limit). Bei Überschreitung antwortet `/mcp` mit 429 und `Retry-After`. IP-Allow-Lists gelten nicht für OAuth-Verbindungen, nur für API-Schlüssel.

### Wer kann was verbinden

Eine verbundene App sieht personenbezogene Daten des Mandanten in der Rolle der Nutzerin, bei `office` und `pdl` also Kunden-, Mitarbeitenden- und Abrechnungsdaten. Der Anbieter der App (etwa OpenAI oder Anthropic) sieht die Tool-Ergebnisse ebenfalls. Das liegt außerhalb der Kontrolle von Nahbar. Lege organisatorisch fest, wer welche Apps verbinden darf, und nutze bei Bedarf `OAUTH_ALLOWED_ROLES`. Die datenschutzrechtliche Einordnung steht im [Verarbeitungsverzeichnis, VT 10](datenschutz/verarbeitungsverzeichnis.md).

### Einstellungen für den Betrieb

| Variable                               | Bedeutung                                                                                                                                                                                                                                                                                                                |
| -------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `PUBLIC_BASE_URL`                      | Öffentliche Adresse ohne Pfad und ohne abschließenden Schrägstrich, etwa `https://nahbar.58lab.org`. Daraus entstehen Aussteller, Zielgruppe (`<PUBLIC_BASE_URL>/mcp`) und alle Endpunkt-URLs, nie aus Anfrage-Headern. Der Standard im Code ist `http://localhost:<PORT>`, im Compose-Stack `https://nahbar.58lab.org`. |
| `OAUTH_ALLOWED_ROLES`                  | Kommagetrennte Systemrollen, die Apps verbinden dürfen: `buero`, `pdl`, `teamleitung`, `betreuungskraft`, `kunde` oder die alten Namen `office`, `teamlead`, `field`, `client`. Ein Zugang braucht eine dieser Rollen. Leer erlaubt alle. Ein unbekannter Name wird mit einer Warnung ignoriert, ein Tippfehler verengt die Liste also nur.                                                                                                   |
| `OAUTH_REGISTER_RATE_LIMIT_PER_MINUTE` | Registrierungen je Minute und Adresse an `/oauth/register`. Standard 10. Eine IPv6-Adresse zählt als ihr /64-Netz. Dazu gilt über alle Adressen ein Gesamtlimit vom Zehnfachen, standardmäßig 100 je Minute.                                                                                                             |

In Hive leitet `deploy/hive/nginx.conf` `/oauth/` und `/.well-known/oauth-*` an die API. Der Reverse-Proxy davor muss dasselbe tun. Mehr braucht er nicht: Für `/.well-known/openid-configuration` gibt es keine Metadaten, ein Aufruf dort endet mit 404, auch wenn der Proxy ihn durchreicht (Hive tut das nur, damit Clients kein HTML der App bekommen).

### Endpunkte

| Endpunkt                                                                         | Zweck                                                                                               |
| -------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- |
| `GET /.well-known/oauth-protected-resource` und `…/mcp`                          | Metadaten der Ressource (RFC 9728). Nennen `<PUBLIC_BASE_URL>/mcp` und den Autorisierungsserver.    |
| `GET /.well-known/oauth-authorization-server` und `…/mcp`                        | Metadaten des Autorisierungsservers (RFC 8414).                                                     |
| `POST /oauth/register`                                                           | Dynamische Client-Registrierung (RFC 7591), JSON.                                                   |
| `GET /oauth/authorize`, `POST /oauth/authorize`                                  | Anmeldeseite und Einwilligungsseite. `GET` zeigt die Anmeldung, `POST` verarbeitet beide Formulare. |
| `POST /oauth/token`                                                              | Code gegen Token tauschen und Refresh. Der Body ist `application/x-www-form-urlencoded`.            |
| `POST /oauth/revoke`                                                             | Widerruf (RFC 7009).                                                                                |
| `GET /api/v1/oauth/grants` (`?scope=tenant`), `DELETE /api/v1/oauth/grants/{id}` | Verbundene Apps für die App von Nahbar, mit JWT. Kein Teil des OAuth-Protokolls.                    |

Die Metadaten sind ohne Anmeldung abrufbar und bis zu fünf Minuten zwischenspeicherbar. `/.well-known/openid-configuration` (auch mit `/mcp`) gibt es nicht mehr und antwortet mit 404: Nahbar ist ein OAuth-2.0-Autorisierungsserver, kein OpenID-Anbieter (keine ID-Token, kein Userinfo, kein JWKS), und MCP-Clients müssen den Namen nach RFC 8414 versuchen. Der Reverse-Proxy leitet den Pfad weiter, damit ein Client die 404 der API bekommt statt der HTML-Seite der App.

Fehler am Tokenendpunkt kommen als JSON mit `error`. Ein unbekannter `client_id` ergibt `invalid_client` mit HTTP 401 und dem Header `WWW-Authenticate: Basic realm="nahbar-oauth"`. Die Einwilligung gilt einmal: Wer sie wiederholt abschickt, sieht die Fehlerseite „Sitzung abgelaufen oder ungültig“.

### Unterstützte Angaben

- **PKCE** nur mit `S256`. Fehlt es oder ist es `plain`, antwortet Nahbar mit `invalid_request`.
- **`resource`** (RFC 8707): Fehlt die Angabe, läuft die Anfrage trotzdem, und das Token gilt für `<PUBLIC_BASE_URL>/mcp`. Ist sie da, muss sie `<PUBLIC_BASE_URL>/mcp` sein. Nahbar akzeptiert auch die Form mit abschließendem Schrägstrich und die Form ohne `/mcp`. Alles andere ergibt `invalid_target`.
- **Nur öffentliche Clients.** `token_endpoint_auth_method` ist `none`. Es gibt keine Client-Geheimnisse. Ein anderer Wert ergibt `invalid_client_metadata`.
- **Weiterleitungsadressen.** `https`, oder `http` auf `127.0.0.1`, `localhost` oder `[::1]`, höchstens 5 je Client, ohne Fragment und Zugangsdaten. Nahbar wandelt den Host in ASCII um: Aus `chаtgpt.com` mit kyrillischem „а“ wird `xn--chtgpt-4nf.com`, so speichert und zeigt Nahbar ihn. Ein Host, der kein gültiger DNS-Name und kein IP-Literal ist, ergibt `invalid_redirect_uri`. Das gilt für Semikolon, Komma, Anführungszeichen, spitze Klammern, unsichtbare und Richtungszeichen, einen abschließenden Punkt und eine rein numerische Top-Level-Endung. Beim Anmelden muss die Adresse genau einer gespeicherten entsprechen, auch im Port. Clients müssen also die `redirect_uris` aus der Antwort der Registrierung verwenden. Sonst zeigt Nahbar eine Fehlerseite und leitet nicht weiter.
- **`client_name`.** Nahbar lehnt jedes nicht druckbare Zeichen ab: Steuerzeichen, Formatzeichen (etwa Richtungsumschalter und Zero-Width-Zeichen), private Zeichen, Zeilen- und Absatztrenner und Leerzeichen außerhalb von ASCII.
- **`iss`** hängt Nahbar an jede Antwort des Autorisierungsendpunkts (RFC 9207).
- **Grant-Typen** `authorization_code` und `refresh_token`. Antworttyp `code`. Nahbar hält sich an die registrierten Typen: Ein Client ohne `refresh_token` bekommt kein Refresh-Token, und sein Refresh-Aufruf ergibt `unauthorized_client`. Lässt ein Client `grant_types` weg, registriert Nahbar beide Typen. Das weicht vom Standard von RFC 7591 ab (nur `authorization_code`). Grund: claude.ai registriert beide, und ein Client, der nichts angibt, soll nicht jede Stunde neu anmelden müssen.
- **Bereinigung.** `cmd/retention` und der geplante Job des Servers löschen abgelaufene Codes, abgelaufene Zugriffs- und Refresh-Token, Verbindungen, die niemand innerhalb von 24 Stunden eingelöst hat, Verbindungen über 90 Tage und registrierte Clients ohne Autorisierung (`last_used_at` leer) nach 24 Stunden. Ein verbrauchter Refresh-Token bleibt bis zu seinem Ablauf, damit die Wiederverwendung erkennbar bleibt. Widerrufene Verbindungen bleiben, der Audit-Trail nennt sie.
- **Kein CORS.** Clients, die im Browser direkt gegen die Endpunkte laufen, funktionieren nicht. Die Ziel-Clients rufen vom Server aus auf.
- `GET /mcp` liefert weiter 405.

## 5. Rate-Limit

Das Limit gilt nur für Anfragen an `/mcp`, die ein `nk_`-Schlüssel oder ein OAuth-Zugriffstoken (`nat_`) authentifiziert.

- Anfragen mit JWT und alle Anfragen an `/api/v1` sind nicht begrenzt. API-Schlüssel und OAuth-Token funktionieren an `/api/v1` gar nicht und liefern dort 401.
- Pro Schlüssel und pro OAuth-Verbindung gibt es einen Token-Bucket im Arbeitsspeicher der API.
- `API_KEY_RATE_LIMIT_PER_MINUTE` setzt das Limit. Standard 60. Der Wert ist auch die Burst-Größe, ein leerer Bucket füllt sich in einer Minute wieder. `0` schaltet das Limit ab.
- Der Zähler gilt je Schlüssel beziehungsweise Verbindung und je API-Prozess. Ein Neustart setzt ihn zurück.

Bei Überschreitung antwortet die API mit HTTP 429, dem Body `{"error":"rate limit exceeded"}` und dem Header `Retry-After` in Sekunden.

## 6. IP-Allow-List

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

## 7. LLM-Modus des Assistenten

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

**Manipulierte Vorschläge.** Das Modell liest Tool-Ergebnisse, und diese enthalten Namen und Texte, die andere Benutzer des Mandanten setzen können. Schreibende Aktionen laufen deshalb erst nach deiner Bestätigung. Bestätige nur, was du so verlangt hast, und prüfe das [Audit-Log](#9-audit-und-fehlerbehebung) regelmäßig.

**Datenschutz.** Tool-Ergebnisse gehen an den konfigurierten Endpunkt. Dazu zählen Kundennamen, Budgets und Rechnungen. Bei Gesundheits- und Sozialdaten brauchst du einen Anbieter in der EU mit Auftragsverarbeitungsvertrag oder einen lokalen OpenAI-kompatiblen Server. Name und Mandant des Benutzers stehen nicht im System-Prompt, nur die Rolle.

## 8. Rollen und Tools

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

`teamlead` liest in den Tools wie in der REST-API alle Teams und ändert nur das eigene: `list_visits`, `list_absences`, `absence_balance` und die Mitarbeiter-, Antrags- und Stundenzahlen in `dashboard_summary` zeigen Mitarbeitende aller Teams. `list_pending_absences`, `list_trips`, `list_today_visits` und `list_travel_statements` zeigen nur das eigene Team, weil sie zu Freigaben, Fahrten und Abrechnungen gehören. `approve_absence`, `reject_absence`, `cancel_absence`, `approve_travel_statement`, `reject_travel_statement`, `submit_travel_statement`, `plan_visit` und `substitute_visit` finden Mitarbeitende anderer Teams nicht und melden einen Fehler, und `request_absence` legt für sie nichts an. `field` erreicht mit `cancel_absence` und `submit_travel_statement` nur die eigenen Datensätze, und `request_absence` beantragt immer für die eigene Mitarbeiter:in, auch wenn `employeeId` oder `employeeName` eine andere nennen. `reschedule_visit` und `substitute_visit` verweigern Einsätze eines anderen Teams. Das gilt auch beim Bestätigen im LLM-Modus. Kunden, Budgets und Rechnungen sind wie in der REST-API mandantenweit sichtbar. `list_today_visits`, `list_visits`, `list_travel_statements` und `absence_balance` verweigern `field`-Benutzern ohne Mitarbeiterzuordnung die Antwort, `list_my_invoices` und `list_my_visits` Kundenbenutzern ohne Kundenzuordnung.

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

Eine ID unterliegt denselben Grenzen wie ein Name. Für `teamlead` bleiben Mitarbeitende und Anträge eines anderen Teams in den schreibenden Tools unauffindbar, auch mit ID, und deren Kandidatenliste zeigt nur das eigene Team. Die lesenden Tools finden Mitarbeitende aller Teams.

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

## 9. Audit und Fehlerbehebung

Jeder Tool-Aufruf, über MCP wie über den Chat, schreibt eine Zeile in `audit_log`. Erfolg: Aktion `assistant.tool`. Fehler: `assistant.tool.error`. Die Zeile enthält Benutzer, Rolle (Spalte `role`), Tool, Argumente (`before`) und Ergebnis oder Fehler (`after`). Bei einem Aufruf mit API-Schlüssel steht dessen ID in der Spalte `api_key_id`, bei einem Aufruf über OAuth die ID der Verbindung in der Spalte `oauth_grant_id`. Bei einem Aufruf mit Benutzer-JWT, etwa im Chat, sind beide leer. Im LLM-Modus kommen zwei Aktionen hinzu: `assistant.propose` beim Vormerken (Entität `pending_action`) und `assistant.confirm` bei der Bestätigung. Ein Vorschlag ohne `assistant.confirm` wurde nie ausgeführt.

`api_key_id` verweist nicht per Fremdschlüssel auf die Schlüsseltabelle. Nach dem Widerruf eines Schlüssels nennt die Zeile ihn weiterhin. Das Anlegen und Widerrufen eines Schlüssels wird ebenfalls protokolliert, Aktion `create` bzw. `delete`, Entität `api_key`.

### Audit bei OAuth

`oauth_grant_id` ist eine einfache UUID-Spalte ohne Fremdschlüssel, wie `api_key_id`. Die Zeile nennt die Verbindung auch nach dem Widerruf. Die Verbindung selbst steht in `oauth_grants`, mit Client (`oauth_clients`) und Benutzer.

Jede `assistant.tool`-Zeile eines Aufrufs über OAuth trägt die `oauth_grant_id`, auch bei lesenden Tools. Die OAuth-Aktionen tragen die Entität `oauth_grant` und die Verbindung als Entitäts-ID. Token und Codes stehen nie im Audit-Trail.

| Aktion          | Wann                                  | `after`                                  |
| --------------- | ------------------------------------- | ---------------------------------------- |
| `oauth.consent` | Die Nutzerin erlaubt den Zugriff.     | `clientId`, `clientName`, `redirectHost` |
| `oauth.token`   | Die App tauscht den Code gegen Token. | `grantType`, `clientId`                  |
| `oauth.refresh` | Die App erneuert die Token.           | `clientId`                               |
| `oauth.revoke`  | Die Verbindung endet.                 | `reason`                                 |

Handelnde Person von `oauth.revoke` ist, wer trennt: die Nutzerin bei `revoked_by_user`, `office` oder `pdl` bei `revoked_by_admin`. Bei den anderen Gründen, auch bei `password_changed`, ist es der Besitzer der Verbindung. Der Grund steht in `after.reason`:

| `reason`            | Bedeutung                                                     |
| ------------------- | ------------------------------------------------------------- |
| `revoked_by_user`   | Der Besitzer hat die Verbindung in der App getrennt.          |
| `revoked_by_admin`  | `office` oder `pdl` hat sie getrennt.                         |
| `code_reuse`        | Die App hat einen verbrauchten Code erneut eingelöst.         |
| `refresh_reuse`     | Die App hat einen verbrauchten Refresh-Token erneut gesendet. |
| `password_changed`  | Das Passwort des Benutzers hat sich geändert.                 |
| `revoked_by_client` | Die App hat `POST /oauth/revoke` aufgerufen.                  |

Fehlgeschlagene Anfragen am Tokenendpunkt ohne Wiederverwendung (etwa ein falscher `code_verifier`) stehen nicht im Audit-Trail.

### Fehlercodes

| Antwort                | Ursache                                                                                                                                                      | Maßnahme                                                                                                             |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------- |
| HTTP 401               | Header fehlt, Schlüssel oder Token ungültig, abgelaufen oder widerrufen. Auch ein Schlüssel oder OAuth-Token an `/api/v1`.                                   | Header `Authorization: Bearer nk_…` prüfen, Schlüssel in der Liste suchen, ggf. neu erzeugen. Bei OAuth siehe unten. |
| HTTP 403               | Adresse des Clients steht nicht in `allowedCidrs`, oder die Adresse ist unbekannt, weil `CLIENT_IP_HEADER` fehlt oder ungültig ist.                          | Zuerst den Proxy-Header prüfen, dann erst Schlüssel rotieren. Siehe [IP-Allow-List](#6-ip-allow-list).               |
| HTTP 404 bei `confirm` | ID unbekannt, abgelaufen, schon bestätigt oder von einem anderen Benutzer.                                                                                   | Die Anfrage im Chat neu stellen.                                                                                     |
| HTTP 405               | `GET /mcp`. Der Server bietet keinen SSE-Stream.                                                                                                             | `POST` verwenden.                                                                                                    |
| HTTP 429               | Rate-Limit überschritten.                                                                                                                                    | Den Header `Retry-After` abwarten oder `API_KEY_RATE_LIMIT_PER_MINUTE` erhöhen.                                      |
| JSON-RPC `-32601`      | Unbekannte Methode.                                                                                                                                          | Nur `initialize`, `ping`, `tools/list`, `tools/call` verwenden.                                                      |
| `result.isError: true` | Das Tool ist gescheitert, z. B. unbekannter Name, fehlende Rolle, kein passender Datensatz oder ein mehrdeutiger Name. Der Grund steht in `content[0].text`. | Tool-Name und Argumente prüfen. Bei einem mehrdeutigen Namen die ID aus der Kandidatenliste verwenden.               |

Tool-Fehler kommen als HTTP 200 mit `isError: true` zurück, nicht als HTTP-Fehler.

### Fehlerbehebung bei OAuth

| Symptom                                                                                                                          | Ursache                                                                                                                                                                                                                                                                                                                                | Maßnahme                                                                                                                                                                                                |
| -------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 401 an `/mcp` mit `WWW-Authenticate` und `resource_metadata`                                                                     | Der Client ist nicht angemeldet, oder das Zugriffstoken ist abgelaufen, widerrufen oder für eine andere Zielgruppe ausgestellt. Auch: Der Benutzer ist gesperrt oder seine Rolle steht nicht mehr in `OAUTH_ALLOWED_ROLES`.                                                                                                            | Der Client soll mit dem Refresh-Token ein neues Zugriffstoken holen. Gelingt das nicht, die App neu verbinden.                                                                                          |
| Der Client findet den Autorisierungsserver nicht, „Discovery“ oder „Verbinden“ schlägt sofort fehl                               | Die Metadaten sind nicht erreichbar. Der Reverse-Proxy reicht `/.well-known/oauth-*` oder `/oauth/` nicht durch, der Host hat keine öffentliche IPv4-Adresse auf Port 443, oder die MCP-Adresse leitet auf einen anderen Host um (der `Authorization`-Header geht dabei verloren).                                                     | Die Metadaten von außen abrufen, siehe Checkliste. Bei claude.ai müssen beide Adressen laut Dokumentation aus `160.79.104.0/21` über IPv4 auf Port 443 erreichbar sein. Die MCP-Adresse nicht umleiten. |
| `invalid_target`, oder 401 an `/mcp` direkt nach einer Änderung der Adresse                                                      | `PUBLIC_BASE_URL` stimmt nicht mit der Adresse überein, unter der Clients Nahbar erreichen, oder sie wurde geändert. Verbindungen sind an die Zielgruppe gebunden, die bei der Einwilligung galt.                                                                                                                                      | `PUBLIC_BASE_URL` auf die öffentliche Adresse ohne abschließenden Schrägstrich setzen, die API neu starten, Apps neu verbinden.                                                                         |
| Fehlerseite „Die Weiterleitungsadresse ist für diese Anwendung nicht registriert.“                                               | Die `redirect_uri` des Clients ist nicht genau eine der bei der Registrierung genannten. Nahbar leitet dann nicht um.                                                                                                                                                                                                                  | In der App neu verbinden, damit sie sich neu registriert. Hilft das nicht, meldet der Client eine andere Adresse als bei der Registrierung (auch ein anderer Port).                                     |
| `invalid_grant` am Tokenendpunkt                                                                                                 | Der Code ist abgelaufen (60 Sekunden) oder verbraucht, der `code_verifier` passt nicht, der Refresh-Token ist verbraucht oder abgelaufen, die Verbindung ist älter als 90 Tage, oder der Benutzer darf keine Apps mehr verbinden.                                                                                                      | App neu verbinden. Ein verbrauchter Refresh-Token oder Code beendet die ganze Verbindung, siehe `code_reuse` und `refresh_reuse` im Audit-Trail.                                                        |
| Die App verlangt plötzlich eine neue Anmeldung, oder `invalid_grant` nach einem Netzwerkfehler oder zwei gleichzeitigen Anfragen | Der Client hat einen Refresh wiederholt oder doppelt gesendet. Der zweite Aufruf nutzt einen verbrauchten Refresh-Token und zählt als Wiederverwendung. Nahbar widerruft dann die ganze Verbindung (`refresh_reuse`). Auch möglich: Die Verbindung ist 90 Tage alt, oder der Benutzer hat sein Passwort geändert (`password_changed`). | Die Nutzerin verbindet die App neu. Bei `refresh_reuse` den Client prüfen: Er muss Refreshes nacheinander senden und nach einem Fehler den neuen Token nicht verwerfen.                                 |
| `invalid_client` mit HTTP 401 und `WWW-Authenticate: Basic`                                                                      | Der `client_id` ist unbekannt. Nahbar löscht Registrierungen, die niemand nach 24 Stunden genutzt hat.                                                                                                                                                                                                                                 | Die App neu verbinden, damit sie sich neu registriert.                                                                                                                                                  |
| `unauthorized_client` beim Refresh                                                                                               | Der Client hat sich ohne `refresh_token` unter `grant_types` registriert.                                                                                                                                                                                                                                                              | Registrierung mit `refresh_token` oder ohne `grant_types`.                                                                                                                                              |
| `invalid_redirect_uri` bei der Registrierung                                                                                     | Der Host der Weiterleitungsadresse ist kein gültiger DNS-Name oder IP-Literal.                                                                                                                                                                                                                                                         | Adresse prüfen.                                                                                                                                                                                         |
| 429 an `/oauth/register`                                                                                                         | Mehr als `OAUTH_REGISTER_RATE_LIMIT_PER_MINUTE` Registrierungen (Standard 10) je Minute von einer Adresse (IPv6: einem /64-Netz) oder mehr als das Zehnfache über alle Adressen.                                                                                                                                                       | `Retry-After` abwarten. Hinter einem Proxy prüfen, ob `CLIENT_IP_HEADER` gesetzt ist, sonst teilen sich alle Clients eine Adresse.                                                                      |
| Anmeldeseite meldet „Für deine Rolle ist die Verbindung externer Anwendungen nicht freigegeben.“ (HTTP 403)                      | Die Rolle steht nicht in `OAUTH_ALLOWED_ROLES`.                                                                                                                                                                                                                                                                                        | Rolle in die Variable aufnehmen oder den Zugang für diese Rolle bewusst gesperrt lassen.                                                                                                                |
| Die Verbindung funktioniert nicht mehr, nachdem ein Benutzer gesperrt wurde                                                      | Gewollt. `/mcp` lehnt Token gesperrter und ausgetretener Benutzer sofort ab.                                                                                                                                                                                                                                                           | Die Sperre widerruft die Verbindung nicht. Nach der Entsperrung neu verbinden, falls der Client weiter 401 bekommt.                                                                                     |
| ChatGPT zeigt „Failed to resolve OAuth client“                                                                                   | Laut einer Drittquelle hat ein Reverse-Proxy die Adresse `/.well-known/oauth-authorization-server/mcp` verändert.                                                                                                                                                                                                                      | Die Pfade mit Suffix `/mcp` unverändert an die API weiterreichen.                                                                                                                                       |

Checkliste, wenn sich ein Client nicht verbinden lässt:

1. `curl https://nahbar.58lab.org/.well-known/oauth-protected-resource` aufrufen. Erwartet: JSON mit `"resource": "https://nahbar.58lab.org/mcp"`.
2. `curl https://nahbar.58lab.org/.well-known/oauth-authorization-server` aufrufen. `issuer` muss die öffentliche Adresse sein. Dasselbe mit dem Suffix `/mcp`.
3. `curl -i -X POST https://nahbar.58lab.org/mcp` ohne Header aufrufen. Erwartet: 401 mit `WWW-Authenticate: Bearer … resource_metadata="…"`.
4. Stimmt `issuer` oder `resource` nicht, `PUBLIC_BASE_URL` prüfen.
5. Reagiert Schritt 1 nicht wie erwartet, den Reverse-Proxy prüfen.
6. In `audit_log` nach `oauth.consent`, `oauth.token` und `oauth.revoke` der Verbindung suchen. Fehlt `oauth.token` nach `oauth.consent`, hat der Client den Code nicht eingelöst.
