## ADDED Requirements

### Requirement: OAuth-Metadaten

Das System SHALL Metadaten zur geschützten Ressource (RFC 9728) unter `/.well-known/oauth-protected-resource` und `/.well-known/oauth-protected-resource/mcp` sowie Metadaten des Autorisierungsservers (RFC 8414) unter `/.well-known/oauth-authorization-server` ohne Anmeldung bereitstellen. Aussteller, Ressource und Endpunkt-URLs MUST aus der Konfiguration `PUBLIC_BASE_URL` stammen und nie aus Anfrage-Headern. Die Ressource MUST `<PUBLIC_BASE_URL>/mcp` lauten. Die Metadaten des Autorisierungsservers MUST ausschließlich `S256` als PKCE-Methode, `token_endpoint_auth_methods_supported: ["none"]`, die Grant-Typen `authorization_code` und `refresh_token` und `authorization_response_iss_parameter_supported: true` nennen. Jede `401`-Antwort von `/mcp` MUST einen `WWW-Authenticate`-Header mit `resource_metadata` tragen.

#### Scenario: Client entdeckt den Autorisierungsserver

- **WHEN** ein Client `POST /mcp` ohne Token aufruft
- **THEN** antwortet der Server mit `401` und `WWW-Authenticate: Bearer … resource_metadata="<PUBLIC_BASE_URL>/.well-known/oauth-protected-resource"`, und die dort abrufbaren Metadaten nennen die Ressource `<PUBLIC_BASE_URL>/mcp` und den Aussteller

#### Scenario: Metadaten des Autorisierungsservers

- **WHEN** ein Client `/.well-known/oauth-authorization-server` abruft
- **THEN** enthält die Antwort Endpunkte für Autorisierung, Token, Registrierung und Widerruf unter `PUBLIC_BASE_URL` und nennt nur `S256`

### Requirement: Dynamische Client-Registrierung

Das System SHALL unter `POST /oauth/register` die dynamische Registrierung öffentlicher Clients nach RFC 7591 anbieten. Der Server MUST nur `token_endpoint_auth_method: none` zulassen und kein Client-Geheimnis ausgeben. Weiterleitungs-URIs MUST `https` verwenden oder `http` mit dem Host `127.0.0.1`, `localhost` oder `[::1]` (beliebiger Port); URIs mit Fragment oder Zugangsdaten MUST abgelehnt werden. Der Host einer Weiterleitungs-URI MUST ein gültiger DNS-Name oder eine IP-Adresse sein; Namen mit Umlauten oder anderen Schriftzeichen MUST in ASCII (Punycode) umgewandelt gespeichert, verglichen und angezeigt werden. Der Client-Name MUST ohne nicht druckbare Zeichen auskommen (Steuer-, Format-, Privatnutzungs- und Trennzeichen). Der Server MUST Anzahl und Länge von Name und URIs begrenzen und Registrierungen je Client-Adresse ratenbegrenzen, bei IPv6 je /64, dazu mit einer Obergrenze über alle Adressen (`429` mit `Retry-After`). Fehler MUST als `invalid_redirect_uri` oder `invalid_client_metadata` nach RFC 7591 zurückkommen. Fehlt `grant_types`, MUST der Server `authorization_code` und `refresh_token` eintragen; ein Client erhält nur dann ein Refresh-Token, wenn er `refresh_token` registriert hat. Registrierte Clients ohne jede Einwilligung MUST nach 24 Stunden gelöscht werden.

#### Scenario: Gültige Registrierung

- **WHEN** ein Client Name und eine `https`-Weiterleitungs-URI registriert
- **THEN** antwortet der Server mit `201`, einer `client_id` und ohne Client-Geheimnis

#### Scenario: Unsichere Weiterleitungs-URI

- **WHEN** ein Client `http://example.com/callback` oder eine URI mit Fragment registriert
- **THEN** antwortet der Server mit `400` und `invalid_redirect_uri`

#### Scenario: Doppelgänger-Host

- **WHEN** ein Client `https://chаtgpt.com/callback` mit kyrillischem „а“ registriert
- **THEN** speichert und zeigt der Server den Host als `xn--chtgpt-4nf.com`, und Hosts mit `;`, `,`, `"`, `<` oder `>` werden mit `invalid_redirect_uri` abgelehnt

