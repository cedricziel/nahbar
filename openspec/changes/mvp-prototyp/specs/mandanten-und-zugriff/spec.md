# Spec Delta

## Purpose

Mandantenfähige Basis für mehrere Betreuungsträger: Jeder Datensatz gehört zu genau einem Träger, Zugriff gibt es nur nach Anmeldung und passender Rolle.

## ADDED Requirements

### Requirement: Mandantentrennung

Das System SHALL jeden fachlichen Datensatz genau einem Mandanten zuordnen. Die API MUST den Mandanten ausschließlich aus der authentifizierten Sitzung ableiten und niemals aus einem vom Client übergebenen `tenant_id`.

#### Scenario: Fremden Kunden abrufen

- **WHEN** ein Benutzer von Träger A einen Kunden von Träger B über die API abruft
- **THEN** antwortet die API mit `404 Not Found` und gibt keine Daten des anderen Trägers preis

#### Scenario: Verweis auf fremde Datensätze

- **WHEN** ein Benutzer von Träger A eine Einsatzserie mit Kunde, Mitarbeiter oder Leistungsart von Träger B anlegt oder eine Rechnung auf einen Kostenträger von Träger B ausstellt
- **THEN** antwortet die API mit `404 Not Found` und legt nichts an

#### Scenario: Mandant beim Anlegen ignorieren

- **WHEN** ein Client beim Anlegen eines Kunden eine fremde `tenant_id` mitschickt
- **THEN** wird der Datensatz dem Mandanten der Sitzung zugeordnet

#### Scenario: Fremdverweis an der API vorbei

- **WHEN** ein Datensatz von Träger A direkt in der Datenbank auf einen Datensatz von Träger B verweisen soll, etwa ein Einsatz auf eine fremde Leistungsart
- **THEN** lehnt die Datenbank das Schreiben mit einer Fremdschlüsselverletzung ab, weil jeder Verweis zwischen Mandantentabellen den Mandanten einschließt

### Requirement: Anmeldung und Sitzung

Das System SHALL eine Anmeldung per E-Mail und Passwort bereitstellen. Nach erfolgreicher Anmeldung MUST ein zeitlich begrenztes Zugriffstoken ausgegeben werden; abgelaufene oder ungültige Token MUST zu `401 Unauthorized` führen. Fehlgeschlagene Anmeldungen MUST je Client-Adresse und je E-Mail-Adresse begrenzt werden (Standard: 10 Fehlversuche in 15 Minuten, konfigurierbar). Danach MUST das System weitere Anmeldungen mit `429 Too Many Requests` und `Retry-After` ablehnen, auch bei richtigem Passwort. Die Client-Adresse MUST aus dem vom Betreiber konfigurierten Proxy-Header stammen und darf nicht aus frei vom Client gesetzten Headern übernommen werden.

#### Scenario: Erfolgreiche Anmeldung

- **WHEN** ein aktiver Benutzer gültige Zugangsdaten eingibt
- **THEN** erhält er ein Zugriffstoken, seine Rolle und seinen Mandanten

#### Scenario: Falsches Passwort

- **WHEN** ein Benutzer ein falsches Passwort eingibt
- **THEN** antwortet das System mit `401 Unauthorized` und ohne Hinweis, ob die E-Mail existiert

#### Scenario: Zu viele Fehlversuche

- **WHEN** von einer Adresse oder für eine E-Mail-Adresse das Limit an fehlgeschlagenen Anmeldungen erreicht ist
- **THEN** antwortet das System mit `429 Too Many Requests` und `Retry-After`, bis der älteste Fehlversuch aus dem Zeitfenster fällt; eine erfolgreiche Anmeldung setzt nur den Zähler der E-Mail-Adresse zurück

#### Scenario: Abgelaufenes Token

- **WHEN** ein Client ein abgelaufenes Token verwendet
- **THEN** antwortet die API mit `401 Unauthorized`

### Requirement: Rollen und Berechtigungen

