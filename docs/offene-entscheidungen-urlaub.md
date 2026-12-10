# Offene Entscheidungen zum Urlaub

Zwei Szenarien der Spezifikation sind nicht gebaut, weil sie eine Fachregel
voraussetzen, die Matthias festlegen muss. Beide hängen am Urlaubskonto eines
Mitarbeiters (`vacation_days`, `vacation_carryover`, genehmigte Tage).

## Urlaubsplanung: Übertrag verfällt

> **WHEN** der konfigurierte Übertragungszeitraum endet und Resturlaub aus dem
> Vorjahr nicht genommen wurde **THEN** markiert das System den verfallenden
> Übertrag und zeigt ihn getrennt an.

**Stand:** Der Übertrag ist eine einzelne Zahl am Mitarbeiter. Es gibt keinen
Übertragungszeitraum, kein Verfallsdatum und keine Trennung zwischen übertragenen
und eigenen Tagen. Der Restanspruch ist Anspruch plus Übertrag minus genehmigte
Tage.

**Zu entscheiden:**

1. Bis wann kann der Übertrag genommen werden (Stichtag, üblich 31. März)? Gilt
   derselbe Stichtag für alle Mandanten oder stellt ihn jeder Mandant ein?
2. Werden übertragene Tage zuerst verbraucht? Davon hängt ab, wie viel am
   Stichtag verfällt.
3. Was verfällt, wenn der Mitarbeiter am Stichtag Urlaub beantragt, aber noch
   nicht genehmigt hat?
4. Wie zeigt die Oberfläche den Verfall: als eigene Zeile „verfällt am …“ im
   Urlaubskonto, als Hinweis im Dashboard oder beides?
5. Mindert der verfallene Übertrag den Restanspruch ab dem Stichtag?

**Vorschlag:** Stichtag je Mandant einstellbar (Standard 31. März), übertragene
Tage zuerst verbrauchen, offene Anträge reservieren Tage wie bisher, der Verfall
mindert den Restanspruch am Stichtag, die Oberfläche zeigt „davon N Tage Übertrag,
verfallen am …“ im Urlaubskonto.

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
