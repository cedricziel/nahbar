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

Der MCP-Server SHALL in `tools/list` ausschließlich die Tools zurückgeben, die die Rolle des authentifizierten Benutzers ausführen darf. Jedes Tool MUST Name, Beschreibung und JSON-Schema enthalten sowie `annotations` mit deutschem `title` und den Hinweisen `readOnlyHint`, `destructiveHint`, `idempotentHint` und `openWorldHint`. Lesende Tools MUST als `readOnlyHint: true` gekennzeichnet sein, schreibende als `false`. Kein Tool MUST `openWorldHint: true` tragen, weil alle nur Daten des eigenen Mandanten berühren. Ein Registry-Test MUST Tools ohne Titel oder mit widersprüchlichen Hinweisen abweisen.

#### Scenario: Feldkraft listet Tools

- **WHEN** eine Feldkraft `tools/list` aufruft
- **THEN** enthält die Antwort ausschließlich `whoami`, `list_today_visits`, `list_visits`, `list_travel_statements`, `list_absences`, `absence_balance` und die Tools für eigene Abwesenheiten und Fahrtkostenabrechnungen (`request_absence`, `cancel_absence`, `submit_travel_statement`)

#### Scenario: Kunde listet Tools

- **WHEN** ein Benutzer der Rolle `client` `tools/list` aufruft
- **THEN** enthält die Antwort ausschließlich `whoami`, `list_my_invoices` und `list_my_visits`

#### Scenario: Büro listet Tools

- **WHEN** ein Benutzer der Rolle `office` `tools/list` aufruft
- **THEN** enthält die Antwort alle für Büro freigegebenen Tools

#### Scenario: Annotationen eines schreibenden Tools

- **WHEN** ein Client `tools/list` aufruft
- **THEN** trägt `approve_absence` `readOnlyHint: false` und `destructiveHint: false`, und `list_clients` trägt `readOnlyHint: true`

### Requirement: Erneute Rechteprüfung bei Ausführung

Der MCP-Server SHALL bei `tools/call` die Rolle erneut prüfen und nicht freigegebene Aufrufe ablehnen, auch wenn das Tool zuvor gelistet wurde. Der Fehler MUST als Tool-Ergebnis mit `isError: true` zurückkommen.

#### Scenario: Verbotener Aufruf

- **WHEN** eine Feldkraft `budget_warnings` aufruft
- **THEN** antwortet der Server mit `isError: true` und dem Hinweis, dass das Tool für die Rolle nicht verfügbar ist

### Requirement: Strukturierte Tool-Ergebnisse

Der MCP-Server SHALL bei erfolgreichem `tools/call` das Ergebnis zusätzlich als JSON-Objekt in `structuredContent` zurückgeben. Der Text in `content` MUST dasselbe Objekt als serialisiertes JSON enthalten. Ist das Ergebnis kein Objekt, MUST es unter dem Schlüssel `result` eingewickelt werden. Bei `isError: true` MUST `structuredContent` fehlen. Das System SHALL kein `outputSchema` veröffentlichen, solange die Ergebnisformen nicht für jedes Tool zugesichert sind.

#### Scenario: Ergebnis als Objekt

- **WHEN** ein Client `list_clients` aufruft
- **THEN** enthält `structuredContent` dasselbe Objekt wie das JSON in `content[0].text`

### Requirement: Eindeutige Zuordnung in Schreib-Tools

Schreib-Tools, die Personen oder Datensätze auflösen, SHALL Name oder ID als gleichwertige Angabe akzeptieren (`absenceId`, `statementId`, `employeeId`, `clientId`, `payerId` neben `employeeName`, `clientName`, `payerName`) und das in den Beschreibungen ausdrücken. Das Eingabe-Schema MUST auf oberster Ebene ein einfaches `type: object` bleiben, ohne `anyOf`, `oneOf`, `allOf` oder `not`, weil gängige LLM-APIs solche Schemas ablehnen; die Namen- und ID-Felder sind dort optional. Fehlt jede Angabe, MUST das Tool mit `isError: true` antworten. Passt ein Name auf mehrere Datensätze, MUST das Tool mit `isError: true` antworten, die Kandidaten mit ihren IDs auflisten und nichts ändern; ein Name, der genau einen Datensatz vollständig trifft, ist eindeutig. Ein unbekannter oder mehrdeutiger Kostenträger bei `create_client` MUST den Aufruf ablehnen. Die Auflösung per ID MUST dieselbe Mandanten- und Team-Bindung wie die per Name einhalten. Lesende Tools, die Kunden, Mitarbeitende, Anträge, Einsätze oder Rechnungen liefern, MUST deren IDs mitliefern.

