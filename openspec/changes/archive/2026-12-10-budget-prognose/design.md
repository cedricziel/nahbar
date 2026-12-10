# Design

## Kontext

Das Budgetkonto (`budget_account.go`, Paket `budget`) rechnet Anspruch, Übertrag und Verbrauch aus Einsätzen auf ausgestellten oder bezahlten Rechnungen an Kostenträger. Einsätze einer Serie entstehen erst, wenn eine Woche im Dienstplan angelegt wird; für spätere Wochen gibt es keine Zeilen in `visits`. Der Betrag eines Einsatzes ist `visitAmount` (angefangene Viertelstunde, Preis am Einsatztag), mit `anfahrtspauschale` zuzüglich Zusatzleistung.

## Entscheidungen

- **Keine Speicherung.** Die Prognose wird bei jedem Abruf berechnet. Sie veraltet so nie, und es braucht keine Migration.
- **Drei Summanden.** Verbrauch aus dem Konto; erbrachte, nicht abgerechnete Einsätze an den Kostenträger (abgeschlossen oder Ausfall, `invoice_id IS NULL`, Kunde mit Abrechnung über Abtretung); geplante Einsätze ab morgen.
- **Fortschreibung.** Für jeden Tag von morgen bis 31.12. zählt ein angelegter Einsatz (Status `planned` oder `in_progress`). Für eine Serie, deren Wochentag in eine Woche ohne angelegten Einsatz dieser Serie fällt, zählt ein virtueller Einsatz mit Zeiten, Leistung und Preis der Serie am Tag. Rhythmus und Startwoche gelten wie beim Anlegen. Tage in einer Kundenabwesenheit entfallen. Dieselbe Regel, die Einsätze anlegt, soll die Termine liefern, damit Prognose und Dienstplan nicht auseinanderlaufen.
- **Erschöpfung.** Die Einsätze werden chronologisch aufsummiert; der erste, mit dem die Summe den Anspruch bis 31.12. übersteigt, liefert das Datum. Gutschriften künftiger Monate zählen zum Anspruch, weil das Jahreskonto Ansparen und Vorgriff innerhalb des Jahres als ein Konto führt.
- **Budgetliste.** Die Liste berechnet die Prognose für alle Kunden in einem Lauf über dieselbe Funktion; bei 60 Kunden und bis zu 53 Wochen bleibt das im Speicher unkritisch.

## Deployment

Keine Migration, keine neue Umgebungsvariable; der Hive-Compose-Stack bleibt unverändert.

## Datenschutz

Keine neuen Daten. Die Prognose ist ein abgeleiteter Wert aus Rechnungs- und Planungsdaten und wird nicht gespeichert, daher gibt es keine eigene Aufbewahrung.

## Offene Fragen an Matthias

- Soll die Prognose auch Verhinderungspflege, § 45a und Privatbudgets einbeziehen, und in welcher Reihenfolge werden diese Töpfe verbraucht (Finanzierungskaskade)?
