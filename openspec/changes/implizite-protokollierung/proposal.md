# Proposal

## Why

Das Änderungsprotokoll (`aenderungsprotokoll`) erfasst Datenänderungen per Trigger, hängt aber an drei Stellen davon ab, dass jemand daran denkt:

- Eine neue Tabelle wird nur erfasst, wenn ihre Migration `track_entity(...)` aufruft. Fehlt der Aufruf, schlägt nur ein Test fehl.
- Fachliche Vorgänge entstehen nur dort, wo ein Handler `audit(...)` aufruft (rund 70 Stellen für 67 schreibende Routen). Ein neuer Endpunkt ohne Aufruf hinterlässt keinen Vorgang.
- Hintergrundjobs setzen den Akteur uneinheitlich; ihre Änderungen erscheinen oft als anonymes „system“.

Lesende Zugriffe werden gar nicht protokolliert. Bei Gesundheitsdaten nach SGB XI muss der Träger nachweisen können, wer welche Daten eingesehen hat.

Ziel: Protokollierung ist eine Eigenschaft der Plattform, nicht des einzelnen Features. Wer einen Endpunkt, ein Werkzeug, einen Job oder eine Tabelle hinzufügt, bekommt die Protokollierung ohne eigenen Code und kann sie nicht versehentlich umgehen.

## What Changes

- **Tabellen:** Eine neue Tabelle mit `tenant_id` wird beim Anlegen automatisch erfasst. Spalten mit Geheimnissen oder Standortdaten werden anhand ihres Namens automatisch ausgeschlossen. Ausnahmen stehen mit Begründung in einer Tabelle der Datenbank statt im Testcode.
- **Vorgänge:** Jede schreibende Anfrage und jeder schreibende Werkzeugaufruf erzeugt genau einen Vorgang, zentral im Routing. Handler können ihn benennen und anreichern (Aktion, Entität, Begründung), müssen ihn aber nicht schreiben. Die bisherigen Aktionsnamen bleiben unverändert, weil sie als Webhook-Ereignisse veröffentlicht sind.
- **Akteur:** Jede schreibende Datenbanksitzung muss einen Kanal tragen. Fehlt er, lehnt die Datenbank die Änderung ab. Hintergrundjobs, Migrationen und der Seed setzen ihn über eine gemeinsame Hilfsfunktion und nennen den Job.
- **Zugriffsprotokoll:** Jede Anfrage an die API und jeder Werkzeugaufruf über MCP oder den Assistenten wird protokolliert, lesend wie schreibend, auch abgelehnte und fehlgeschlagene: Person oder Schlüssel, Rolle, Kanal, Route, angesprochene Entitäten, Status, Zeit, Anfrage-ID. Suchbegriffe und Abfrageparameter werden nicht gespeichert.
- **Einsicht:** `office` und `pdl` sehen im Änderungsprotokoll zusätzlich die Zugriffe und am Verlauf eines Datensatzes, wer ihn eingesehen hat. Das Lesen des Zugriffsprotokolls wird selbst protokolliert.

Nicht-Ziele: Protokollierung statischer Dateien der Web-App und von `/healthz`/`/readyz`, Speichern von Anfrage- oder Antwortinhalten, Export des Zugriffsprotokolls, Alarmierung bei auffälligen Zugriffen, Zugriffe mit Eigentümerrechten außerhalb der Anwendung (z. B. `psql` auf Hive).

## Capabilities

### New Capabilities

- `implizite-protokollierung`: automatische Erfassung neuer Tabellen, Vorgang je schreibender Anfrage, Pflicht-Akteur je Datenbanksitzung, Zugriffsprotokoll für jede Anfrage.

### Modified Capabilities

Keine; `aenderungsprotokoll` ist noch nicht archiviert, seine Anforderungen bleiben gültig.

## Impact

- **Backend:** Migration mit Ereignis-Trigger, Ausnahmetabelle, Pflicht-Kanal im Erfassungstrigger, Tabelle `access_log`; Middleware im Modul-Routing; Akteur-Hilfsfunktion für Jobs; Umstellung der rund 70 `audit(...)`-Aufrufe auf die Anreicherung; Lese-Endpunkt und MCP-Werkzeug für Zugriffe.
- **Frontend:** Filter „Zugriffe“ im Änderungsprotokoll, Abschnitt „Eingesehen von“ im Verlauf.
- **Deployment:** Der Ereignis-Trigger braucht Superuser-Rechte beim Migrieren; das ist auf Hive der Eigentümer `matthias` (`POSTGRES_USER`). Das Zugriffsprotokoll wächst mit jeder Anfrage und ist deshalb monatlich partitioniert.
- **Datenschutz:** Das Zugriffsprotokoll ist selbst personenbezogen. Es enthält keine Inhalte und keine Suchbegriffe und wird 10 Jahre aufbewahrt wie die übrige Historie.
