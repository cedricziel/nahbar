# Design

## Begriff

„Einsatz“ heißt in Nahbar schon der einzelne Besuch im Dienstplan. Die Specs sprechen deshalb vom **Bedarfseinsatz**. Die Oberfläche nennt ihn wie Matthias' bisheriges Programm „Einsatz“, und die vorgegebenen Bezeichnungen lauten „Einsatz 1“ bis „Einsatz 4“.

## Datenmodell (Migration 083)

`083_care_slots.sql`:

```sql
CREATE TABLE client_care_slots (
  id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id            uuid NOT NULL REFERENCES tenants(id),
  client_id            uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  position             smallint NOT NULL CHECK (position BETWEEN 1 AND 4),
  label                text NOT NULL CHECK (length(label) BETWEEN 1 AND 40),
  -- Rhythmus, Dauer, Kräfte und Leistung wie bisher an clients:
  care_pattern, care_visits, care_interval_weeks, care_weekdays, care_daily_kind,
  care_interval_days, care_month_ordinal, care_weekday, care_skip_holidays,
  care_minutes, care_staff, care_service_type_id,
  time_from            time,      -- Beginn oder Anfang des Zeitfensters
  time_to              time,      -- Ende des Zeitfensters; NULL = fester Beginn
  employee_id          uuid REFERENCES employees(id) ON DELETE SET NULL,  -- Stammkraft
  UNIQUE (client_id, position),
  CHECK (time_to IS NULL OR time_from < time_to)
);
CREATE UNIQUE INDEX ON client_care_slots (client_id, lower(label));
ALTER TABLE assignments ADD COLUMN care_slot_id uuid REFERENCES client_care_slots(id) ON DELETE SET NULL;
```

- Die Bedarfsspalten übernehmen Typen und Prüfungen der heutigen Spalten an `clients`.
- Die Bedarfsspalten an `clients` sind `care_pattern`, `care_visits`, `care_interval_weeks`, `care_weekdays`, `care_daily_kind`, `care_interval_days`, `care_month_ordinal`, `care_weekday`, `care_skip_holidays`, `care_minutes`, `care_staff` und `care_service_type_id`. `care_level`, `care_hints` und `care_record*` gehören nicht dazu und bleiben.
- Die Migration legt für jeden Kunden mit mindestens einem gesetzten Bedarfswert (`care_staff = 2` zählt, `care_staff = 1` allein nicht) eine Zeile mit `position = 1`, `label = 'Einsatz 1'` und denselben Werten an. Ein `DO`-Block vergleicht danach die Zahl der Kunden mit Bedarf mit der Zahl der neuen Zeilen. Weichen sie ab, bricht die Migration ab.
- Danach löscht die Migration die Bedarfsspalten an `clients`. Ein Rückweg führt über die tägliche Sicherung (`automatische-backups`).
- Bestehende Serien behalten `care_slot_id = NULL`. Bei Kunden mit einem Einsatz zählen sie trotzdem für ihn (siehe Zuordnungsregel).
- Die Leistungsart wandert in den Einsatz: Morgens Grundpflege und abends Hauswirtschaft sind dann zwei Einsätze mit eigener Leistung. Bei einem Einsatz ändert sich dadurch nichts.

## Zuordnung von Serien zu Einsätzen

Eine aktive Serie des Kunden in der gewählten Woche gehört zu **höchstens einem** Bedarfseinsatz. Nahbar prüft dafür der Reihe nach:

1. Die Serie trägt einen Einsatz (`care_slot_id`): Sie gehört zu ihm. Das gilt für jede Serie, die aus dem Einsatz eingeplant oder im Serien-Dialog zugeordnet wurde.
2. Der Kunde hat genau einen Einsatz: Die Serie gehört zu ihm. So rechnet jeder Bestandskunde wie vor der Umstellung.
3. Sonst passt die Serie zu einem Einsatz, wenn ihr Beginn genau dessen Beginn ist oder im Zeitfenster `[von, bis]` liegt, beide Grenzen eingeschlossen. Passt sie zu genau einem Einsatz, gehört sie zu ihm.
4. Andernfalls gehört sie zu keinem Einsatz. Sie zählt nirgends, und die Zeile des Kunden nennt „n Serien ohne Einsatz“.

