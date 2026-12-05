# Proposal

## Why

Abrechnung und Budgetkonto bilden drei Alltagsfälle nicht ab:

- **Zahlung ist nur ein Schalter.** „Als bezahlt markieren“ setzt die Rechnung auf bezahlt. Teilzahlungen, mehrere Zahlungseingänge und Kürzungen durch die Pflegekasse lassen sich nicht erfassen. Das Mahnwesen mahnt deshalb immer die volle Summe.
- **Überschreitung landet ganz bei der Kasse.** Übersteigt eine Rechnung an die Pflegekasse das verfügbare Budget, bleibt nur die Freigabe mit Begründung. Die Kasse erhält die volle Summe und lehnt den Überhang ab. Üblich ist, den gedeckten Teil der Kasse und den Rest der versicherten Person privat in Rechnung zu stellen.
- **Das Jahreskonto kennt nur diesen Dienst.** Ein Übertrag aus der Zeit vor dem Vertrag und Leistungen anderer Anbieter fehlen. Das verfügbare Budget wird dadurch zu hoch ausgewiesen, wie es die Änderung `entlastungsbetrag-jahreskonto` als Nicht-Ziel festhält.

## What Changes

- **Zahlungseingänge:** Je ausgestellter Rechnung erfasst das Büro eine oder mehrere Zahlungen mit Datum, Betrag, Verwendungszweck und Zahlungsweg. Der Zahlungsstand („offen“, „teilweise bezahlt“, „bezahlt“) und der offene Betrag werden daraus abgeleitet. Eine falsch erfasste Buchung lässt sich löschen.
- **Kürzungen:** Das Büro erfasst eine Kürzung durch den Kostenträger mit Betrag, Datum und Grund. Sie mindert die Forderung und den Budgetverbrauch der Rechnung.
- **„Als bezahlt markieren“** wird zu „Restbetrag als Zahlung erfassen“. Der bestehende Endpunkt und das Assistenz-Werkzeug bleiben und buchen den offenen Betrag.
- **Mahnwesen** rechnet mit dem offenen Betrag statt mit der Rechnungssumme.
- **Aufteilung bei Überschreitung:** Beim Ausstellen einer Rechnung an den Kostenträger kann das Büro die Rechnung aufteilen: Die Kasse erhält den gedeckten Teil, über den Rest entsteht eine verknüpfte Privatrechnung an die versicherte Person. Die Freigabe mit Begründung bleibt als zweite Möglichkeit.
- **Anfangsbestand und Fremdnutzung:** Je Kunde und Jahr kann das Büro einen Übertrag aus dem Vorjahr festlegen und Beträge erfassen, die bei anderen Anbietern verbraucht wurden (Datum, Betrag, Notiz; Entlastungsbetrag oder Verhinderungspflege). Das Jahreskonto rechnet damit.
- **App:** Zahlungsdialog mit Teilzahlung und Kürzung, Zahlungen und offener Betrag in der Rechnungsdetailansicht, Aufteilung im Ausstellen-Dialog, Erfassung von Fremdnutzung und Übertrag in der Budgetkonto-Karte.

Nicht-Ziele:

- Kein Kontoauszugsimport (CAMT.053/054) und kein automatischer Abgleich; Zahlungen werden von Hand erfasst. Als Folgeaufgabe vorgemerkt.
- Keine Überzahlungen und Guthaben: Eine Zahlung darf den offenen Betrag nicht übersteigen.
- Eine Kürzung erzeugt keine automatische Nachberechnung an die versicherte Person.
- Das Stornieren einer aufgeteilten Kassenrechnung storniert die verknüpfte Privatrechnung nicht mit.
- Keine Änderung an DATEV-Export und Rechnungs-PDF außer der Kürzungsposition der aufgeteilten Kassenrechnung.

## Capabilities

### New Capabilities

- `zahlungseingang`: Zahlungen und Kürzungen je Rechnung, abgeleiteter Zahlungsstand und offener Betrag.
- `budgetueberschreitung`: Aufteilung einer Rechnung an den Kostenträger in gedeckten Teil und Privatrechnung.

### Modified Capabilities

- `mahnwesen`: Mahnliste, Mahnung und Mahnschreiben rechnen mit dem offenen Betrag.
- `budgetkonto`: Übertrag aus dem Vorjahr, Fremdnutzung und Kürzungen fließen ins Jahreskonto (neue Anforderungen zur Änderung `entlastungsbetrag-jahreskonto`).

## Impact

- **Backend:** Migrationen für `invoice_payments`, die Verknüpfung aufgeteilter Rechnungen und `client_budget_adjustments`; `handlers_invoice.go`, `handlers_dunning.go`, `budget_account.go`, Paket `budget`, `messages.go`, Routen im Modul `abrechnung` und `kern`.
- **Frontend:** `screens/invoices.dart`, `budget_overrun.dart`, `budget_account_view.dart`, Modelle und API-Client.
- **Deployment:** drei Migrationen, keine Änderung am Hive-Compose-Stack.
