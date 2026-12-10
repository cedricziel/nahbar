# Proposal

## Why

Matthias hat die Rückfrage A20 aus dem Antwortbogen beantwortet (`docs/feedback/2026-12-09-matthias-video.md`):

> **A20** Welche Vertragsdaten braucht Ihre Steuerberatung, und in welcher Form?
> Antwort: „Format egal; alle Daten des Personalbogens.“

Abgleich mit dem Code: Nahbar erfasst die Daten des Personalbogens (Spec `mitarbeiter-erfassung`, Anforderung „Personalangaben“), Vertragsdaten (Eintritt, Befristung, Austritt, Beschäftigungsart, Wochenstunden, Urlaub) und Löhne (`lohn-und-befristung`). Es gibt aber keinen Export für die Steuerberatung. Die Mitarbeiterliste lässt sich exportieren, doch ohne Personalangaben (Anforderung „Schutz der Personalangaben“). Die Datenauskunft (`handlers_personal_data.go`) dient der betroffenen Person und nicht der Steuerberatung.

## What Changes

- **Personalbogen als PDF je Kraft:** Auf der Mitarbeiterseite erzeugt „Personalbogen exportieren“ ein PDF mit den Abschnitten Stammdaten, Vertrag, Personalangaben und Lohn (gültiger Lohn und Historie). Der Stand ist das Datum des Exports.
- **Personalbögen als CSV für mehrere Kräfte:** Die Mitarbeiterliste exportiert die gefilterten Kräfte mit denselben Feldern, eine Zeile je Kraft.
- **Schutz:** Exportieren darf nur, wer die neue Berechtigung `personalbogen.exportieren` hat und Personalangaben und Löhne der Kraft sehen darf. Die Vorlagen Büro, Geschäftsführung und Verwaltung haben sie. Jeder Export steht im Zugriffsprotokoll mit Person, Zeitpunkt, Format und den exportierten Kräften.

## Nicht-Ziele

- Ein Lohnbuchhaltungsformat (DATEV LODAS, Lohn und Gehalt) oder eine Schnittstelle zur Steuerberatung. Matthias sagt „Format egal“.
- Versand per E-Mail oder Freigabelink aus Nahbar.
- Dokumente der Kraft (Führerschein, Führungszeugnis) im Export.
- Lohnabrechnung, Arbeitszeitnachweise und Monatsstunden im Export.
- Export über Assistent, MCP oder Webhooks.

## Capabilities

### New Capabilities

- `personalbogen-export`: Export der Personalbogendaten einer oder mehrerer Kräfte für die Steuerberatung, mit Berechtigung und Zugriffsprotokoll.

### Modified Capabilities

Keine.

## Impact

- **Backend:** zwei Routen (PDF je Kraft, CSV für eine Auswahl), neue Berechtigung, Eintrag im Zugriffsprotokoll mit den Kräften. Keine Migration nötig; die reservierte Nummer 083 bleibt frei.
- **Frontend:** Schaltfläche auf der Mitarbeiterseite und Export in der Mitarbeiterliste.
- **Deployment:** keine Änderung am Hive-Compose-Stack.
