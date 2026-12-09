# Design: Teamübergreifende Einsicht

## Ansatz

Die Reichweite steckt in den Grants der Systemrollen, nicht in Rollennamen (`permissions.go`, `module-und-berechtigungen`). Ein Grant `einsaetze.lesen:team` begrenzt Lesen auf das Team, `einsaetze.umplanen:team` das Ändern. Lese- und Schreibrechte sind getrennte Schlüssel. Die Änderung weitet deshalb nur vier Lese-Grants der Systemrolle `teamleitung` von `team` auf `alle` und repariert die Stellen, an denen ein Lesepfad über einen Schreib-Grant geprüft wird oder umgekehrt.

RLS kennt nur den Mandanten (`app.tenant_id`); es gibt keine Team-Policy. Eine Migration ist nicht nötig.

## Grants der Systemrolle `teamleitung`

| Grant                    | heute  | neu      |
| ------------------------ | ------ | -------- |
| `uebersicht.lesen`       | `team` | **`alle`** |
| `dienstplan.lesen`       | `team` | **`alle`** |
| `einsaetze.lesen`        | `team` | **`alle`** |
| `abwesenheiten.lesen`    | `team` | **`alle`** |
| `klienten.lesen`, `mitarbeitende.lesen` | `alle` | `alle` (unverändert) |
| `anhaenge.lesen`, `fahrten.lesen`, `fahrtkostenabrechnungen.lesen` | `team` | `team` (Ausnahme, siehe Offene Fragen) |
| alle schreibenden Grants (`dienstplan.bearbeiten`, `einsaetze.durchfuehren`, `einsaetze.umplanen`, `einsaetze.hinweisen`, `einsaetze.korrigieren`, `leistungen.freigeben`, `arbeitszeit.korrigieren`, `anhaenge.hochladen`, `abwesenheiten.beantragen`, `abwesenheiten.freigeben`, `fahrten.korrigieren`, `fahrtkostenabrechnungen.*`, `zugaenge.verwalten`) | `team` | `team` (unverändert) |

Zu ändern an drei Stellen, die zusammenpassen müssen:

- `apps/api/internal/api/permissions.go`, `systemRoles`, Eintrag `teamleitung`.
- `apps/app/lib/access.dart`, `_systemRoleGrants['teamleitung']` (Spiegel für den Demo-Modus).
- `scopedLater` in `permissions.go` prüfen: Gespeicherte Zuordnungen von Systemrollen lesen die Grants aus dem Code, eine Datenmigration ist nicht nötig. Eigene Rollen eines Mandanten bleiben unberührt.

`containment.go` (Schutz vor Rechteausweitung) braucht keine Änderung: Eine Teamleitung kann danach Rollen mit `einsaetze.lesen:alle` vergeben, aber nur, wenn sie das Recht selbst hält, und das ist gewollt.

## Lesestellen, die mit den Grants mitgehen

Diese Stellen filtern heute über `teamScopeCond`/`canManageTeam` mit dem Lese-Grant. Mit `alle` entfällt der Filter ohne Codeänderung; jede braucht einen Test, dass eine Teamleitung das fremde Team sieht.

| Stelle                                                                  | Grant                 |
| ----------------------------------------------------------------------- | --------------------- |
| `schedule` (Serien, Einsätze, Mitarbeiterspalten, Wochenabfrage), `listAssignments` (`handlers_schedule.go`) | `dienstplan.lesen` |
| `listVisits`, `getVisit` (`handlers_visit.go`)                          | `einsaetze.lesen`     |
| `listWorkDays` (`work_days.go`)                                         | `einsaetze.lesen`     |
| `listAbsences`, `absenceBalance` (`handlers_absence.go`), `absenceAffectedVisits` (`handlers_absence_planning.go`), `absencesVisible` (`handlers_masterdata.go`) | `abwesenheiten.lesen` |
| `utilization` über `employeeFilterCond`, `employeeFilterOptions`, `utilizationDrilldown` (`utilization.go`) | `uebersicht.lesen` bzw. `dienstplan.lesen` |
| `dashboard`, `employeeFilterArgs/Cond` (`handlers_dashboard.go`)        | `uebersicht.lesen`    |
| `runDashboardSummary` (`tools.go`), `runListAbsences` (`tools_read.go`), `resolveEmployee` für lesende Werkzeuge (`tools_resolve.go`) | wie REST |

