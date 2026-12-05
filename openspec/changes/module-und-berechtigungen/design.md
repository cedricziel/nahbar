# Design

## Kontext

Die API kennt fünf feste Rollen. `requireRoles(...)` schützt Routen in `server.go`, Handler grenzen Daten mit `c.Role == "field"` oder `"teamlead"` ein, Werkzeuge tragen `Roles []string`, `users.role` hat eine `CHECK`-Einschränkung, und die App spiegelt alles in `access.dart`. Funktionen lassen sich nicht abschalten.

## Entscheidungen

### Module im Code

Ein Katalog in `internal/api` beschreibt jedes Modul: Schlüssel, Name, vorausgesetzte Module, Berechtigungen, Routen und Werkzeuge. Jedes Modul registriert seine Routen in einer eigenen Datei (`routes_<modul>.go`), `server.go` ruft nur noch die Module der Reihe nach auf. Handler bleiben vorerst im Paket `api`; eine Aufteilung in Unterpakete ist ein späterer, rein technischer Schritt.

Erster Modulschnitt:

| Modul | Setzt voraus | Inhalt |
| --- | --- | --- |
| `kern` (immer an) | – | Anmeldung, Übersicht, Klienten, Mitarbeitende, Kataloge, Zugänge, Rollen, Module, Mandant, API-Schlüssel, Datenschutz, Feiertage |
| `einsatzplanung` | `kern` | Dienstplan, Zuordnungen, Veröffentlichen, Auslastung |
| `einsaetze` | `kern` | Einsätze lesen, Check-in/-out, Anhänge, Umplanen, Vertretung, Leistungsnachweise |
| `abwesenheiten` | `kern` | Urlaub, Krankheit, Freigabe, betroffene Einsätze |
| `fahrtkosten` | `einsaetze` | Fahrten, Korrekturen, Kilometersätze, Fahrtkostenabrechnungen |
| `abrechnung` | `einsaetze` | Rechnungen, Budgets, Zahlungen, Storno |
| `mahnwesen` | `abrechnung` | Mahnstufen, Mahnschreiben, Mahngebühren |
| `buchhaltungsexport` | `abrechnung` | DATEV-Export und Einstellungen |
| `kundendokumente` | `kern` | Dokumente an Klienten |
| `assistent` | `kern` | Chat-Assistent und MCP-Schnittstelle |
| `webhooks` | `kern` | Abonnements und Zustellungen |

### Module je Mandant

`tenants.disabled_modules TEXT[]` speichert die ausgeschalteten Module. Ein Modul ist aktiv, wenn es nicht ausgeschaltet ist und alle Voraussetzungen aktiv sind. Ein neues Modul ist damit für bestehende Mandanten an, außer eine seiner Voraussetzungen ist aus; dann bleibt es aus, bis die Voraussetzung wieder an ist. Eine Middleware prüft vor der Berechtigung, ob das Modul der Route aktiv ist, und antwortet sonst mit 404, damit ein abgeschaltetes Modul wie nicht vorhanden wirkt. Ausschalten verweigert das System mit 409, solange ein aktives Modul es voraussetzt; Einschalten verweigert es, solange eine Voraussetzung aus ist. Hintergrundjobs eines Moduls (z. B. Webhook-Verteiler) überspringen Mandanten, bei denen es aus ist. Das Ausschalten selbst löscht nichts; Aufbewahrungsjob und Betroffenenrechte des Kerns laufen weiter und löschen auch Daten ausgeschalteter Module nach ihren Fristen.

### Berechtigungen und Reichweite

Eine Berechtigung hat die Form `<bereich>.<aktion>`, z. B. `rechnungen.ausstellen`. Datenbezogene Berechtigungen tragen eine Reichweite: `alle` (ganzer Mandant), `team` (Mitarbeitende der geleiteten Teams und deren Klienten, wie heute bei `teamlead`, dazu stets die eigenen Datensätze, damit `team` alles umfasst, was `eigene` umfasst) oder `eigene` (verknüpfte Mitarbeiterin bzw. verknüpfte Kundin). Gespeichert wird `einsaetze.lesen:team`. Der Katalog im Code legt je Berechtigung fest, welche Reichweiten zulässig sind, und ist über `GET /api/v1/permissions` abrufbar.

