# Design

## Context

Siehe `proposal.md`. Der MCP-Endpunkt liegt in `apps/api/internal/api/handlers_assistant.go` (`mcp`, `authenticateAny`). Mandantentrennung läuft über Zeilensicherheit mit `app.tenant_id`; Zugänge, die vor dem Mandantenkontext aufgelöst werden müssen (Anmeldung, API-Schlüssel), nutzen schmale `SECURITY DEFINER`-Funktionen. Davor steht nginx im Web-Container (`deploy/hive/nginx.conf`), davor Pangolin. Die öffentliche Adresse ist `https://nahbar.58lab.org`.

## Goals / Non-Goals

**Goals:**

- ChatGPT, claude.ai, Claude Desktop und Claude Code verbinden sich ohne manuell erzeugten Schlüssel.
- OAuth 2.1 und RFC 9700 (Security BCP): PKCE `S256` verpflichtend, Codes einmalig und kurz, Refresh-Rotation mit Wiederverwendungserkennung, keine offenen Weiterleitungen, Ressourcenbindung der Token.
- Rechte wie bei der Anmeldung in der App: Sperre, Austritt, Rollenwechsel und Passwortregeln gelten sofort.

**Non-Goals:** siehe `proposal.md`.

## Decisions

### 1. Eigener Autorisierungsserver statt externem Identitätsanbieter

Nahbar hat Benutzer, Passwörter, Sperren und Ratenbegrenzung der Anmeldung bereits. Ein externer Anbieter (Keycloak, Authentik) wäre ein weiterer Dienst im Hive-Stack und ein zweites Benutzerverzeichnis. Der Autorisierungsserver bleibt deshalb klein: eine Anmeldeseite, eine Einwilligungsseite und vier Endpunkte, alle in der API.

### 2. Undurchsichtige Token, nur als Hash gespeichert

Zugriffstoken (`nat_…`), Refresh-Token (`nrt_…`) und Codes (`noc_…`) sind je 32 Zufallsbytes in Base64url mit Präfix, damit Secret-Scanner sie erkennen. Gespeichert wird `SHA-256` als Hex, wie bei API-Schlüsseln (`nk_…`). Das genügt bei 256 Bit Entropie; ein langsamer Hash wäre nur Aufwand. Die Suche läuft über den Hash (Index), der Vergleich damit in der Datenbank; wo Go Werte vergleicht (PKCE, Client-ID, Weiterleitungs-URI), nutzt der Code `crypto/subtle`. Ein JWT als Zugriffstoken wurde verworfen: Es ließe sich nicht sofort widerrufen, und Rollen im Token würden Rollenwechsel verzögern.

Lebensdauern: Code 60 s, Zugriffstoken 1 h, Refresh-Token 30 Tage, bei jeder Rotation erneuert (gleitend).

### 3. Datenmodell: Client, Freigabe, Code, Token

- `oauth_clients`: global (die Registrierung kennt keinen Mandanten), ohne Zeilensicherheit. Enthält nur selbst angegebene Metadaten.
- `oauth_grants`: eine Freigabe je Einwilligung (Mandant, Benutzer, Client, Ressource), mit Zeitpunkten für Aktivierung, letzte Nutzung und Widerruf. Eine Freigabe ist die Rotationsfamilie ihrer Refresh-Token. Sie ist zugleich die Einheit, die Benutzer sehen und widerrufen.
- `oauth_codes` und `oauth_tokens`: Hash, Freigabe, Ablauf, bei Refresh-Token `used_at` für die Rotation.
- Alle Tabellen außer `oauth_clients` tragen `tenant_id` und Zeilensicherheit. Die Endpunkte `/oauth/token` und `/oauth/revoke` kennen den Mandanten erst, wenn sie ein Token auflösen. Eine `SECURITY DEFINER`-Funktion `oauth_token_tenant(hash)` liefert den Mandanten zu einem Code- oder Token-Hash; danach läuft alles in einer Transaktion mit gesetztem Mandanten. `lookup_oauth_token(hash, resource)` löst Zugriffstoken für `/mcp` auf, wie `lookup_api_key`.

### 4. Zugriffstoken gelten nur für `/mcp`

