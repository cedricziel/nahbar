# Design

## Zahlungen und Kürzungen

Neue Tabelle `invoice_payments` je Mandant (RLS, Änderungsprotokoll): Rechnung, Art (`payment` oder `cut`), Datum, Betrag in Cent (> 0), Verwendungszweck, Zahlungsweg (`ueberweisung`, `lastschrift`, `bar`, `sonstige`; nur bei Zahlungen), Grund (nur bei Kürzungen, Pflicht), angelegt von und am.

- Offener Betrag = Rechnungssumme − Zahlungen − Kürzungen. Eine Buchung, die den offenen Betrag übersteigt, lehnt das System ab.
- Der Status der Rechnung bleibt `issued`, bis der offene Betrag 0 ist; dann wird er `paid`, und `paid_at` ist das Datum der ausgleichenden Buchung. Der abgeleitete Zahlungsstand `paymentState` ist `open` (nichts gebucht), `partial` (teilweise) oder `paid`. So bleiben Filter, Dashboard, Export und Assistenz-Werkzeuge, die mit `issued` und `paid` arbeiten, unverändert gültig.
- Buchungen sind nur auf ausgestellten Rechnungen mit positiver Summe möglich, nicht auf Entwürfen, Stornos oder Gutschriften.
- Eine Buchung lässt sich löschen, solange die Rechnung nicht storniert ist; der Status folgt dem neuen offenen Betrag.
- `POST /invoices/{id}/pay` bucht den offenen Betrag als Zahlung (Zahlungsweg `sonstige`). Eine bereits bezahlte Rechnung bleibt unverändert.
- Die Migration legt für jede bezahlte Rechnung eine Zahlung über die Rechnungssumme zum bisherigen `paid_at` an, damit offener Betrag und Status übereinstimmen.
- Rechte: Buchen und Löschen mit `zahlungen.erfassen`, Lesen mit `rechnungen.lesen`.

## Kürzung und Budgetverbrauch

Der Verbrauch einer Kassenrechnung im Jahreskonto ist ihre Summe abzüglich der Kürzungen, verteilt auf ihre Einsätze wie bisher. Was die Kasse nicht gezahlt hat, hat das Budget nicht verbraucht.

## Aufteilung bei Überschreitung

`POST /invoices/{id}/issue` nimmt `splitBudget: true`. Bei einer Überschreitung:

1. Das System bestimmt den größten Betrag, den das Konto in den Leistungsmonaten deckt, wenn er wie der Verbrauch auf die Einsätze verteilt wird (Binärsuche über die Kontoberechnung). Dieser Betrag ersetzt auch den bisherigen „gedeckten Betrag“ in der Antwort `budget_exceeded`.
2. Die Kassenrechnung erhält eine Position „Nicht durch das Budget gedeckt, privat berechnet“ über den Überhang mit negativem Betrag; ihre Summe ist der gedeckte Betrag. Einsätze und übrige Positionen bleiben.
3. Eine neue Privatrechnung (ohne Kostenträger, gleicher Zeitraum) mit einer Position über den Überhang wird in derselben Transaktion ausgestellt und über `split_from_invoice_id` mit der Kassenrechnung verknüpft. Sie hat keine Einsätze und verbraucht kein Budget.
4. Deckt das Konto nichts, lehnt das System die Aufteilung ab; die Rechnung kann dann privat erzeugt oder mit Begründung freigegeben werden.

Der gedeckte Betrag wird wie jeder Verbrauch anteilig auf die Einsätze verteilt. Bei einer Rechnung über mehrere Monate begrenzt deshalb der knappste Monat den gedeckten Betrag: Ist in einem Leistungsmonat nichts mehr verfügbar, deckt das Konto nichts von der Rechnung, auch wenn spätere Monate Guthaben hätten. Monatsrechnungen sind davon nicht betroffen. Eine monatsgenaue Zuordnung der Kürzungsposition wäre eine eigene Änderung.

`splitBudget` und `overrideBudget` schließen sich aus. Das Audit-Log hält Aufteilung, Beträge und die Nummer der Privatrechnung fest.

## Anfangsbestand und Fremdnutzung

Neue Tabelle `client_budget_adjustments` je Mandant (RLS, Änderungsprotokoll): Kunde, Art (`carry_over` oder `external_use`), Topf (`entlastung` oder `verhinderung`), Jahr, Datum, Betrag in Cent (≥ 0), Notiz.

- `carry_over` gibt es je Kunde und Jahr höchstens einmal, nur für den Entlastungsbetrag. Er ersetzt den berechneten Übertrag aus dem Vorjahr und verfällt wie dieser am 30.06.
- `external_use` zählt im Monat seines Datums als Verbrauch, wird wie eigene Rechnungen zuerst aus dem Übertrag gedeckt und erscheint im Monatsverlauf getrennt als „bei anderen Anbietern“.
- `GET /clients/{id}/budget-account` liefert die Einträge des Jahres mit. Anlegen und Löschen über `POST`/`DELETE /clients/{id}/budget-adjustments` mit `klienten.bearbeiten`.

## Datenschutz und Aufbewahrung

Zahlungen und Kürzungen sind Buchhaltungsdaten der Rechnung und folgen deren Aufbewahrung (10 Jahre, § 147 AO). Verwendungszweck, Grund und Notiz sind Freitext; die App weist darauf hin, keine Gesundheitsdaten einzutragen. Fremdnutzung enthält Betrag, Datum und Notiz, keine Daten des anderen Anbieters außer dem, was das Büro in die Notiz schreibt.

## Deployment

Drei Migrationen, die beim Start laufen. Keine neuen Dienste, Umgebungsvariablen oder Volumes im Hive-Compose-Stack.
