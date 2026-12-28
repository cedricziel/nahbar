# Proposal

## Why

Die Kundentabelle eines Trägers nennt je Kunde die Krankenkasse. Der Kunden-Import ließ die Spalte bisher aus; das Büro hat den Kostenträger danach von Hand an jedem Kunden nachgetragen. Für die Inbetriebnahme muss der Import ihn übernehmen.

## What Changes

- Neues Importfeld „Kostenträger“ für Kunden. Der Import ordnet den Namen einem vorhandenen Kostenträger des Mandanten zu und trägt ihn als `payerId` ein.
- Die Zuordnung vergleicht ohne Rücksicht auf Groß- und Kleinschreibung, Leerzeichen, Bindestriche und Umlautschreibung. Sie rät nicht unscharf und kennt keine Kürzel („TK“ trifft „Techniker Krankenkasse“ nicht).
- Ein unbekannter oder mehrdeutiger Kostenträger ist ein Fehler der Zeile. Der Kundenimport legt keinen Kostenträger an: Das Anlegen verlangt `kataloge.bearbeiten` und die Art des Kostenträgers, beides gibt eine CSV-Datei nicht her.
- „Privatversichert“ (und leere Zelle) heißt Selbstzahler: kein `payerId`, Abrechnungsart `private`. Es entsteht kein Kostenträger dieses Namens.
- Eigener Import der Kassenstammdaten mit Anlegen und Aktualisieren (Matthias, 28. Dezember 2026).
- Die Abrechnungsart bleibt `private`, sofern die Datei keine auf Papier vorliegende Abtretung mit Datum nennt; diese gilt als „Dokument fehlt“, bis sie hochgeladen oder digital unterschrieben ist.

Nicht-Ziele: Kostenträger aus der Kundendatei anlegen, Kürzel und unscharfe Zuordnung.

## Capabilities

### Modified Capabilities

- `csv-import`: Kunden-Import um das Feld Kostenträger.

## Impact

Go-API: `import_fields.go`, `import_plan.go`, `import_payer.go`. Der Import-Assistent der App liest die Felder aus der Vorschau und braucht keine Änderung.
