# Proposal

## Why

Das Büro plant Urlaube heute in einer Excel-Jahresübersicht: links die Namen, rechts alle Tage des Jahres, genommene Tage angekreuzt. So sieht Matthias auf einen Blick, wann zu viele Kräfte gleichzeitig fehlen. Nahbar hat auf der Seite „Urlaub“ nur einen Monatskalender (`urlaubsplanung`, Requirement „Urlaubskalender“). Er zeigt je Tag, wer fehlt, aber nicht das ganze Jahr und nicht Person für Person. Matthias hat sich in seiner Rückmeldung vom 9. Dezember 2026 diese Jahresübersicht in Nahbar gewünscht.

Die Status „beantragt“, „genehmigt“ und „abgelehnt“, die Matthias ebenfalls angesprochen hat, gibt es bereits (`absences.status`, Requirement „Genehmigung und Ablehnung“). Diese Änderung spezifiziert sie nicht neu.

## What Changes

- Die Seite „Urlaub“ bekommt neben dem Monatskalender die Ansicht **Jahr** (`/vacation?view=jahr&year=2027`).
- Der Jahresplaner zeigt je Mitarbeiterin oder Mitarbeiter eine Zeile und je Tag des Jahres eine Spalte, gruppiert unter Monatsüberschriften. Wochenenden und Feiertage in NRW sind schattiert.
- Genehmigte Abwesenheiten sind nach Art gekennzeichnet (Urlaub, Krank, Sonstiges), beantragte deutlich anders als genehmigte. Abgelehnte und stornierte erscheinen nicht.
- Teamfilter wie im Monatskalender, Jahreswechsel vor und zurück, Sprung auf das aktuelle Jahr.
- Ein Tipp auf eine Markierung öffnet die Abwesenheit mit den Aktionen, die die Seite für sie schon anbietet (genehmigen, ablehnen, stornieren).

Nicht-Ziele: ein Regelwerk, wer wann Urlaub genehmigt bekommt (etwa höchstens zwei Kräfte eines Teams gleichzeitig). Es ist eine offene Entscheidung für Matthias und steht auf der Entscheidungsliste der Rückmeldung vom 9. Dezember 2026; die übrigen offenen Urlaubsregeln stehen in `docs/offene-entscheidungen-urlaub.md`. Ebenso ausgeschlossen: Anträge im Planer per Ziehen anlegen, Urlaubssalden oder eine Tagessumme der Abwesenden im Planer (die Tagesliste bleibt im Monatskalender), Druck- oder PDF-Ausgabe, Standortfilter, Kundenabwesenheiten.

## Capabilities

### New Capabilities

- `urlaub-jahresplaner`: Jahresübersicht der Abwesenheiten aller Mitarbeitenden auf der Seite „Urlaub“.

### Modified Capabilities

Keine. Die Regeln des Monatskalenders aus `urlaubsplanung` bleiben unverändert.

## Impact

- **Backend:** Die Abwesenheitsliste liefert die Abwesenheiten eines Jahres im Umfang der Person, sofern sie das noch nicht kann; Feiertage kommen aus `GET /api/v1/holidays?year=`. Keine Migration.
- **Frontend:** Ansicht „Jahr“ in `apps/app/lib/screens/vacation.dart` als gemeinsames Widget, im Komponenten-Inventar eingetragen.
- **Deployment:** Web-Build, gegebenenfalls API-Build; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** Der Planer zeigt nur, was der Monatskalender derselben Person zeigt. Eine Krankmeldung erscheint als „Krank“ ohne Grund oder Notiz. Betreuungskräfte sehen nur ihre eigene Zeile.
