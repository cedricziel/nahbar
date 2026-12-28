# Tasks

## 1. Backend

- [x] 1.1 CSV-Leser mit Trennzeichen- und Kodierungserkennung, deutschen Daten und Zahlen, Obergrenzen 5 MB und 5.000 Zeilen; Unit-Tests mit Dateien aus Excel (Windows-1252, Semikolon) und UTF-8 mit BOM bestehen
- [x] 1.2 Kunden-Import mit Mapping, Vorschau und Plausibilitätsprüfung in einer Transaktion; Integrationstests für Vorschau ohne Schreibzugriff, Fehlerliste mit Zeile und Spalte, Dubletten und „nichts halb importiert“ bestehen
- [x] 1.3 Mitarbeitenden-Import mit Zugängen und Einladungen über den Versand aus `zugangsversand` (bis dahin Links in der Antwort); Integrationstests für E-Mail-Pflicht, vergebene Adresse und Rollenzuordnung bestehen
- [x] 1.4 Serien-Import mit Verweisen auf Bestandsdaten und den Konfliktregeln der Planung; Integrationstests für unbekannten Kunden, Überschneidung und Austrittsdatum bestehen
- [x] 1.5 Migration und Routen für Presets mit Mandanten-Trennung; Row-Level-Security-Test, Integrationstests und Sicherheitssuite (neue Routen in der Routentabelle) bestehen
- [x] 1.6 Importvorgang im Änderungsprotokoll ohne Inhalte und Links; Integrationstest besteht

## 2. App

- [x] 2.1 Import-Assistent mit Dateiauswahl, Zuordnung, Preset-Auswahl, Vorschau und Ergebnis auf den Seiten Kunden, Mitarbeitende und Dienstplan; Widget-Test besteht, auch bei 320 px
- [x] 2.2 Fehlerliste mit Zeile, Spalte und Grund sowie Download der Linkliste für nicht zugestellte Einladungen; Widget-Test besteht

## 3. Story-Tests und Auslieferung

- [x] 3.1 Story-Tests der Capability `csv-import` ohne `pending`; `make score` zeigt S14 AK1 und AK2 sowie S19 AK1 bis AK4 erfüllt
- [x] 3.2 Betriebshandbuch beschreibt den Ablauf des Imports und das Format der Dateien; die Beispiele laufen gegen eine Wegwerf-Instanz
- [ ] 3.3 Auf Hive deployen; `https://nahbar.58lab.org` zeigt „Import“ auf der Kundenseite

## 4. Budgets und Abtretung

- [ ] 4.1 Neue Kundenfelder in Zuordnung, Prüfung, Vorschau und Speichern; Verifikation: Integrationstests zu „Budgets und Abtretung im Kundenimport“ mit der Musterdatei
