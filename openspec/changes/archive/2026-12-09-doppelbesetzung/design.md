# Design: Doppelbesetzung

## Modell: zwei verbundene Serien und zwei Einsätze

Eine Doppelbesetzung besteht aus zwei Serien und je Termin aus zwei Einsätzen, eine Zeile je Kraft. Das Wort „Doppelbelegung“ in `vierzehntaegige-serien` meint dagegen eine Kraft mit zwei überlappenden Serien und bleibt davon getrennt.

Gründe für zwei Zeilen statt einer zweiten Kraft am Einsatz:

- `assignments.employee_id` und `visits.employee_id` sind `NOT NULL`, und rund 20 Abfragen verbinden Einsätze über `employee_id` mit Mitarbeitenden. Alles, was je Kraft läuft, funktioniert mit zwei Zeilen ohne Änderung:
  - Konfliktprüfung (`validateAssignment`, `visitMoveConflicts`);
  - Wochenstunden (`seriesWeekHoursSQL`, `visitWeekHoursSQL`);
  - Auslastung (`utilization.go`);
  - Fahrtenkette (`rebuildTripChain`, `travel.PlanDay`; eindeutiger Index `trips_visit_leg_idx (visit_id, leg)`);
  - Veröffentlichung, Benachrichtigungen, Austritt und Abwesenheiten;
  - Rechnung und Budget: zwei Zeilen ergeben die doppelte Zeit.
- Eine zweite Spalte am Einsatz bräche den Fahrtenindex, die Eigen-Reichweite der Feld-App und die Vertretung.

Was die Paare zusammenhält:

- Serien: Zwei Serien teilen `staffing_pair_id`.
- Einsätze: Die beiden Einsätze eines Termins teilen `staffing_pair_key`.

## Datenmodell

Migration `065_double_staffing.sql`. Die Nummer folgt auf 063 (`bedarf-leistungsart`) und 064 (`import-lohn-45b-befristung`). Ist sie beim Bau vergeben, nimmt der Build die nächste freie Nummer und passt diese Zeile an.

```sql
ALTER TABLE clients
  ADD COLUMN care_staff SMALLINT NOT NULL DEFAULT 1 CHECK (care_staff IN (1, 2));

ALTER TABLE assignments ADD COLUMN staffing_pair_id UUID;
CREATE INDEX assignments_staffing_pair_idx ON assignments (tenant_id, staffing_pair_id)
  WHERE staffing_pair_id IS NOT NULL;

ALTER TABLE visits ADD COLUMN staffing_pair_key UUID;
CREATE INDEX visits_staffing_pair_idx ON visits (tenant_id, staffing_pair_key)
  WHERE staffing_pair_key IS NOT NULL;
```

**`care_staff`**

- `1` ist die Vorgabe, `2` heißt „braucht 2 Kräfte“.
- Die Spalte gehört zum Bedarf wie `care_minutes`.
- `track_entity('clients', …)` erfasst sie ohne Zutun.

**`staffing_pair_id`**

- Höchstens zwei aktive Serien teilen einen Wert. Die API prüft das in der Transaktion: `SELECT … FROM assignments WHERE staffing_pair_id = $1 FOR UPDATE`.
- Eine Serie mit Paar-ID, aber ohne Partner, ist eine Doppelbesetzung mit fehlender zweiter Kraft.

**`staffing_pair_key`**

- Beide Einsätze eines Termins tragen denselben Schlüssel.
- `ensureVisits` berechnet ihn deterministisch: `md5(a.staffing_pair_id::text || ':' || series_day::text)::uuid`. So erhalten beide Serien, unabhängig voneinander erzeugt, denselben Schlüssel für denselben Tag.
- Fügt jemand einem einzelnen Einsatz eine zweite Kraft hinzu, erhält das Paar einen zufälligen Schlüssel (`gen_random_uuid()`).

**Löschen und Änderungsverlauf**

- `assert_history_erasable` (Migrationen 049–051) braucht keine neue Verzweigung, weil jede Zeile weiter genau eine Kraft hat.
- Die Datenauskunft nennt bei doppelbesetzten Einsätzen die andere Kraft nur mit Namen.

## API

**Bedarf**

- `CareDemand` bekommt `staff` (1 oder 2, Vorgabe 1).
- Es gilt in `GET/POST/PUT /clients` und in `PUT /clients/{id}/care-demand`.
- Ein anderer Wert ergibt 400.

**Serien**

`POST /assignments` nimmt optional `secondEmployeeId` an.

- Gleich `employeeId`: 400 „Bitte zwei verschiedene Betreuungskräfte wählen“.
- Der Handler prüft `allowTeam` für beide Kräfte und ruft `validateAssignment` je Kraft.
- In einer Transaktion legt er zwei Serien mit derselben neuen `staffing_pair_id` an.
- Antwort `201`: `{assignments: [a, b], warnings: {<employeeId>: […]}}`.
- Bei einem harten Konflikt antwortet er mit `409` und `conflicts` je Kraft.

`PUT /assignments/{id}` übernimmt gemeinsame Felder auf den Partner:

- Gemeinsame Felder: `clientId`, `serviceTypeId`, `weekday`, `startTime`, `endTime`, `intervalWeeks`, `anchorWeek`, `validFrom`, `validTo`, `active`, `notes`.
- `employeeId` ändert nur die eigene Serie und darf nicht der Partner sein.
- Konflikte werden für beide Kräfte geprüft, Teamrechte für beide Serien.
- `regenerableVisitsSQL` erzeugt die Einsätze beider Serien neu.

Teilen und Löschen:

- `POST /assignments/{id}/split` teilt beide Serien zum selben Datum. Die neuen Hälften erhalten eine neue gemeinsame `staffing_pair_id`.
- `DELETE /assignments/{id}` beendet nur diesen Platz. Der Partner behält seine `staffing_pair_id`, also „2. Kraft fehlt“.
- `POST /assignments/{id}/second-employee` mit `employeeId` füllt den fehlenden Platz: Der Handler legt eine Partnerserie mit den gemeinsamen Feldern ab `validFrom` an.
- `DELETE /assignments/{id}/staffing-pair` hebt die Doppelbesetzung auf: `staffing_pair_id = NULL`.

`Assignment` und `ScheduleAssignment` bekommen:

- `staffingPairId`;
- `partnerEmployeeId` und `partnerEmployeeName`, beide `null`, wenn der Platz fehlt;
- `partnerMissing`.

Die Wochenansicht liefert weiter eine Zeile je Serie. Beide Serien eines Paars erscheinen so in der Zeile ihrer Kraft.

**Einsätze**

`Visit` bekommt:

- `staffingPairKey`;
- `partner: {employeeId, firstName, lastName} | null`;
- `partnerMissing`.

Für Kundenzugänge (`clientVisit`) gibt es nur `partnerFirstName`, wie heute für die Kraft.

`POST /visits/{id}/second-employee` (`einsaetze.umplanen`) mit `employeeId`:

- Legt einen Partnereinsatz mit denselben Zeiten, Kunde, Leistung und Preis an.
- Setzt auf beiden einen neuen `staffing_pair_key`.
- `visitMoveConflicts` prüft die neue Kraft.

Verschieben, Vertreten und Absagen:

- **Verschieben** (`rescheduleVisit`) verlegt beide Zeilen mit demselben Schlüssel in einer Transaktion. Konflikte werden für beide Kräfte geprüft, beide Kräfte benachrichtigt.
- **Vertretung** (`substituteVisit`) ändert nur die eigene Zeile. `substituteSuggestions` schließt den Partner aus; die bestehende Überlappungsprüfung tut das schon.
- **Absage** (`cancelVisit`) mit dem Grund Kunde oder Büro sagt beide Zeilen ab und benachrichtigt beide Kräfte.
- **Ausfall einer Kraft:** Krankheit oder Urlaub bleibt Vertretung oder ein offener Platz, also keine Absage.

Kundenabwesenheiten setzen weiter jede Zeile einzeln aus; `carersOf` nennt beide Kräfte.

**Offener Bedarf**

Wie in `betreuungsbedarf` gerechnet, aber je Platzgruppe statt je Serie. Eine Gruppe ist eine Serie ohne Paar-ID oder alle aktiven Serien einer Paar-ID.

```text
slot  = Serie ohne Paar  → staff 1
        Paar mit 2 Serien → staff 2
        Paar mit 1 Serie  → staff 1, Kennzeichen „2. Kraft fehlt“
zählt = slot.staff >= client.care_staff
planVisits  = Σ 1 / interval_weeks             über zählende Slots
planMinutes = Σ Dauer / interval_weeks         über zählende Slots (einmal je Slot)
```

- `openDemandSQL` in `care_demand_open.go` gruppiert dafür zuerst nach `COALESCE(staffing_pair_id, id)`.
- Die Antwort bekommt `staff` und `incompletePairs` (Zahl der Slots mit fehlender zweiter Kraft).
- Die Demo-Kopie in `open_demand_model.dart` folgt.

**Bedarf einplanen**

- `POST /clients/{id}/care-demand/series` nimmt `secondEmployeeId` an. Es ist Pflicht, wenn `care_staff = 2`, sonst nicht erlaubt.
- Pro Wochentag entsteht ein Paar.
- `GET /clients/{id}/care-demand/candidates` nimmt `excludeEmployeeId` an. Damit entfällt die erste Kraft aus den Vorschlägen für die zweite.

## Abrechnung

**Rechnung**

- `planInvoice` (`handlers_invoice.go`) gruppiert zusätzlich nach `staffing_pair_key IS NOT NULL`.
- Die Paar-Position heißt `<Leistung>, 2 Kräfte`.
- Die Menge ist die Summe der abrechenbaren Minuten aller Zeilen. Jede Kraft wird mit ihrer eigenen Ist-Zeit gerundet (`billedMinutes`).
- Das ergibt die doppelte Zeit, ohne neue Preislogik.

**Budget**

`visitAmount` (`budget_account.go`) zählt je Zeile; der Verbrauch verdoppelt sich ohne Änderung. Ein Test hält das fest.