Jede Freigabe trägt die Ressource (`<PUBLIC_BASE_URL>/mcp`) als Zielgruppe; `lookup_oauth_token` vergleicht sie. `/api/v1` kennt nur JWTs, ein `nat_`-Token scheitert dort schon an der Signatur. Mandant, Benutzer und Rolle werden bei jeder Anfrage aus `users` gelesen (wie bei API-Schlüsseln), und `user_can_sign_in` gilt: Sperre, Austritt und Rollenwechsel wirken sofort, ohne Token-Rotation.

### 5. Autorisierungsseite ohne Sitzungsspeicher

Es gibt keine Sitzung im Browser, die der Autorisierungsserver nutzen könnte (die App hält ihr JWT im Speicher). Deshalb meldet sich der Benutzer auf der Seite jedes Mal an. Der Ablauf hat drei Schritte, alle zustandslos:

1. `GET /oauth/authorize` prüft Client, Weiterleitungs-URI, PKCE und Ressource, setzt ein CSRF-Cookie (`HttpOnly`, `SameSite=Strict`, `Secure` bei HTTPS, Pfad `/oauth/`) und zeigt das Anmeldeformular. Die Parameter wandern als versteckte Felder mit.
2. `POST` mit E-Mail und Passwort prüft alles erneut (versteckte Felder sind Angreiferdaten) und nutzt dieselbe Anmeldelogik wie `/api/v1/auth/login` (Sperre, Austritt, Ratenbegrenzung je Adresse und E-Mail). Bei Erfolg zeigt die Seite die Einwilligung mit einem signierten, fünf Minuten gültigen Ticket (HMAC-SHA-256 über Benutzer, Mandant, Anfrageparameter, CSRF-Wert, Ablauf). Der Schlüssel wird aus `JWT_SECRET` abgeleitet.
3. `POST` der Einwilligung prüft Ticket, CSRF-Cookie und Formularwert (konstante Zeit), legt die Freigabe und den Code an und leitet mit `code`, `state` und `iss` (RFC 9207) um. „Abbrechen“ leitet mit `error=access_denied` um.

Fehler vor der erfolgreichen Prüfung von Client und Weiterleitungs-URI zeigen eine Fehlerseite und leiten nie um. Danach gehen Fehler nach RFC 6749 an die Weiterleitungs-URI. Zusätzlich lehnt der Server `POST`-Anfragen mit `Sec-Fetch-Site: cross-site` ab.

### 6. Weiterleitungs-URIs und Registrierung

Registrierte URIs: `https` oder `http` nur für Loopback (`127.0.0.1`, `localhost`, `[::1]`), jeder Port, kein Fragment, keine Zugangsdaten. Beim Autorisieren muss die URI exakt einer registrierten entsprechen. Abweichung von RFC 8252, der beliebige Ports für Loopback verlangt: Claude Code registriert den Port seiner Rückruf-URI, und exakter Vergleich ist die strengere Wahl. Registrierung: ausschließlich `token_endpoint_auth_method: none`, höchstens fünf URIs, Namen bis 100 und URIs bis 512 Zeichen, Anfragekörper bis 16 KiB, höchstens 10 Registrierungen je Minute und Adresse. Ungenutzte Clients bleiben bis zu einer späteren Aufräumaufgabe bestehen; `last_used_at` liegt dafür bereit.

### 7. Einwilligungsseite benennt den Client ehrlich

Der Clientname ist selbst angegeben. Die Seite kennzeichnet ihn als ungeprüft, zeigt den Host der Weiterleitungs-URI und sagt, dass die Anwendung mit der Rolle und im Mandanten des Benutzers handelt, einschließlich ändernder Werkzeuge. Logos werden nicht geladen (Tracking, Inhaltsrisiko). Alle Werte werden HTML-escaped.

### 8. Rollenpolitik

Standard: alle Rollen dürfen Apps verbinden, denn die Werkzeugliste ist bereits pro Rolle gefiltert und jede Ausführung prüft die Rolle erneut. `OAUTH_ALLOWED_ROLES` (kommagetrennt, z. B. `office,pdl`) schränkt das ein. Die Prüfung läuft beim Anmelden auf der Seite, beim Refresh und bei jeder MCP-Anfrage. Eine spätere Einschränkung trennt bestehende Freigaben also sofort. Eine Mandanteneinstellung wäre mehr Oberfläche und eine Migration; die Umgebungsvariable genügt, solange es ein Mandant je Deployment ist.