Schon heute teamübergreifend und nur mit einem Test festzuschreiben: `listEmployees`/`getEmployee`, `listClients`/`getClient` und `GET /care-demand/open` (`care_demand_open.go` filtert nicht nach Team).

## Stellen mit falschem Grant

| Stelle | heute | neu |
| ------ | ----- | --- |
| `queryVisits` für `list_visits` (`tools_read.go`) | prüft `einsaetze.durchfuehren` | `einsaetze.lesen`, damit MCP und REST gleich lesen |
| `getVisit` liefert Anhänge mit | `einsaetze.lesen` | Anhangsliste und Download nur mit `anhaenge.lesen` in Reichweite (`employeeInTeamScope` mit `anhaenge.lesen`); sonst leere Liste und 404 beim Download |
| `employeeInTeamScope` (`handlers_visit.go`) und `proofScope` (`care_proof.go`) | Grant als Argument | jeden Aufrufer prüfen: lesende Aufrufer übergeben den Lese-Grant, schreibende den Schreib-Grant |

Lesepfade, die über einen Schreib-Grant laufen und für die Teamleitung im Team bleiben: `careCandidates` (Vorschläge beim Einplanen), `substituteSuggestions`, `visitsToSuspend`. Sie gehören zu Schreibabläufen; das ist gewollt und hält das Szenario „Teamleitung plant nur ihr Team ein“.

## Schreibstellen, die im Team bleiben

Unverändert, aber mit Regressionstest gegen das fremde Team: `allowTeam` in `createAssignment`, `updateAssignment`, `deleteAssignment`, `splitAssignment` (`handlers_schedule.go`), `createCareSeries` (`care_demand_series.go`), `publishSchedule`, `substituteVisit` (`handlers_publish.go`), `rescheduleVisit`, Korrekturen (`handlers_visit_corrections.go`), `work_days.go`, `absence_actions.go`, `travel_actions.go`, `plan_visit`, `approve_absence`, `reschedule_visit`, `substitute_visit` in den Werkzeugen.

`putCareDemand` hat keine Teamprüfung, weil Kunden kein Team haben. Das bleibt so, wie das Szenario „Teamleitung pflegt den Bedarf“ es verlangt.

## Oberfläche

Nach dem Skill `ui-components`, ohne neue Komponenten:

- **Teamfilter mit Vorgabe:** Dienstplan (`schedule_filter.dart`), Urlaubskalender (`vacation.dart`), Übersicht (`dashboard.dart`) und Auslastung (`utilization_model.dart`) setzen beim ersten Öffnen für eine Teamleitung `currentUser.team` als Filter, sonst „Alle Teams“. Die Wahl bleibt bis zum Abmelden bestehen. Bestehende `FilterDropdown`/`FilterSearchSelect` reichen.
- **Bearbeiten nur im eigenen Team:** Eine Hilfsfunktion `Access.canChangeFor(permission, employeeTeam)` in `access.dart` ersetzt die verteilten `can('dienstplan.bearbeiten')`-Prüfungen in `schedule.dart` (Zelle, Drag-and-drop, Seriendialog, Vertretungsbanner), `termine.dart`, `vacation.dart` (Freigabe) und dem Einsatzdetail. Fremde Serien und Einsätze zeigen keine Aktionen; Drag-and-drop auf oder von fremden Zeilen ist aus. `_planningStaff` bleibt, wie es ist.
- **Seiten:** `pageAccess` in `access.dart` braucht keine Änderung; die Seiten sind schon mit Team-Reichweite erreichbar.

## Specs, die das alte Leseverhalten festschreiben

Diese Szenarien in offenen Changes beschreiben die Teamgrenze beim Lesen. Der Build-PR schreibt sie mit ihren Tests um (die Anforderung hat sich geändert); Titel bleiben, wo der Sinn bleibt:

