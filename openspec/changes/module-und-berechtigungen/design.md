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

`tenants.disabled_modules TEXT[]` speichert die ausgeschalteten Module. Neue Module sind damit für bestehende Mandanten an. Eine Middleware prüft vor der Berechtigung, ob das Modul der Route aktiv ist, und antwortet sonst mit 404, damit ein abgeschaltetes Modul wie nicht vorhanden wirkt. Ausschalten verweigert das System mit 409, solange ein aktives Modul es voraussetzt; Einschalten verweigert es, solange eine Voraussetzung aus ist. Hintergrundjobs eines Moduls (z. B. Webhook-Verteiler) überspringen Mandanten, bei denen es aus ist. Daten bleiben unverändert.

### Berechtigungen und Reichweite

Eine Berechtigung hat die Form `<bereich>.<aktion>`, z. B. `rechnungen.ausstellen`. Datenbezogene Berechtigungen tragen eine Reichweite: `alle` (ganzer Mandant), `team` (Mitarbeitende der geleiteten Teams und deren Klienten, wie heute bei `teamlead`) oder `eigene` (verknüpfte Mitarbeiterin bzw. verknüpfte Kundin). Gespeichert wird `einsaetze.lesen:team`. Der Katalog im Code legt je Berechtigung fest, welche Reichweiten zulässig sind, und ist über `GET /api/v1/permissions` abrufbar.

Handler fragen `scope(c, "einsaetze.lesen")` statt Rollennamen ab und bauen daraus ihre Filter. Damit ersetzt eine Funktion die heutigen Zweige für `field`, `teamlead` und `client`.

### Rollen

- **Systemrollen:** `buero`, `pdl`, `teamleitung`, `betreuungskraft`, `kunde`. Ihre Berechtigungen stehen im Code, entsprechen exakt dem heutigen Zugriff und sind nicht bearbeitbar. So erhalten sie neue Berechtigungen automatisch mit dem Katalog. `buero` hat stets alle Berechtigungen.
- **Eigene Rollen:** Tabelle `roles` (Mandant, Schlüssel, Name, Art `personal` oder `kunde`, Berechtigungen `TEXT[]`) mit RLS wie alle Mandantentabellen. Eigene Rollen lassen sich als Kopie einer Systemrolle anlegen.
- **Zuordnung:** Tabelle `user_roles (user_id, role_key)`. Ein Zugang hat mindestens eine Rolle; alle Rollen haben dieselbe Art wie seine Verknüpfung.
- Die effektiven Rechte sind die Vereinigung; je Berechtigung gilt die weiteste Reichweite (`alle` > `team` > `eigene`).

### Schutz vor Rechteausweitung

Ein Zugang A darf einen Zugang B nur verwalten, eine Rolle R nur vergeben und eine eigene Rolle nur anlegen, ändern oder löschen, wenn die Rechte von B bzw. R (vorher und nachher) eine Teilmenge der Rechte von A sind, Reichweiten eingeschlossen. Das ersetzt `pdlManagedRoles`. Folge: `pdl` darf künftig auch `pdl` vergeben, weil diese Rolle keine Rechte über die eigenen hinaus hat; `buero` bleibt für `pdl` gesperrt. Unverändert gilt: niemand ändert die eigenen Rollen, sperrt sich selbst oder erzeugt für sich einen Reset-Link. Mindestens ein aktiver Zugang MUST die Rolle `buero` behalten.

### Sitzung und Token

Das JWT enthält keine Rolle mehr. `tenantTx` prüft bereits je Anfrage die Sitzungsversion; dieselbe Abfrage liefert künftig die effektiven Berechtigungen und die aktiven Module. Rechte wirken damit sofort, ohne Token zu erneuern. Eine Änderung der Rollen eines Zugangs erhöht weiter die Sitzungsversion. Eine geänderte eigene Rolle wirkt bei der nächsten Anfrage aller Zugänge mit dieser Rolle. API-Schlüssel erhalten die Rechte ihres Zugangs. Das Audit-Protokoll speichert statt der Rolle die sortierten Rollenschlüssel.

`/me` und die Login-Antwort liefern `roles` (Schlüssel und Name), `permissions` und `modules`; `role` entfällt.

### Migration

Die Migration legt `roles`, `user_roles` und `tenants.disabled_modules` an, überträgt `users.role` (`office`→`buero`, `pdl`→`pdl`, `teamlead`→`teamleitung`, `field`→`betreuungskraft`, `client`→`kunde`), entfernt die Spalte und passt `lookup_login` und `lookup_api_key` an. Sie erhöht die Sitzungsversion aller Zugänge, weil alte Tokens eine Rolle tragen.

### App

`access.dart` ordnet jeder Seite ein Modul und eine Berechtigung zu und liest beides aus `/me`. Die Startseite richtet sich nach den Rechten: Übersicht bei `uebersicht.lesen`, sonst „Meine Einsätze“ bei `einsaetze.durchfuehren`, sonst „Meine Betreuung“ für Kundenzugänge. Neu sind die Einstellungsseiten „Module“ und „Rollen“ sowie eine Mehrfachauswahl der Rollen auf „Benutzer & Zugänge“.

## Datenschutz und Aufbewahrung

Ausgeschaltete Module löschen keine Daten; Aufbewahrungsfristen laufen weiter, der Aufbewahrungsjob gehört zum Kern. Standort- und Rechnungsdaten sind nur mit der passenden Berechtigung und Reichweite lesbar; die Reichweiten bilden die heutigen Grenzen exakt ab (Kunden sehen nur eigene, veröffentlichte Einsätze, vom Personal nur den Vornamen).

## Deployment (Hive)

Eine Migration, keine neuen Dienste und keine Änderung am Compose-Stack. Nach dem Deploy müssen sich alle Benutzer neu anmelden.

## Risiken

- **Großer Umbau der Prüfungen:** Jede Route und jeder Handler ändert sich. Gegenmittel: Die Systemrollen entsprechen exakt den alten Rollen, und die Sicherheitssuite prüft jede Route je Systemrolle vor und nach dem Umbau.
- **Konflikte mit offenen PRs**, die Routen oder Werkzeuge ergänzen: Sie müssen nach dem Merge ihre Route einem Modul und einer Berechtigung zuordnen.
- **Fehlkonfiguration durch eigene Rollen:** Der Ausweitungsschutz und die nicht bearbeitbare Rolle `buero` verhindern, dass ein Mandant sich aussperrt oder Rechte erschleicht.
