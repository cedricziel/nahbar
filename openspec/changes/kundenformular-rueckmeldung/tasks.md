## 1. API

- [x] 1.1 Optionale Anschrift am Kontakt mit Prüfung der Postleitzahl; Verifikation: `go test ./internal/api/`
- [x] 1.2 Patientenverfügung am Kunden mit Auskunft, Änderungsverlauf und Löschung; Verifikation: `go test ./internal/api/ -run 'Intake|Erstgespraech|AdvanceDirective'`

## 2. App

- [x] 2.1 Anschrift im Kundendialog und auf der Kundenseite; Verifikation: `flutter test test/client_form_layout_test.dart`
- [x] 2.2 Rechnungs-E-Mail und Versicherungsart zu den Stammdaten; Verifikation: `flutter test test/client_form_layout_test.dart test/client_intake_test.dart`
- [x] 2.3 Keine Angabe zu zwei Kräften beim Anlegen; Verifikation: `flutter test test/client_form_layout_test.dart`
- [x] 2.4 Reihenfolge Kostenträger, Versichertennummer, Abrechnungsart; Versicherungsart aus dem Kostenträger; Verifikation: `flutter test test/client_form_layout_test.dart`
- [x] 2.5 Patientenverfügung im Kundendialog und auf der Karte „Erstgespräch“; Verifikation: `flutter test test/client_intake_test.dart`

## 3. Auslieferung

- [ ] 3.1 Deploy auf Hive und URL melden; Verifikation: Kundendialog auf der Instanz geöffnet
