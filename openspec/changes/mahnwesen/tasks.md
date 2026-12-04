# Tasks

## 1. Backend

- [x] 1.1 Migration `004_dunning.sql` mit `dunning_entries`, Gebührenspalten und RLS anlegen; `go run ./cmd/migrate` besteht
- [x] 1.2 Endpunkte für Liste, Eskalation und Verlauf implementieren, Schreibzugriff nur für `office` und `pdl`; Rollentest besteht
- [x] 1.3 Eskalation verweigern für bezahlte, stornierte, Entwurfs-, nicht fällige Rechnungen, Gutschriften und über Stufe 3 hinaus; Integrationstests bestehen
- [x] 1.4 Mandantentrennung testen; Mandant B sieht und mahnt keine Rechnungen von Mandant A

## 2. App

- [x] 2.1 `ApiClient`, `AppState` und Mapping für Mahnwesen ergänzen; Unit-Test des Mappings besteht
- [x] 2.2 `DunningPage` an die API anbinden, Demo-Modus als Fallback behalten; Widget-Test besteht
- [x] 2.3 Layout bei 320 px prüfen; Widget-Test ohne Überlauf besteht

## 3. Später

- [x] 3.1 PDF-Mahnschreiben auf Basis von `internal/pdf`; PDF lässt sich herunterladen
- [x] 3.2 Gebühren je Mandant in den Einstellungen bearbeitbar machen; Änderung wirkt auf die nächste Mahnung
- [x] 3.3 Mahnwesen auf Hive deployen; `https://nahbar.58lab.org` zeigt Mahnstufen
