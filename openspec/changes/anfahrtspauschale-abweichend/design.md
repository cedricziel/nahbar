# Design

## Kontext

Die Zusatzleistung hängt seit Migration 070 über `service_types.addon_service_type_id` an der Hauptleistung. Ihr Preis kommt an einer Stelle zustande: `addonPrice()` in `apps/api/internal/api/handlers_invoice.go:205` ruft `service_price_at(addon, Einsatztag)`. Diese Stelle nutzen die Rechnungspositionen (`flatLines`), das Festschreiben beim Erzeugen (`visits.addon_cents`), das Budgetkonto (`addonCents()` in `budget_account.go:39`) und der Leistungsnachweis (`handlers_proof.go:163`, Zahl der Anfahrten). Ausgestellte Rechnungen lesen `visits.addon_cents` und bleiben so stabil.

## Entscheidungen

- **Tabelle `client_addon_prices`** (Migration `088_client_addon_prices.sql`): `id`, `tenant_id`, `client_id`, `service_type_id` (die pauschale Zusatzleistung), `amount_cents INTEGER NOT NULL CHECK (amount_cents >= 0)`, `valid_from DATE NOT NULL`, `valid_to DATE NULL CHECK (valid_to >= valid_from)`, `note TEXT NOT NULL DEFAULT ''`, `created_by`, `created_at`, `updated_at`. Fremdschlüssel mandantengebunden wie in Migration 011. Die Tabelle hat `tenant_id`, also protokolliert der Event-Trigger aus Migration 040 sie automatisch als Entität `client_addon_price`.
- **Keine Überschneidung.** Je Kunde und Zusatzleistung dürfen sich Zeiträume nicht überschneiden. `btree_gist` ist nicht installiert; der Handler sperrt die Kundenzeile (`SELECT … FOR UPDATE`) und prüft die Überschneidung in derselben Transaktion. Verstoß: `422` mit Meldung am Feld „Gültig ab“.
- **Preisfunktion.** `client_addon_price_at(client, service, day) RETURNS INTEGER` liefert den Betrag der Vereinbarung oder `NULL`. `addonPrice()` wird zu `COALESCE(client_addon_price_at(v.client_id, s.addon_service_type_id, Tag), service_price_at(s.addon_service_type_id, Tag))`. Damit gelten Rechnung, Festschreiben, Budget und Nachweis ohne weitere Änderung.
- **0,00 €.** `addon_cents` wird 0, der Nachweis zählt keine Anfahrt (`> 0`), das Budget zählt nichts. `flatLines` filtert Zusatzleistungsgruppen mit Preis 0, damit keine Position „0,00 €“ entsteht.
- **Kennzeichnung.** `flatLines` gruppiert zusätzlich nach „vereinbart ja/nein“; eine vereinbarte Gruppe heißt „Anfahrtspauschale (abweichende Vereinbarung)“. Das Rechnungs-PDF übernimmt die Bezeichnung der Position. Der Monatsblatt-Summenblock des Leistungsnachweises nennt bei einer Vereinbarung im Zeitraum „Anfahrtspauschale abweichend vereinbart: 2,50 € je Einsatz“ (je Betrag eine Zeile).
- **Ausgestellte Rechnungen.** Unverändert, weil `addon_cents` beim Erzeugen festgeschrieben wird. Nach Storno entsteht die Pauschale mit der dann gültigen Vereinbarung neu, wie bei Katalogpreisen.
- **Keine Haushaltsverknüpfung.** Eine Verknüpfung „gleicher Haushalt wie …“ hätte keine Wirkung auf die Abrechnung, bräuchte aber eine zweite Kundenreferenz, eine Auswahl, eine symmetrische Anzeige und Regeln für Löschung und Anonymisierung (Art. 17 DSGVO: die Verknüpfung müsste beim Löschen eines Kunden auf beiden Seiten verschwinden). Matthias braucht den Grund der Abweichung, keine Struktur. Die Notiz der Vereinbarung trägt ihn. Ein späterer Change kann die Verknüpfung nachrüsten, wenn Planung oder Tourenbildung sie brauchen.
- **API.**
  - `GET /clients/{id}/addon-prices` (Berechtigung `rechnungen.lesen`): Liste mit Leistung, Betrag, Zeitraum, Notiz.
  - `POST /clients/{id}/addon-prices`, `PUT /clients/{id}/addon-prices/{priceId}`, `DELETE /clients/{id}/addon-prices/{priceId}` (Berechtigung `kundenpreise.festlegen`). `service_type_id` MUST auf eine aktive Leistung „pauschal je Einsatz“ zeigen, sonst `422` am Feld „Zusatzleistung“.
- **Rechte.** Neue Berechtigung `kundenpreise.festlegen` in `executivePermissions` (`apps/api/internal/api/permissions.go:252`): Büro und Geschäftsführung haben sie, Verwaltung, Pflegedienstleitung, Teamleitung und Einsatzkräfte nicht.
- **App.** Kundenseite, Bereich „Abrechnung“: Karte „Abweichende Vereinbarungen“ mit einer Zeile je Vereinbarung („Anfahrtspauschale · 2,50 € je Einsatz · ab 01.03.2027 · gleicher Haushalt wie Frau Meier“). Ein Dialog (kurze, fokussierte Entscheidung) mit Zusatzleistung (Dropdown, wenige Werte), Betrag, Gültig ab, Gültig bis, Notiz. Ohne `kundenpreise.festlegen` ist die Karte nur lesbar. Umsetzung mit den geteilten Komponenten nach `.claude/skills/ui-components/SKILL.md`.

## Deployment

Eine Migration (088), keine neue Umgebungsvariable; der Hive-Compose-Stack bleibt unverändert. Die Migration legt nur Tabelle und Funktion an; bestehende Rechnungen und Preise ändern sich nicht.

## Datenschutz und Aufbewahrung

Die Vereinbarung ist eine Abrechnungsgrundlage des Kunden und folgt der Aufbewahrung der Rechnungen (zehn Jahre). Die Notiz ist Freitext; die App weist darauf hin, nur den Grund zu nennen. Bei der Anonymisierung eines Kunden wird die Notiz geleert, Betrag und Zeitraum bleiben für die Nachvollziehbarkeit der Rechnungen. Keine Standortdaten.

## Tests

- Journey-Test: `TestJourneyAnfahrtspauschaleAbweichend` in `apps/api/internal/e2etest/journey_anfahrtspauschale_abweichend_test.go`: Matthias legt für Herrn Meier 2,50 € fest, Petra leistet bei beiden Meiers Einsätze, Nicole rechnet ab; die Rechnungen, das PDF, der Leistungsnachweis und das Budgetkonto von Herrn Meier zeigen 2,50 €, die von Frau Meier 5,00 €.
- Story-Tests: im Go-Teil in `apps/api/internal/api/client_addon_price_integration_test.go` und `client_addon_price_billing_integration_test.go`, in der App in `apps/app/test/client_addon_prices_test.dart` (Widget-Tests bei 320 px und 1280 px gegen eine Fake-API, ohne die Chrome-Läufe der `integration_test`-Stories).
