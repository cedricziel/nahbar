# mcp-schnittstelle Specification

## Purpose
Ein MCP-Endpunkt, über den eigene Assistenten der Nutzer Workflows auslösen können – mit denselben Rollen- und Mandantenrechten wie der jeweilige Benutzer.

## Requirements

### Requirement: MCP-Endpunkt

Das System SHALL unter `POST /mcp` einen MCP-Server gemäß JSON-RPC 2.0 bereitstellen, der mindestens `initialize`, `tools/list`, `tools/call` und `ping` unterstützt. Antworten MUST als JSON mit `application/json` erfolgen.

#### Scenario: Initialisierung

- **WHEN** ein MCP-Client `initialize` mit gültigem Bearer-Token aufruft
- **THEN** erhält er Protokollversion, Serverinfo und die Capability `tools`

#### Scenario: Unbekannte Methode

- **WHEN** ein Client eine nicht unterstützte Methode aufruft
- **THEN** antwortet der Server mit JSON-RPC-Fehler `-32601`

### Requirement: Authentifizierung

Der MCP-Server SHALL Bearer-Token von Benutzern (JWT) und persönliche API-Schlüssel (`nk_…`) akzeptieren. Ein API-Schlüssel MUST Mandant, Benutzer und Rolle erben und bei Ablauf oder Widerruf abgelehnt werden.

#### Scenario: Gültiger API-Schlüssel

- **WHEN** ein Client einen gültigen, nicht abgelaufenen Schlüssel sendet
- **THEN** werden die Tool-Aufrufe im Mandanten und mit der Rolle des Schlüsselinhabers ausgeführt

#### Scenario: Abgelaufener Schlüssel

- **WHEN** ein Client einen abgelaufenen Schlüssel sendet
- **THEN** antwortet der Server mit `401 Unauthorized`

### Requirement: Rollenabhängige Tool-Liste

Der MCP-Server SHALL in `tools/list` ausschließlich die Tools zurückgeben, die die Rolle des authentifizierten Benutzers ausführen darf. Jedes Tool MUST Name, Beschreibung und JSON-Schema enthalten.

#### Scenario: Feldkraft listet Tools

- **WHEN** eine Feldkraft `tools/list` aufruft
- **THEN** enthält die Antwort ausschließlich `whoami` und `list_today_visits`

#### Scenario: Büro listet Tools

- **WHEN** ein Benutzer der Rolle `office` `tools/list` aufruft
- **THEN** enthält die Antwort alle für Büro freigegebenen Tools

### Requirement: Erneute Rechteprüfung bei Ausführung

Der MCP-Server SHALL bei `tools/call` die Rolle erneut prüfen und nicht freigegebene Aufrufe ablehnen, auch wenn das Tool zuvor gelistet wurde. Der Fehler MUST als Tool-Ergebnis mit `isError: true` zurückkommen.

#### Scenario: Verbotener Aufruf

- **WHEN** eine Feldkraft `budget_warnings` aufruft
- **THEN** antwortet der Server mit `isError: true` und dem Hinweis, dass das Tool für die Rolle nicht verfügbar ist

### Requirement: API-Schlüsselverwaltung

Das System SHALL API-Schlüssel für einen Benutzer erzeugen, auflisten und widerrufen können. Der Klartextschlüssel MUST nur einmal bei der Erzeugung angezeigt und ausschließlich als Hash gespeichert werden. Erstellung, Auflistung und Widerruf MUST den Rollen `office` und `pdl` vorbehalten sein. Die Liste MUST zu jedem Schlüssel den Zeitpunkt seiner letzten erfolgreichen Authentifizierung (`lastUsedAt`) enthalten. Der Server MAY diesen Zeitpunkt höchstens einmal pro Minute und Schlüssel aktualisieren; schlägt die Aktualisierung fehl, MUST die Anfrage trotzdem bedient werden.

#### Scenario: Schlüssel erzeugen

- **WHEN** ein Büro-Benutzer einen Schlüssel mit Namen und Laufzeit erzeugt
- **THEN** erhält er einmalig den Klartextschlüssel und der Server speichert nur dessen Hash

#### Scenario: Schlüssel widerrufen