#### Scenario: Unsichtbare Zeichen im Namen

- **WHEN** ein Client einen Namen mit U+202E oder U+200B registriert
- **THEN** antwortet der Server mit `400` und `invalid_client_metadata`

#### Scenario: Kein Refresh ohne Registrierung

- **WHEN** ein Client nur `authorization_code` registriert und einen Code einlöst
- **THEN** enthält die Antwort kein Refresh-Token, und ein Refresh-Versuch ergibt `unauthorized_client`

#### Scenario: Vertraulicher Client

- **WHEN** ein Client `token_endpoint_auth_method: client_secret_basic` verlangt
- **THEN** antwortet der Server mit `400` und `invalid_client_metadata`

#### Scenario: Registrierungsflut

- **WHEN** eine Adresse (bei IPv6 ein /64) oder alle Adressen zusammen mehr Registrierungen senden, als ihr Budget erlaubt
- **THEN** antwortet der Server mit `429` und `Retry-After`

### Requirement: Autorisierungsendpunkt

Das System SHALL unter `/oauth/authorize` den Authorization-Code-Ablauf mit PKCE anbieten. `code_challenge` mit `code_challenge_method=S256` MUST verpflichtend sein; fehlende oder andere Methoden (auch `plain`) MUST abgelehnt werden. Ein vorhandener Parameter `resource` MUST der MCP-Ressource entsprechen, sonst `invalid_target`. Die `redirect_uri` MUST exakt einer registrierten URI des Clients entsprechen. Ist Client oder Weiterleitungs-URI unbekannt oder ungültig, MUST der Server eine Fehlerseite anzeigen und DARF NICHT weiterleiten. `state` MUST unverändert zurückgegeben werden, die Antwort MUST den Aussteller als `iss` enthalten. Die Seite MUST deutsch, ohne JavaScript, mit Schutz gegen Cross-Site-Request-Forgery, strenger Content-Security-Policy und `frame-ancestors 'none'` ausgeliefert werden. Der Benutzer meldet sich mit E-Mail und Passwort an (dieselben Regeln wie in der App: Sperre, Austritt, Ratenbegrenzung) und willigt anschließend ein. Anmelde- und Einwilligungsseite MUST den vom Client selbst angegebenen Namen als ungeprüft kennzeichnen und den Host der Weiterleitungs-URI nennen; die Einwilligungsseite MUST außerdem darauf hinweisen, dass die Anwendung mit der Rolle und im Mandanten des Benutzers handelt. Das Einwilligungsticket MUST nur einmal einlösbar sein. Das CSRF-Cookie MUST über https `__Host-nahbar_oauth_csrf` heißen (Secure, Path=/, ohne Domain).

#### Scenario: Erfolgreiche Autorisierung

- **WHEN** ein Benutzer sich anmeldet und einwilligt
- **THEN** leitet der Server mit einem einmaligen `code`, dem unveränderten `state` und `iss` an die registrierte URI um

#### Scenario: Ticket doppelt verwendet

- **WHEN** dasselbe Einwilligungsticket ein zweites Mal gesendet wird
- **THEN** zeigt der Server die Fehlerseite und legt keine zweite Freigabe an

#### Scenario: Fehlende PKCE-Angaben

- **WHEN** eine Anfrage keinen `code_challenge` oder `code_challenge_method=plain` enthält
- **THEN** antwortet der Server mit `invalid_request` an die geprüfte Weiterleitungs-URI

#### Scenario: Fremde Weiterleitungs-URI

- **WHEN** die `redirect_uri` nicht exakt einer registrierten entspricht
- **THEN** zeigt der Server eine Fehlerseite und leitet nicht um

#### Scenario: Falsche Ressource

- **WHEN** `resource` nicht die MCP-Ressource nennt
- **THEN** antwortet der Server mit `invalid_target`

#### Scenario: Anmeldung eines gesperrten Benutzers

- **WHEN** ein gesperrter oder ausgetretener Benutzer sich anmeldet
- **THEN** lehnt der Server die Anmeldung ab und zeigt keine Einwilligung

#### Scenario: Verweigerung

