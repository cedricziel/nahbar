# Design

## Entscheidungen

- **Zwei neue Angaben am Kunden.** `clients.verhinderung_in_use` und `umwandlung_in_use` stehen neben `relief_in_use` und beginnen mit „nein“. `relief_in_use` bleibt dreiwertig, weil „nicht erfasst“ beim Entlastungsbetrag weiter als genutzt gilt.
- **Übernahme.** Verhinderungspflege gilt als genutzt, wenn die Verwaltung sie bisher für die Monatsunterschrift voreingestellt hat oder ein Einsatz dieser Leistungsart geplant war.
- **API.** `PUT /clients/{id}` nimmt `verhinderungInUse` und `umwandlungInUse`. Fehlen sie, bleibt der gespeicherte Wert; ältere Apps ändern nichts.

## Deployment

Migration 095 ergänzt Spalten. Keine neue Umgebungsvariable; der Hive-Compose-Stack bleibt unverändert.

## Datenschutz und Aufbewahrung

Die Angaben sind Teil der Kundenakte, der Datenauskunft und des Änderungsprotokolls. Beim Anonymisieren werden sie zurückgesetzt.