Das System SHALL die Rollen `office`, `pdl`, `teamlead`, `field` und `client` unterscheiden. Jede Rolle MUST nur die für sie vorgesehenen Aktionen ausführen dürfen; insbesondere MUST Feldkräfte ausschließlich ihre eigenen Einsätze und Kunden sehen und Kunden MUST ausschließlich ihre eigenen Daten sehen. Teamleitungen MUST auf ihr eigenes Team beschränkt sein: Einsatzserien, Einsätze und Kennzahlen zeigen und ändern nur Mitarbeitende des eigenen Teams. Eine Teamleitung ohne Team MUST keine teambezogenen Daten sehen.

#### Scenario: Feldkraft öffnet Rechnungen

- **WHEN** eine Feldkraft die Rechnungsliste, eine Rechnung oder deren PDF aufruft
- **THEN** antwortet die API mit `403 Forbidden`

#### Scenario: Feldkraft oder Kunde öffnet den Wochenplan

- **WHEN** eine Feldkraft oder ein Kundenbenutzer den Wochenplan oder die Einsatzserien abruft
- **THEN** antwortet die API mit `403 Forbidden`; Feldkräfte sehen ihre Einsätze über die Einsatzliste

#### Scenario: Teamleitung öffnet Rechnungen

- **WHEN** eine Teamleitung die Rechnungsliste, eine Rechnung oder deren PDF aufruft
- **THEN** antwortet die API mit `403 Forbidden`; Rechnungsdaten sind `office`, `pdl` und dem jeweiligen Kunden vorbehalten

#### Scenario: Teamleitung sieht Abrechnungskennzahlen

- **WHEN** eine Teamleitung das Dashboard oder die Kennzahlen des Assistenten abruft
- **THEN** enthalten sie weder offene Rechnungen noch Umsatz

#### Scenario: Teamleitung genehmigt Urlaub

- **WHEN** eine Teamleitung einen Urlaubsantrag eines Mitarbeiters ihres Teams genehmigt
- **THEN** wird der Antrag genehmigt und der Urlaubssaldo aktualisiert

#### Scenario: Teamleitung plant für ein anderes Team

- **WHEN** eine Teamleitung eine Einsatzserie für einen Mitarbeiter eines anderen Teams anlegt, ändert oder löscht
- **THEN** antwortet die API mit `403 Forbidden`; `office` und `pdl` dürfen das weiterhin

#### Scenario: Teamleitung ruft Einsätze eines anderen Teams ab

- **WHEN** eine Teamleitung die Einsatzliste oder einen einzelnen Einsatz eines Mitarbeiters eines anderen Teams abruft
- **THEN** enthält die Liste nur Einsätze des eigenen Teams und der fremde Einsatz antwortet mit `404 Not Found`, auch beim Ein- und Auschecken

#### Scenario: Teamleitung ohne Team öffnet das Dashboard

- **WHEN** eine Teamleitung ohne zugewiesenes Team das Dashboard aufruft
- **THEN** zeigt das Dashboard keine teambezogenen Kennzahlen, statt die Zahlen aller Teams zu liefern

#### Scenario: Kunde sieht fremde Rechnung

- **WHEN** ein Kundenbenutzer eine Rechnung eines anderen Kunden abruft
- **THEN** antwortet die API mit `404 Not Found`

#### Scenario: Kundenbenutzer ohne Kundenzuordnung

- **WHEN** ein Kundenbenutzer ohne zugeordneten Kunden die Rechnungsliste aufruft
- **THEN** ist die Liste leer

### Requirement: Mandantenstammdaten

Das System SHALL Mandanten mit Name, eindeutigem Kürzel, Anschrift, Steuernummer, IK-Nummer, Logo und Zeitzone verwalten. Das Kürzel MUST innerhalb der Installation eindeutig sein.

#### Scenario: Neuen Träger anlegen

- **WHEN** ein Benutzer mit der Rolle `office` einen neuen Träger mit bereits vergebenem Kürzel anlegt
- **THEN** lehnt das System die Anlage mit einem Validierungsfehler ab

### Requirement: Audit-Trail

Das System SHALL Änderungen an abrechnungsrelevanten Daten – Kundenbudget, Leistungspreise, Einsätze, Rechnungen und Fahrtkostensätzen – mit Benutzer, Zeitpunkt und Vorher-/Nachher-Wert protokollieren. Der Audit-Trail MUST unveränderbar sein.

