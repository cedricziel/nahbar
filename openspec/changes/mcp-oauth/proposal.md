# Proposal

## Why

`POST /mcp` nimmt heute nur ein Benutzer-JWT oder einen persönlichen API-Schlüssel (`nk_…`) an. Der Schlüssel muss im Büro erzeugt, kopiert und in den Client eingetragen werden. ChatGPT-Connectoren und die benutzerdefinierten Connectoren von Claude (claude.ai, Claude Desktop) bieten dafür kein Feld; sie sprechen nur OAuth mit dynamischer Client-Registrierung. Claude Code kann einen Schlüssel als Header senden, öffnet für HTTP-Server aber auch den OAuth-Ablauf. Solange Nahbar kein OAuth kann, lassen sich diese Clients nicht verbinden (`docs/assistent-und-mcp.md`, Abschnitt 3).

## What Changes

- Nahbar wird für den MCP-Endpunkt sein eigener OAuth-Autorisierungsserver nach der MCP-Authorization-Spezifikation (Protokoll 2025-06-18), eingebaut in die Go-API:
  - Metadaten: geschützte Ressource (RFC 9728) unter `/.well-known/oauth-protected-resource` und `/.well-known/oauth-protected-resource/mcp`, Autorisierungsserver (RFC 8414) unter `/.well-known/oauth-authorization-server`. `401`-Antworten von `/mcp` tragen `WWW-Authenticate: Bearer resource_metadata="…"`.
  - Dynamische Client-Registrierung (RFC 7591) unter `POST /oauth/register`, nur öffentliche Clients, mit Prüfung der Weiterleitungs-URIs und Ratenbegrenzung je Adresse.
  - Autorisierung unter `/oauth/authorize`: Authorization-Code-Ablauf mit PKCE (nur `S256`) und Ressourcenindikator (RFC 8707). Eine serverseitig erzeugte deutsche Seite ohne JavaScript führt durch Anmeldung (E-Mail und Passwort wie in der App) und Einwilligung.
  - Token unter `/oauth/token`: Code gegen Zugriffs- und Refresh-Token tauschen, Refresh-Token rotieren, Wiederverwendung eines rotierten Tokens widerruft die ganze Freigabe. Widerruf unter `/oauth/revoke` (RFC 7009).
- `POST /mcp` akzeptiert zusätzlich OAuth-Zugriffstoken. Sie gelten nur dort, nie unter `/api/v1`. Mandant, Benutzer und aktuelle Rolle kommen bei jeder Anfrage aus der Datenbank, nicht aus dem Token.
- Die App zeigt im Bereich „MCP-Zugang“ die verbundenen Apps des Benutzers und widerruft sie; `office` und `pdl` sehen und widerrufen alle Freigaben des Mandanten, wie bei API-Schlüsseln. Dafür gibt es REST-Endpunkte unter `/api/v1/oauth/grants`.
- Neue Konfiguration `PUBLIC_BASE_URL` (Aussteller und Ressource) und `OAUTH_ALLOWED_ROLES` (Rollen, die Apps verbinden dürfen; Standard alle). nginx leitet `/.well-known/oauth-*` und `/oauth/` an die API weiter.
- Das Audit-Protokoll hält Einwilligung, Tokenausgabe, Widerruf und jeden Tool-Aufruf mit der OAuth-Freigabe fest (neue Spalte `oauth_grant_id`).
- Dokumentation: Anleitung für ChatGPT, claude.ai, Claude Desktop und Claude Code ohne `mcp-remote`-Header, Widerruf und Fehlersuche.
- Migration `024_oauth.sql` (Clients, Freigaben, Codes, Tokens) und `025_audit_oauth_grant.sql`.

Nicht-Ziele: OpenID Connect (`id_token`, `userinfo`), vertrauliche Clients mit Client-Geheimnis, Client-Verwaltungsendpunkte (RFC 7592), Scopes pro Werkzeug (alle Freigaben gelten mit der vollen Rolle des Benutzers), Abmelden über Einmalanmeldung bei einem externen Identitätsanbieter, Anmeldung mit Passkeys oder Zwei-Faktor, CORS für browserbasierte MCP-Clients, Weiterleitungs-URIs mit eigenem Schema (`claude://`), automatisches Aufräumen ungenutzter Clients (folgt separat; die Registrierung ist dafür begrenzt), `/api/v1` mit OAuth-Token.

## Capabilities

### New Capabilities

Keine.

### Modified Capabilities

- `mcp-schnittstelle`: neue Anforderungen für Metadaten, Registrierung, Autorisierung, Token, Widerruf und Verwaltung der Freigaben, Rollenpolitik; geänderte Anforderungen für Authentifizierung, Audit und Ratenbegrenzung.

## Impact

- **Backend:** neue Dateien `oauth_*.go` in `apps/api/internal/api`, Umbau der Anmeldung in eine wiederverwendbare Funktion, `authenticateAny` und `audit`, Konfiguration, Migrationen 023 und 024.
- **Frontend:** Karte „MCP-Zugang“ in `apps/app/lib/screens/assistant.dart` zeigt verbundene Apps mit Widerruf.
- **Deployment:** `PUBLIC_BASE_URL` im Hive-Compose-Stack setzen (`https://nahbar.58lab.org`); nginx bekommt Locations für `/.well-known/oauth-*` und `/oauth/`; die Autorisierungsseite trägt eine eigene Content-Security-Policy. Die Migrationen laufen beim nächsten Start des Migrationsdienstes.
- **Datenschutz/Aufbewahrung:** Codes und Token werden nur als SHA-256-Hash gespeichert. Ein Client speichert nur selbst angegebene Metadaten (Name, URIs), keine Adresse des Registrierenden. Freigaben bleiben nach dem Widerruf als Datensatz ohne Token erhalten, damit das Audit-Protokoll die handelnde Freigabe benennen kann. Das Verzeichnis der Verarbeitungstätigkeiten nennt OAuth als weitere Zugangsart.
