# Ausfall: volle Berechnung des geplanten Einsatzes

## Why

Matthias hat die Rückfrage R1 zu A9 beantwortet: Sagt ein Kunde kurzfristig ab, wird der Einsatz voll berechnet, und die Anfahrtspauschale kommt dazu. „Volle Berechnung“ heißt der Preis des geplanten Einsatzes, kein ermäßigter Ausfallbetrag.

Heute rechnet Nahbar jeden Ausfall mit genau einer Stunde der geplanten Leistung ab, unabhängig von der geplanten Dauer (`outageMinutes = 60` in `apps/api/internal/api/handlers_invoice.go:163`, Position „Ausfall am TT.MM.JJJJ (1 Stunde)“). Die Regel ist fest und nicht einstellbar. Ein Einsatz von 90 Minuten wird so zu niedrig, einer von 30 Minuten zu hoch berechnet.

Die Anfahrtspauschale zum Ausfall regelt der Change `anfahrtspauschale-abweichend`.

## What Changes

- Ein Ausfall wird mit der geplanten Dauer des Einsatzes berechnet, nach angefangener Viertelstunde gerundet wie ein geleisteter Einsatz, zum Preis des Einsatztags.
- Die Position heißt „Ausfall am TT.MM.JJJJ (90 Minuten)“ mit der berechneten Dauer; der Leistungsnachweis zeigt „Ausfall (90 Minuten)“.
- Unverändert: Ein Ausfall geht privat an den Kunden, nie an den Kostenträger, und mindert den Entlastungsbetrag nicht. Die Erkennung „kurzfristig“ bleibt.

## Konflikt mit der Board-Story S12

S12 AK2 im Katalog lautet „Absage durch Kunden am gleichen Tag = kurzfristig: Einsatz wird Ausfall mit 1 Stunde“. Matthias' Antwort ersetzt diese Regel. Der Change ändert den Katalogtext nicht; Cedric oder der Orchestrator bestätigt vor dem Bau, dass die Antwort S12 AK2 ablöst, und passt dann den Katalog an.

## Nicht-Ziele

- Keine Einstellung je Mandant zwischen „1 Stunde“ und „volle Dauer“; Nahbar kennt nur eine Regel, und Matthias braucht die volle Dauer.
- Keine Änderung an der Absage durch den Dienst und an Absagen vor dem Einsatztag.
- Keine Neuberechnung ausgestellter Rechnungen.
