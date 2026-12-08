# Design: Betreuungsbedarf

## Datenmodell

### Bedarf als Spalten am Kunden

Ein Kunde hat höchstens einen Bedarf, und der Bedarf hat keine eigene Geschichte außer dem Änderungsverlauf. Deshalb liegt er als drei Spalten an `clients`, nicht in einer eigenen Tabelle:

```sql
ALTER TABLE clients
  ADD COLUMN care_visits         SMALLINT CHECK (care_visits BETWEEN 1 AND 7),
  ADD COLUMN care_interval_weeks SMALLINT CHECK (care_interval_weeks IN (1, 2)),
  ADD COLUMN care_minutes        SMALLINT CHECK (care_minutes BETWEEN 15 AND 600),
  ADD CONSTRAINT clients_care_rhythm_check CHECK (
    (care_visits IS NULL) = (care_interval_weeks IS NULL)
    AND (care_interval_weeks IS DISTINCT FROM 2 OR care_visits = 1));
```

- Der Rhythmus ist das Paar aus `care_visits` und `care_interval_weeks`: „wöchentlich 2x“ ist (2, 1), „14-tägig“ ist (1, 2). Das Paar statt eines Enums erspart eine Migration, wenn „wöchentlich 3x“ kommt, und die Deckungsrechnung braucht ohnehin Zahlen.
- `NULL` heißt „nicht erfasst“. Eine Dauer ohne Rhythmus ist erlaubt.
- Der Änderungsverlauf (`track_entity('clients', …)`) erfasst die neuen Spalten ohne Zutun.
- Eine eigene Tabelle lohnt erst bei mehreren Bedarfen je Kunde, etwa je Leistungsart. Das ist ein Nicht-Ziel.

### Rhythmus der Serie

```sql
ALTER TABLE assignments
  ADD COLUMN interval_weeks SMALLINT NOT NULL DEFAULT 1 CHECK (interval_weeks IN (1, 2)),
  ADD COLUMN anchor_week    DATE,
  ADD CONSTRAINT assignments_anchor_check CHECK (
    (interval_weeks = 1 AND anchor_week IS NULL)
    OR (interval_weeks = 2 AND anchor_week IS NOT NULL AND EXTRACT(ISODOW FROM anchor_week) = 1));
```

- `anchor_week` ist der Montag der Startwoche. Eine Serie läuft in Woche `w` (Montag), wenn `((w - anchor_week) / 7) % 2 = 0`. Der Rest wird mit `mod`, nicht mit `%` auf negativen Zahlen gebildet, damit auch Wochen vor dem Anker richtig zählen.
- Die Startwoche hängt bewusst nicht an `valid_from`. Das Teilen einer Serie ab einem Datum (`/assignments/{id}/split`) setzt ein neues `valid_from`, muss aber die Wochen behalten; der Anker wird deshalb kopiert.
- Fehlt beim Anlegen die Startwoche, setzt die API `mondayOf(valid_from)`.
- `DEFAULT 1` macht alle bestehenden Serien wöchentlich, ohne Daten zu verändern.

Eine Hilfsfunktion in Go (`seriesRunsIn(week, interval, anchor)`) und ein SQL-Ausdruck (`seriesRunsSQL`) sind die einzigen Stellen, die die Parität rechnen. Alle Stellen unten rufen sie auf.

## Migration

Eine Migration mit der nächsten freien Nummer auf `main` (Stand heute `060`): beide `ALTER TABLE` oben, sonst nichts. Sie ist additiv und hat Standardwerte; ein Rollback des Images auf den Stand vor der Änderung läuft weiter, weil alte Abfragen die neuen Spalten ignorieren. Ein altes Image würde 14-tägige Serien aber wöchentlich erzeugen; deshalb erst deployen, dann 14-tägige Serien anlegen. Keine Datenmigration.

## Stellen, die den Serienrhythmus kennen müssen

| Stelle                                                  | Änderung                                                                              |
| ------------------------------------------------------- | ------------------------------------------------------------------------------------- |
| `ensureVisits` (`handlers_schedule.go`)                 | Tag überspringen, wenn die Woche nicht läuft                                          |
| Wochenansicht `schedule` (`handlers_schedule.go`)       | Serie ohne Besuch in einer freien Woche nicht liefern; ein verschobener Besuch bleibt |
| `validateAssignment`: Überschneidung                    | nur Serien gleicher Parität oder wöchentliche zählen                                  |
| `absenceInSeries`                                       | nur Tage in laufenden Wochen prüfen                                                   |
| `seriesWeekHoursSQL` (`schedule_conflicts.go`)          | 14-tägige Serie nur in laufender Woche zählen; geprüft wird die erste laufende Woche  |
| `splitAssignment`, `updateAssignment`                   | `interval_weeks` und `anchor_week` lesen, kopieren und überschreiben können           |
| `Assignment`, `assignmentRequest`, `ScheduleAssignment` | Felder `intervalWeeks` und `anchorWeek`                                               |
| Datenauskunft (`handlers_personal_data.go`)             | neue Spalten mit ausgeben                                                             |

