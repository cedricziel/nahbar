# Design

## Kontext

`service_types` kennt `unit` als freien Text (Vorgabe `hour`), die Abrechnung wertet ihn nicht aus. Rechnungspositionen entstehen in `planInvoice` als Gruppen je Leistung und Preis aus Minuten (`billedMinutes`, angefangene Viertelstunde je Einsatz) und je Ausfall als eigene Zeile. Das Budgetkonto rechnet Einsätze mit `visitAmount` (Preis je Minute × Minuten). Eine Doppelbesetzung sind zwei Einsätze mit gleichem `staffing_pair_key`.

## Entscheidungen

### Abrechnungsart an der Leistung

Neue Spalte `service_types.billing_unit` mit `minutes` (Vorgabe, alle bestehenden Leistungen) oder `per_visit`. Der Preis einer pauschalen Leistung ist der Betrag je Einsatz, mit Gültigkeitsdatum wie bei anderen Preisen (`service_price_at`). `unit` bleibt als Anzeigetext unverändert.

### Zusatzleistung

Neue Spalte `service_types.addon_service_type_id` (nullable, gleicher Mandant). Erlaubt nur bei einer zeitbasierten Leistung und nur auf eine aktive pauschale Leistung; keine Ketten (die Zusatzleistung hat selbst keine Zusatzleistung). Ein Einsatz mit der pauschalen Leistung als eigener Leistung bleibt möglich und wird ebenfalls je Einsatz berechnet.

### Rechnungspositionen

`planInvoice` bildet je Zusatzleistung und Preis eine Gruppe aus den abgerechneten Einsätzen der Hauptleistung:

- gezählt wird ein Einsatz je Doppelbesetzungspaar (`COALESCE(staffing_pair_key, id)`), nicht je Kraft;
- Ausfälle (`outageVisit`) zählen nicht;
- maßgeblich ist der Preis der Zusatzleistung am Einsatztag; die Rechnung trägt eine Position je Preis.

`invoice_lines` erhält `quantity` (ganze Zahl, nullable). Pauschalpositionen speichern `quantity` = Anzahl Einsätze und `quantity_minutes` = 0; Zeitpositionen bleiben unverändert. Damit der Leistungsnachweis und das Budgetkonto die Pauschale einem Einsatz zuordnen können, speichert jeder abgerechnete Einsatz den Betrag seiner Pauschale (`visits.addon_cents`, nullable, eingefroren beim Erzeugen wie `billed_minutes`). Stornieren setzt ihn wie `billed_minutes` zurück.

### Budget

`visitAmount` addiert `addon_cents` (bei noch nicht abgerechneten Einsätzen den Preis, den die Zusatzleistung haben wird). Budgetprüfung, Aufteilung bei Überschreitung und Warnungen arbeiten damit unverändert auf Beträgen.

### Fahrtkosten bleiben getrennt

Kilometergeld aus `trips` und `travel_statements` erscheint nie auf einer Rechnung. Der Test `TestInvoiceHasNoTravelCostPosition` bleibt grün, weil seine Leistung keine Zusatzleistung hat. Er prüft weiter, dass keine Position „Fahrtkosten“ oder „Kilometer“ entsteht; die Pauschale heißt im Katalog „Anfahrtspauschale“.

## Migration und Deployment

Eine Migration mit zwei Spalten an `service_types`, einer an `invoice_lines`, einer an `visits`. Bestehende Leistungen werden `minutes`, bestehende Rechnungen ändern sich nicht. Der Hive-Compose-Stack bleibt unverändert.

## Datenschutz und Aufbewahrung

Keine neuen Personendaten. Pauschalpositionen sind Rechnungsdaten und werden wie diese zehn Jahre aufbewahrt; die Löschung eines Kunden behält sie wie alle Rechnungspositionen (Capability `datenschutz-betroffenenrechte`).

## Offene Fragen an Matthias

- Eine Pauschale je Einsatz auch bei Doppelbesetzung, oder je eingesetzter Kraft?
- Keine Pauschale bei einem Ausfall (kurzfristige Absage), obwohl die Kraft angefahren ist?
- ~~Wie hoch ist die Anfahrtspauschale, und ist sie mit der Pflegekasse als Teil der Leistung nach § 45b SGB XI vereinbart?~~ Beantwortet am 10.12.2026 (A8): 5 €, die Pflegekasse zahlt sie mit; umgesetzt in der Change `anfahrtspauschale-vorgabe`. Die beiden Fragen oben sind als Rückfragen R1 und R2 neu gestellt.