- **WHEN** der Benutzer „Abbrechen“ wählt
- **THEN** leitet der Server mit `error=access_denied` und dem `state` um und legt keine Freigabe an

#### Scenario: Fremdseitige Formularübermittlung

- **WHEN** eine Einwilligung ohne passendes CSRF-Cookie oder mit manipuliertem Ticket übermittelt wird
- **THEN** lehnt der Server sie ab und legt keine Freigabe an

### Requirement: Tokenendpunkt

Das System SHALL unter `POST /oauth/token` die Grant-Typen `authorization_code` und `refresh_token` für öffentliche Clients bereitstellen. Ein Code MUST nur einmal, innerhalb von 60 Sekunden und nur mit passendem `code_verifier` (S256), `client_id` und `redirect_uri` einlösbar sein; wird ein Code erneut eingelöst, MUST der Server die Anfrage ablehnen und die daraus entstandene Freigabe widerrufen. Zugriffstoken MUST rund eine Stunde, Refresh-Token rund 30 Tage gelten. Bei jedem Refresh MUST der Server das Refresh-Token rotieren; wird ein bereits rotiertes Refresh-Token verwendet, MUST er die gesamte Freigabe widerrufen. Zugriffstoken MUST an Mandant, Benutzer, Client und die MCP-Ressource gebunden sein. Codes und Token MUST nur als Hash gespeichert und nie protokolliert werden. Fehler MUST nach RFC 6749 (`invalid_request`, `invalid_client`, `invalid_grant`, `unsupported_grant_type`, `invalid_target`) und Antworten mit `Cache-Control: no-store` erfolgen.

#### Scenario: Code einlösen

- **WHEN** ein Client einen gültigen Code mit passendem `code_verifier` einlöst
- **THEN** erhält er Zugriffs- und Refresh-Token mit `token_type: Bearer` und `expires_in`

#### Scenario: Code wiederverwendet

- **WHEN** derselbe Code ein zweites Mal eingelöst wird
- **THEN** antwortet der Server mit `invalid_grant` und die zugehörigen Token funktionieren nicht mehr

#### Scenario: PKCE passt nicht

- **WHEN** der `code_verifier` nicht zur `code_challenge` passt
- **THEN** antwortet der Server mit `invalid_grant`

#### Scenario: Refresh-Rotation

- **WHEN** ein Client ein Refresh-Token einlöst
- **THEN** erhält er ein neues Zugriffs- und ein neues Refresh-Token, und das alte Refresh-Token ist verbraucht

#### Scenario: Wiederverwendung eines rotierten Tokens

- **WHEN** ein bereits rotiertes Refresh-Token erneut gesendet wird, auch durch einen wiederholten oder parallelen Refresh desselben Clients
- **THEN** antwortet der Server mit `invalid_grant` und widerruft die Freigabe samt aller ihrer Token; die Nutzerin muss die App erneut verbinden

#### Scenario: Höchstdauer einer Freigabe

- **WHEN** eine Freigabe älter als 90 Tage ab Einwilligung ist
- **THEN** antwortet der Refresh mit `invalid_grant`, kein Token überlebt diese Frist, und die App erscheint nicht mehr als verbunden

#### Scenario: Unbekannter Client am Tokenendpunkt

- **WHEN** die `client_id` unbekannt ist
- **THEN** antwortet der Server mit `401`, `invalid_client` und einem `WWW-Authenticate`-Header

### Requirement: Widerruf und Verwaltung von Freigaben

Das System SHALL unter `POST /oauth/revoke` den Widerruf von Zugriffs- und Refresh-Token nach RFC 7009 anbieten; der Widerruf MUST die gesamte Freigabe beenden und MUST auch bei unbekannten Token mit `200` antworten. Das System SHALL unter `/api/v1/oauth/grants` jedem angemeldeten Benutzer seine eigenen Freigaben (Client, Zeitpunkte, Weiterleitungs-Host) anzeigen und widerrufen lassen. Die Rollen `office` und `pdl` MUST zusätzlich alle Freigaben des Mandanten sehen und widerrufen können; andere Rollen MUST fremde Freigaben weder sehen noch widerrufen. Die App MUST die verbundenen Apps im Bereich „MCP-Zugang“ anzeigen. Der Widerruf MUST im Audit-Protokoll stehen.