Innerhalb eines Einsatzes rechnet Nahbar wie heute: Besuche und Minuten je Woche über `visitRate`, Doppelbesetzung als ein Besuch, eine Serie mit zu wenigen Kräften zählt nicht.

Warum so:

- **Der Rhythmus entscheidet nicht über die Zuordnung.** Er geht wie heute über die Umrechnung in die Deckung ein. Eine Werktagsserie für einen täglichen Einsatz zählt 5 von 7 Besuchen. Würde der Rhythmus die Zuordnung entscheiden, fiele sie ganz heraus, und der Einsatz stünde mit 0 von 7 da. Das wäre falsch.
- **Keine Toleranz um den Beginn.** Eine Regel wie „±30 Minuten“ ist willkürlich und überrascht bei 08:00 und 08:31. Wer Spielraum braucht, gibt ein Zeitfenster an. Wer genau sein will, ordnet die Serie im Serien-Dialog zu.
- **Mehrdeutig heißt keiner.** Zählte eine Serie für zwei Einsätze, wäre der Bedarf doppelt gedeckt. Der Hinweis „Serie ohne Einsatz“ führt Nicole zur Zuordnung im Serien-Dialog.
- **Die Verknüpfung schlägt die Uhrzeit.** Verschiebt Nicole eine eingeplante Serie auf 08:30, bleibt sie beim Einsatz „morgens“. So ist es auch im Planungsdialog des bisherigen Programms, in dem man den Einsatz an der Planung wählt.

## Validierung

- 1 bis 4 Einsätze je Kunde. Ein Kunde ohne Einsatz hat „Kein Betreuungsbedarf erfasst“.
- Die Bezeichnung ist 1 bis 40 Zeichen lang und je Kunde eindeutig, ohne Rücksicht auf Groß- und Kleinschreibung. Vorgegeben ist „Einsatz n“ mit der kleinsten freien Position n.
- Rhythmus, Dauer, Kräfte und Leistungsart prüft Nahbar je Einsatz mit denselben Regeln und Meldungen wie bisher.
- Die Zeit ist leer, ein Beginn oder ein Zeitfenster mit „von“ vor „bis“. Meldung: „Das Zeitfenster muss vor seinem Ende beginnen“.
- Die Stammkraft ist eine aktive Kraft des Mandanten und beim Kunden nicht ausgeschlossen. Meldung: „Diese Betreuungskraft kann nicht Stammkraft sein“. Scheidet eine Stammkraft später aus, bleibt sie am Einsatz stehen, mit dem Zusatz „ausgeschieden“, und die Planung wählt sie nicht vor.
- Ein fünfter Einsatz wird abgelehnt: „Ein Kunde hat höchstens vier Einsätze“.

## API

- `GET /clients/{id}` liefert `careSlots: [{id, position, label, timeFrom, timeTo, employeeId, employeeName, employeeActive, …Felder von CareDemand}]`, sortiert nach Position. `careDemand` bleibt als Einsatz 1 für ältere App-Stände und MCP-Werkzeuge erhalten.
- `POST /clients/{id}/care-demand/slots`, `PUT /clients/{id}/care-demand/slots/{slotId}` und `DELETE /clients/{id}/care-demand/slots/{slotId}` brauchen dieselben Rechte wie `PUT /clients/{id}/care-demand`: Kunden bearbeiten oder Dienstplan bearbeiten.
- `PUT /clients/{id}/care-demand` (flache Form) schreibt weiter Einsatz 1 und legt ihn bei Bedarf an. Hat der Kunde mehr als einen Einsatz, antwortet die Route mit 409 „Bitte die Einsätze einzeln bearbeiten“.
- `GET /care-demand/open` liefert eine Zeile je offenem Einsatz: die bisherigen Felder plus `slotId`, `slotLabel`, `timeFrom`, `timeTo`, `employeeId`, `employeeName` und `unassignedSeries`. Die Zahl der Serien ohne Einsatz gilt für den Kunden und steht in jeder seiner Zeilen.
- `GET /clients/{id}/care-demand/candidates` und `POST /clients/{id}/care-demand/series` nehmen `slotId`. Fehlt sie, gilt Einsatz 1. Die Vorschläge stellen die Stammkraft vor die bevorzugten Kräfte. Angelegte Serien tragen `care_slot_id`.
- Serien (`/assignments`) haben das Feld `careSlotId`. Es muss ein Einsatz desselben Kunden sein, sonst 422 „Dieser Einsatz gehört zu einem anderen Kunden“.
- Jede Änderung an Einsätzen steht im Änderungsverlauf des Kunden, mit Bezeichnung und geänderten Werten. Die Datenauskunft (`datenschutz-betroffenenrechte`) liefert die Einsätze mit, und die Löschung eines Kunden entfernt sie (`erasure.go`).