### 9. Audit

`audit_log` bekommt `oauth_grant_id UUID` ohne Fremdschlüssel, analog zu `api_key_id`: Der Eintrag soll die Freigabe auch nennen, wenn sie später aufgeräumt wird. Die Freigabe nennt Client und Benutzer; eine zusätzliche Client-Spalte wäre redundant. Einwilligung (`oauth.consent`), Tokenausgabe (`oauth.token`), Refresh, Widerruf und Wiederverwendungserkennung werden mit Freigabe protokolliert, nie mit Token oder Codes. Tool-Aufrufe erben die Freigabe aus den Claims.

### 10. Konfiguration und nginx

`PUBLIC_BASE_URL` bestimmt Aussteller, Ressource und alle Endpunkt-URLs; Host-Header fließen nie in Metadaten ein. Vorgabe lokal `http://localhost:<PORT>`, im Compose-Stack `https://nahbar.58lab.org`. nginx leitet `/.well-known/oauth-*` und `/oauth/` an die API. Die globale Content-Security-Policy von nginx enthält `form-action 'self'`; Chrome wendet sie auch auf die Weiterleitung nach dem Absenden an und würde die Umleitung zum Client blockieren. Für `/oauth/authorize` entfällt deshalb die nginx-CSP (leerer Wert, wie bei `Cache-Control`), und die API setzt eine eigene mit `form-action 'self' <Ursprung der Weiterleitungs-URI>`. Alle anderen Sicherheits-Header bleiben. Token-Antworten tragen `Cache-Control: no-store`, nginx lässt sie unverändert. Die Seite setzt `X-Frame-Options`, `X-Content-Type-Options` und `Referrer-Policy` selbst; nginx blendet diese drei Header der API für `/oauth/` aus, damit sie nicht doppelt ankommen.

### 11. Umsetzungsdetails

- Die Metadaten stehen nur unter `/.well-known/oauth-authorization-server` (und `…/mcp`). Der OpenID-Name entfällt: Nahbar ist ein OAuth-2.0-Server ohne ID-Token, Userinfo und JWKS, und die MCP-Spezifikation verlangt, dass Clients zuerst den Namen nach RFC 8414 abfragen (claude.ai tut das). nginx leitet den OpenID-Pfad weiter, damit ein abfragender Client das 404 der API statt des HTML der App erhält.
- Als `resource` akzeptiert der Server `<PUBLIC_BASE_URL>/mcp`, mit abschließendem Schrägstrich und ohne `/mcp`; das Token trägt immer `<PUBLIC_BASE_URL>/mcp`. Eine fehlende Angabe ist zulässig.
- `offline_access` steht in `scopes_supported`, weil ChatGPT und claude.ai es für Refresh-Token anfragen. Der Scope schränkt nichts ein.
- Weiterleitungs-URIs gelten exakt, auch im Port. Das weicht von RFC 8252 ab (Port beliebig bei Loopback), weil jede Anmeldung eines Loopback-Clients ihre URI ohnehin selbst registriert.
- Der Widerrufsgrund steht in `audit_log.after.reason`: `revoked_by_user`, `revoked_by_admin`, `revoked_by_client`, `code_reuse` oder `refresh_reuse`.

### 12. Härtung nach der Prüfung

