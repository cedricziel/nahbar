## 1. API

- [x] 1.1 Feld „Kennung“ am Kunden mit Längenprüfung, nicht für den eigenen Zugang des Kunden, geleert beim Archivieren; Verifikation: `go test ./internal/api/ -run 'TestClientIdentifier|TestClientWithInvoiceIsArchivedAndReadOnly'`
- [x] 1.2 Feld „Kennung“ im Kunden-Import; Verifikation: `go test ./internal/api/ -run TestCsvImportTakesTheIdentifier`

## 2. App

- [x] 2.1 Spalten und Export der Kundenliste, Filter nach Entlastungsbetrag neben der Suche; Verifikation: `flutter test test/client_table_test.dart test/client_export_test.dart test/client_relief_test.dart`
- [x] 2.2 Kennung im Kundendialog und in der Kundenakte; Verifikation: `flutter test test/master_data_test.dart`
- [x] 2.3 Textfilter für Kennung, Telefon und Versichertennummer; Verifikation: `flutter test test/client_table_test.dart test/text_match_test.dart`

## 3. Auslieferung

- [ ] 3.1 Deploy auf Hive und URL melden; Verifikation: Kundenliste auf der Instanz geöffnet
