# Design

## Context

Siehe `proposal.md`. Der Assistent und der MCP-Server müssen dieselben Rollen- und Mandantenregeln wie die REST-API durchsetzen. Die bestehende API nutzt JWT, RBAC und eine tenant-gebundene Transaktion mit `app.tenant_id`; darauf baut die Tool-Schicht auf.

## Goals / Non-Goals

**Goals:**

- Eine Tool-Registry als einzige Quelle für Assistent und MCP.
- Rollenparität ohne Umgehungsweg, inklusive objektbezogener Filter.
- Externe Assistenten über einen standardisierten MCP-Endpunkt anbinden.
- API-Schlüssel mit begrenzter Laufzeit, Widerruf und Hash-Speicherung.
- Jeder Aufruf nachvollziehbar im Audit-Trail.

**Non-Goals:**

- Ein eigener LLM-Provider oder Modellbetrieb im Produkt.
- Frei formulierte SQL- oder Shell-Tools.
- MCP-Ressourcen, Prompts oder Sampling; zunächst nur Tools.
- Feingranulare Scopes je Tool über die Rolle hinaus.

## Decisions

### 1. Eine Registry, zwei Oberflächen

`internal/api/tools.go` definiert `Tool{Name, Description, Roles, InputSchema, Run}`. Der Assistent und der MCP-Server rufen dieselbe `runTool`-Funktion auf. Damit können die Oberflächen nicht auseinanderlaufen.

**Alternative verworfen:** getrennte Tool-Listen für Chat und MCP – doppelte Pflege und unterschiedliche Rechte.

### 2. Rollenprüfung an zwei Stellen

`tools/list` filtert nach Rolle; `tools/call` prüft erneut. Ein Client, der ein Tool errät, erhält trotzdem keine Ausführung. Die Prüfung liegt zentral in `findTool`.

**Alternative verworfen:** nur Filterung in der Liste – ein manipulierter Client könnte jedes Tool aufrufen.

### 3. Eingebauter Assistent: deterministischer Intent-Router

Für den Prototyp erkennt der Assistent Schlüsselbegriffe (Budget, Urlaub, Rechnungen, Einsätze, Fahrtkosten, Auslastung) und ruft genau ein Tool auf. Das ist vorhersagbar, schnell und ohne externe Abhängigkeit. Die Architektur erlaubt später einen LLM-Call mit denselben Tool-Definitionen.

**Alternative verworfen:** sofortiger LLM-Zwang – zusätzlicher Dienst, Kosten und Latenz, bevor die Tool-Schicht steht.

### 4. MCP als zustandsloses JSON-RPC über HTTP

`POST /mcp` verarbeitet `initialize`, `tools/list`, `tools/call`, `ping` und Benachrichtigungen. Die Antwort ist JSON; auf SSE wird verzichtet, weil alle Tools kurz laufen. nginx proxied `/mcp` an die API.

**Alternative verworfen:** stdio-Server – passt nicht zu einer mandantenfähigen Web-SaaS.

### 5. API-Schlüssel erben die Benutzerrolle

Ein Schlüssel gehört zu genau einem Benutzer und Mandanten. Er speichert nur den SHA-256-Hash, läuft optional ab und wird bei jedem Aufruf aufgelöst. Die Auflösung erfolgt über die `SECURITY DEFINER`-Funktion `lookup_api_key`, weil vor dem Mandantenkontext noch keine RLS-Bindung existiert.

**Alternative verworfen:** RLS auf `api_keys` abschalten – die schmale Funktion ist die kleinere Angriffsfläche.

### 6. Audit statt Protokollierung im Client

Jeder Tool-Aufruf schreibt in `audit_log`: Benutzer, Rolle, Tool, Argumente, Ergebnis oder Fehler. Der Clientanzeige wird nicht vertraut.

### 7. Frontend

Die Assistenten-Seite zeigt Chat, Tool-Karten, die rollenabhängige Tool-Liste und den MCP-Zugang. Im Prototyp spiegelt eine lokale Engine die Backend-Registry, damit die Oberfläche ohne API läuft; die Backend-Registry bleibt die Wahrheit für echte Aufrufe und MCP.

## Risks / Trade-offs

- **Prompt Injection über Tool-Ergebnisse** → der deterministische Router führt keine Anweisungen aus Tool-Texten aus; externe LLMs erhalten nur strukturierte Ergebnisse.
- **Schlüsselmissbrauch** → Laufzeit, Widerruf, Hash-Speicherung, Audit; Rate-Limiting und IP-Bindung sind nächste Härtungsschritte.
- **Rollenfehler** → zentrale Prüfung in `findTool`, Tests mit Feldkraft und Büro, `tools/list` und `tools/call`.
- **Zu breite Tools** → Tools bleiben fachlich geschnitten; kein generisches SQL-Tool.
- **MCP-Kompatibilität** → zustandsloses JSON-RPC deckt den Tool-Teil ab; Ressourcen/Prompts folgen bei Bedarf.

## Migration Plan

1. Migrationen `002_api_keys.sql` und `003_api_key_lookup.sql` anwenden.
2. API deployen; `/mcp` über nginx freigeben.
3. Im Büro einen Schlüssel erzeugen und in Claude/ChatGPT als Bearer-Header eintragen.
4. Rollen-Test: Feldkraft-Schlüssel darf nur `whoami` und `list_today_visits`.
5. Rollback: Routen entfernen; die Migrationen sind additiv.
