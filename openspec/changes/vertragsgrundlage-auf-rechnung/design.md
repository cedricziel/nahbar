# Design

## Kontext

`contractKinds` (`apps/api/internal/pdf/proof_sheet.go`) leitet die Vertragsart aus `service_types.category` der Einsätze ab. `proofPayer` (`apps/api/internal/api/handlers_proof.go`) nennt die Pflegekasse der Kundin auch bei Privatabrechnung. Die Rechnung kennt ihren Empfänger: `payer_id` oder privat (`privatePayer` in `billing_run.go`).

## Entscheidungen

- **Eine Funktion.** `contractBasis(recipientPrivate bool, categories []string) []string` im Paket `pdf` ersetzt `contractKinds`: privat → `["Privat"]`; sonst `"§ 45b SGB XI"` für jede Kategorie außer `verhinderungspflege` und `"Verhinderungspflege § 39 SGB XI"` für diese, in dieser Reihenfolge. Pauschale Zusatzleistungen (Anfahrtspauschale) zählen wie ihre Hauptleistung.
- **Leistungsnachweis je Kunde und Monat** (ohne Rechnung): Er deckt die Einsätze aller Rechnungen des Monats. Sind Einsätze an einen Kostenträger und privat abgerechnet, nennt er beide Grundlagen, etwa „§ 45b SGB XI, Privat“. Nicht abgerechnete Einsätze folgen der Abrechnungsart der Kundin (Abtretung → Kostenträger, sonst privat).
- **Rechnungs-PDF.** Unter der versicherten Person bzw. unter der Anschrift der Privatkundin steht „Vertragsgrundlage: <Grundlagen>“. Bei Kostenträgern folgt „Abrechnung aufgrund Abtretungserklärung“. Der bisherige feste Satz „Abrechnung nach § 45b SGB XI aufgrund Abtretungserklärung“ entfällt.
- **API.** `GET /api/v1/invoices/{id}` liefert `contractBasis: string[]`. Liste und Export bleiben unverändert.
- **App.** Das Rechnungsdetail zeigt im Kopf „Vertragsgrundlage“ mit den Werten, kommagetrennt; Textstil aus `theme.dart`.
- **Festgeschriebene Dokumente.** Ausgestellte Rechnungen mit gespeichertem PDF (`festgeschriebene-rechnungen`) bleiben unverändert; neu erzeugt werden nur Entwürfe und Rechnungen ohne gespeichertes PDF.
- **Keine Migration.** Die Grundlage wird beim Erzeugen abgeleitet; die Migrationsnummern 077–079 werden hier nicht gebraucht.
- **Rechte.** Wie bisher: wer Rechnung oder Nachweis sehen darf, sieht die Grundlage.

## Deployment

Keine Migration, keine neue Umgebungsvariable; der Hive-Compose-Stack bleibt unverändert.

## Datenschutz und Aufbewahrung

Keine neuen Daten. Die Grundlage ist aus Rechnungsdaten abgeleitet und folgt der Aufbewahrung der Rechnung (zehn Jahre).

## Tests

- Journey-Test: `TestJourneyVertragsgrundlage` in `apps/api/internal/e2etest/journey_vertragsgrundlage_test.go` (Pflegekassen- und Privatrechnung desselben Monats, PDF und Detail, Leistungsnachweis).
- Pending-Story-Tests: `apps/api/internal/e2etest/story_vertragsgrundlage_test.go` und `apps/app/integration_test/vertragsgrundlage_test.dart`.
