# Proposal

## Why

Niemand kann nachvollziehen, wer einen Kunden, einen Einsatz oder eine Rechnung wann geändert hat und wie der Datensatz vorher aussah. Bei Rückfragen von Pflegekassen, Prüfungen und Streit über abgerechnete Leistungen fehlt dieser Nachweis. Die Tabelle `audit_log` hält fachliche Vorgänge fest, etwa „Rechnung gestellt“ oder „Dienstplan veröffentlicht“. Jeder Handler schreibt sie selbst; was ein Handler nicht protokolliert, fehlt, und den vollständigen Zustand eines Datensatzes zu einem Zeitpunkt enthält sie nicht.

Webhooks (eigene Änderung, Thread „Introduce Events and Webhooks“) brauchen dieselbe Information: welche Entität sich wie geändert hat. Ein gemeinsamer Änderungsdatensatz verhindert zwei Ereignismodelle für denselben Vorgang.

## What Changes

- Jede Anlage, Änderung und Löschung einer Fachentität erzeugt in derselben Transaktion einen unveränderlichen Änderungsdatensatz: Mandant, handelnde Person oder handelnder Schlüssel, Kanal, Entität, ID, Vorgang, fortlaufende Version je Entität, Zustand vorher und nachher, geänderte Felder, Anfrage-ID und Zeitpunkt.
- Die Erfassung geschieht in der Datenbank, nicht in den Handlern; neue Tabellen werden durch einen Eintrag in einer Liste erfasst.
- Jede Entität hat eine Versionshistorie: Liste der Versionen, Zustand einer Version, Unterschied zwischen zwei Versionen.
- Mandantenweites Änderungsprotokoll mit Filtern nach Zeitraum, Entität, Person und Vorgang.
- Sichtbar für `office` und `pdl` (Seite „Änderungsprotokoll“ und Reiter „Verlauf“ an jedem Datensatz), lesbar über REST und MCP.
- Fortlaufende Sequenznummer, damit die Webhook-Zustellung den Änderungsdatensatz als Outbox lesen kann.
- Aufbewahrung 10 Jahre wie Rechnungen; Standortdaten werden nie in die Historie übernommen.
- `audit_log` bleibt das Protokoll fachlicher Vorgänge, erhält denselben Kontext (Kanal, Schlüssel, Anfrage) und lässt sich über die Transaktion den Datenänderungen zuordnen. Ein Fehler beim Schreiben eines Vorgangs bricht die Anfrage ab, statt ihn stillschweigend zu verlieren.

Nicht-Ziele: Wiederherstellen einer früheren Version per Knopfdruck (folgt separat, weil Rechnungen und festgeschriebene Nachweise nicht zurückgesetzt werden dürfen), optimistische Sperre per Versionsnummer (`If-Match`), Webhook-Abonnements und Zustellung (eigene Änderung), Protokoll lesender Zugriffe, Export des Protokolls, Änderungen am Mandanten durch den Plattformbetrieb außerhalb der Anwendung.

## Capabilities

### New Capabilities

- `aenderungsprotokoll`: Änderungserfassung, Versionshistorie je Entität, mandantenweites Änderungsprotokoll, Aufbewahrung.

### Modified Capabilities

Keine.

## Impact

- **Backend:** Migration `020_entity_changes.sql` (Tabelle, Trigger-Funktion, Trigger je Tabelle, Erweiterung von `audit_log`); Anfragekontext setzt Person, Schlüssel, Kanal und Anfrage-ID; Handler `/api/v1/changes` und `/api/v1/history/{entity}/{id}`; MCP-Werkzeuge; Aufbewahrungslauf.
- **Frontend:** Seite „Änderungsprotokoll“, Reiter „Verlauf“ mit Unterschiedsansicht.
- **Webhooks:** lesen `entity_changes` und `audit_log` über eine gemeinsame Sequenz; kein eigener Erfassungsweg.
- **Deployment:** Migration läuft beim nächsten Start des Migrationsdienstes. Jede schreibende Anfrage schreibt zusätzliche Zeilen; Speicherbedarf wächst mit der Änderungsrate.
- **Datenschutz/Aufbewahrung:** Die Historie enthält Personen- und Gesundheitsdaten von Kundinnen und Kunden. Sie bleibt 10 Jahre (§ 147 AO, wie Rechnungen) und ist nur `office` und `pdl` zugänglich. Koordinaten und Genauigkeit werden nie gespeichert; die Verallgemeinerung von Fahrtbezeichnungen gilt auch für die Historie.
