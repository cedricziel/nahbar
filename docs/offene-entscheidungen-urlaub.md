# Entscheidungen zum Urlaub

Zwei Szenarien der Spezifikation waren nicht gebaut, weil sie eine Fachregel
voraussetzten, die Matthias festlegen musste. Beide hingen am Urlaubskonto eines
Mitarbeiters (`vacation_days`, `vacation_carryover`, genehmigte Tage). Matthias
hat beide am 9. Dezember 2026 im Video-Feedback entschieden (A26, A27,
`docs/feedback/2026-12-09-matthias-video.md`), beide sind gebaut.

## Urlaubsplanung: Übertrag verfällt

> **WHEN** der konfigurierte Übertragungszeitraum endet und Resturlaub aus dem
> Vorjahr nicht genommen wurde **THEN** markiert das System den verfallenden
> Übertrag und zeigt ihn getrennt an.

**Entschieden (A26, Matthias, Video-Feedback vom 9. Dezember 2026):** Vorschlag
übernommen.

- Der Stichtag ist je Mandant einstellbar, Standard 31. März.
- Übertragene Tage werden zuerst verbraucht.
- Offene Anträge reservieren Tage wie bisher. Auch ein offener Antrag, der bis zum
  Stichtag beginnt, hält übertragene Tage fest.
- Am Stichtag verfällt der ungenutzte Übertrag und mindert den Restanspruch.
- Das Urlaubskonto zeigt „davon N Tage Übertrag, verfallen am …“, nach dem
  Stichtag „N Tage Übertrag verfallen am …“.

**Gebaut:**

- Migration `085_vacation_carryover_cutoff.sql`: `tenants.vacation_carryover_cutoff_month`
  und `_day` (31. März), ein Mandant ändert sie mit
  `PUT /api/v1/tenant/vacation-carryover-cutoff` (`mandant.verwalten`). Der Tag
  muss in jedem Jahr existieren, den 29. Februar gibt es also nicht.
- `loadVacationBalances` (`apps/api/internal/api/vacation_balance.go`) ist die
  einzige Stelle der Regel für Urlaubskonto (`carryoverExpires`,
  `carryoverLapsing`, `carryoverLapsed`), Assistenten-Werkzeug und
  Mitarbeiterliste (`vacationCarryoverLapsing`, `vacationRemaining`).
- Die Prüfung eines Antrags und seiner Genehmigung (`availableFor`) lässt
  übertragene Tage nur für Tage bis zum Stichtag zählen. Wer 5 Tage Übertrag und
  10 Tage Anspruch hat, kann nach dem Stichtag höchstens 10 Tage buchen, vor dem
  Stichtag 15.
- Ob der Stichtag verstrichen ist, entscheidet der Zeitpunkt der Anfrage
  (`now`, im Test `X-Test-Now`). Ein Antrag wird dem Stichtag nach seinem
  Beginn zugeordnet, wie dem Jahr.
- App: Einstellungen › Mandant › „Urlaubsübertrag“ (`VacationCutoffCard`) und die
  Zeile unter den Resttagen im Urlaubskonto (Tabelle und mobile Liste).

**Zu beachten:** Ein Antrag, der über den Stichtag läuft, zählt ganz zu der Seite,
auf der er beginnt. Teilt Matthias das anders, ist das eine Änderung an
`vacation_balance.go`.

## Mitarbeiterverwaltung: Unterjähriger Eintritt

> **WHEN** ein Mitarbeiter am 1. Juli eintritt **THEN** wird der Jahresanspruch
> anteilig für die verbleibenden Monate berechnet.

**Entschieden (A27, Matthias, Video-Feedback vom 9. Dezember 2026):** Vorschlag
übernommen, Teilmonate zählen nicht.

- Ein Zwölftel je voll beschäftigtem Monat. Ein Eintritt am 1. zählt den Monat
  voll, sonst beginnt die Zählung mit dem Folgemonat.
- Der Austritt ist das Spiegelbild: Ein Austritt am Monatsletzten zählt den Monat
  voll, sonst endet die Zählung mit dem Vormonat.
- Rundung nach § 5 BUrlG: Ein Bruchteil ab einem halben Tag wird auf einen ganzen
  Tag aufgerundet, ein kleinerer bleibt stehen (auf zwei Stellen). 30 Tage ab
  1. August sind 12,5 und damit 13 Tage, 25 Tage ab 1. Dezember sind 2,08 Tage.
- Dieselbe Regel für gesetzlichen Urlaub und Mehrurlaub. Eintritt am 1. Juli bei
  30 Tagen ergibt 15 Tage.

**Gebaut:** `proratedVacation` (`apps/api/internal/api/vacation_proration.go`) ist
die einzige Stelle der Regel. Sie speist

- das Urlaubskonto (`GET /api/v1/absences/balance`, Feld `entitlement`) und damit
  die Prüfung eines Antrags und seiner Genehmigung auf genügend Resttage, auch im
  Werkzeug des Assistenten,
- die Mitarbeiterliste und den Mitarbeiter (`vacationEntitlement`,
  `vacationRemaining`),
- in der App die Urlaubskonten der Urlaubsübersicht (Tabelle und mobile Liste),
  die Resttage der Mitarbeiterliste und den Durchschnitt „Ø Resturlaub“
  (`Employee.vacationEntitlement`). Der Jahresplaner zeigt nur Abwesenheiten,
  keine Anspruchszahlen, und braucht die Regel deshalb nicht.

`vacationDays` bleibt der Vertragswert je Jahr und damit das, was der
Mitarbeiterdialog bearbeitet. Der anteilige Anspruch wird nie gespeichert.

**Zu beachten:** Maßgeblich sind Eintritts- und Austrittsdatum des Mitarbeiters
(`startDate`, `exitDate`). Wer mit dem Anlagedatum als Eintritt erfasst wurde,
erhält im Anlagejahr nur den anteiligen Anspruch; das Datum ist dann zu
korrigieren.