#### Scenario: Mehrdeutiger Name

- **WHEN** ein Assistent `approve_absence` mit `employeeName` aufruft und zwei Mitarbeitende mit offenem Antrag passen
- **THEN** antwortet das Tool mit `isError: true`, nennt beide Anträge samt `absenceId` und `employeeId` und genehmigt keinen

#### Scenario: Aufruf per ID

- **WHEN** ein Assistent `approve_travel_statement` mit `statementId` aufruft
- **THEN** wird genau diese Abrechnung genehmigt

#### Scenario: Teamleitung und fremde ID

- **WHEN** eine Teamleitung `approve_absence` oder `plan_visit` mit der `employeeId` einer Person aus einem anderen Team aufruft
- **THEN** antwortet das Tool mit `isError: true` und ändert nichts

### Requirement: Lesende Tools für Zeiträume, Abrechnungen, Abwesenheiten und Kunden

Der MCP-Server SHALL lesende Tools anbieten, die die Zugriffsregeln der gleichnamigen REST-Listen übernehmen: Feldkräfte sehen ausschließlich ihre eigenen Datensätze, Teamleitungen Einsätze und Abwesenheiten aller Teams, Fahrten und Fahrtkostenabrechnungen aber nur die ihres Teams, `client` nur die des eigenen Kunden. `list_visits` MUST einen Zeitraum aus `from` und `to` (JJJJ-MM-TT, Standard heute, höchstens 31 Tage) sowie Mitarbeiter:in und Kunde per Name oder ID als Filter entgegennehmen; `list_today_visits` MUST erhalten bleiben. `list_trips` MUST einen optionalen `month` (JJJJ-MM, Standard der laufende Monat) annehmen. `list_travel_statements` MUST Abrechnungen mit ID nach `month` und `status` filtern, damit deren ID als `statementId` für `approve_travel_statement` dient. `list_absences` MUST Anträge aller Status nach `status`, Zeitraum (höchstens 366 Tage) und Mitarbeiter:in filtern, `absence_balance` Anspruch, Übertrag, genehmigte und beantragte Tage sowie Resturlaub eines Jahres liefern. Für `client` MUST `list_my_invoices` die eigenen Rechnungen ohne Entwürfe und `list_my_visits` die eigenen veröffentlichten Einsätze mit dem Vornamen der Betreuungskraft liefern, ohne Zeitraum für die nächsten 30 Tage. Ein ungültiges Datum, ein Zeitraum mit Ende vor Beginn oder über der Obergrenze und ein unbekannter Status MUST als `isError: true` zurückkommen. Eine Feldkraft MUST mit fremder `employeeId` weiterhin nur die eigenen Daten erhalten. Eine Teamleitung MUST Mitarbeitende anderer Teams in `list_visits`, `list_absences` und `absence_balance` finden, in `list_trips` und `list_travel_statements` nicht.

#### Scenario: Einsätze einer Woche

- **WHEN** `office` `list_visits` mit `from` und `to` aus einer Woche aufruft
- **THEN** enthält die Antwort die Einsätze aller Mitarbeitenden in diesem Zeitraum samt `id`, `clientId` und `employeeId`

#### Scenario: Zeitraum zu lang

- **WHEN** `list_visits` mit einem Zeitraum von mehr als 31 Tagen aufgerufen wird
- **THEN** antwortet das Tool mit `isError: true` und nennt die Obergrenze

#### Scenario: Feldkraft sieht nur eigene Einsätze

