# Proposal

## Why

Matthias hat im Video-Feedback vom 09.12.2026 drei Wünsche an den Zahlungsweg einer Rechnung genannt: einen sichtbaren Zahltermin, eine Mahnsperre und „Teil wurde gezahlt, Rest an folgende Rechnung“.

Vorhanden ist:

- Teilzahlungen und Kürzungen je Rechnung mit offenem Betrag und Zahlungsstand (Migration 037, Änderung `zahlungen-und-budgetaufteilung`).
- Ein Fälligkeitsdatum je Rechnung. Es ist aber fest 14 Tage nach dem Ausstellen, steht nur im PDF („Zahlungsziel“), in der Mahnliste und im Dashboard, nicht in der Rechnungsliste, und lässt sich nicht ändern.

Es fehlt:

- **Zahltermin:** ein einstellbares Zahlungsziel und ein vereinbarter späterer Zahltermin für einzelne Rechnungen, etwa bei Ratenabsprache.
- **Mahnsperre:** Eine Rechnung in Klärung, etwa mit der Pflegekasse oder bei einem Todesfall, darf nicht gemahnt werden, soll aber in der Mahnliste sichtbar bleiben.
- **Übertrag des Rests:** Zahlt eine Kundin einen Teil, will Matthias den Rest auf die nächste Rechnung an denselben Empfänger setzen, statt ihn zu mahnen.

## What Changes

- **Zahlungsziel je Mandant** in Tagen (Vorgabe 14) bestimmt das Fälligkeitsdatum beim Ausstellen. Das Büro kann das Fälligkeitsdatum einer ausgestellten, nicht bezahlten Rechnung auf einen vereinbarten Zahltermin verschieben. Die Rechnungsliste zeigt die Spalte „Fällig am“.
- **Mahnsperre je Rechnung** mit Grund und optionalem Enddatum. Gesperrte Rechnungen bleiben in der Mahnliste, tragen ein Kennzeichen und lassen sich nicht mahnen.
- **Rest auf Folgerechnung übertragen:** Eine Buchung „Übertrag“ schließt den offenen Rest der alten Rechnung. Die nächste Rechnung an denselben Empfänger erhält die Position „Übertrag aus Rechnung <Nr>“. Der Übertrag verbraucht kein Budget, und der Buchhaltungsexport bucht ihn nicht erneut als Erlös.

Nicht-Ziele: Mahnsperre für einen ganzen Kunden oder Kostenträger (Matthias hat am 10.12.2026 bestätigt, dass die Sperre je Rechnung reicht, A13), Ratenpläne mit mehreren Zahlterminen, Zinsen, automatische Mahnläufe, Übertrag zwischen verschiedenen Empfängern, Änderung des festgeschriebenen PDFs nach dem Ausstellen.

## Capabilities

### New Capabilities

- `zahlungsziel`: Zahlungsziel des Betriebs und verschiebbarer Zahltermin je Rechnung.
- `mahnsperre`: Rechnungen von der Mahnung ausnehmen, ohne sie aus der Mahnliste zu nehmen.
- `rechnungsuebertrag`: offenen Rest einer Rechnung auf die nächste Rechnung an denselben Empfänger übertragen.

### Modified Capabilities

Keine. Die Regeln für überfällige Rechnungen aus `mahnwesen` gelten weiter; eine übertragene Rechnung hat den offenen Betrag 0 und ist deshalb nicht überfällig.

## Impact

- **Backend:** Migration für `tenants.payment_term_days`, Mahnsperre an `invoices`, Buchungsart `carryover` in `invoice_payments` und Verweis der Übertragsposition in `invoice_lines`; Routen für Zahltermin, Mahnsperre und Übertrag; Rechnungserzeugung, Budgetkonto und Buchhaltungsexport berücksichtigen den Übertrag.
- **Frontend:** Spalte „Fällig am“ und Aktionen in der Rechnungsansicht, Kennzeichen und Filter in der Mahnliste, Einstellung des Zahlungsziels.
- **Deployment:** nur die Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** siehe `design.md`.
