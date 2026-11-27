# Proposal

## Why

Nutzer sollen Kunden, Einsätze, Budgets und Abrechnung auch in natürlicher Sprache bedienen können, ohne die Oberfläche zu verlassen. Gleichzeitig sollen eigene Assistenten (Claude, ChatGPT, interne Agenten) Workflows auslösen können. Beides darf niemals mehr Rechte haben als der angemeldete Benutzer.

## What Changes

- Eingebauter Assistent in der App mit Chat, Vorschlägen, Tool-Karten und Rollenanzeige.
- Zentrale Tool-Registry im Backend: jedes Tool deklariert Name, Beschreibung, JSON-Schema, erlaubte Rollen und Ausführung.
- Assistent und MCP nutzen dieselbe Registry und dieselben Berechtigungsprüfungen.
- MCP-Server unter `POST /mcp` (JSON-RPC 2.0, Streamable HTTP) mit `initialize`, `tools/list`, `tools/call` und `ping`.
- Persönliche API-Schlüssel (`nk_…`) für externe Assistenten; der Schlüssel erbt Mandant und Rolle des Benutzers, ist widerrufbar und zeitlich begrenzbar.
- Audit-Trail für jeden Assistenten- und MCP-Tool-Aufruf mit Benutzer, Rolle, Tool und Argumenten.
- UI für Tool-Übersicht und MCP-Zugang inkl. Schlüsselerzeugung.

## Capabilities

### New Capabilities

- `assistent`: eingebauter, rollenbewusster Assistent mit Tool-Zugriff, Chat und Audit.
- `mcp-schnittstelle`: MCP-Endpunkt, API-Schlüssel, rollenabhängige Tool-Filterung und Workflow-Auslösung durch externe Assistenten.

### Modified Capabilities

Keine.

## Impact

- **Backend:** `internal/api/tools.go`, `handlers_assistant.go`, Migrationen `002_api_keys.sql` und `003_api_key_lookup.sql`, neue Routen `/assistant/chat`, `/api-keys`, `/mcp`.
- **Frontend:** neue `AssistantPage`, Navigationseintrag „Assistent", Tool- und MCP-Karten.
- **Betrieb:** nginx proxied `/mcp` an die API; MCP-Clients benötigen `Authorization: Bearer <JWT oder nk_…>`.
- **Sicherheit:** Tool-Filterung in `tools/list` und erneute Prüfung in `tools/call`; RLS bleibt aktiv, API-Key-Lookup über eine schmale `SECURITY DEFINER`-Funktion.