Veröffentlichung, Absagen, Vertretung und Kundenabwesenheiten arbeiten auf einzelnen Besuchen und bleiben unverändert. Sie sehen 14-tägige Serien nur über die Besuche, die `ensureVisits` erzeugt. Der Assistent (`tools.go`) legt weiter wöchentliche Serien an.

## API

Alle Antworten folgen den bestehenden Konventionen (camelCase, deutsche Fehlermeldungen, `warnings` neben gespeicherten Serien).

- **Kunde:** `GET /clients/{id}` und `GET /clients` liefern `careDemand: {visits, intervalWeeks, minutes} | null`; fehlende Teile sind `null`. `POST/PUT /clients` nehmen dasselbe Objekt an (`klienten.bearbeiten`).
- **Bedarf allein:** `PUT /clients/{id}/care-demand` mit demselben Objekt, erlaubt mit `klienten.bearbeiten` oder `dienstplan.bearbeiten`. Die Route liegt im Modul `einsatzplanung` wie die Kundenabwesenheiten. Sie gibt Nicole genau dieses Recht, ohne ihr die übrigen Kundendaten zu öffnen. Der Router prüft heute ein Recht je Route; die Route bekommt deshalb `dienstplan.bearbeiten`, und der Handler lässt zusätzlich `klienten.bearbeiten` zu. Die zweite Prüfung entfällt, wenn der Router „eines von“ kann.
- **Serie:** `POST/PUT /assignments` nehmen `intervalWeeks` (Standard 1) und `anchorWeek` (`YYYY-MM-DD`, ein Montag; Standard: Montag von `validFrom`) an; `split` übernimmt beide, wenn sie fehlen.
- **Offener Bedarf:** `GET /care-demand/open?week=YYYY-MM-DD` (`dienstplan.lesen`) liefert je offenem Kunden `clientId`, `clientName`, `visits`, `intervalWeeks`, `minutes`, `neededVisitsPerWeek`, `plannedVisitsPerWeek`, `neededMinutesPerWeek` (`null` ohne Dauer) und `plannedMinutesPerWeek`. Bruchteile kommen als Zahl mit einer Nachkommastelle; die App formatiert sie deutsch.
- **Vorschläge:** `GET /clients/{id}/care-demand/candidates?weekdays=1,4&start=10:00&end=11:30&validFrom=…&anchorWeek=…` (`dienstplan.bearbeiten`) liefert dieselbe Form wie `substitute-suggestions` (`items` mit `reasons` und `warnings`, `hint`). Die Rangfolge (bevorzugt, bekannt, Rest; Ausschluss nie) wird aus `substituteSuggestions` in eine gemeinsame Funktion gezogen. Statt der Besuchsprüfung prüft sie je Kandidat und Wochentag `validateAssignment` und lässt Kandidaten mit hartem Konflikt weg.
- **Einplanen:** `POST /clients/{id}/care-demand/series` (`dienstplan.bearbeiten`) mit `employeeId`, `serviceTypeId`, `weekdays`, `startTime`, `endTime` (nur ohne Dauer), `validFrom` und `anchorWeek` (nur 14-tägig). Der Handler prüft die Zahl der Wochentage gegen die fehlenden Besuche, ruft je Wochentag `validateAssignment` und legt alle Serien in einer Transaktion an. Er antwortet mit `201` und den Serien samt Warnungen, oder mit `409` und allen Konflikten je Wochentag. Die Teamprüfung ist dieselbe wie bei `POST /assignments`.

## Deckung berechnen

Für die gewählte Woche `w` (Montag) und jeden Kunden mit `status='active'`, Rhythmus und Vertragszeitraum, der `w` berührt:

```text
needVisits   = care_visits / care_interval_weeks
needMinutes  = needVisits * care_minutes                      (NULL ohne Dauer)
planVisits   = Σ 1 / a.interval_weeks                         über aktive Serien des Kunden,
planMinutes  = Σ (a.end_time - a.start_time) / a.interval_weeks   die w berühren
offen        = planVisits < needVisits OR planMinutes < needMinutes
```

