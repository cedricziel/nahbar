# Proposal

## Why

Matthias hat den ersten Teil der Frage A7 aus dem Antwortbogen beantwortet (`docs/feedback/2026-12-09-matthias-video.md`):

> **A7** Brauchen Sie aus dem bisherigen Programm die Einsatz-Slots 1–4, die Preiskategorie, „Leistung berechnen“ oder „Keine Folgeverordnung“? Soll der Kundenimport „werktags“, „täglich“ und „monatlich“ verstehen?
> Antwort zum Feld „Einsatz“: „Das Feld Einsatz steuert im Prinzip eine Zuordnung zwischen Mitarbeiter und Klient, damit man sagen kann: morgens Mitarbeiter X, abends Mitarbeiter Y. Das wird dann über diese Einsätze gesteuert.“

Abgleich mit dem Code:

- Ein Kunde hat genau einen Betreuungsbedarf mit einem Rhythmus, einer Dauer, einer Leistungsart und der Zahl der Kräfte (`CareDemand`, `apps/api/internal/api/care_demand.go:38`; Spalten `care_*` an `clients`).
- „Morgens Kraft X, abends Kraft Y“ geht heute schon mit zwei Serien, denn eine Serie ist Kunde, Kraft und Uhrzeit.
- Es fehlt dreierlei:
  - Der Bedarf kann nicht sagen, dass ein Kunde täglich morgens 45 Minuten und täglich abends 30 Minuten braucht, jeweils mit eigener Kraft.
  - Der offene Bedarf rechnet je Kunde (`careCoverage`, `apps/api/internal/api/care_demand_open.go:77`). Er sagt nicht, welcher Einsatz fehlt.
  - „In Serie einplanen“ schlägt Kräfte vor, wählt aber nie eine Kraft oder eine Uhrzeit vor (`betreuungsbedarf`, Anforderung „Bedarf in Serien einplanen“).

## What Changes

- **Bedarfseinsätze:** Der Bedarf eines Kunden besteht aus einem bis vier Bedarfseinsätzen. Jeder hat eine Bezeichnung („Einsatz 1“ oder frei, etwa „morgens“), einen Rhythmus, optional einen Beginn oder ein Zeitfenster, eine Dauer, eine Leistungsart, die Zahl der Kräfte und optional eine Stammkraft.
- **Umstellung ohne Verlust:** Der bestehende Bedarf wird zu „Einsatz 1“. Ein Kunde mit genau einem Einsatz ohne eigene Bezeichnung, Uhrzeit und Stammkraft sieht und rechnet wie bisher. Der Kundenimport füllt weiter nur Einsatz 1.
- **Offener Bedarf je Einsatz:** Die Liste zeigt eine Zeile je ungedecktem Bedarfseinsatz. Eine Serie gehört zu dem Einsatz, aus dem sie geplant oder dem sie zugeordnet wurde. Ohne Zuordnung gehört sie zu dem einen Einsatz, dessen Zeit zu ihrem Beginn passt.
- **Einplanen je Einsatz:** Aus einem Einsatz wählt die Planung Stammkraft, Beginn, Dauer und Leistung vor. Erst Nicoles Bestätigung legt Serien an, und diese merken sich den Einsatz.
- **Serien-Dialog:** Bei Kunden mit mehreren Einsätzen kann eine Serie einem Einsatz zugeordnet werden, wie im Planungsdialog des bisherigen Programms.

## Nicht-Ziele

- Preiskategorie, „Leistung berechnen“ und „Keine Folgeverordnung“: Diese Teile von A7 sind noch offen.
- Neue Schreibweisen im Kundenimport („werktags“, „täglich“, „monatlich“) und Import mehrerer Einsätze je Kunde: noch offen.
- Ob eine Serie mit anderer Leistung den Bedarf deckt (Rückfrage R5): Die Deckung bleibt wie heute unabhängig von der Leistung.
- Nahbar plant nicht selbst. Es legt keine Serie ohne Nicoles Bestätigung an und verschiebt keine bestehende Serie.
- Mehr als vier Einsätze je Kunde. Mehr als eine Stammkraft je Einsatz; die zweite Kraft einer Doppelbesetzung wählt Nicole beim Einplanen.

## Capabilities

### New Capabilities

Keine.

### Modified Capabilities

- `betreuungsbedarf`: Bedarf aus bis zu vier Bedarfseinsätzen, Umstellung des bestehenden Bedarfs, Deckung je Einsatz im offenen Bedarf, Vorauswahl von Stammkraft und Beginn beim Einplanen.

## Impact

- **Backend:** Migration 083 mit Tabelle `client_care_slots` und Spalte `assignments.care_slot_id`. Neue Routen für Einsätze; offener Bedarf, Vorschläge und Einplanen rechnen je Einsatz.
- **Frontend:** Bedarfsabschnitt der Kundenseite mit Einsatzliste, Bedarf-Dialog je Einsatz, Einsatz-Spalte im offenen Bedarf, Einsatz-Auswahl im Serien-Dialog.
- **Deployment:** eine Migration, keine neue Umgebungsvariable, Hive-Compose-Stack unverändert.
