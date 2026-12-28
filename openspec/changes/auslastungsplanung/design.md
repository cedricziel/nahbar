# Design

## Vorlage: Matthias' Excel-Planung

Der Screenshot des Reiters „ab 09 26“ enthält echte Namen. Kein Name daraus steht im Repo; Specs und Tests nutzen die Personas.

Bestätigt (Cedric, 10.12.2026):

- Spalte B ist die Wochenstundenzahl der Kraft (Soll je Woche).
- Spalte S ist das „Ist“ der Woche: die Summe der Stunden aller Besuche in den Zeilen der Kraft, also das, was für diese Woche eingeplant ist.
- Spalte C sind die Plus- und Minusstunden nach Planstand. Matthias rechnet immer über den Zwei-Wochen-Zyklus: C = (Ist Woche A + Ist Woche B) − 2 × Soll.
- Die Farben in C sind eine Ampel für Über- und Minusstunden: grün ist im Rahmen, gelb sind Überstunden, rot sind Minusstunden.
- Rechts von S beginnt die zweite Woche (B) im selben Aufbau wie D bis R.
- Montag bis Freitag reichen als Standard. Samstag und Sonntag blendet ein Schalter ein.

Annahmen, die Matthias noch bestätigen soll:

1. Ein Block je Kraft hat zwei bis drei Zeilen. Jede Zeile ist ein Besuch je Tag, nach Uhrzeit sortiert. Zusammen ergeben die Zeilen die Tour des Tages.
2. Notizen in Spalte A („ganzer Tag“, „nicht Freitags“) beschreiben die Verfügbarkeit.
3. D bis R sind Montag bis Freitag mit je drei Unterspalten: Kunde, Stunden, Zeitfenster.
4. Eine schraffierte Zelle heißt „nicht verfügbar“.
5. Die Schwellen der Ampel nennt Matthias nicht. Die Beispiele im Bild passen zu: grün von −1,0 bis +1,0 Stunden (+0,75 und +1 sind grün), gelb über +1,0 (+1,75 ist gelb), rot unter −1,0 (−1,25 ist rot). Die Schwellen sind Konstanten an einer Stelle, damit sie sich leicht ändern lassen.
6. Der Reiter „ab 09 26“ ist der ab September 2026 gültige Planstand. In Nahbar entspricht das Serien mit `valid_from`; einen eigenen Planstand gibt es nicht.
7. Woche A und B: Matthias teilt in gerade und ungerade Woche (A24). Die Tafel übernimmt die Zählung aus `zwei-wochen-planer`: A ist die ungerade Kalenderwoche.

## Verhältnis zu bestehenden Changes

**`zwei-wochen-planer`** (Spec gemergt, Bau läuft). Die Tafel baut darauf auf und ersetzt ihn nicht:

- Wiederverwendet werden das Wochenpaar aus einem Datum (Task 1.1, KW 53 eingeschlossen) und das Soll je Woche aus der Soll-Rechnung der Auslastung (Task 1.2). Die Tafel ruft dieselben Go-Funktionen auf und rechnet sie nicht nach.
- Auch das Ist der Tafel zählt wie „geplant“ dort: nicht abgesagte Einsätze der Woche, Doppelbesetzung für beide Kräfte.
- Es bleibt die Tabellenansicht `/utilization/two-weeks` mit erbrachten Stunden, dem Hinweis „ungleich verteilt“, Sortierung und Export. Sie ist die Auswertung, die Tafel ist das Werkzeug zum Planen.
- Der Umschalter in der Auslastung bekommt drei Teile: „Monat | Zwei Wochen | Planungstafel“.
- Der Hinweis „ungleich verteilt“ (Unterschied der geplanten Stunden über 2,0) erscheint auch in der Tafelzeile, aus derselben Funktion.

