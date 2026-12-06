# Proposal

## Why

Jeder Mandant bekommt heute alle Funktionen, ob er sie braucht oder nicht. Ein Dienst ohne Selbstzahler braucht kein Mahnwesen, ein kleiner Dienst keine Fahrtkostenabrechnung. Gleichzeitig steckt die Rechtevergabe in fünf festen Rollen (`office`, `pdl`, `teamlead`, `field`, `client`). Rund 85 Routen, etwa 60 Prüfungen in Handlern, die MCP-Werkzeuge, eine Datenbank-Einschränkung und die Freigabeliste der App nennen diese Namen direkt. Eine Teamleitung, die selbst Einsätze fährt, oder eine Verwaltungskraft, die nur Rechnungen schreibt, lässt sich damit nicht abbilden, und jede neue Funktion muss alle Stellen von Hand nachziehen.

## What Changes

- **Module:** Die Funktionen werden in Module gegliedert (z. B. Kern, Einsatzplanung, Einsätze, Abwesenheiten, Fahrtkosten, Abrechnung, Mahnwesen, Buchhaltungsexport, Kundendokumente, Assistent, Webhooks). Jedes Modul bringt seine Berechtigungen, Routen, MCP-Werkzeuge und Menüeinträge mit und nennt die Module, die es voraussetzt.
- **Module je Mandant:** Das Büro schaltet Module für den eigenen Mandanten ein oder aus. Routen und Werkzeuge eines ausgeschalteten Moduls antworten mit 404, die App blendet seine Seiten aus. Daten bleiben erhalten. Der Kern ist immer an.
- **Berechtigungen statt Rollennamen:** API, Werkzeuge und App prüfen Berechtigungen wie `rechnungen.ausstellen` oder `einsaetze.lesen` mit einer Reichweite (`alle`, `team`, `eigene`) statt Rollennamen.
- **Rollen als Bündel:** Eine Rolle ist eine benannte Menge von Berechtigungen. Die fünf heutigen Rollen werden zu Systemrollen mit unverändertem Zugriff. Das Büro legt eigene Rollen an.
- **Mehrere Rollen je Zugang:** Ein Zugang kann mehrere Rollen haben. Seine Rechte sind die Vereinigung aller Rollen, bei Reichweiten gilt die weiteste.
- **Keine Rechteausweitung:** Wer Rollen vergibt oder bearbeitet, darf nur Berechtigungen weitergeben, die er selbst besitzt. Das ersetzt die Sonderregel für `pdl`.
- **Rollen des Planungsboards:** Neben den fünf bisherigen Systemrollen entstehen `verwaltung` und `geschaeftsfuehrung`; `buero` heißt in der Oberfläche „Admin“ und behält seinen Schlüssel und alle Rechte. Es gilt Verwaltung ⊂ Geschäftsführung ⊂ Admin. Die Teamleitung darf Zugänge der Mitarbeitenden ihrer Teams verwalten (sperren, Einladung erneut senden).
- Bestehende Zugänge erhalten beim Migrieren genau ihre bisherige Rolle. Für Benutzer ändert sich ohne Zutun des Büros nichts. **BREAKING** für API-Clients: `role` in `/me`, Login-Antwort und Benutzerliste wird durch `roles`, `permissions` und `modules` ersetzt.

Nicht-Ziele:

- Kein Lizenz- oder Tarifmodell: Welche Module ein Mandant bezahlt, entscheidet diese Änderung nicht; der Betreiber schaltet nichts frei.
- Keine Aufteilung in getrennt ausgelieferte Dienste oder Plugins von Dritten; Module bleiben Teil eines Programms.
- Keine Berechtigungen je einzelnem Datensatz (z. B. „nur Kundin X“) über die Reichweiten `alle`, `team`, `eigene` hinaus.
- Keine eigene Berechtigungsauswahl für API-Schlüssel; ein Schlüssel hat weiterhin die Rechte seines Zugangs.
- Kunden- und Mitarbeitendenrollen lassen sich nicht mischen. Ein Zugang ist mit einer Mitarbeiterin oder einem Mitarbeiter, mit einer Kundin oder einem Kunden oder, wie bestehende Büro-Zugänge, mit niemandem verknüpft; Zugänge ohne Verknüpfung zählen zum Personal.

## Capabilities

### New Capabilities

- `module-und-berechtigungen`: Modulkatalog, Module je Mandant, Berechtigungen mit Reichweite, Rollen als Berechtigungsbündel, mehrere Rollen je Zugang, Schutz vor Rechteausweitung.

### Modified Capabilities

- `assistent` und `mcp-schnittstelle`: Werkzeuge prüfen Berechtigung und Modul statt Rollennamen (Delta folgt mit der Umsetzung der Werkzeuge).

## Impact

- **Backend:** neuer Modul- und Berechtigungskatalog in `internal/api`, Routentabelle in `server.go` je Modul, Rollenprüfungen in allen Handlern, `tools.go`, `handlers_users.go`, Login und `/me`, Sicherheits-Routentabelle.
- **Datenbank:** neue Tabellen für Rollen, Rollenzuordnungen und Module je Mandant; Migration der Spalte `users.role`; Anpassung von `lookup_login` und `lookup_api_key`.
- **Frontend:** `access.dart` liest Berechtigungen und Module aus `/me`; neue Einstellungsseiten „Module“ und „Rollen“; Mehrfachauswahl der Rollen auf „Benutzer & Zugänge“.
- **Deployment:** eine Migration, keine Änderung am Hive-Compose-Stack. Laufende Sitzungen werden beim Migrieren ungültig und melden sich neu an.