#### Scenario: Preisänderung nachvollziehen

- **WHEN** ein Benutzer den Stundensatz einer Leistungsart ändert
- **THEN** enthält der Audit-Trail einen Eintrag mit altem und neuem Preis sowie dem auslösenden Benutzer

#### Scenario: Rechnung stornieren

- **WHEN** eine ausgestellte Rechnung storniert wird
- **THEN** protokolliert das System Storno, Grund und Benutzer

### Requirement: Zugriffsprotokolle ohne Suchbegriffe

Das System SHALL in den Zugriffsprotokollen von API und Reverse Proxy Methode, Pfad, Status und Client-Adresse festhalten, MUST aber den Query-String nicht protokollieren, weil er Suchbegriffe wie Kundennamen und Filter enthalten kann.

#### Scenario: Kundensuche

- **WHEN** ein Benutzer Kunden mit `GET /api/v1/clients?query=Mustermann` sucht
- **THEN** enthalten die Zugriffsprotokolle von nginx und API den Pfad `/api/v1/clients`, aber nicht den Suchbegriff

### Requirement: Betriebsgeheimnisse und Demo-Daten

Das System SHALL das Passwort der Datenbankrolle der API aus der Betreiberkonfiguration (`APP_DB_PASSWORD`) beziehen und beim Migrieren setzen, sodass kein im Repository veröffentlichtes Passwort im Produktivbetrieb gilt. Der Compose-Stack MUST ohne diese Variable den Start verweigern. Demo-Mandanten mit bekannten Zugangsdaten MUST nur angelegt werden, wenn der Betreiber dies ausdrücklich mit `SEED_DEMO=true` verlangt; der Standard ist, keine Demo-Daten anzulegen.

#### Scenario: Produktivstart ohne Demo-Daten

- **WHEN** der Stack ohne `SEED_DEMO` startet und kein Demo-Mandant existiert
- **THEN** legt der Seed-Dienst keinen Mandanten an

#### Scenario: Passwort der App-Rolle gesetzt

- **WHEN** `migrate` mit `APP_DB_PASSWORD` läuft
- **THEN** meldet sich die API-Rolle nur noch mit diesem Passwort an, auch bei Sonderzeichen im Wert

#### Scenario: Fehlende Variable

- **WHEN** `APP_DB_PASSWORD` in der `.env` fehlt
- **THEN** bricht `docker compose` mit einem Hinweis auf die Variable ab

### Requirement: Sicherheits-Header im Web-Frontend

Der Web-Server SHALL auf jede Antwort, auch auf die durchgereichte API, `Strict-Transport-Security: max-age=31536000`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY` und eine `Permissions-Policy` setzen, die Kamera, Mikrofon und Standort nur der eigenen Origin erlaubt. Eine Content-Security-Policy MUST nur Quellen der eigenen Origin zulassen, WebAssembly für CanvasKit erlauben und `frame-ancestors 'none'` enthalten. Der Server MUST seine Version nicht preisgeben.

#### Scenario: App mit Sicherheits-Headern

- **WHEN** ein Browser die Web-App lädt
- **THEN** tragen HTML, Skripte und API-Antworten die Sicherheits-Header, und die App startet ohne CSP-Verstöße

#### Scenario: Einbettung in fremde Seite

- **WHEN** eine fremde Seite die App in einem Frame lädt
- **THEN** verweigert der Browser die Anzeige

### Requirement: Anmeldung ohne vorbelegte Zugangsdaten

Die Anmeldemaske SHALL leer starten. Demo-Zugangsdaten MUST nur vorbelegt und angezeigt werden, wenn die App mit `--dart-define=DEMO=true` gebaut wurde.

#### Scenario: Regulärer Build

- **WHEN** die Anmeldemaske eines regulären Builds geöffnet wird
- **THEN** sind E-Mail und Passwort leer und kein Demo-Zugang wird angezeigt

#### Scenario: Demo-Build

- **WHEN** die App mit `--dart-define=DEMO=true` gebaut wurde
- **THEN** sind E-Mail und Passwort des Demo-Kontos vorbelegt