**`bedarf-einsaetze`** (Spec gemergt in #633, Bau steht aus). Die Karten sind die Zeilen des offenen Bedarfs je Bedarfseinsatz (`GET /care-demand/open`) mit `slotId`, Bezeichnung, Zeit, Stammkraft und „n Serien ohne Einsatz“. Angelegt wird über `POST /clients/{id}/care-demand/series` mit `slotId`. Die Serie trägt dann `care_slot_id`. Die Zuordnungsregeln für Serien und die Vorauswahl der Stammkraft gelten unverändert.

**`vertretungsvorschlag`**. Die Vertretung behält ihre Reihenfolge aus `rankSuggestions` (`suggestion_ranking.go`). Die Tafel nutzt daraus nur die Texte „bevorzugt“ und „war 5-mal bei diesem Kunden“ und ordnet ihre Zellen nicht nach Eignung; siehe „Angaben je Zelle“.

## Datenmodell (Migration 086)

`086_employee_availability.sql`:

```sql
ALTER TABLE employees
  ADD COLUMN unavailable_weekdays smallint[] NOT NULL DEFAULT '{}'
    CHECK (unavailable_weekdays <@ ARRAY[1,2,3,4,5,6,7]::smallint[]),
  ADD COLUMN planning_note text NOT NULL DEFAULT ''
    CHECK (length(planning_note) <= 80),
  ADD COLUMN max_weekly_hours numeric(5,2)
    CHECK (max_weekly_hours IS NULL OR max_weekly_hours > 0);
```

- Wochentage zählen 1 = Montag bis 7 = Sonntag, wie `care_weekdays`.
- Höchststunden sind optional. Die API lehnt Höchststunden unter den Wochenstunden ab: „Höchststunden dürfen nicht unter den Wochenstunden liegen“.
- Die neuen Spalten laufen über die Änderungsverfolgung der Mitarbeitenden (`aenderungsprotokoll`) und gehören zur Datenauskunft der Kraft.
- 087 bleibt frei.

## Rechnung je Zeile

Die Zeile folgt Matthias' Spalten B, S und C:

- **Soll** (Zeilenkopf): die Wochenstundenzahl der Kraft (`weekly_hours`), ungekürzt wie Spalte B.
- **Ist** (je Woche A und B): Stunden der nicht abgesagten Einsätze der Kraft in dieser Woche, Samstag und Sonntag eingeschlossen, auch wenn der Schalter aus ist. Das ist dieselbe Zahl, die `zwei-wochen-planer` „geplant“ nennt. Die Tafel heißt sie „Ist“ wie Matthias' Spalte S. Die erbrachten Stunden zeigt weiter die Ansicht „Zwei Wochen“.
- **Plus/Minus** (Zeilenkopf): (Ist A + Ist B) − 2 × Soll, mit Vorzeichen und einer Nachkommastelle („−2,5 Std.“, „+1,0 Std.“, „0,0 Std.“). Gefärbt als Ampel: grün von −1,0 bis +1,0, gelb darüber, rot darunter. Je Woche gibt es keinen eigenen Plus/Minus-Wert.
- **Abwesenheit** kürzt das Soll der Tafel nicht. Die Tafel ist der wiederkehrende Plan wie Matthias' Reiter; ein Urlaub zeigt sich als schraffierter Tag. Das anteilig gekürzte Soll steht weiter in der Ansicht „Zwei Wochen“.
- **Höchststunden:** Liegt das Ist einer Woche über den Höchststunden, zeigt die Woche den Hinweis „über Höchststunden“.
- **Stunden bis Soll** je Zelle: Soll minus Ist der Woche dieser Zelle.
- Nach jedem Anlegen oder Verschieben liefert die API die geänderten Zeilen und die Karten neu. Die App ersetzt sie, ohne die Tafel neu zu laden.

## Zellen und Tour

- Eine Zelle ist Kraft × Woche × Wochentag. Sie zeigt die Einsätze dieses Tages nach Beginn: Kunde, Dauer in Stunden, Zeit („Helga Schneider · 2,0 · 10:15–12:15“).
- Gezeigt werden Einsätze aus Serien und Einzeleinsätze, keine abgesagten. 14-tägige Einträge tragen `StatusChip.fortnightly`, Doppelbesetzungen `StatusChip.doubleStaffed`.
- Tage mit genehmigter Abwesenheit, vor dem Eintritt, nach dem Austritt und Wochentage aus `unavailable_weekdays` sind schraffiert. Die Tafel zeigt „abwesend“ ohne Grund und „nicht verfügbar“; den Grund einer Abwesenheit nennt sie nicht.
- Die Tour eines Tages beginnt und endet am Wohnort oder am Büro, je nachdem, was näher am ersten bzw. letzten Kunden liegt. So rechnet auch `travel.PlanDay`.

## API

Alle Routen gelten nur im eigenen Mandanten.

`GET /utilization/board?week=JJJJ-MM-TT&team=…&location=…&employmentType=…` mit `dienstplan.lesen`:

```json
{
  "weekA": {"start": "2027-01-04", "isoWeek": 1},
  "weekB": {"start": "2027-01-11", "isoWeek": 2},
  "rows": [{
    "employeeId": "…", "name": "Petra …", "team": "Team A", "editable": true,
    "weeklyHours": 20, "maxWeeklyHours": null,
    "unavailableWeekdays": [5], "planningNote": "ganzer Tag",
    "a": {"istHours": 18, "overMax": false},
    "b": {"istHours": 16, "overMax": false},
    "plusMinus": -6, "uneven": false,
    "days": {"a": [{"weekday": 1, "blocked": null,
                    "visits": [{"assignmentId": "…", "visitId": null, "clientId": "…",
                                "clientName": "…", "start": "08:00", "end": "10:00",
                                "hours": 2, "intervalWeeks": 2, "pairedWith": null}]}],
             "b": […]}
  }],
  "demand": [{"slotId": "…", "clientId": "…", "clientName": "…", "slotLabel": "vormittags",
              "rhythm": "wöchentlich 1x", "minutes": 120, "timeFrom": "10:00", "timeTo": "13:00",
              "employeeId": null, "employeeName": null, "city": "Neuss",
              "coverage": "0 von 1 Besuchen", "draggable": true, "unassignedSeries": 0}],
  "hiddenWeekendVisits": 0
}
```

- `days` enthält immer sieben Tage. Ob die App Samstag und Sonntag zeigt, entscheidet nur der Schalter.
- `editable` ist falsch, wenn die Kraft nicht im Team einer Teamleitung ist.
- `demand` sind die offenen Bedarfseinsätze für Woche A aus `careCoverage`, gefiltert wie der offene Bedarf. `draggable` gilt für den Rhythmus „wöchentlich“ und „14-tägig“.
- Für 30 Kräfte genügen eine Abfrage der Serien und eine der Einzeleinsätze für 14 Tage. Pro Zelle gibt es keine eigene Abfrage.

`POST /utilization/board/suggestions` mit `dienstplan.bearbeiten`, Body `{"slotId": "…", "week": "JJJJ-MM-TT", "start": "10:00"?}`. Ist `start` gesetzt, rechnet die Route nur diese Uhrzeit. So prüft die App eine Zelle beim Ziehen mit einer anderen Uhrzeit nach. Die Antwort enthält eine Zelle je Kraft, Woche und Werktag, geordnet nach Name der Kraft, Woche und Tag. Gesperrte Zellen haben `fits: false` und nennen den Grund in `conflicts`. Der Name der Route bleibt:

```json
{
  "cells": [
    {
      "employeeId": "…",
      "week": "a",
      "weekday": 2,
      "start": "10:15",
      "end": "12:15",
      "fits": true,
      "detourKm": 4.0,
      "detourMinutes": 8,
      "distanceSource": "routing",
      "remainingHours": 3,
      "conflicts": [],
      "warnings": [],
      "reasons": ["Stammkraft", "passt 10:15–12:15", "+4 km Umweg", "3 Std. bis Soll"]
    }
  ]
}
```

Mit `cell: {employeeId, week, weekday}` und optional `intervalWeeks` bewertet die Route nur die Zelle, auf die die Karte gelegt wird, wie ein Ablegen sie bewertet: Ein ausgeschlossener Kunde oder ein nicht verfügbarer Wochentag sperren die Zelle dann nicht, sondern werden zur Warnung, und bei wöchentlichem Rhythmus gilt die Prüfung auch für die andere Woche des Paars (Abwesenheit, Überschneidung). Die Antwort enthält dann genau diese Zelle. So zeigt die Bestätigungsleiste Konflikte und Warnungen, bevor `POST …/series` etwas anlegt.

Anlegen über `POST /clients/{id}/care-demand/series` mit `slotId`, `employeeId`, `weekdays: [n]`, `startTime`, `validFrom`, `anchorWeek` und dem neuen optionalen Feld `intervalWeeks` (1 oder 2). Es ist nur bei wöchentlichem oder 14-tägigem Bedarf erlaubt und sonst ein 422. Fehlt es, gilt der Rhythmus des Bedarfseinsatzes wie heute. Die Antwort enthält zusätzlich `board: {rows, demand}` für die betroffene Kraft, wenn der Aufruf `?board=JJJJ-MM-TT` trägt.

Verschieben über `POST /assignments/{id}/split` mit `from`, `employeeId`, `weekday`, `startTime`, `endTime`, `anchorWeek`. Beginnt die Serie erst am gewählten Tag oder später und hat keine vergangenen Einsätze, ändert die App sie über `PUT /assignments/{id}`. Die Meldungen von `split` bleiben, wie sie sind; ein Datum vor heute lehnt die Route schon heute ab („Das Datum muss … nicht in der Vergangenheit liegen.“, `messages.go`). Auch hier liefert `?board=` die geänderten Zeilen.

## Konfliktprüfung beim Ziehen

Sie nutzt `validateAssignment` und `carerConflicts` unverändert. Die Route `suggestions` liefert die Ergebnisse je Zelle, damit die App schon beim Überfahren zeigen kann, was geht.

| Prüfung                                                          | Wirkung                                                                   |
| ---------------------------------------------------------------- | ------------------------------------------------------------------------- |
| Überschneidung mit einem Einsatz der Kraft, Fahrweg eingerechnet | Konflikt, Ablegen gesperrt                                                |
| Austritt vor oder während der Serie                              | Konflikt                                                                  |
| Kunde nicht aktiv, Serie außerhalb der Kundenzeit                | Konflikt                                                                  |
| Kraft beim Kunden ausgeschlossen                                 | Zelle gesperrt; beim Ablegen Warnung „Der Kunde möchte diese Betreuungskraft nicht“ |
| Wochentag nicht verfügbar                                        | Zelle gesperrt; beim Ablegen Warnung „Petra ist freitags nicht verfügbar“ |
| Genehmigte Abwesenheit an einem Tag der ersten acht Wochen       | Warnung mit Zeitraum                                                      |
| Befristung endet (A23)                                           | Warnung „Die Befristung von … endet am …“                                 |
| Wochen- oder Höchststunden überschritten                         | Warnung, Zelle bleibt möglich                                             |
| Fehlende Qualifikation (`missingQualifications`)                 | Warnung, Zelle bleibt möglich                                             |

Ausschluss und fehlende Verfügbarkeit sperren die Zelle beim Aufnehmen der Karte: Sie ist grau und nennt den Grund. Wer die Karte trotzdem bewusst dort ablegt, bekommt die Warnung und kann „Trotzdem anlegen“.

Ein Konflikt sperrt das Ablegen. Eine Warnung zeigt die Bestätigungsleiste, und erst „Trotzdem anlegen“ legt an.

## Uhrzeit und Lücke

- Hat der Bedarfseinsatz einen festen Beginn, gilt dieser. Passt er nicht in die Tour, ist das ein Konflikt.
- Hat er ein Zeitfenster, nimmt Nahbar den frühesten Beginn im Fenster, zu dem der Einsatz samt Fahrweg vom vorigen und zum nächsten Besuch in die Tour passt. Der Beginn wird auf 5 Minuten aufgerundet.
- Ohne Zeit sucht Nahbar die erste solche Lücke zwischen 08:00 und 18:00. Das ist ein fester Planungstag, der einstellbar wird, sobald Matthias einen anderen braucht.
- Fahrzeit aus der Entfernung: Kilometer geteilt durch 30 km/h, auf volle 5 Minuten aufgerundet. Das ist eine Annahme, bis A24 zur Fahrzeit beantwortet ist. `travel` liefert heute nur Kilometer.
- Die Bestätigungsleiste zeigt den Beginn änderbar. Eine geänderte Zeit prüft `POST /utilization/board/suggestions` mit `start` neu.

## Angaben je Zelle

Geprüft werden die aktiven Kräfte der Tafel, Montag bis Freitag in beiden Wochen. Teamleitungen bekommen nur Kräfte ihres Teams. Es gibt keine Rangfolge, keine beste Zelle und keine Vorauswahl. Matthias hat das am 28. Dezember 2026 so entschieden: Die Teamleitung entscheidet, Nahbar liefert die Angaben.

- **Mögliche Zelle:** Alle möglichen Zellen haben dieselbe Hervorhebung. Jede nennt diese Angaben:
  1. Ob die Kraft den Kunden kennt: „Stammkraft“ oder „bevorzugt“, dazu „war 5-mal bei diesem Kunden“. Trifft nichts davon zu, steht dort „noch nie bei diesem Kunden“.
  2. Die Uhrzeit: „passt 10:15–12:15“.
  3. Den Umweg: „+4 km Umweg“, bei geschätzter Entfernung neben gerouteten „≈ +4 km Umweg“.
  4. Die freien Stunden: „3 Std. bis Soll“, über dem Soll „1,5 Std. über Soll“.
- **Warnungen** (Tabelle oben) ändern weder Hervorhebung noch Reihenfolge. Die Zelle zeigt ihre Zahl mit Tooltip, die Liste und die Bestätigungsleiste nennen den Text.
- **Gesperrte Zelle:** grau mit dem Grund als Text: „Der Kunde möchte diese Betreuungskraft nicht“, „Melanie ist freitags nicht verfügbar“, „kein freies Zeitfenster zwischen 10:00 und 13:00“, „… ist an diesem Tag nicht beschäftigt“ oder „Der Tag liegt in der Vergangenheit“.
- **Reihenfolge:** alphabetisch nach dem angezeigten Namen der Kraft, dann Woche A vor B und Montag bis Freitag. Umlaute zählen wie ihr Grundbuchstabe. Sie gilt für die Antwort und den Listenmodus.
- **Umweg:** d(vorher, neu) + d(neu, nachher) − d(vorher, nachher). Vorher und nachher sind die Nachbarn in der Tour, am Tagesanfang und -ende der Wohnort.
- **Fehlende Position:** Fehlt die Position von Kunde oder Wohnort (`Point.Valid` ist falsch), steht „Weg unbekannt“.

**Laufzeit.** 30 Kräfte × 10 Tage sind 300 Zellen mit je höchstens drei Entfernungen. Nahbar rechnet alle Zellen mit Luftlinie mal Umwegfaktor (`travel.Calculator` ohne Router), das braucht keinen Netzaufruf. Ist `OSRM_URL` gesetzt, fragt Nahbar danach die Strecken aller möglichen Zellen bei OSRM ab: jede Strecke einmal, höchstens 32 gleichzeitig und mit einem Gesamtbudget von 600 ms. Früher galt das nur für die besten zehn Zellen; ohne Rangfolge gibt es diese Auswahl nicht mehr. Was in dieser Zeit nicht zurückkommt, bleibt geschätzt („≈“). Ziel: Antwort unter 1 s bei 30 Kräften mit je drei Einsätzen an zehn Tagen.

## App

- **Route** `/utilization/board?week=JJJJ-MM-TT` (echte Route, `docs/oberflaeche.md`). Sie ist in `access.dart` an `dienstplan.lesen` gebunden. Ziehen gibt es nur mit `dienstplan.bearbeiten`.
- **Neue gemeinsame Komponenten**, ins Inventar von `ui-components` aufzunehmen:
  - `PlanningBoard` (`planning_board.dart`): Namensspalte fest, Wochenblöcke A und B mit Tageszellen, Zeilenkopf mit Soll und Plus/Minus, je Woche das Ist.
  - `DemandCard`: eine Bedarfskarte, ziehbar oder mit „Einplanen“.
  - `SuggestionPanel` listet im Listenmodus die möglichen Zellen, je mit `SuggestionDetails`. `WeekStepper` blättert um ein Wochenpaar, `FilterDropdown` und `FilterSearchSelect` filtern nach Team, Standort und Beschäftigungsart.
  - Plus/Minus und „über Höchststunden“ nutzen Farben aus `theme.dart`.
- **Wochenende:** Der Schalter „Wochenende anzeigen“ steht im `PageHeader` und ist aus. Ist er aus und es gibt Wochenendbesuche, zeigt die Tafel „n Besuche am Wochenende ausgeblendet“. Die App darf den Schalter je Gerät merken (`SharedPreferences`), muss es aber nicht. Die Stunden zählen unabhängig davon.
- **Bedarfsliste:** links, eigene Scrollfläche, sortiert nach Kunde. Sie hat einen Suchfilter, „nur mit Stammkraft“ und den Rhythmus als Filter. Nicht ziehbare Karten zeigen „Einplanen“, das die bestehende Planungsseite des Bedarfseinsatzes öffnet.
- **Ziehen:** Beim Aufnehmen einer Karte lädt die App die Angaben je Zelle; bis sie da sind, zeigt `SoftProgress.loading` einen Ladebalken. Beim Ablegen erscheint eine Bestätigungsleiste unter der Tafel, kein modaler Dialog. Sie zeigt Kraft, Tag, Beginn (änderbar, `TimeField`) und den Rhythmus („nur Woche A, 14-tägig“ oder „Woche A+B, wöchentlich“). Vorgewählt ist der Rhythmus des Bedarfs. Dazu kommen das erste Datum (der Tag in der Woche, frühestens heute) und Warnungen sowie „Anlegen“ bzw. „Trotzdem anlegen“. Danach bietet `showNotice` „Rückgängig“ an; das löscht die angelegte Serie, solange sie keinen abgeschlossenen Einsatz hat.
- **Bedienung ohne Ziehen:** Tippen auf eine Karte wählt sie aus und hebt die möglichen Zellen hervor. Tippen auf eine Zelle öffnet die Bestätigungsleiste. Mit der Tastatur geht es genauso (Enter wählt, Tab wandert durch die Zellen).
- **Verschieben:** Ein Eintrag einer Serie lässt sich ziehen, wenn die Kraft `editable` ist. Die Bestätigungsleiste fragt „Ab wann?“. Vorgewählt ist der erste Termin der Serie ab heute. Einzeleinsätze sind nicht ziehbar; Tippen öffnet sie im Dienstplan.
- **Breite:** Die Tafel braucht mindestens 1280 px. Darunter zeigt die Seite den Listenmodus. Der Breakpoint kommt aus `theme.dart`; fehlt dort ein Wert für 1280 px, wird er dort ergänzt.
- **Listenmodus:** Oben steht ein Umschalter „Woche A | Woche B“, darunter zwei Reiter „Kräfte“ und „Offener Bedarf“. „Kräfte“ ist eine `MobileCard` je Kraft mit Soll, Ist der gewählten Woche, Plus/Minus und den Touren der fünf (sieben) Tage als Text. „Offener Bedarf“ zeigt die `DemandCard`s mit „Einplanen“. Das öffnet die Liste aller möglichen Zellen („Petra · Di A · 10:15–12:15 · +4 km · 3 Std. bis Soll“), alphabetisch nach Kraft und dann nach Tag, ohne Nummern; ein Tipp führt zur Bestätigung. Ziehen gibt es im Listenmodus nicht.
- **Export:** `ExportButton` im `PageHeader` erzeugt eine CSV wie die Tafel: je Kraft Soll, Ist A, Ist B und Plus/Minus, dann je Tag die Tour als Text. Der Export folgt Filter und Wochenende-Schalter.

## Berechtigungen

- Matthias (Geschäftsführung) und das Büro sehen die Tafel und planen alle Kräfte.
- Nicole (Teamleitung) sieht nach `teamuebergreifende-einsicht` auch andere Teams. Ziehen kann sie nur in Zeilen ihres Teams, und die Angaben je Zelle nennen nur ihr Team. Die API antwortet für fremde Kräfte mit 403 wie heute bei Serien.
- Petra (Betreuungskraft) hat kein `dienstplan.lesen`. Die Route fehlt in ihrer Navigation, und die API antwortet mit 403.
- Verfügbarkeit, Planungshinweis und Höchststunden ändert, wer Mitarbeitende bearbeiten darf.

## Datenschutz

- Neu gespeichert werden nur Verfügbarkeit, Planungshinweis und Höchststunden der Kraft. Sie werden mit der Kraft aufbewahrt und gelöscht und stehen in ihrer Datenauskunft.
- Für Wege nutzt Nahbar die vorhandenen Positionen von Kunden, Wohnort und Büro. Es entstehen keine neuen Standortdaten. Angaben je Zelle und Umwege werden nicht gespeichert.
- An OSRM gehen nur Koordinatenpaare, keine Namen, und nur, wenn der Betreiber `OSRM_URL` setzt.
- Die Tafel nennt keine Abwesenheitsgründe, nur „abwesend“.
- Rechnungsdaten sind nicht betroffen.

## Deployment

- Migration 086 läuft beim Start der API.
- Keine neue Umgebungsvariable. `OSRM_URL` und `ROUTE_DETOUR_FACTOR` wirken wie bisher; ohne `OSRM_URL` sind alle Umwege geschätzt.
- Der Hive-Compose-Stack bleibt unverändert.

## Tests

- **Journey-Test** `TestJourneyAuslastungsplanung` in `apps/api/internal/e2etest/journey_auslastungsplanung_test.go`:
  1. Nicole (team@) öffnet die Tafel für KW 1/2 2027 und sieht die Karte „Helga Schneider, vormittags“.
  2. Sie lädt die Angaben je Zelle und wählt eine mögliche Zelle einer Kraft ihres Teams.
  3. Sie legt die Serie für Woche A+B dort an.
  4. Danach hat Petra die Serie, die Karte fehlt im offenen Bedarf, Petras Ist ist in A und B um 2,0 gestiegen und ihr Plus/Minus um 4,0.
- **UI-Journey** in `apps/app/integration_test/auslastungsplanung_test.dart`: dieselbe Geschichte mit echtem Ziehen der Karte in die hervorgehobene Zelle. Anfangs `pending`.
- **Story-Tests** in `apps/api/internal/e2etest/story_auslastungsplanung_test.go`, anfangs `pending`.
- **Lasttest** `TestBoardSuggestionsUnderOneSecond`: 30 Kräfte mit je drei Einsätzen an zehn Tagen. Ein Router-Stub antwortet nach 50 ms; die Antwort muss unter 1 s kommen.