Handler fragen `scope(c, "einsaetze.lesen")` statt Rollennamen ab und bauen daraus ihre Filter. Damit ersetzt eine Funktion die heutigen Zweige für `field`, `teamlead` und `client`.

### Rollen

- **Systemrollen:** `buero`, `pdl`, `teamleitung`, `betreuungskraft`, `kunde`. Ihre Berechtigungen stehen im Code, entsprechen exakt dem heutigen Zugriff und sind nicht bearbeitbar. So erhalten sie neue Berechtigungen automatisch mit dem Katalog. `buero` hat stets alle Berechtigungen.
- **Eigene Rollen:** Tabelle `roles` (Mandant, Schlüssel, Name, Art `personal` oder `kunde`, Berechtigungen `TEXT[]`) mit RLS wie alle Mandantentabellen. Eigene Rollen lassen sich als Kopie einer Systemrolle anlegen.
- **Zuordnung:** Tabelle `user_roles (user_id, role_key)`. Ein Zugang hat mindestens eine Rolle; alle Rollen haben dieselbe Art wie der Zugang. Die Art ergibt sich aus der Verknüpfung: mit einer Kundin oder einem Kunden verknüpft heißt `kunde`, sonst `personal`. Zugänge ohne Verknüpfung (z. B. Demo- und Altzugänge des Büros) bleiben zulässig und sind `personal`; ihre Reichweite `eigene` umfasst keine Datensätze.
- Die effektiven Rechte sind die Vereinigung; je Berechtigung gilt die weiteste Reichweite (`alle` > `team` > `eigene`).

### Schutz vor Rechteausweitung

Ein Zugang A darf einen Zugang B nur verwalten, eine Rolle R nur vergeben und eine eigene Rolle nur anlegen, ändern oder löschen, wenn die Rechte von B bzw. R (vorher und nachher) eine Teilmenge der Rechte von A sind. Verglichen werden die tatsächlich erreichbaren Datensätze, nicht nur die Bezeichnung der Reichweite: `alle` enthält jede Reichweite; `team` von B ist nur enthalten, wenn A dieselbe Berechtigung mit `alle` hat oder mit `team`, B nur Teams leitet, die auch A leitet, und B's eigene Datensätze in A's Reichweite liegen; `eigene` von B ist nur enthalten, wenn A die Berechtigung mit `alle` hat, B dieselbe verknüpfte Person hat oder A sie mit `team` hat und B's verknüpfte Person in A's Teams liegt. Für Rollen R ohne Zugang gilt der strengste Fall: `team` in R verlangt `alle` bei A. Das ersetzt `pdlManagedRoles`. Bewusste Abweichung vom bisherigen Zugriff: `pdl` darf künftig auch `pdl` vergeben, weil diese Rolle keine Rechte über die eigenen hinaus hat; `buero` bleibt für `pdl` gesperrt. Unverändert gilt: niemand ändert die eigenen Rollen, sperrt sich selbst oder erzeugt für sich einen Reset-Link. Mindestens ein aktiver Zugang MUST die Rolle `buero` behalten.

### Sitzung und Token

Das JWT enthält keine Rolle mehr. Damit ein solches Token nach einem Rückweg nicht von der alten Version angenommen wird (sie liest eine fehlende Rolle als leere Rolle), signiert die neue Version ihre Tokens mit einem eigenen Schlüssel, der aus `JWT_SECRET` und einer Versionskennung abgeleitet ist, und trägt eine eigene Zielgruppe ein. Die alte Version kann neue Tokens nicht prüfen und antwortet mit 401; umgekehrt nimmt die neue Version keine alten Tokens an. `tenantTx` prüft bereits je Anfrage die Sitzungsversion; dieselbe Abfrage liefert künftig die effektiven Berechtigungen und die aktiven Module. Rechte wirken damit sofort, ohne Token zu erneuern. Eine Änderung der Rollen eines Zugangs erhöht weiter die Sitzungsversion. Eine geänderte eigene Rolle wirkt bei der nächsten Anfrage aller Zugänge mit dieser Rolle. API-Schlüssel erhalten die Rechte ihres Zugangs. Das Audit-Protokoll speichert statt der Rolle die sortierten Rollenschlüssel.

