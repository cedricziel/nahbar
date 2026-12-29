## Why

Die Skizze der Kundenakte nennt im Kopf eine Kundennummer und „Pflegegrad seit“. Nahbar kennt keine Kundennummer und überschreibt den Pflegegrad bei jeder Änderung. Am Telefon und auf Schreiben fehlt damit eine eindeutige Angabe, und eine Höherstufung ist nur im Änderungsprotokoll zu finden.

## What Changes

- Jeder Kunde bekommt automatisch eine Kundennummer. Der Betrieb stellt Vorsatz, Startwert und Stellenzahl ein.
- Der CSV-Import übernimmt vorhandene Kundennummern, etwa aus dem Altsystem.
- Suche, Kundenliste, Export und Kundenkopf zeigen die Kundennummer.
- Der Pflegegrad bekommt einen Verlauf mit Beginn je Eintrag. Der Kopf nennt „Pflegegrad 3 (seit 05/2024)“.

## Capabilities

### New Capabilities

- `kundennummer`: Vergabe, Einstellung, Import und Anzeige der Kundennummer.
- `pflegegradverlauf`: Pflegegrade eines Kunden mit Beginn.

## Abgrenzung zur Kennung

Die Kennung (Change `kunden-kennung`) ist ein freier Text des Büros: freiwillig, änderbar und nicht eindeutig. Die Kundennummer vergibt Nahbar selbst, sie ist eindeutig und bleibt gleich. Beide Felder bestehen nebeneinander. Im Import gehört eine Spalte „Kundennummer“ zur Kundennummer.

## Voraussetzung

Das Datum „Pflegegrad seit“ und seine Wirkung auf den Entlastungsbetrag beschreibt der Change `budget-2027` (PR #787). Dieser Change ergänzt nur den Verlauf und die Anzeige. Der Verlauf wird nach PR #787 gebaut; die Kundennummer hängt nicht davon ab.

## Nicht-Ziele

- Kundennummer auf Rechnungen und Leistungsnachweisen.
- Begutachtungstermine und Anträge auf Höherstufung: sie kommen mit `antraege-und-fristen`.
- Höchstbeträge bei einem Wechsel des Pflegegrads im Jahr: diese Frage ist in `budget-2027` offen.

## Impact

API, Datenbank, CSV-Import, Suche, Kundenseite, Kundenliste und Mandanteneinstellungen.
