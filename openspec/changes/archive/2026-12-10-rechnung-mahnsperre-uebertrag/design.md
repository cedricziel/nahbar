# Design

## Zahlungsziel und Zahltermin

- `tenants.payment_term_days SMALLINT NOT NULL DEFAULT 14 CHECK (BETWEEN 0 AND 90)`. Beim Ausstellen gilt `due_date = Ausstellungstag + payment_term_days` statt der festen 14 Tage.
- `PUT /invoices/{id}/due-date` mit `dueDate` und `note`: nur für ausgestellte Rechnungen mit offenem Betrag > 0; das Datum darf nicht vor dem Ausstellungstag liegen. Recht: `zahlungen.erfassen`. Der Änderungsverlauf hält altes und neues Datum fest.
- Das festgeschriebene PDF (`festgeschriebene-rechnungen`) bleibt unverändert; es nennt das ursprüngliche Zahlungsziel. Mahnliste und Mahnschreiben rechnen mit dem neuen Datum.

## Mahnsperre

Spalten an `invoices`: `dunning_block_reason TEXT NOT NULL DEFAULT ''`, `dunning_block_until DATE`, `dunning_blocked_by UUID`, `dunning_blocked_at TIMESTAMPTZ`. Gesperrt ist eine Rechnung, wenn ein Grund gesetzt ist und `dunning_block_until` leer ist oder heute oder später liegt. Ein abgelaufenes Enddatum hebt die Sperre ohne Job auf; die Spalten bleiben als Verlauf, bis jemand eine neue Sperre setzt oder sie aufhebt.

- `PUT /invoices/{id}/dunning-block` (Grund Pflicht, bis zu 500 Zeichen; Enddatum optional, nicht in der Vergangenheit) und `DELETE /invoices/{id}/dunning-block`; Recht: `mahnungen.erstellen`.
- Mahnen einer gesperrten Rechnung, auch über den Assistenten oder MCP, antwortet `409` mit „Für diese Rechnung besteht eine Mahnsperre“ und dem Enddatum, falls gesetzt.
- Die Mahnliste liefert `dunningBlock` (Grund, bis) und nimmt den Filter `blocked` (`yes`, `no`, `all`, Vorgabe `all`) an.

## Übertrag

Neue Buchungsart `carryover` in `invoice_payments.kind`. Sie schließt den gesamten offenen Betrag der alten Rechnung; die Rechnung wird wie bei jeder ausgleichenden Buchung `paid`, und der abgeleitete Zahlungsstand ist `carried` („übertragen“).

Ein Übertrag ist „offen“, solange keine Rechnung ihn trägt. Die nächste Rechnung, die das System für denselben Kunden und denselben Empfänger erzeugt (derselbe Kostenträger, oder beide privat), übernimmt alle offenen Überträge als Positionen „Übertrag aus Rechnung <Nr>“ ohne Einsätze und ohne Leistungsart. `invoice_lines.carryover_payment_id` verweist auf die Buchung.

- Budgetkonto, Budgetprüfung beim Ausstellen und Aufteilung bei Überschreitung zählen Übertragspositionen nicht; sie wurden mit der alten Rechnung schon verbraucht.
- Buchhaltungsexport: Die Erlösbuchung einer Rechnung ist ihre Summe ohne Übertragspositionen. Die Forderung bleibt auf demselben Debitorenkonto; eine eigene Umbuchung ist nicht nötig. Die Steuerberatung hat bestätigt, dass der Übertrag nicht erneut als Erlös gebucht wird (A12/R3, beantwortet am 10.12.2026).
- Wird der Entwurf mit dem Übertrag verworfen oder die neue Rechnung storniert, ist der Übertrag wieder offen und geht in die nächste Rechnung.
- Die Übertragsbuchung lässt sich löschen, solange keine ausgestellte Rechnung sie trägt; eine Position in einem Entwurf verschwindet dabei mit. Danach ist der Rest auf der alten Rechnung wieder offen und mahnbar.
- Eine Rechnung mit Übertragsbuchung lässt sich erst stornieren, wenn der Übertrag gelöscht ist.
- Recht für Übertragen und Löschen: `zahlungen.erfassen`. Übertragen ist nur bei ausgestellten Rechnungen mit offenem Betrag > 0 möglich, die nicht storniert und keine Gutschrift sind.

## Datenschutz und Aufbewahrung

Grund der Mahnsperre und Notiz zum Zahltermin können Gesundheits- oder Lebensumstände nennen (Krankenhaus, Todesfall). Sie sind nur mit `rechnungen.lesen` sichtbar, erscheinen nicht im Mahnschreiben und nicht im PDF und werden mit den Rechnungsdaten aufbewahrt (`billing_record_retention_years`, mindestens zehn Jahre) und danach mit ihnen gelöscht. Assistent und MCP nennen eine Sperre, aber nicht ihren Grund.

## Deployment

Eine Migration, keine neue Umgebungsvariable. Die Migration erweitert die Prüfung von `invoice_payments.kind`; bestehende Buchungen bleiben unverändert.