- **WHEN** eine Feldkraft `list_visits` mit der `employeeId` einer Kollegin aufruft
- **THEN** enthält die Antwort ausschließlich ihre eigenen veröffentlichten Einsätze

#### Scenario: Teamleitung und fremdes Team

- **WHEN** Nicole als Teamleitung von Team Nord `list_visits`, `list_absences` und `absence_balance` mit dem Namen von Sandra aus Team Süd und danach `list_travel_statements` aufruft
- **THEN** liefern die ersten drei Tools Sandras Einsätze, Anträge und Urlaubskonto, und `list_travel_statements` zeigt nur Abrechnungen von Team Nord

#### Scenario: Abrechnung finden und genehmigen

- **WHEN** `office` `list_travel_statements` mit `status` `submitted` aufruft und die zurückgegebene `id` als `statementId` an `approve_travel_statement` übergibt
- **THEN** wird genau diese Abrechnung genehmigt

#### Scenario: Urlaubskonto

- **WHEN** eine Feldkraft `absence_balance` ohne Angaben aufruft
- **THEN** enthält die Antwort ihr eigenes Konto mit `entitlement`, `carryover`, `approved`, `pending`, `remaining` und `available`

#### Scenario: Kunde sieht nur Eigenes

- **WHEN** ein Kunde `list_my_invoices` oder `list_my_visits` aufruft
- **THEN** enthält die Antwort nur Rechnungen ohne Entwürfe und veröffentlichte Einsätze des eigenen Kunden, die Betreuungskraft nur mit Vornamen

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

Der MCP-Server SHALL Schreib-Workflows wie Urlaubsgenehmigung und -ablehnung, Beantragen und Stornieren von Abwesenheiten, Einsatzplanung, Kundenanlage, Fahrtkostenfreigabe, -einreichung und -ablehnung, Rechnungsstellung, Zahlungserfassung sowie das Verschieben und Übergeben von Einsätzen als Tools bereitstellen. Jedes Schreib-Tool MUST dieselben Validierungen, Nebenwirkungen und Audit-Regeln wie die entsprechende API-Aktion verwenden; beide MUST dieselbe Funktion aufrufen, damit sie nicht auseinanderlaufen.

#### Scenario: Urlaub über MCP genehmigen

- **WHEN** ein berechtigter Assistent `approve_absence` mit einem offenen Antrag aufruft
- **THEN** wird der Antrag genehmigt, der Saldo aktualisiert und der Aufruf protokolliert

### Requirement: Abwesenheiten und Fahrtkostenabrechnungen über MCP

Die Tools `reject_absence` und `reject_travel_statement` SHALL den Rollen `office`, `pdl` und `teamlead` vorbehalten sein, `request_absence`, `cancel_absence` und `submit_travel_statement` zusätzlich der Rolle `field`. Sie MUST dieselbe Funktion wie die REST-Aktionen `POST /absences`, `POST /absences/{id}/reject`, `POST /absences/{id}/cancel`, `POST /travel-statements/{id}/reject` und `POST /travel-statements/{id}/submit` ausführen und damit Prüfungen, Statuswechsel, Urlaubssaldo und Audit-Einträge (`create`, `reject`, `cancel`, `submit`) übernehmen. Feldkräfte MUST nur eigene Abwesenheiten und Abrechnungen erreichen, `request_absence` legt für sie immer für die eigene Mitarbeiter:in an. Teamleitungen MUST nur Personen des eigenen Teams erreichen. Ein Statuswechsel, den die API verweigert, etwa das Ablehnen eines genehmigten Antrags, MUST als `isError: true` zurückkommen und nichts ändern. `reject_travel_statement` MUST einen Grund verlangen. Alle Tools außer `request_absence`, das einen neuen Datensatz anlegt, MUST als idempotent gekennzeichnet sein, weil eine Wiederholung am Status scheitert.

#### Scenario: Antrag über MCP ablehnen

- **WHEN** ein berechtigter Assistent `reject_absence` mit einem offenen Antrag und einem Grund aufruft
- **THEN** ist der Antrag abgelehnt, der Grund steht als Notiz am Antrag, und der Audit-Eintrag `reject` entspricht dem der REST-Aktion