## App

- Kundenseite, Abschnitt „Betreuungsbedarf“: eine Zeile je Einsatz, etwa „Einsatz 1 morgens: täglich, ab 08:00, je 45 Minuten, Petra“. Bei genau einem Einsatz ohne eigene Bezeichnung, Zeit und Stammkraft steht der Bedarf wie bisher ohne Bezeichnung da. Dazu kommen „Einsatz hinzufügen“ (bis vier) und je Zeile Bearbeiten und Entfernen.
- Der bestehende Bedarf-Dialog bearbeitet einen Einsatz. Er bekommt die Felder Bezeichnung, Zeit (keine, Beginn, Zeitfenster) und Stammkraft. Die Stammkraft wählt man über `SearchSelect<T>`, weil es mehr als fünf Kräfte gibt. Der Dialog bleibt bei 320 px und 1280 px bedienbar. Eine eigene Route ist nicht nötig, weil jeder Dialog nur einen Einsatz bearbeitet.
- Offener Bedarf, gemeinsame Tabelle: neue Spalten „Einsatz“, „Zeit“ und „Stammkraft“, Spaltenfilter für Stammkraft, Export mit allen drei Spalten. „Einplanen“ öffnet die Planungsseite für diesen Einsatz.
- Serien-Dialog: Hat der Kunde mehr als einen Einsatz, gibt es eine Auswahl „Einsatz“ mit höchstens vier Optionen und „keiner“, als Dropdown.

## Berechtigungen

Unverändert: Den Einsatz sieht, wer den Kunden sieht. Ändern darf ihn, wer Kunden oder den Dienstplan bearbeiten darf. Den offenen Bedarf sieht, wer den Dienstplan sieht, und eine Teamleitung plant nur mit Kräften ihres Teams ein. Eine Stammkraft aus einem anderen Team darf Nicole am Einsatz sehen, aber nicht einplanen; die Planung wählt sie dann nicht vor.

## Datenschutz

Neu ist nur die Stammkraft am Einsatz. Sie ist Planungsdatum wie die bevorzugten Kräfte, wird mit dem Kunden gelöscht und beim Löschen der Kraft geleert. Es gibt keine neuen Standort- oder Rechnungsdaten.

## Deployment

Migration 083 läuft beim Start der API. Es gibt keine neue Umgebungsvariable, und der Hive-Compose-Stack bleibt unverändert. Vor dem Deploy prüft der Orchestrator, dass die nächtliche Sicherung vorhanden ist, weil die Migration Spalten löscht.

## Tests

- Journey-Test `TestJourneyBedarfEinsaetze` in `apps/api/internal/e2etest/journey_bedarf_einsaetze_test.go`. Matthias (demo@) legt bei einem Kunden „morgens“ (täglich 08:00, 45 Min., Petra) und „abends“ (täglich 18:00, 30 Min.) an. Nicole (team@) sieht beide offen, plant „morgens“ mit der vorausgewählten Petra ein und legt für abends eine Serie um 18:00 ohne Zuordnung an. Danach ist der Kunde nicht mehr offen. Petra (feld@) darf die Einsätze nicht ändern.
- Story-Tests in `apps/api/internal/e2etest/story_bedarf_einsaetze_test.go`, anfangs `pending`.
- Migrationstest: Ein Kunde mit Bedarf hat nach 083 genau einen Einsatz mit denselben Werten.