`/me` und die Login-Antwort liefern `roles` (Schlüssel und Name), `permissions` und `modules`; `role` entfällt.

### Migration

Die Migration ist rein additiv, damit der Hive-Rückweg „vorheriges Image gegen dieselbe Datenbank starten“ weiter funktioniert. Sie legt `roles`, `user_roles` und `tenants.disabled_modules` an und überträgt `users.role` (`office`→`buero`, `pdl`→`pdl`, `teamlead`→`teamleitung`, `field`→`betreuungskraft`, `client`→`kunde`). Die Spalte `users.role` mit ihren bisherigen Werten und `lookup_login`/`lookup_api_key` mit ihrer bisherigen Signatur bleiben erhalten; die neue Version liest Rollen über neue Funktionen. Bei jeder Rollenänderung schreibt die API in `users.role` die alte Rolle, die den neuen Rollen am nächsten kommt, ohne mehr Rechte zu geben: die höchste alte Rolle, deren Rechte vollständig in den effektiven Rechten des Zugangs liegen. Gibt es keine solche Rolle (z. B. eine eigene Rolle nur für Rechnungen), ist der Zugang für die alte Version gesperrt: Die beibehaltenen `lookup_login` und `lookup_api_key` liefern für ihn keinen Treffer, die neuen Funktionen schon. Ein zurückgerolltes Image gibt damit nie mehr Rechte als die neue Version und sperrt im Zweifel. Tokens der neuen Version prüft es nicht (siehe „Sitzung und Token“), alle müssen sich nach einem Rückweg neu anmelden. Erst eine spätere Änderung entfernt `users.role`, wenn kein Rückweg vor diese Version mehr nötig ist. Die Migration erhöht die Sitzungsversion aller Zugänge, weil neue Tokens keine Rolle mehr tragen.

### App

`access.dart` ordnet jeder Seite ein Modul und eine Berechtigung zu und liest beides aus `/me`. Die Startseite richtet sich nach den Rechten: Übersicht bei `uebersicht.lesen`, sonst „Meine Einsätze“ bei `einsaetze.durchfuehren`, sonst „Meine Betreuung“ für Kundenzugänge. Neu sind die Einstellungsseiten „Module“ und „Rollen“ sowie eine Mehrfachauswahl der Rollen auf „Benutzer & Zugänge“.

## Datenschutz und Aufbewahrung

Ausgeschaltete Module löschen keine Daten; Aufbewahrungsfristen laufen weiter, der Aufbewahrungsjob gehört zum Kern. Standort- und Rechnungsdaten sind nur mit der passenden Berechtigung und Reichweite lesbar; die Reichweiten bilden die heutigen Grenzen exakt ab (Kunden sehen nur eigene, veröffentlichte Einsätze, vom Personal nur den Vornamen).

## Deployment (Hive)

Eine additive Migration, keine neuen Dienste und keine Änderung am Compose-Stack. Nach dem Deploy müssen sich alle Benutzer neu anmelden. Rückweg: vorheriges Image starten; eigene Rollen, Mehrfachrollen und ausgeschaltete Module wirken dann nicht, jeder Zugang hat höchstens seine bisherige Rolle. Nach einem Rückweg und erneutem Deploy gleicht die API `users.role` nicht rückwärts ab; im Rückweg geänderte Rollen muss das Büro prüfen.

## Risiken

- **Großer Umbau der Prüfungen:** Jede Route und jeder Handler ändert sich. Gegenmittel: Die Systemrollen entsprechen exakt den alten Rollen, und die Sicherheitssuite prüft jede Route je Systemrolle vor und nach dem Umbau.
- **Konflikte mit offenen PRs**, die Routen oder Werkzeuge ergänzen: Sie müssen nach dem Merge ihre Route einem Modul und einer Berechtigung zuordnen.
- **Fehlkonfiguration durch eigene Rollen:** Der Ausweitungsschutz und die nicht bearbeitbare Rolle `buero` verhindern, dass ein Mandant sich aussperrt oder Rechte erschleicht.
