# Anfahrtspauschale: abweichende Vereinbarung je Kunde

## Why

Matthias hat am 10. Dezember 2026 auf die Frage A8 geantwortet:

> „Aktuell 5 €; die Pflegekasse zahlt sie mit.“

Danach hat er über Cedric nachgereicht: Wohnen zwei Kunden im selben Haushalt, etwa ein Ehepaar, betreut eine Kraft beide nacheinander. Der erste Kunde zahlt die volle Anfahrtspauschale von 5 €, für den zweiten legt Matthias den Betrag von Hand fest. Cedric: „das ist quasi eine abweichende Vereinbarung dann“.

Heute rechnet Nahbar die Zusatzleistung für jeden abgerechneten Einsatz der Hauptleistung zum Katalogpreis des Einsatztages ab (`addonPrice()` in `apps/api/internal/api/handlers_invoice.go:205`). Rechnung, Budgetkonto und Leistungsnachweis lesen diesen einen Preis. Es gibt keinen Preis je Kunde und keinen Haushalt. Matthias müsste für den zweiten Kunden jede Rechnung von Hand korrigieren.

## What Changes

- **Abweichende Vereinbarung am Kunden.** Das Büro legt für einen Kunden und eine pauschale Zusatzleistung einen eigenen Betrag je Einsatz fest, auch 0,00 €. Die Vereinbarung gilt ab einem Datum, auf Wunsch bis zu einem Datum, und trägt eine optionale Notiz wie „gleicher Haushalt wie Frau Meier“.
- **Vorrang.** Für Einsätze im Gültigkeitszeitraum gilt der Betrag der Vereinbarung statt des Katalogpreises. Eine Preisänderung im Katalog ändert ihn nicht. Bei 0,00 € entsteht keine Position.
- **Überall derselbe Betrag.** Rechnung, Rechnungs-PDF, Leistungsnachweis, Budgetkonto, Budgetprüfung und Budgetwarnungen verwenden den vereinbarten Betrag. Ausgestellte Rechnungen bleiben unverändert.
- **Rechte und Historie.** Nur Büro und Geschäftsführung legen Vereinbarungen an, ändern oder löschen sie (neue Berechtigung `kundenpreise.festlegen`). Jede Änderung steht in der Änderungshistorie.
- **App.** Die Kundenseite zeigt die Vereinbarungen im Bereich „Abrechnung“; ein Dialog legt sie an oder ändert sie.

## Nicht-Ziele

- Keine Haushaltsverknüpfung zwischen zwei Kunden und keine automatische Haushaltserkennung; die Notiz nennt den Grund (Begründung in `design.md`).
- Keine abweichenden Stundensätze und keine abweichenden Preise für Hauptleistungen; nur die pauschale Zusatzleistung.
- Keine Änderung ausgestellter Rechnungen und keine automatische Gutschrift.
- Die Ausfalldauer (volle Berechnung statt einer Stunde) regelt der Change `ausfall-volle-berechnung`.
- R2 (deaktivierte Zusatzleistung) kommt bei Matthias nicht vor; das gebaute Verhalten bleibt.
- Die Vorgabe von 5,00 € im Katalog (Change `anfahrtspauschale-vorgabe`) bleibt unberührt.
