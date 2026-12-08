# Excel-Dateien im Import

## Warum

Die Kundschaft führt ihre Listen in Excel und lädt die Arbeitsmappe direkt hoch. Seit dem CSV-Import verweist der Assistent sie auf „Speichern unter … CSV“. Das ist ein Umweg, der Datum, Zahlen und führende Nullen aus Versehen verändern kann.

## Was sich ändert

- Der Import liest `.xlsx`-Arbeitsmappen. Er liest das erste sichtbare Blatt; hat die Mappe mehrere sichtbare Blätter, wählt die Person eines aus.
- Zellen behalten ihre Bedeutung: Datumszellen werden Daten, Zahlen werden Zahlen ohne Rundungsrauschen, Text bleibt Text, leere Zellen bleiben leer.
- Grenzen schützen den Server: 5 MB je Datei, 5.000 Zeilen, entpackt höchstens 64 MB.
- Das alte Format `.xls` bleibt abgelehnt, mit einem Hinweis auf `.xlsx` und CSV.

Nicht-Ziele: Formeln auswerten, verbundene Zellen auflösen, mehrere Blätter in einem Import.
