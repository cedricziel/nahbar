# Design

## Kontoberechnung

Das Konto wird bei jeder Anfrage aus Beträgen und Rechnungen berechnet und nicht gespeichert. So bleibt es nach Stornos, nachträglichen Rechnungen und geänderten Beträgen ohne Abgleich richtig.

Für den Entlastungsbetrag läuft die Berechnung Monat für Monat vom Leistungsbeginn (`start_date`) bis zum Ende des angefragten Jahres:

1. Liegt der Monat zwischen Leistungsbeginn und Vertragsende, kommt der Monatsbetrag zum Topf des laufenden Jahres hinzu. Der Monatsbetrag ist der eigene Betrag des Kunden oder der am Monatsersten gültige Betrag.
2. Der Verbrauch des Leistungsmonats nimmt zuerst aus dem Übertrag des Vorjahres (nur Januar bis Juni), dann aus dem Topf des laufenden Jahres.
3. Was nicht gedeckt ist, wird als „nicht gedeckt“ ausgewiesen und nicht mit späteren Monaten verrechnet.
4. Nach dem Juni verfällt der Rest des Übertrags. Am Jahresende wird der Rest des laufenden Topfs zum Übertrag des nächsten Jahres.

Für die Verhinderungspflege gilt der Jahresbetrag, der am 31.12. des Jahres gültig ist (so gilt für 2025 der Gemeinsame Jahresbetrag von 3.539 €, auf den Leistungen aus dem ersten Halbjahr angerechnet werden). Ohne Pflegegrad 2 ist der Jahresbetrag 0. Es gibt keinen Übertrag.

Verbrauch sind Einsätze auf ausgestellten oder bezahlten Rechnungen an einen Kostenträger, nach dem Monat des geplanten Beginns. Stornierte Rechnungen lösen ihre Einsätze bereits heute; Privatrechnungen verbrauchen kein Budget.

## Prüfung beim Ausstellen

Das System berechnet das Konto mit und ohne die Einsätze der Rechnung. Steigt der nicht gedeckte Betrag, ist das Budget überschritten. Die Antwort `409` mit `budget_exceeded` nennt die Rechnungssumme und den davon gedeckten Betrag. Die Prüfung läuft in derselben Transaktion wie das Ausstellen.

## Beträge mit Gültigkeitsdatum

- `budget_rate_defaults` (ohne Mandant, nur lesbar für die Anwendung) enthält die gesetzlichen Beträge mit `valid_from` und Quelle. Eine Gesetzesänderung ist eine Migration mit neuer Zeile.
- `budget_rates` (je Mandant, RLS) überschreibt ab einem Datum. Gültig ist der Eintrag mit dem jüngsten `valid_from` bis zum Stichtag aus beiden Tabellen; bei gleichem Datum gewinnt der Mandant.
- `clients.budget_cents` und `clients.verhinderung_budget_cents` werden optional (NULL = Mandanten- oder Standardbetrag). Die Migration setzt die bisherigen Standardwerte 13100 und 161200 auf NULL.

## Datenschutz und Aufbewahrung

Keine neuen personenbezogenen Daten. Das Konto wird aus vorhandenen Rechnungs- und Einsatzdaten berechnet und nicht gespeichert; die Aufbewahrung der Rechnungen bleibt unverändert.

## Deployment

Eine Migration (`023_budget_accounts.sql`), die beim Start läuft. Keine neuen Dienste, Umgebungsvariablen oder Volumes im Hive-Compose-Stack.
