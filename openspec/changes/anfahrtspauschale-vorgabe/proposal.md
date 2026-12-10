# Anfahrtspauschale: 5 € als Vorgabe

## Why

Matthias hat am 10. Dezember 2026 auf die Frage A8 geantwortet:

> „Aktuell 5 €; die Pflegekasse zahlt sie mit.“

Die Abrechnung ist gebaut (Capability `anfahrtspauschale`): Eine Leistung „pauschal je Einsatz“ lässt sich als Zusatzleistung an eine Leistung nach Zeit hängen. Sie steht je Einsatz einmal auf der Rechnung, auch auf der Rechnung an die Pflegekasse. Sie verbraucht das Budget ihrer Hauptleistung (`visitAmount` und `addonCents` in `apps/api/internal/api/budget_account.go:28`), bei einer Leistung nach § 45b also den Entlastungsbetrag. Es fehlt die Leistung selbst. Kein Mandant hat eine „Anfahrtspauschale“ im Katalog, die Demodaten auch nicht, und der Katalogdialog schlägt für eine neue pauschale Leistung 35,00 € vor.

## What Changes

- **Katalogeintrag als Vorgabe.** Jeder Mandant bekommt die Leistung „Anfahrtspauschale“ (Kürzel `AF`, pauschal je Einsatz, 5,00 €, Kategorie Entlastung). Neue Mandanten bekommen sie beim Anlegen, bestehende einmalig per Migration. Sie hängt an keiner Leistung; das Büro ordnet sie selbst zu, damit sich keine laufende Abrechnung ungefragt ändert.
- **Demodaten.** Die Demomandanten haben die Anfahrtspauschale zu 5,00 € als Zusatzleistung an „Einzelbetreuung“.
- **Dialog.** Wählt das Büro für eine neue Leistung „pauschal je Einsatz“ und hat den Preis nicht angefasst, schlägt der Dialog 5,00 € vor.
- **Bestätigung:** Die Pauschale geht auf die Rechnung an die Pflegekasse und zählt zum Entlastungsbetrag nach § 45b. Das ist gebaut (Requirement „Pauschale im Budget“) und ändert sich nicht.

## Nicht-Ziele

- Keine Antwort auf die Rückfragen R1 und R2 (Doppelbesetzung, Ausfall, deaktivierte Zusatzleistung); das gebaute Verhalten bleibt.
- Keine automatische Zuordnung als Zusatzleistung bei bestehenden Mandanten.
- Kein Kilometergeld auf Rechnungen; die Anfahrtspauschale bleibt eine Katalogleistung.
- Keine Änderung bestehender Preise; ein Mandant mit eigener Anfahrtspauschale behält sie.
