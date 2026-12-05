# Proposal

## Why

Das Planungsboard verlangt an mehreren Stellen einen „Hinweis in der App“: Petra soll erfahren, dass sich ein veröffentlichter Einsatz geändert hat (S1 AK4), dass Frau Meier abgesagt hat (S12 AK3), dass ihre Einsätze wegen einer Abwesenheit ausgesetzt sind (S12 AK5) und dass eine Vertretung eingeplant wurde (S13 AK4). Heute gibt es nur das Kennzeichen „Geändert“ am Einsatz. Die Glocke in der Kopfzeile der App zeigt immer „Keine neuen Benachrichtigungen“, weil es dahinter nichts gibt. Ohne Hinweise muss Petra jeden Einsatz öffnen, um Änderungen zu bemerken, und fährt im Zweifel zu einem abgesagten Termin.

## What Changes

- Jeder Zugang (Mitarbeitende, Teamleitung, Büro, Kundinnen und Kunden) hat eine eigene Liste von **Hinweisen**: Text, Art, Zeitpunkt, gelesen oder ungelesen und, wenn passend, der Einsatz, auf den sich der Hinweis bezieht.
- Die Glocke der App zeigt die Zahl ungelesener Hinweise. Ein Tipp auf einen Hinweis öffnet den Einsatz und markiert ihn als gelesen.
- Ändert sich ein veröffentlichter Einsatz (Tag, Uhrzeit oder Mitarbeiter:in), erhält die betroffene Betreuungskraft sofort einen Hinweis. Änderungen an Entwürfen lösen keinen aus.
- Die Teamleitung erhält ab dem Mittwoch vor der Frist eine Erinnerung, dass der Plan der Folgewoche noch Entwürfe enthält (Frist: Donnerstag, siehe Change `planveroeffentlichung`).
- Andere Changes erzeugen Hinweise nach denselben Regeln: `einsatzkorrekturen` (Absage und Ausfall), `kundenabwesenheiten` (ausgesetzte Einsätze), `vertretungsvorschlag` (Vertretung).

Nicht-Ziele: Versand per SMS, E-Mail oder Push (Benachrichtigungskanäle gehören zu S16), einstellbare Hinweisarten je Zugang, Hinweise zu Zeiterfassung und Abrechnung, Löschen von Hinweisen durch den Nutzer (gelesene Hinweise bleiben 30 Tage sichtbar).

## Capabilities

### New Capabilities

- `hinweise`: Hinweise in der App, ihre Auslöser bei Änderungen am veröffentlichten Plan und ihre Anzeige.

### Modified Capabilities

Keine.

## Impact

- **Backend:** neue Tabelle für Hinweise (Migration), Routen zum Lesen und Markieren, Erzeugung in den Handlern für Verschieben und Vertretung; jeder Zugang liest nur die eigenen Hinweise.
- **Frontend:** Glocke in `shell.dart`, Hinweisliste, Sprung zum Einsatz.
- **Deployment:** nur die Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** Hinweistexte nennen Kunde, Tag und Uhrzeit, aber keine Absagegründe und keine Gesundheitsangaben. Hinweise an Kundinnen und Kunden nennen nur den Vornamen der Betreuungskraft. Gelesene Hinweise werden nach 30 Tagen gelöscht, ungelesene nach 90.
