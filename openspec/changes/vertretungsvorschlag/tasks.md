# Tasks

## 1. Backend

- [ ] 1.1 Migration: „Vertretung gewünscht“, bevorzugte und ausgeschlossene Mitarbeitende am Kunden, mit Änderungsverlauf; Verifikation: Migrationstest und `TestEveryTenantTableIsTrackedOrExempt` bestehen
- [ ] 1.2 Kunden-API liefert und speichert die Wünsche nur für Zugänge mit `klienten.bearbeiten`, lehnt Überschneidung mit `422` ab und blendet sie für Betreuungskräfte aus; Verifikation: Story-Tests „Wünsche am Kunden speichern“ und „Bevorzugt und ausgeschlossen zugleich“ ohne `pending`
- [ ] 1.3 `GET /api/v1/visits/{id}/substitute-suggestions` mit Verfügbarkeit, Ausschluss, Rangfolge, Gründen und Warnungen im Umfang des Aufrufers; Verifikation: Story-Tests „Nur verfügbare Vertretungen“, „Bevorzugte Vertretung steht oben“, „Bekannte Betreuungskraft steht vor Unbekannten“, „Ausgeschlossene werden nie vorgeschlagen“ und „Vertretung nicht gewünscht“ ohne `pending`
- [ ] 1.4 Manuelle Zuweisung einer ausgeschlossenen Betreuungskraft gibt die Warnung zurück; Verifikation: Story-Test „Ausgeschlossene manuell zuweisen“
- [ ] 1.5 Hinweise bei `substituteVisit` für Vertretung, bisherige Betreuungskraft und Kunden mit App-Zugang (nur Vorname), keine bei Entwürfen; setzt `hinweise-in-der-app` voraus; Verifikation: Story-Tests „Vertretung informiert die Mitarbeitenden“, „Vertretung informiert die Kundin in der App“ und „Zuweisung im Entwurf“
- [ ] 1.6 Kennzeichen „Kunde informiert“ am Einsatz für Kunden ohne App-Zugang; Verifikation: Story-Test „Kunde ohne App-Zugang“

## 2. App

- [ ] 2.1 Kundenformular mit den drei Angaben, nur sichtbar mit Recht zum Bearbeiten; Verifikation: Widget-Test bei 320 px und 1280 px
- [ ] 2.2 Dialog „Vertretung zuweisen“ zeigt die Rangliste mit Gründen und Warnungen statt aller Mitarbeitenden, „Keine Vertretung verfügbar“ und „Kunde wünscht keine Vertretung“; Verifikation: Widget-Test bei 320 px und 1280 px
- [ ] 2.3 „Kunde bitte telefonisch informieren“ mit Tipp zum Anrufen und „Kunde informiert“; Verifikation: Widget-Test

## 3. Verifikation und Auslieferung

- [ ] 3.1 `verify.sh --unit`, `flutter test` und `openspec validate --all` bestehen; `make score` zeigt S13 AK1 bis AK4 als erfüllt
- [ ] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org)