| Szenario | Datei | Test | neu |
| -------- | ----- | ---- | --- |
| „Teamleitung ruft Einsätze eines anderen Teams ab“ | `changes/mvp-prototyp/specs/mandanten-und-zugriff/spec.md` | `rest_team_scope_test.go` | Lesen liefert den Einsatz, Ein- und Auschecken antwortet mit 404 |
| „Teamleitung ohne Team öffnet das Dashboard“ | dieselbe | `rest_team_scope_test.go` | zeigt die Zahlen aller Teams mit Filter „Alle Teams“ |
| „Konflikte einer anderen Teamleitung“ | `changes/mvp-prototyp/specs/urlaubsplanung/spec.md` | `absence_planning_integration_test.go` | Abruf gelingt, Freigabe nicht |
| „Teamkalender öffnen“ | dieselbe | `vacation_calendar_test.dart` | Vorgabe eigenes Team, Wahl eines anderen Teams zeigt dessen Abwesenheiten |
| Anforderung „Teams und Standorte“, Szenario „Teamleitung sieht fremdes Team“ | `changes/mvp-prototyp/specs/mitarbeiterverwaltung/spec.md` | keiner | Teamleitung sieht, gibt aber nur das eigene Team frei (das gilt für Mitarbeitende schon heute) |
| „Team filtern“ | `changes/mvp-prototyp/specs/auslastungsplanung/spec.md` | `utilization_integration_test.go` | Filter auf ein Team zeigt dessen Mitarbeitende, auch ein fremdes |

Das Szenario „Teamleitung und fremdes Team“ (`mcp-schnittstelle`) behält seinen Titel und bekommt in dieser Änderung den neuen Inhalt; OpenSpec lässt ein Szenario in einer geänderten Anforderung nicht fallen. Bis zum Build prüfen seine Tests in `tools_read_test.go` und `tools_absence_travel_test.go` noch das alte Verhalten und zählen deshalb als erfüllt; der Build-PR 1.1 schreibt sie auf den neuen Inhalt um. Weitere Go-Tests, die die alte Teamgrenze beim Lesen prüfen und angepasst werden müssen: `api/tools_team_scope_test.go`, `api/team_access_integration_test.go`, `api/absence_visibility_test.go`, `api/assignment_filter_integration_test.go`, `api/scope_test.go`, `securitytest/scope_test.go`, `securitytest/roles_test.go`.

Unverändert gültig: „Reichweite team“ in `module-und-berechtigungen` (allgemeine Regel für eigene Rollen), „Teamleitung plant für ein anderes Team“, „Vertretung aus einem anderen Team“, „Teamleitung genehmigt Urlaub eines anderen Teams“, „Teamleitung und fremde ID“, „Teamleitung plant nur ihr Team ein“.

## Datenschutz und Aufbewahrung

Die Teamleitung sieht mehr Personaldaten: Einsatzzeiten, Abwesenheiten mit Art (auch Krankheit, ohne Diagnose) und Auslastung aller Mitarbeitenden. Das folgt Matthias' Vorgabe der gleichen Einsicht auf Leitungsebene. Standortdaten (Fahrten, Geopunkte von Check-in/Check-out in Fahrten) und Anhänge bleiben im Team. Jeder Abruf landet wie bisher im Zugriffsprotokoll (`implizite-protokollierung`). Rechnungsdaten sieht die Teamleitung nur als Summen der Übersicht. Keine neue Aufbewahrung.

## Deployment

Kein neuer Dienst, keine Migration, keine Umgebungsvariable, keine Änderung am Hive-Compose-Stack. Nach dem Deploy gelten die neuen Grants beim nächsten Login, weil `/me` sie aus dem Code liest; bestehende Sitzungen erhalten sie spätestens mit dem nächsten Token.

## Risiken

- **Lese- und Schreibschlüssel vermischt:** Eine Stelle, die heute über `dienstplan.lesen` auch schreibt, würde Schreiben öffnen. Gegenmittel: die Schreibtabelle oben als Checkliste und je Schreibstelle ein Test gegen das fremde Team im Sicherheits-Suite (`securitytest/scope_test.go`).
- **Unterschiedliche Grants für dieselbe Seite:** Die Auslastung filtert über `uebersicht.lesen`, ihre Optionen und der Drilldown über `dienstplan.lesen`. Beide werden `alle`; ein Test prüft beide Wege gemeinsam.
- **App-Aktionen:** Wer eine fremde Serie bearbeiten könnte, bekäme nur ein 403. Die neue Hilfsfunktion und ein Widget-Test je Seite verhindern Aktionen, die scheitern.
