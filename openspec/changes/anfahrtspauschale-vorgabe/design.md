# Design

## Kontext

`service_types` hat seit Migration 070 `billing_unit` (`minutes` oder `per_visit`) und `addon_service_type_id`. `(tenant_id, code)` ist eindeutig. Mandanten entstehen über den Betriebsbefehl (`apps/api/internal/tenantadmin/tenantadmin.go`) oder die Demodaten (`apps/api/internal/seed/seed.go`); beide legen heute keinen Katalog bzw. keine pauschale Leistung an. Das Budgetkonto rechnet die Zusatzleistung zum Topf der Hauptleistung: Hauptleistung nicht `verhinderungspflege` → Entlastungsbetrag.

## Entscheidungen

- **Eine Vorgabe an einer Stelle.** Eine Go-Konstante `defaultTravelFlat` (Kürzel `AF`, Name „Anfahrtspauschale“, Kategorie `entlastung`, `per_visit`, 500 Cent) wird von Betriebsbefehl, Demodaten und Migration genutzt. Die Migration schreibt die Werte als SQL-Literal; ein Test prüft, dass Konstante und Migration übereinstimmen.
- **Migration `078_default_travel_flat.sql`.** Für jeden Mandanten ohne Leistung mit Kürzel `AF` und ohne pauschale Leistung namens „Anfahrtspauschale“: Eintrag anlegen, aktiv, ohne Zuordnung. Die Gültigkeit des Preises beginnt am Tag der Migration, wie bei jedem neu angelegten Preis. Idempotent über `ON CONFLICT (tenant_id, code) DO NOTHING` und die Namensprüfung.
- **Betriebsbefehl.** Legt den Eintrag in derselben Transaktion wie den Mandanten an.
- **Demodaten.** Legen den Eintrag an und setzen ihn als `addon_service_type_id` von „Einzelbetreuung“ (`EB`). Andere Demoleistungen bleiben ohne Zusatzleistung, damit bestehende Tests mit festen Beträgen auf anderen Leistungen gültig bleiben.
- **Dialog.** `ServiceTypeDialog` setzt beim Umschalten auf „pauschal je Einsatz“ den Preis auf 5,00 €, solange der Preis bei einer neuen Leistung unverändert auf der Vorgabe steht; beim Zurückschalten auf „nach Zeit“ zurück auf 35,00 €. Bestehende Leistungen behalten ihren Preis.
- **API.** Keine neue Route.
- **Rechte.** Unverändert: nur das Büro ändert den Katalog.

## Deployment

Eine Migration (078), keine neue Umgebungsvariable; der Hive-Compose-Stack bleibt unverändert. Nach dem Deploy steht im Katalog jedes Mandanten „Anfahrtspauschale 5,00 € je Einsatz“; Matthias ordnet sie seinen Leistungen nach § 45b zu.

## Datenschutz und Aufbewahrung

Keine personenbezogenen Daten. Rechnungen mit der Pauschale folgen der bestehenden Aufbewahrung (zehn Jahre).

## Tests

- Journey-Test: `TestJourneyAnfahrtspauschaleVorgabe` in `apps/api/internal/e2etest/journey_anfahrtspauschale_vorgabe_test.go`: Katalog zeigt die Vorgabe, Büro ordnet sie zu, Rechnung an die Pflegekasse und Budgetkonto enthalten sie.
- Pending-Story-Tests: `apps/api/internal/e2etest/story_anfahrtspauschale_vorgabe_test.go` und `apps/app/integration_test/anfahrtspauschale_vorgabe_test.dart`.
