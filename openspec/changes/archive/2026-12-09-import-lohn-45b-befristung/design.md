# Design: Lohn, Befristung und Entlastungsbetrag

## Datenmodell

Migration `064_wages_contract_end_relief.sql` (nächste freie Nummer nach `063` aus `bedarf-leistungsart`; ist sie beim Bau vergeben, die nächste freie nehmen und diese Zeile anpassen):

```sql
ALTER TABLE employees
  ADD COLUMN contract_end DATE,
  ADD CONSTRAINT employees_contract_end_check CHECK (contract_end IS NULL OR start_date IS NULL OR contract_end >= start_date);

CREATE TABLE employee_wages (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id     UUID NOT NULL REFERENCES tenants(id),
  employee_id   UUID NOT NULL,
  valid_from    DATE NOT NULL,
  hourly_cents  INTEGER CHECK (hourly_cents > 0),
  monthly_cents INTEGER CHECK (monthly_cents > 0),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT employee_wages_amount_check CHECK (hourly_cents IS NOT NULL OR monthly_cents IS NOT NULL),
  CONSTRAINT employee_wages_once_per_day UNIQUE (tenant_id, employee_id, valid_from),
  CONSTRAINT employee_wages_employee_fk FOREIGN KEY (tenant_id, employee_id)
    REFERENCES employees (tenant_id, id) ON DELETE CASCADE
);
-- RLS wie alle Mandantentabellen: ENABLE/FORCE ROW LEVEL SECURITY und die Policy
-- tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid; GRANT an die App-Rolle.
-- Änderungsverlauf: track_entity('employee_wages', …) wie bei clients und employees.

ALTER TABLE clients ADD COLUMN relief_in_use BOOLEAN;  -- NULL = nicht erfasst
```

- Die Befristung ist eine eigene Spalte neben `exit_date`. `exit_date` beendet Planung hart (`seriesExitConflict`, `endPlanningAtExit`); `contract_end` warnt nur.
- Löhne liegen in einer eigenen Tabelle, weil sie eine Geschichte mit Gültigkeit haben. Beträge in Cent wie überall.
- Der Anspruch auf den Entlastungsbetrag braucht keine Spalte: Er folgt aus `clients.care_level` (1 bis 5) und dem Betrag, den das Jahreskonto schon nutzt (`clients.budget_cents` oder der gültige Satz aus `budget_rates`/`budget_rate_defaults`).

## Berechtigungen

Zwei neue Berechtigungen im Modul `kern` (`permissions.go`, `permissions`):

- `verguetung.lesen` „Löhne ansehen“, ohne Reichweite;
- `verguetung.bearbeiten` „Löhne pflegen“, ohne Reichweite.

`buero`, `geschaeftsfuehrung` und `verwaltung` erhalten sie automatisch, weil ihre Grants aus „alle außer …“ entstehen. `pdl`, `teamleitung`, `betreuungskraft` und `kunde` erhalten sie nicht. Der Spiegel in `access.dart` und die Rollenübersicht (`handlers_roles.go`) nennen sie. `contract_end` und `relief_in_use` brauchen keine neue Berechtigung: Sie folgen `mitarbeitende.lesen`/`.bearbeiten` bzw. `klienten.lesen`/`.bearbeiten`.

## API

- **Mitarbeitende:** `Employee` und `employeeRequest` (`types.go`, `handlers_masterdata.go`) bekommen `contractEnd` (`YYYY-MM-DD` oder `null`). Prüfung gegen `startDate` mit „Die Befristung darf nicht vor dem Eintritt enden“ (400). Nur mit `verguetung.lesen` enthält `Employee` zusätzlich `currentWage: {validFrom, hourlyCents, monthlyCents} | null`, berechnet für heute in `time.Local`.
- **Lohnhistorie:**
  - `GET /employees/{id}/wages` (`verguetung.lesen`) liefert die Einträge, neuester zuerst.
  - `POST /employees/{id}/wages` (`verguetung.bearbeiten`) mit `validFrom`, `hourlyCents`, `monthlyCents`; gleiches `validFrom` ersetzt den Eintrag (Upsert). Ohne Betrag oder mit 0: 400 „Bitte einen Stundenlohn oder ein Monatsgehalt angeben“.
  - `DELETE /employees/{id}/wages/{wageId}` (`verguetung.bearbeiten`).
  - Die Routen liegen in `routes_kern.go`.
- **Warnung Befristung:** `validateAssignment` und `visitMoveConflicts` geben eine weiche Warnung „Die Befristung von <Vorname> endet am TT.MM.JJJJ“, wenn die Serie ohne Ende oder mit Ende nach `contract_end` läuft bzw. der Einsatz nach `contract_end` liegt. Gleicher Weg wie `weekHoursWarning`.
- **Mitarbeiterliste:** `GET /employees` liefert `contractEnd`; die Markierung „endet in 30 Tagen“ berechnet die App aus `contractEnd` und heute.
- **Kunden:** `Client` und Kundenrequest bekommen `reliefInUse` (`true`, `false`, `null`) und, nur lesend, `reliefEntitlementCents` (`0` ohne Anspruch). `GET /clients?reliefInUse=true|false|unknown` filtert; ein unbekannter Wert ist 400 wie die übrigen Listenfilter.

## Import

In `import_fields.go`:

| Art | Key | Label | Aliasse |
| --- | --- | ----- | ------- |
| `employees` | `contractEnd` | Befristet bis | Befristung, Befristet, Vertragsende |
| `employees` | `hourlyWage` | Stundenlohn | Gesamtlohn €/Std., Lohn €/Std., Stundenlohn € |
| `employees` | `monthlySalary` | Monatsgehalt | Monatslohn, Gehalt, Monatsbrutto |
| `employees` | `wageValidFrom` | Lohn gültig ab | Lohn ab |
| `clients` | `reliefInUse` | Entlastungsbetrag genutzt | 45b genutzt, Nutzt Entlastungsbetrag |
| `clients` | `reliefAmount` | Entlastungsbetrag (€/Monat) | Entlastungsbetrag €, Betrag 45b |

- Die Zuordnung vergleicht normalisierte Namen exakt; „Rechnerischer Monatsbruttolohn €“ trifft deshalb keinen Alias. Ein Test hält das fest. „Grundlohn €/Std.“ und „Zulage §45b €/Std.“ bleiben unzugeordnet.
- Beträge: ein Parser `csvimport.Euro` („15,00“, „1.690,00“, „15,00 €“, „15“) mit Tabellentest; Ergebnis in Cent, größer null.
- Lohn: Ist `hourlyWage` oder `monthlySalary` gesetzt, legt der Import einen Eintrag in `employee_wages` an, gültig ab `wageValidFrom`, sonst ab `startDate`, sonst ab dem Importtag (`time.Local`).
- Berechtigung: Ist ein Lohnfeld zugeordnet und fehlt `verguetung.bearbeiten`, lehnen Vorschau und Lauf mit 403 „Keine Berechtigung für Lohnangaben“ ab.
- Nutzung: `ja`, `x`, `true`, `1` → `true`; `nein`, `false`, `0` → `false`; leer → `NULL`; sonst Zeilenfehler „Bitte ja oder nein angeben“.
- Monatsbetrag: gleich dem am Importtag gültigen Satz → `budget_cents = NULL`; sonst `budget_cents` = Betrag.
- `matthias_beispieldaten_test.go` nimmt „Befristet bis“ und „Gesamtlohn“ aus der Lückenliste und prüft die importierten Werte aller zehn Mitarbeiterinnen.

## Oberfläche

Nach dem Skill `ui-components`:

- **Mitarbeiterseite** (`/employees/:id`, `EmployeeDetailPage` in `screens/employees.dart`): `InfoRow` „Befristung“ in den Stammdaten; neue `SectionCard` „Vergütung“ nur mit `verguetung.lesen`, mit dem gültigen Lohn als `InfoRow` und der Historie als Liste von `EntryCard` (wenige Einträge, keine Tabelle). Aktion „Lohn eintragen“ öffnet einen kurzen Dialog mit `DateField` „gültig ab“ und zwei Betragsfeldern; Löschen per `confirmAction`.
- **Mitarbeiterdialog** (`employee_dialog.dart`): `DateField` „Befristet bis“ mit `clearable`.
- **Mitarbeiterliste** (`NahbarTable`): `StatusChip` „Befristung endet TT.MM.JJJJ“ in der Namensspalte, wenn `contractEnd` in den nächsten 30 Tagen liegt; Spalte „Befristet bis“ sortierbar und im Export.
- **Kundenseite** (`/clients/:id`): `InfoRow` „Entlastungsbetrag“ im Budgetabschnitt, etwa „Anspruch 131,00 €/Monat, genutzt“.
- **Kundendialog:** Dropdown „Entlastungsbetrag genutzt“ mit drei Werten (genutzt, nicht genutzt, nicht erfasst); drei feste Werte bleiben ein Dropdown.
- **Kundenliste:** Spaltenfilter „Entlastungsbetrag“ per `FilterDropdown` (drei Werte), im Export enthalten.
- Beträge formatiert `euro()` aus `models.dart`, Daten `dateDe`.

## Datenschutz und Aufbewahrung

- Löhne sind Beschäftigtendaten (§ 26 BDSG). Nur `verguetung.lesen` sieht sie; jeder Abruf der Lohnhistorie landet im Zugriffsprotokoll wie andere Personaldaten. Assistent und MCP erhalten kein Lohnwerkzeug; Mitarbeitende kommen dort ohne Lohn.
- Die Datenauskunft einer Mitarbeiterin (`handlers_personal_data.go`) enthält Befristung und Lohnhistorie.
- Löschung und Anonymisierung einer Mitarbeiterin (`erasure.go`) löschen ihre Lohneinträge und leeren `contract_end`. Die gesetzliche Aufbewahrung von Lohnunterlagen liegt in der Lohnbuchhaltung, nicht in Nahbar; das steht in der Datenschutzdokumentation (`docs/`).
- `relief_in_use` ist ein Abrechnungsmerkmal des Kunden ohne Gesundheitsbezug über den Pflegegrad hinaus; Datenauskunft gibt es aus, die Löschung eines Kunden leert es.
- Standortdaten berührt die Änderung nicht. Rechnungsdaten ändern sich nicht.

## Deployment

Eine additive Migration mit einer neuen Tabelle, kein neuer Dienst, keine Umgebungsvariable, keine Änderung am Hive-Compose-Stack. Ein älteres Image ignoriert Tabelle und Spalten.

## Risiken

- **Löhne in Listen:** `GET /employees` darf `currentWage` nur mit `verguetung.lesen` liefern; ein Sicherheitstest prüft Teamleitung und Betreuungskraft, auch über Export und MCP.
- **Parallele Import-Änderungen:** `bedarf-leistungsart` und `serienimport-14-taegig` ändern `import_fields.go` und `import_plan.go`. Die Import-Aufgaben laufen nacheinander.
- **Migrationsnummer:** 063 vergibt `bedarf-leistungsart`, 065 `doppelbesetzung`. Wer zuerst baut, nimmt die nächste freie Nummer.