#### Scenario: Passwortwechsel beendet Freigaben

- **WHEN** ein Benutzer sein Passwort ändert oder ein Administrator es zurücksetzt
- **THEN** werden alle Freigaben des Benutzers widerrufen (Grund `password_changed`), Zugriffs- und Refresh-Token werden abgelehnt, ein Rollenwechsel dagegen beendet sie nicht

#### Scenario: Abgelaufenes aufräumen

- **WHEN** der Retention-Lauf ausgeführt wird
- **THEN** löscht er abgelaufene Codes und Token (verbrauchte Refresh-Token erst nach ihrem Ablauf), nie eingelöste Freigaben nach 24 Stunden, Freigaben nach 90 Tagen und ungenutzte Clients nach 24 Stunden

#### Scenario: Eigene Freigabe widerrufen

- **WHEN** ein Benutzer eine seiner Freigaben widerruft
- **THEN** werden Zugriffs- und Refresh-Token dieser Freigabe mit `401` beziehungsweise `invalid_grant` abgelehnt

#### Scenario: Fremde Freigabe

- **WHEN** eine Feldkraft die Freigabe eines anderen Benutzers widerrufen will
- **THEN** antwortet die API mit `404`

#### Scenario: Büro sieht alle Freigaben

- **WHEN** ein Benutzer der Rolle `office` die Freigaben des Mandanten abruft
- **THEN** enthält die Liste die Freigaben aller Benutzer des Mandanten und keine anderer Mandanten

### Requirement: Rollenpolitik für OAuth

Das System SHALL über `OAUTH_ALLOWED_ROLES` festlegen, welche Rollen Apps verbinden dürfen; ohne Angabe sind alle Rollen zugelassen. Die Prüfung MUST bei der Anmeldung auf der Autorisierungsseite, beim Refresh und bei jeder MCP-Anfrage erfolgen.

#### Scenario: Rolle nicht zugelassen

- **WHEN** `OAUTH_ALLOWED_ROLES=office,pdl` gilt und eine Feldkraft sich auf der Autorisierungsseite anmeldet
- **THEN** zeigt der Server keine Einwilligung, und eine bereits ausgestellte Freigabe dieser Rolle wird an `/mcp` mit `401` abgelehnt

## MODIFIED Requirements

### Requirement: Authentifizierung

Der MCP-Server SHALL Bearer-Token von Benutzern (JWT), persönliche API-Schlüssel (`nk_…`) und OAuth-Zugriffstoken (`nat_…`) akzeptieren. Ein API-Schlüssel MUST Mandant, Benutzer und Rolle erben und bei Ablauf oder Widerruf abgelehnt werden. Ein OAuth-Zugriffstoken MUST nur an `/mcp` gelten, bei Ablauf, Widerruf der Freigabe, fremder Zielgruppe, gesperrtem oder ausgetretenem Benutzer abgelehnt werden und die aktuelle Rolle des Benutzers aus der Datenbank verwenden, nicht aus dem Token. OAuth-Zugriffstoken MUST unter `/api/v1` mit `401` abgelehnt werden.

#### Scenario: Gültiger API-Schlüssel

- **WHEN** ein Client einen gültigen, nicht abgelaufenen Schlüssel sendet
- **THEN** werden die Tool-Aufrufe im Mandanten und mit der Rolle des Schlüsselinhabers ausgeführt

#### Scenario: Abgelaufener Schlüssel

- **WHEN** ein Client einen abgelaufenen Schlüssel sendet
- **THEN** antwortet der Server mit `401 Unauthorized`

#### Scenario: Gültiges OAuth-Token

- **WHEN** ein Client ein gültiges Zugriffstoken an `/mcp` sendet
- **THEN** laufen die Tool-Aufrufe im Mandanten und mit der aktuellen Rolle des Benutzers

#### Scenario: Rollenwechsel wirkt sofort

- **WHEN** das Büro die Rolle des Benutzers ändert, während sein Zugriffstoken noch gültig ist
- **THEN** zeigt `tools/list` sofort die Werkzeuge der neuen Rolle

#### Scenario: Gesperrter Benutzer

- **WHEN** ein Benutzer gesperrt wird oder austritt
- **THEN** lehnt `/mcp` seine OAuth-Token mit `401` ab