- Die Umrechnung auf eine Woche macht wöchentliche und 14-tägige Serien vergleichbar. Zwei 14-tägige Serien in wechselnden Wochen decken einen wöchentlichen Bedarf.
- Eine 14-tägige Serie zählt in jeder Woche halb, auch in der freien. Sonst wäre ein 14-täglicher Kunde in jeder zweiten Woche „offen“.
- Eine Abfrage mit `GROUP BY client` über `clients LEFT JOIN assignments` reicht. Bei 5.000 Kunden ist das ohne neuen Index schnell genug, weil `assignments` nach Mandant und Kunde gefiltert wird. Der Vergleich läuft in Minuten als ganze Zahlen mal Rhythmuswochen, damit keine Gleitkommarundung einen gedeckten Kunden offen macht.
- Einzelbesuche, Absagen und Abwesenheiten zählen nicht. Der Bedarf ist ein Planungsziel, kein Ist.

## Oberfläche

Nach dem Skill `ui-components`:

- **Kundenseite** (`/clients/:id`): eine Zeile „Betreuungsbedarf“ als `InfoRow` in der bestehenden `SectionCard` mit den Stammdaten, etwa „wöchentlich 2x, je 90 Minuten“ oder „Kein Betreuungsbedarf erfasst“. Die Aktion „Bearbeiten“ öffnet einen kurzen Dialog mit dem Rhythmus als Dropdown („kein Rhythmus“, „wöchentlich“, „14-tägig“), bei wöchentlich einem Zahlfeld „Besuche je Woche“ (1–7) und der Dauer als Zahlfeld in Minuten. Ein Dialog passt, weil das eine kurze, fokussierte Entscheidung ist. Der Kundendialog für neue Kunden bekommt dieselben zwei Felder.
- **Seriendialog** im Dienstplan: Rhythmus als Dropdown „wöchentlich“/„14-tägig“; bei 14-tägig ein `DateField` für die Startwoche, das nur Montage zulässt. Die Serie zeigt im Dienstplan den Zusatz „alle 14 Tage“ als `StatusChip`.
- **Offener Bedarf**: eine eigene Seite mit echter Route `/schedule/open-demand`, erreichbar aus der Planung über eine Aktion im `PageHeader` und mit einem `KpiCard` „Offener Bedarf: n Kunden“ über dem Dienstplan. Die Liste ist eine `NahbarTable` mit den Spalten Kunde, Ort, Rhythmus, Dauer, Besuche (geplant/benötigt), Minuten (geplant/benötigt) und Fehlend. Sie ist sortierbar, hat eine Summenzeile mit den fehlenden Minuten, einen Spaltenfilter für Ort und Rhythmus, Export und der Wochenwahl, die der Dienstplan schon hat; sie wird dazu ein gemeinsames Widget in `filter_bar.dart` neben `MonthStepper` und ins Inventar des Skills aufgenommen. `EmptyState`: „Alle Kunden mit Bedarf sind eingeplant.“
- **Einplanen**: eine eigene Seite `/schedule/open-demand/:clientId`, weil die Auswahl mehrere Schritte hat (Wochentage, Beginn, Datum, dann Vorschläge). Wochentage als `StatusChip.filter`, `TimeField` für den Beginn, das Ende nur zur Anzeige, `DateField` für das erste Datum und die Startwoche. Die Betreuungskraft wählt Nicole per `SearchSelect<T>` mit den Vorschlägen oben und den Gründen als Untertitel. Konflikte und Warnungen erscheinen per `WarningNotice` und `showNotice`.

## Datenschutz und Aufbewahrung

Rhythmus und Dauer sind Planungsdaten. Die Datenauskunft gibt sie mit aus, und die Löschung eines Kunden (`erasure.go`) setzt die drei Spalten auf `NULL`. Standort- und Rechnungsdaten berührt die Änderung nicht. Rechnungen entstehen weiter aus den Besuchen, nicht aus dem Bedarf.

## Deployment

Eine additive Migration, kein neuer Dienst, keine neue Umgebungsvariable, keine Änderung am Hive-Compose-Stack. Die Migration läuft beim Start der API wie bisher.

## Risiken

- **Parität an vielen Stellen:** Jede Stelle, die Serien je Woche liest, muss die freie Woche kennen. Gegenmittel sind die eine Go-Funktion und der eine SQL-Ausdruck, die Tabelle oben als Checkliste und ein Test je Stelle.
- **Wochen um den Jahreswechsel:** Die Parität rechnet mit Tagesdifferenzen zwischen Montagen, nicht mit ISO-Kalenderwochen. So entsteht kein Sprung in Jahren mit 53 Wochen.
- **Zeitzone:** Montage und Wochentage zählen wie bisher in `time.Local` und `zone.Name()`; die neuen Berechnungen dürfen keine Zone fest einbauen.
- **Unklare Texte im Import:** Neue Schreibweisen der Kundschaft führen zu Zeilenfehlern statt zu falschem Bedarf. Das ist gewollt; die Aliasliste wächst mit den Rückmeldungen.
- **Konflikt mit laufenden Import-PRs:** #446 und #449 ändern `import_fields.go` und den Import-E2E-Test. Die Import-Aufgabe beginnt erst nach deren Merge.
