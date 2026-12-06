# Proposal

## Why

Ein Träger, der zu Nahbar wechselt, hat seine Kunden, Mitarbeitenden und laufenden Einsatzpläne im Altsystem oder in Tabellen. Heute legt das Büro jeden Datensatz von Hand an; das System kann Listen nur als CSV exportieren (`bedienbare-oberflaeche`), aber keine einlesen. Das Planungsboard verlangt den Import von Mitarbeitenden samt Zugangsdaten (S14) und von Kunden und laufenden Einsatzplänen mit Feld-Mapping, Vorschau, gespeicherten Zuordnungen und einer Prüfung, die nie einen halben Import hinterlässt (S19).

## What Changes

- Neuer Import-Assistent für drei Arten: Kunden, Mitarbeitende und laufende Einsatzserien. Er liest CSV (Semikolon oder Komma, UTF-8 oder Windows-1252, deutsche Datums- und Dezimalformate).
- Feld-Mapping: Die Person ordnet jede Spalte einem Zielfeld zu; gleichnamige Spalten werden vorgeschlagen.
- Vorschau vor dem Import: die ersten Zeilen so, wie sie gespeichert würden, Zahl der Zeilen und der Fehler. Die Vorschau speichert nichts.
- Presets: Zuordnungen lassen sich je Mandant und Art unter einem Namen speichern und wiederverwenden.
- Plausibilitätsprüfung mit denselben Regeln wie die manuelle Eingabe, dazu Dubletten in der Datei und im Bestand und Verweise von Serien auf Kunden und Mitarbeitende. Alle Fehler erscheinen mit Zeile, Spalte und Grund. Enthält die Datei einen Fehler, speichert das System nichts.
- Mitarbeitenden-Import legt für jede Person einen Zugang der Rolle `betreuungskraft` mit Einladungslink an. Der Versand läuft über `zugangsversand`; Links, die das System nicht versenden konnte, erscheinen einmalig in der Antwort.
- Der Import wird im Änderungsprotokoll als ein Vorgang festgehalten.

Nicht-Ziele: Import anderer Arten (Rechnungen, Zahlungen, Budgets, Einsatzhistorie, Dokumente), Aktualisieren oder Überschreiben bestehender Datensätze, laufende Synchronisation mit dem Altsystem, Excel-Dateien (nur CSV), Importvorlagen bestimmter Altsysteme, automatisches Geocodieren der Adressen, Teilimport „nur die fehlerfreien Zeilen“.

## Capabilities

### New Capabilities

- `csv-import`: CSV-Import von Kunden, Mitarbeitenden und Serien mit Mapping, Vorschau, Presets, Plausibilitätsprüfung und Zugängen für importierte Mitarbeitende.

### Modified Capabilities

Keine.

## Impact

- **Backend:** neue Routen für Vorschau, Import und Presets je Art, Prüfung vor dem Speichern, ein Vorgang je Import in einer Datenbanktransaktion; Migration für die Preset-Tabelle mit Mandanten-Trennung.
- **Frontend:** Import-Assistent auf den Seiten Kunden, Mitarbeitende und Dienstplan mit Dateiauswahl, Zuordnung, Vorschau und Ergebnis; Download der Linkliste für nicht versendete Einladungen.
- **Deployment:** eine Migration, keine Änderung am Hive-Compose-Stack. Die Obergrenzen (5 MB, 5.000 Zeilen) halten die Anfrage im Speicher.
- **Datenschutz:** Dateien enthalten Personen- und Gesundheitsdaten (Pflegegrad, Versichertennummer). Das System speichert die Datei nie, auch nicht bei der Vorschau; Presets enthalten nur Spaltenüberschriften und Zielfelder. Das Protokoll nennt Dateiname und Zeilenzahl, nie Inhalte oder Links.