#### Scenario: Ablehnen im falschen Status

- **WHEN** ein Assistent `reject_absence` für einen genehmigten Antrag oder `reject_travel_statement` für einen Entwurf aufruft
- **THEN** antwortet das Tool mit `isError: true` und der Datensatz bleibt unverändert

#### Scenario: Feldkraft beantragt Urlaub

- **WHEN** eine Feldkraft `request_absence` mit Art, `from` und `to` aufruft
- **THEN** entsteht der Antrag für ihren eigenen Datensatz mit denselben Prüfungen wie in der App (Überschneidung, Resturlaub, Jahreswechsel), auch wenn sie eine andere Mitarbeiter:in angibt

#### Scenario: Feldkraft und fremde Datensätze

- **WHEN** eine Feldkraft `cancel_absence` oder `submit_travel_statement` für Daten einer anderen Mitarbeiter:in aufruft
- **THEN** antwortet das Tool mit `isError: true` und ändert nichts

#### Scenario: Teamleitung und fremdes Team

- **WHEN** eine Teamleitung `reject_absence`, `cancel_absence`, `reject_travel_statement` oder `submit_travel_statement` für eine Person eines anderen Teams aufruft
- **THEN** antwortet das Tool mit `isError: true` und ändert nichts

### Requirement: Rechnungen und Einsätze über MCP

Die Tools `issue_invoice` und `mark_invoice_paid` SHALL den Rollen `office` und `pdl` vorbehalten sein, `reschedule_visit` und `substitute_visit` den Rollen `office`, `pdl` und `teamlead`. Das lesende Tool `list_draft_invoices` (`office`, `pdl`) MUST die IDs der Rechnungsentwürfe liefern. `issue_invoice` MUST wie `POST /invoices/{id}/issue` einen Entwurf ausstellen und ablehnen, wenn Positionen, Bankverbindung oder Versichertennummer fehlen. Für Einsätze ohne Unterschrift, eine nicht abgedeckte Abtretungserklärung und eine Budgetüberschreitung MUST es dieselbe ausdrückliche Bestätigung verlangen wie die REST-Route (`confirmUnsigned`, `confirmAssignment`, `overrideBudget` mit `overrideReason`) und das Argument in der Fehlermeldung nennen. `mark_invoice_paid` MUST nur ausgestellte Rechnungen bezahlen und eine bezahlte unverändert lassen. `reschedule_visit` und `substitute_visit` MUST harte Konflikte ablehnen, weiche als `warnings` zurückgeben und Einsätze oder Mitarbeitende anderer Teams für eine Teamleitung verweigern. Alle vier Schreib-Tools MUST die Audit-Einträge der REST-Aktion (`issue`, `pay`, `reschedule`, `substitute`) schreiben und als idempotent gekennzeichnet sein, weil eine Wiederholung nichts mehr ändert.

#### Scenario: Rechnung über MCP ausstellen

- **WHEN** ein Büro-Benutzer `issue_invoice` mit der ID eines Entwurfs aufruft
- **THEN** ist die Rechnung ausgestellt, trägt eine Rechnungsnummer, und der Audit-Trail enthält den Eintrag `issue`

#### Scenario: Abtretungserklärung deckt den Zeitraum nicht ab

- **WHEN** `issue_invoice` für eine Rechnung an die Pflegekasse ohne `confirmAssignment` aufgerufen wird und die Abtretungserklärung den Zeitraum nicht abdeckt
- **THEN** antwortet das Tool mit `isError: true`, nennt `confirmAssignment` und lässt den Entwurf unverändert

#### Scenario: Teamleitung stellt keine Rechnung aus

- **WHEN** eine Teamleitung oder Feldkraft `issue_invoice` oder `mark_invoice_paid` aufruft
- **THEN** antwortet der Server mit `isError: true` und ändert nichts

#### Scenario: Teamleitung verschiebt fremden Einsatz

- **WHEN** eine Teamleitung `reschedule_visit` oder `substitute_visit` für einen Einsatz eines anderen Teams aufruft
- **THEN** antwortet das Tool mit `isError: true` und ändert den Einsatz nicht