**Leistungsnachweis**

- `ProofVisit` (`pdf/proof.go`) bekommt `DoubleStaffed bool`.
- Die Zeile zeigt „Doppelbesetzung“ hinter der Kraft.
- `proofVisits` (`handlers_proof.go`) liest den Schlüssel.
- Die Summe bleibt die Summe aller Zeilen.

**Unterschrift**

- Je Zeile, wie bisher (`signVisitAsClient`).
- Der Monatsnachweis (`signCareProof`) deckt alle Zeilen.

**Fahrten**

Keine Änderung: `rebuildTripChain` läuft je Kraft und Tag, also hat jede Kraft ihre eigene Fahrt und ihr eigenes Kilometergeld. Ein Integrationstest hält das fest.

**Anfahrt beim Kunden**

Nicht Teil dieser Änderung; siehe Offene Fragen im Proposal.

## Oberfläche

Nach dem Skill `ui-components`:

**Bedarfsdialog** (`care_demand_dialog.dart`) und Kundenseite

- Eine Checkbox „braucht 2 Kräfte“.
- `careDemandLabel` hängt „, 2 Kräfte“ an.

**Seriendialog** im Dienstplan

- Ein zweites `SearchSelect<Employee>` „2. Kraft (optional)“; es schließt die erste Kraft aus.
- Ist am Kunden `care_staff = 2`, ist das Feld Pflicht.

**Dienstplan** (`schedule.dart`, `_DayCell`)

- Neue Chip-Varianten im Inventar: `StatusChip.doubleStaffed(partnerName)` mit „2 Kräfte · <Vorname>“ und `StatusChip.partnerMissing` mit „2. Kraft fehlt“ (Warnfarbe aus `theme.dart`).
- Beide kommen ins Inventar des Skills `ui-components`.
- Drag-and-drop einer Paarserie auf eine andere Kraft tauscht nur diesen Platz. Das Ziel darf nicht der Partner sein.

**Einsatzaktionen**

- „2. Kraft hinzufügen“ öffnet einen kurzen Dialog mit `SearchSelect<Employee>`. Das ist eine fokussierte Entscheidung, deshalb ein Dialog.

**Offener Bedarf** (`open_demand.dart`)

- Die Spalte „Kräfte“ (1 oder 2) bekommt einen `FilterDropdown`.
- Der Hinweis „2. Kraft fehlt“ steht in der Zeile.

**Planungsseite** (`care_demand_plan.dart`)

- Bei `care_staff = 2` gibt es zwei `SearchSelect` mit Vorschlägen („1. Kraft“, „2. Kraft“). Die zweite lädt die Vorschläge mit `excludeEmployeeId`.

**Feld-App** (`field.dart`)

- Die Karte im Reiter „Heute“, `_WeekVisitRow` und das Einsatzdetail zeigen „mit <Vor- und Nachname>“ als `InfoRow` bzw. Untertitel.
- Ist der Platz frei, zeigen sie „2. Kraft fehlt“.

**Modelle**

- `models.dart` und `api_mapping.dart` lesen `partner*`, `staffingPairId` und `staffingPairKey`.

## Datenschutz und Aufbewahrung

- Eine Kraft sieht am doppelbesetzten Einsatz Vor- und Nachnamen der Kollegin. Telefonnummer, Adresse und Status der Kollegin sieht sie nicht.
- Kunden sehen wie bisher nur Vornamen.
- Standortdaten bleiben je Kraft: Geotagging nur bei Check-in und Check-out der eigenen Zeile, Fahrten je Kraft.
- Rechnungsdaten: Die Position „2 Kräfte“ nennt keine Namen.
- Die Aufbewahrung von Rechnungen und Nachweisen ändert sich nicht.

## Deployment

- Eine additive Migration mit Standardwerten.
- Kein neuer Dienst, keine Umgebungsvariable, keine Änderung am Hive-Compose-Stack.
- Ein älteres Image ignoriert die Spalten. Paare würden dann als zwei unabhängige Serien behandelt. Deshalb erst deployen, dann Doppelbesetzungen anlegen.

## Risiken

- **Partner auseinanderlaufen lassen:** Jede Schreibstelle für Serien muss das Paar mitnehmen:
  - `updateAssignment`, `splitAssignment`, `deleteAssignment`;
  - `createCareSeries`, `endPlanningAtExit`;
  - Import, Assistent und MCP (die nur einzelne Serien kennen).
  Gegenmittel: eine Hilfsfunktion `pairOf(tx, assignmentID)` und ein Test je Stelle.
- **Austritt einer Kraft:** `endPlanningAtExit` beendet ihre Serie. Der Partner wird zu „2. Kraft fehlt“; das ist gewollt und erscheint im offenen Bedarf.
- **Deckung doppelt zählen:** Ohne die Gruppierung nach Paar zählt die heutige Abfrage zwei Besuche. Der Test „Doppelbesetzung zählt einmal“ fängt das.
- **Größe:** Das ist die größte der sechs Änderungen. Die Tasks teilen sie in sieben PRs.
