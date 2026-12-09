# Design

## Kontext

Das Geburtsdatum nutzt `DateField` aus `apps/app/lib/date_time_fields.dart`, einen reinen Kalender-Auswahlknopf (`initialDate: DateTime(1950)`). Postleitzahl und Ort sind zwei freie Textfelder (`clients.zip`, `clients.city`). Für Postleitzahlen gibt es keine Daten im System.

## Entscheidungen

### Tippeingabe als Variante des gemeinsamen Datumsfelds

Kein eigenes Feld im Kundendialog: `DateField` erhält eine Variante (etwa `DateField.typed`), die ein Textfeld mit Kalender-Symbol rendert. Regeln der Auslegung:

- genau acht Ziffern → `TTMMJJJJ`;
- `T.M.JJJJ` bis `TT.MM.JJJJ` mit Punkten;
- zweistellige Jahre werden nicht geraten, sondern abgelehnt;
- das Datum wird beim Verlassen des Felds oder mit Enter übernommen und dann als `TT.MM.JJJJ` angezeigt;
- `firstDate`/`lastDate` gelten wie beim Kalender; beim Geburtsdatum 01.01.1900 bis heute.

Meldungen: „Bitte ein gültiges Datum eingeben, z. B. 12011936“ und „Das Geburtsdatum darf nicht in der Zukunft liegen“. Die API prüft das Geburtsdatum heute nur auf Pflicht und Format; künftig lehnt sie auch ein Datum nach heute ab (Kalendertag in der Zeitzone des Betriebs).

### Postleitzahlen als Datendatei in der API

- **Quelle:** GeoNames-Postleitzahlen für Deutschland, Lizenz CC BY 4.0. Die Namensnennung steht im Handbuch unter „Datenquellen“. Amtliche Verzeichnisse (Deutsche Post) sind lizenzpflichtig.
- **Form:** eine aufbereitete Datei `PLZ → Orte` (rund 8.200 Postleitzahlen, etwa 0,5 MB), die ins API-Binary eingebettet wird. Keine Tabelle, keine Migration: Die Daten sind mandantenunabhängig und ändern sich selten.
- **Aktualisierung:** ein Skript `scripts/update-plz.sh` lädt die Quelle, normalisiert sie und schreibt die Datei; ein PR pro Jahr reicht. Die Datei nennt Quelle und Abrufdatum.
- **Route:** `POST /api/v1/postcodes/lookup` mit `{"plz":"40210"}` im Body, für Zugänge mit `klienten.bearbeiten`. Die Postleitzahl steht nicht im Pfad, weil das Zugriffsprotokoll von nginx (`deploy/hive/nginx.conf`) und der Anfrage-Logger der API (`server.go`) den Pfad festhalten, den Body aber nicht. Antwort `{"plz":"40210","places":["Düsseldorf"]}`. Unbekannt → `200` mit leerer Liste (kein Fehler, weil eine fehlende Postleitzahl die Eingabe nicht blockieren soll). Kein fünfstelliges Zahlformat → `422`.
- Der Vorschlag überschreibt keinen von Hand eingegebenen Ort: Ist „Ort“ gefüllt und passt nicht, zeigt der Dialog „Zur Postleitzahl gehört: …“.

### Datenschutz und Aufbewahrung

Die Postleitzahl geht nur im Body an die eigene API und wird dort weder gespeichert noch in einem Protokoll (nginx, API-Anfrage-Logger, Zugriffsprotokoll) vermerkt (sie ist ohne Bezug zu einer Person). Zur Laufzeit wird kein externer Dienst gefragt.

## Deployment

Keine Migration, keine Konfiguration. Das API-Image enthält die Datendatei; Hive zieht es wie gewohnt.

## Risiken

- Die Liste kann veralten. Folge: Der Ort wird nicht vorgeschlagen und bleibt frei eingebbar; nichts blockiert.
