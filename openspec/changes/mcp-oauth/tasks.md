# Tasks

## 1. Grundlagen und Metadaten

- [ ] 1.1 Migration `024_oauth.sql` (Clients, Freigaben, Codes, Token, Auflösungsfunktionen), `PUBLIC_BASE_URL` und `OAUTH_ALLOWED_ROLES` in der Konfiguration; `go run ./cmd/migrate` und Konfigurationstests bestehen
- [ ] 1.2 Metadaten der Ressource und des Autorisierungsservers, `WWW-Authenticate` mit `resource_metadata` an `/mcp`; Integrationstests bestehen

## 2. Registrierung und Autorisierung

- [ ] 2.1 `POST /oauth/register` mit URI-Prüfung, Längengrenzen und Ratenbegrenzung; Tests bestehen
- [ ] 2.2 Anmeldelogik als wiederverwendbare Funktion; bestehende Anmeldetests bestehen unverändert
- [ ] 2.3 `/oauth/authorize`: Prüfung der Anfrage, Fehlerseite statt Umleitung, Anmeldeseite; Tests bestehen
- [ ] 2.4 Einwilligung, CSRF-Schutz, Code-Ausgabe, Audit; Tests bestehen

## 3. Token und Zugriff

- [ ] 3.1 `POST /oauth/token` (Code, PKCE, Refresh-Rotation, Wiederverwendungserkennung) und `POST /oauth/revoke`; Tests bestehen
- [ ] 3.2 `authenticateAny` nimmt OAuth-Token an (Zielgruppe, Ablauf, Widerruf, aktuelle Rolle, Ratenbegrenzung), Migration `028_audit_oauth_grant.sql`; Tests bestehen
- [ ] 3.3 `/api/v1/oauth/grants` (eigene und, für `office`/`pdl`, alle Freigaben) mit Widerruf; Tests bestehen
- [ ] 3.4 Sicherheits-Routentabelle und Sicherheitssuite um OAuth erweitern, E2E-Lauf DCR → Autorisieren → Token → `tools/list` → Refresh → Widerruf; `verify` besteht

## 4. App, Betrieb, Dokumentation

- [ ] 4.1 Karte „MCP-Zugang“ zeigt verbundene Apps mit Widerruf; Widget-Test besteht, auch bei 320 px
- [ ] 4.2 nginx-Locations und Header, Compose und `.env.example`; `deploy/hive/test/` besteht
- [ ] 4.3 `docs/assistent-und-mcp.md` und Verarbeitungsverzeichnis aktualisieren; `openspec validate` besteht

## 5. Auslieferung

- [ ] 5.1 Auf Hive deployen; `https://nahbar.58lab.org/.well-known/oauth-authorization-server` antwortet und ein Connector verbindet sich