#### Scenario: OAuth-Token an der REST-API

- **WHEN** ein Client ein OAuth-Zugriffstoken an einen Endpunkt unter `/api/v1` sendet
- **THEN** antwortet die API mit `401`

#### Scenario: Token für eine andere Ressource

- **WHEN** ein Zugriffstoken gesendet wird, dessen Freigabe an eine andere Ressource gebunden ist
- **THEN** antwortet `/mcp` mit `401`

### Requirement: Audit und Missbrauchsschutz

Das System SHALL jeden MCP-Aufruf mit Schlüssel-ID oder OAuth-Freigabe, Benutzer, Rolle, Tool und Ergebnis protokollieren. Einwilligung, Tokenausgabe, Refresh, Widerruf und die Erkennung eines wiederverwendeten Refresh-Tokens MUST mit der Freigabe protokolliert werden, ohne Token oder Codes. Fehlgeschlagene Authentifizierungen MUST ohne Preisgabe von Schlüssel- oder Benutzerdaten beantwortet werden.

#### Scenario: Aufruf protokollieren

- **WHEN** ein externer Assistent `list_clients` aufruft
- **THEN** enthält der Audit-Trail den Schlüssel oder die OAuth-Freigabe, den Benutzer und das Ergebnis

#### Scenario: Ungültiger Schlüssel

- **WHEN** ein Client einen unbekannten Schlüssel sendet
- **THEN** antwortet der Server mit `401` und ohne Hinweis, ob der Schlüssel existiert

#### Scenario: Einwilligung protokollieren

- **WHEN** ein Benutzer einer App den Zugriff erlaubt
- **THEN** enthält der Audit-Trail einen Eintrag `oauth.consent` mit Freigabe, Client und Benutzer, aber ohne Code

### Requirement: Ratenbegrenzung und Adressbindung

Das System SHALL Anfragen mit API-Schlüsseln und OAuth-Zugriffstoken pro Schlüssel beziehungsweise Freigabe begrenzen (Token-Bucket, konfigurierbar über `API_KEY_RATE_LIMIT_PER_MINUTE`, Standard 60) und bei Überschreitung mit `429 Too Many Requests` und `Retry-After` beantworten. Ein API-Schlüssel MAY eine Liste erlaubter IP-Adressen oder CIDR-Bereiche tragen; Anfragen von anderen Adressen MUST mit `403 Forbidden` abgelehnt werden. Eine leere Liste erlaubt jede Adresse. Die Adressprüfung MUST vor der Ratenbegrenzung erfolgen. Als Client-Adresse MUST die TCP-Adresse des Aufrufers gelten; nur der konfigurierte Reverse-Proxy (`TRUSTED_PROXY_CIDR`) darf sie über `X-Forwarded-For` setzen. Ist `CLIENT_IP_HEADER` gesetzt, aber fehlt der Header oder ist er ungültig, MUST die Anfrage mit einem adressgebundenen Schlüssel mit `403` abgelehnt werden.

#### Scenario: Limit überschritten

- **WHEN** ein Schlüssel mehr Anfragen sendet, als sein Budget erlaubt
- **THEN** antwortet der Server mit `429` und `Retry-After`, und andere Schlüssel bleiben unbeeinflusst

#### Scenario: Limit für OAuth-Freigaben

- **WHEN** ein OAuth-Zugriffstoken mehr Anfragen sendet, als das Budget erlaubt
- **THEN** antwortet der Server mit `429` und `Retry-After`, und andere Freigaben bleiben unbeeinflusst

#### Scenario: Nicht erlaubte Adresse

- **WHEN** ein Schlüssel mit Adressbindung von einer nicht erlaubten Adresse genutzt wird
- **THEN** antwortet der Server mit `403`, auch wenn die Anfrage Weiterleitungs-Header mit einer erlaubten Adresse enthält

#### Scenario: Weiterleitungs-Header aus dem LAN

- **WHEN** ein Host, der nicht der konfigurierte Proxy ist, `X-Forwarded-For` mit einer erlaubten Adresse sendet
- **THEN** ignoriert der Webserver den Header und die API prüft die tatsächliche Adresse des Hosts