- **Passwortwechsel:** Ein Trigger auf `users.password_hash` widerruft alle Freigaben des Benutzers (Grund `password_changed`, Token und Codes gelöscht). `token_version` taugt dafür nicht, weil auch Rollen- und Statuswechsel sie erhöhen; ein Rollenwechsel soll ohne neue Verbindung wirken, Sperren greifen schon über `user_can_sign_in`.
- **Doppelgänger:** Weiterleitungs-Hosts werden mit IDNA (UTS 46) nach ASCII gewandelt und nur als DNS-Name oder IP zugelassen; das Gespeicherte und Angezeigte ist Punycode. Vor der Umwandlung scheiden Zeichen aus, die keine Buchstabe, Ziffer, Markierung, Bindestrich oder Punkt sind (so auch Zero-Width- und Richtungszeichen). Gemischte Schriften lässt Nahbar zu, denn die Anzeige als `xn--…` zeigt sie unverwechselbar. Der Client-Name darf nur druckbare Zeichen enthalten (`unicode.IsPrint`).
- **Registrierungsbudget:** je IPv4-Adresse oder IPv6-/64, dazu eine Obergrenze über alle Adressen vom Zehnfachen des Adressbudgets (Standard 100 je Minute), ohne neue Variable.
- **Aufräumen** (`cmd/retention`, Scheduler): abgelaufene Codes und Token, verbrauchte Refresh-Token erst nach ihrem eigenen Ablauf (für die Wiederverwendungserkennung), nie eingelöste Freigaben nach 24 Stunden, Freigaben nach 90 Tagen, Clients ohne Einwilligung nach 24 Stunden. Widerrufene Freigaben bleiben für den Audit-Trail.
- **Höchstdauer:** 90 Tage ab Einwilligung, unabhängig von der Rotation. Zugriffs- und Refresh-Token laufen spätestens dann ab; danach verbindet die Nutzerin die App neu.
- **Refresh-Wiederverwendung bleibt streng** (RFC 9700 4.14). Ein wiederholter oder paralleler Refresh trennt die Verbindung; das ist dokumentiert. Eine Karenzzeit für Wiederholungen würde den Schutz gegen gestohlene Token aufweichen.
- **Cookie:** Über https heißt es `__Host-nahbar_oauth_csrf` (Secure, Path=/), lokal über http bleibt der einfache Name, weil Browser das Präfix dort ablehnen.
- **Ticket:** Die `jti` des Einwilligungstickets steht eindeutig an der Freigabe (`oauth_grants.ticket_id`); ein zweiter Einlösungsversuch scheitert am Index.
- **Grant-Typen:** Ein Client bekommt nur dann ein Refresh-Token, wenn er `refresh_token` registriert hat. Fehlt `grant_types`, trägt Nahbar beide ein, abweichend vom RFC-7591-Standard (nur `authorization_code`). Grund: claude.ai meldet beide, und ein Client, der dazu schweigt, soll nicht stündlich neu anmelden müssen. Das Risiko ist gering, denn ein ungenutztes Refresh-Token liegt beim Client und endet nach spätestens 90 Tagen.
- **`invalid_client`** am Tokenendpunkt antwortet mit `401` und `WWW-Authenticate: Basic realm="nahbar-oauth"` (RFC 6749 5.2).
- **Audit-Prüfung:** Jeder Tool-Aufruf, auch ein lesender, schreibt `assistant.tool` mit `oauth_grant_id`; ein Test deckt das ab.

## Risks / Trade-offs

- **Immer neue Anmeldung:** Wer in der App angemeldet ist, meldet sich für jede Verbindung erneut an. Akzeptiert; ein Verbinden ist selten.
- **Rotation und Wiederholung:** Ein Client, der nach einem Netzfehler dasselbe Refresh-Token erneut sendet, löst die Wiederverwendungserkennung aus und verliert die Freigabe. Das ist die Vorgabe von RFC 9700 für öffentliche Clients; der Benutzer verbindet neu.
- **Selbst angegebene Clientnamen:** Ein Angreifer kann sich als „ChatGPT“ registrieren. Die Seite warnt, zeigt den Weiterleitungs-Host, und der Benutzer widerruft jederzeit.
- **Ratenbegrenzung im Speicher:** Je API-Instanz, wie bei API-Schlüsseln und Anmeldung.
- **Kein CORS für Browser-Clients:** Der MCP Inspector im Browser braucht es; die Zielclients rufen serverseitig auf.

## Migration Plan

1. Migrationen 023 und 024 laufen mit dem Migrationsdienst; sie ändern keine bestehende Tabelle außer der zusätzlichen Spalte in `audit_log`.
2. `PUBLIC_BASE_URL` in `.env` auf Hive setzen, deployen; ohne die Variable zeigt der Compose-Stack auf `https://nahbar.58lab.org`.
3. Zurückrollen: vorheriges Image starten; die neuen Tabellen bleiben ungenutzt, die Spalte stört nicht.