- **WHEN** ein Büro-Benutzer einen Schlüssel widerruft
- **THEN** werden weitere Aufrufe mit diesem Schlüssel mit `401` abgelehnt

#### Scenario: Letzte Nutzung

- **WHEN** ein Client sich mit einem Schlüssel authentifiziert, der noch nie oder vor über einer Minute genutzt wurde
- **THEN** zeigt die Schlüsselliste für ihn den Zeitpunkt dieser Anfrage als `lastUsedAt`, und die App zeigt „Zuletzt genutzt: …“ statt „Noch nie genutzt“

#### Scenario: Schlüsselliste für andere Rollen

- **WHEN** eine Teamleitung, eine Feldkraft oder ein Kundenbenutzer die API-Schlüssel des Mandanten abruft
- **THEN** antwortet die API mit `403 Forbidden`

### Requirement: Audit und Missbrauchsschutz

Das System SHALL jeden MCP-Aufruf mit Schlüssel-ID, Benutzer, Rolle, Tool und Ergebnis protokollieren. Fehlgeschlagene Authentifizierungen MUST ohne Preisgabe von Schlüssel- oder Benutzerdaten beantwortet werden.

#### Scenario: Aufruf protokollieren

- **WHEN** ein externer Assistent `list_clients` aufruft
- **THEN** enthält der Audit-Trail den Schlüssel, den Benutzer und das Ergebnis

#### Scenario: Ungültiger Schlüssel

- **WHEN** ein Client einen unbekannten Schlüssel sendet
- **THEN** antwortet der Server mit `401` und ohne Hinweis, ob der Schlüssel existiert

### Requirement: Ratenbegrenzung und Adressbindung

Das System SHALL Anfragen mit API-Schlüsseln pro Schlüssel begrenzen (Token-Bucket, konfigurierbar über `API_KEY_RATE_LIMIT_PER_MINUTE`, Standard 60) und bei Überschreitung mit `429 Too Many Requests` und `Retry-After` beantworten. Ein API-Schlüssel MAY eine Liste erlaubter IP-Adressen oder CIDR-Bereiche tragen; Anfragen von anderen Adressen MUST mit `403 Forbidden` abgelehnt werden. Eine leere Liste erlaubt jede Adresse. Die Adressprüfung MUST vor der Ratenbegrenzung erfolgen. Als Client-Adresse MUST die TCP-Adresse des Aufrufers gelten; nur der konfigurierte Reverse-Proxy (`TRUSTED_PROXY_CIDR`) darf sie über `X-Forwarded-For` setzen. Ist `CLIENT_IP_HEADER` gesetzt, aber fehlt der Header oder ist er ungültig, MUST die Anfrage mit einem adressgebundenen Schlüssel mit `403` abgelehnt werden.

#### Scenario: Limit überschritten

- **WHEN** ein Schlüssel mehr Anfragen sendet, als sein Budget erlaubt
- **THEN** antwortet der Server mit `429` und `Retry-After`, und andere Schlüssel bleiben unbeeinflusst

#### Scenario: Nicht erlaubte Adresse

- **WHEN** ein Schlüssel mit Adressbindung von einer nicht erlaubten Adresse genutzt wird
- **THEN** antwortet der Server mit `403`, auch wenn die Anfrage Weiterleitungs-Header mit einer erlaubten Adresse enthält

#### Scenario: Weiterleitungs-Header aus dem LAN

- **WHEN** ein Host, der nicht der konfigurierte Proxy ist, `X-Forwarded-For` mit einer erlaubten Adresse sendet
- **THEN** ignoriert der Webserver den Header und die API prüft die tatsächliche Adresse des Hosts

### Requirement: Workflow-Auslösung

Der MCP-Server SHALL Schreib-Workflows wie Urlaubsgenehmigung, Einsatzplanung, Kundenanlage und Fahrtkostenfreigabe als Tools bereitstellen. Jedes Schreib-Tool MUST dieselben Validierungen und Audit-Regeln wie die entsprechende API-Aktion verwenden.

#### Scenario: Urlaub über MCP genehmigen

- **WHEN** ein berechtigter Assistent `approve_absence` mit einem offenen Antrag aufruft
- **THEN** wird der Antrag genehmigt, der Saldo aktualisiert und der Aufruf protokolliert
