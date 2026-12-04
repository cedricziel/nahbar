# Tasks

## 1. Tool-Schicht

- [x] 1.1 Zentrale Tool-Registry mit Name, Beschreibung, JSON-Schema, Rollen und Executor anlegen; `go build ./...` besteht
- [x] 1.2 Tools für Kennzahlen, Kunden, Budgets, Einsätze, Urlaub, Rechnungen, Fahrtkosten und Stammdaten implementieren; Aufrufe gegen Seed-Daten liefern Ergebnisse
- [x] 1.3 Rollenprüfung zentral in `findTool` und erneut in `tools/call`; Feldkraft-Test blockiert `budget_warnings`
- [x] 1.4 Audit-Eintrag für jeden Tool-Aufruf mit Benutzer, Rolle, Argumenten und Ergebnis schreiben; Eintrag in `audit_log` sichtbar

## 2. Eingebauter Assistent

- [x] 2.1 `POST /api/v1/assistant/chat` mit Intent-Router für Budget, Urlaub, Rechnungen, Einsätze, Fahrtkosten und Auslastung implementieren; curl-Tests bestehen
- [x] 2.2 Hilfe-Antwort mit rollenabhängiger Tool-Liste implementieren; Feldkraft erhält nur ihre Tools
- [x] 2.3 Flutter-Seite „Assistent" mit Chat, Vorschlägen, Tool-Karten und Rollenanzeige bauen; `flutter analyze` besteht
- [x] 2.4 Tool- und MCP-Karten in der Seitenleiste ergänzen; Screenshot erstellt

## 3. MCP-Server

- [x] 3.1 `POST /mcp` mit JSON-RPC 2.0, `initialize`, `tools/list`, `tools/call` und `ping` implementieren; curl-Initialisierung liefert Serverinfo
- [x] 3.2 `tools/list` nach Rolle filtern; Büro sieht 12 Tools, Feldkraft 2
- [x] 3.3 `tools/call` erneut prüfen und verbotene Aufrufe als `isError: true` beantworten; Feldkraft-Test besteht
- [x] 3.4 API-Schlüssel erzeugen, auflisten und widerrufen; Klartext nur einmal, Hash in der Datenbank
- [x] 3.5 API-Key-Auflösung über `lookup_api_key` trotz RLS implementieren; gültiger Schlüssel authentifiziert, abgelaufener liefert 401
- [x] 3.6 nginx-Route `/mcp` für den Hive-Stack ergänzen

## 4. Härtung und Betrieb

- [x] 4.1 Rate-Limiting und IP-/Gerätebindung für API-Schlüssel ergänzen; Missbrauchstest besteht
- [x] 4.2 Optionalen LLM-Modus für den eingebauten Assistenten über OpenAI-kompatible Schnittstelle ergänzen; Tool-Calling-Test besteht
- [x] 4.3 UI an die echte Backend-Assistenten- und Schlüssel-API anbinden; Login und Tool-Aufruf funktionieren gegen die gehostete API
- [x] 4.4 Assistent und MCP auf Hive deployen; `https://nahbar.58lab.org/mcp` antwortet auf `initialize`
- [x] 4.5 Dokumentation für Claude/ChatGPT-Anbindung und Schlüsselverwaltung ergänzen
- [x] 4.6 `lastUsedAt` bei jeder Authentifizierung mit API-Schlüssel pflegen (höchstens einmal pro Minute) und in der Schlüsselliste der App anzeigen
