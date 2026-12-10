# Design

## Bestand

| Feld                         | Ebene            | Wer schreibt                                                | Wer sieht es heute                       | Neue Beschriftung            |
| ---------------------------- | ---------------- | ----------------------------------------------------------- | ---------------------------------------- | ---------------------------- |
| `clients.care_hints` (≤ 500) | Kunde, dauerhaft | Büro, Teamleitung (`kunden.bearbeiten`)                     | Kundenmaske; Feld-App vor dem Start      | „Besonderheiten des Kunden“  |
| `visits.team_hint` (≤ 500)   | Einsatz, vorab   | `einsaetze.hinweisen` (Teamleitung für ihr Team, Büro, PDL) | Dienstplan; Feld-App ab Veröffentlichung | „Besonderheit vom Büro“      |
| `visits.notes`               | Einsatz, danach  | Betreuungskraft beim Check-out                              | nur die Feld-App selbst                  | „Besonderheit von <Vorname>“ |

`visits.notes` wird beim Check-out mitgeschickt und offline in die Warteschlange gelegt (`app_state.dart`, `completeVisit`). Die Löschung der Betreuungsdokumentation leert es schon (`erasure.go`), und der Export personenbezogener Daten der Mitarbeiterin lässt es aus (`handlers_personal_data.go`). Kundenzugänge bekommen es nicht (`clientVisit`).

## Entscheidungen

### Ein Begriff statt zweier Felder

Die Besonderheit vom Büro bleibt `team_hint`, die Besonderheit der Betreuungskraft ist `notes`. Ein neues Feld neben `notes` hieße, dass Petra in der Feld-App „Notizen“ und „Besonderheit“ unterscheiden müsste, obwohl der Platzhalter von `notes` schon „Besonderheiten“ nennt und das Büro die Notizen nie zu sehen bekam. Bestehende Notizen erscheinen nach dem Deployment als Besonderheit. Das ist gewollt: Sie waren als Bericht gedacht.

Die beiden einsatzbezogenen Texte werden nicht zusammengelegt. Jeder hat einen eigenen Autor und eigene Rechte, und Petras Ergänzung darf den Text des Büros nicht überschreiben.

### Bis wann Petra schreiben darf

Petra darf ihre Besonderheit schreiben, wenn der Einsatz `in_progress` oder `completed` ist, solange er **nicht geprüft** ist (`reviewed_at IS NULL`), sein Monat nicht freigegeben ist und er nicht abgerechnet ist. Vor dem Start (`planned`) und an abgesagten Einsätzen ist es nicht möglich; den Grund einer Absage erfasst der Absage-Dialog.

Begründung: Nicole liest Besonderheiten in der Tagesprüfung am Folgetag. Nach ihrer Freigabe würde eine neue oder geänderte Besonderheit niemandem mehr auffallen. Eine Frist bis zur Monatsfreigabe ließe also Text entstehen, den keiner liest. Die Grenze „bis zur Prüfung“ macht einen eigenen Hinweis an die Teamleitung überflüssig. Wird ein geprüfter Einsatz durch eine Zeitkorrektur wieder `ungeprüft` (Change `leistungsfreigabe`), darf Petra wieder schreiben.

### Kein Hinweis an die Teamleitung

Eine neue Besonderheit erzeugt keinen Eintrag in der Glocke. Nicole prüft jeden Einsatz in der Tagesprüfung (S8). Die Markierung und der Filter „Nur mit Besonderheit“ zeigen ihr dort alles, und nach der Prüfung ist die Besonderheit gesperrt. Ein Hinweis je Einsatz würde die Glocke füllen. Der Change `hinweise-in-der-app` schließt Hinweise zur Zeiterfassung ausdrücklich aus.

### Schnellwahl

Die Chips „Arztfahrt“, „Einkauf“ und „Begleitung“ fügen ihr Wort am Textende ein, durch „, “ getrennt. Sie speichern keine Kategorie. Das hält Abrechnung und Kilometer heraus. Eine Auswertung nach Art wäre ein eigener Change. Steht eine Besonderheit vom Büro am Einsatz, zeigt die App zusätzlich den Chip „Wie vom Büro vermerkt“, der „Erledigt: <Text des Büros>“ einfügt.

### 500 Zeichen für die Besonderheiten des Kunden

500 Zeichen sind 70 bis 80 Wörter. Für eine Grundbotschaft („Frau Meier braucht Ruhe, nicht drängen; spricht gern über ihren Garten; Hund im Haus“) reicht das. Ausführliche Absprachen stehen im Erstgespräch (`agreements`), das die Feld-App im selben Kasten zeigt. Die Grenze bleibt.

## Datenmodell (Migration 089)

```sql
ALTER TABLE visits
  ADD COLUMN IF NOT EXISTS notes_by      UUID REFERENCES users(id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS notes_at      TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS team_hint_by  UUID REFERENCES users(id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS team_hint_at  TIMESTAMPTZ;
```

Kein Backfill. Alte Einträge zeigen den Text ohne Autor und Zeitpunkt. `visits` bleibt in `track_entity`, also stehen alle Änderungen im Änderungsverlauf. `TestEveryTenantTableIsTrackedOrExempt` muss bestehen. Die Löschung der Betreuungsdokumentation leert zusätzlich `notes_by` und `notes_at`.

## API

- `PUT /visits/{id}/notes` mit `{"notes": "…"}`, Berechtigung `einsaetze.durchfuehren`, nur am eigenen Einsatz (sonst `404` wie beim Check-out, fremde Kraft `403`).
  - `200` mit dem Einsatz.
  - `409` mit `reason` `not_started`, `cancelled`, `reviewed`, `locked` oder `invoiced` und deutscher Meldung, über denselben Weg wie die Sync-Konflikte (`failSyncConflict`).
  - `422` bei mehr als 500 Zeichen (Feld `notes`, Meldung „Die Besonderheit darf höchstens 500 Zeichen lang sein.“).
  - Leerer Text löscht die Besonderheit.
  - Setzt `notes_by` und `notes_at`, Audit-Aktion `update_visit_notes`.
- `POST /visits/{id}/check-out`: `notes` über 500 Zeichen → `422`. Ein nicht leerer Text setzt `notes_by` und `notes_at`. Die Feld-App begrenzt die Eingabe, ein Check-out aus der Warteschlange trifft die Grenze also nicht.
- `PUT /visits/{id}/hint` setzt zusätzlich `team_hint_by` und `team_hint_at`. Das Verhalten bleibt sonst gleich.
- Einsatzantwort für Mitarbeiterzugänge: zusätzlich `notesBy` und `teamHintBy` (Vorname und Nachname) sowie `notesAt` und `teamHintAt`. `clientVisit` bleibt ohne diese Felder. Eine Betreuungskraft erhält nur eigene Einsätze, wie bisher.
- Die Tagesprüfung lädt die Einsätze wie bisher. „Mit Besonderheit“ heißt `notes <> '' OR team_hint <> ''` und wird in der App berechnet. Der Endpunkt bekommt keinen neuen Filter.

## Oberfläche

- **Feld-App, Einsatzansicht:** Der Kasten oberhalb von „Einsatz starten“ zeigt zuerst „Besonderheiten des Kunden“, dann die Angaben aus dem Erstgespräch, dann „Besonderheit vom Büro“ mit Autor und Zeitpunkt. Darunter ersetzt der Abschnitt „Besonderheit von Petra“ die „Notizen zum Einsatz“: Textfeld mit `maxLength: 500`, Chips, „Speichern“ am laufenden oder abgeschlossenen Einsatz, gesperrt mit dem Satz „Nicole hat den Einsatz geprüft.“ Foto und Sprachmemo bleiben in diesem Abschnitt.
- **Offline:** „Speichern“ legt `PUT /visits/{id}/notes` in die bestehende Warteschlange. Ein `409` erscheint in den Sync-Konflikten mit dem Text der Besonderheit, wie ein Check-out-Konflikt.
- **Einsatzdetail im Büro:** Beide Besonderheiten mit Beschriftung, Autor und Zeitpunkt. Die Besonderheit vom Büro ist dort bearbeitbar, die der Betreuungskraft nur lesbar.
- **Tagesprüfung:** In der Liste trägt ein Einsatz das Kennzeichen „Besonderheit“ mit dem Text darunter. Im Zeitstrahl hat der Ist-Balken, sonst der Soll-Balken, ein Symbol mit Tooltip. Die Tabelle bekommt die Spalte „Besonderheit“. Der Schalter „Nur mit Besonderheit“ filtert Liste, Zeitstrahl und Tabelle und steht im Pfad (`besonderheit=1`).
- **Umbenennung:** Kundenmaske (`client_dialog.dart`), Kundenakte (zeigt die Besonderheiten des Kunden neu als Lesefeld), Feld-App (`field.dart`), Dienstplan-Dialog („Besonderheit bearbeiten“, Feld „Besonderheit vom Büro“), Änderungsverlauf (`changes_model.dart`: `care_hints`, `team_hint`, `notes`, `update_visit_hint`, neu `update_visit_notes`).
- Komponenten aus dem Inventar: `NahbarTable` für die Spalte und den Filter, Chips aus `theme.dart`. Es entsteht kein lokaler Kasten.

## Berechtigungen

| Zugang            | Besonderheit vom Büro                     | Besonderheit der Betreuungskraft       |
| ----------------- | ----------------------------------------- | -------------------------------------- |
| Petra (feld@)     | lesen am eigenen veröffentlichten Einsatz | schreiben und lesen am eigenen Einsatz |
| Nicole (team@)    | schreiben und lesen im eigenen Team       | lesen im eigenen Team                  |
| Büro, PDL (demo@) | schreiben und lesen                       | lesen                                  |
| Kundin (kunde@)   | nein                                      | nein                                   |

## Datenschutz und Aufbewahrung

„Arztfahrt“ oder „nur Apotheke“ verrät den Gesundheitszustand. Die Besonderheit der Betreuungskraft zählt deshalb zur Betreuungsdokumentation: Aufbewahrung nach `care_record_retention_years`, Löschung mit `care_records_erased_at` (schon so für `notes` und `team_hint`), jeder Lesezugriff im Zugriffsprotokoll (alle API-Routen laufen durch `logAccess`). Sie steht nicht im Datenexport der Mitarbeiterin, nicht auf dem Leistungsnachweis und nicht auf der Rechnung.

## Tests

- Dass der Bericht freiwillig ist, prüft schon `feldapp`: „Bericht ist optional“ (Change `abrechnungstakt`, S6 AK1). Dieser Change wiederholt das Szenario nicht.

- Journey: `TestStoriesEinsatzBesonderheit/Arztfahrt in der Tagesprüfung` (`apps/api/internal/e2etest/story_einsatz_besonderheit_test.go`). Petra checkt mit „Arztfahrt“ aus, und Nicole lädt den Tag der Tagesprüfung und findet den Text mit Petras Namen.
- UI: `apps/app/integration_test/einsatz_besonderheit_test.dart`.
- Bestehende Tests, die alte Beschriftungen prüfen und angepasst werden müssen: `apps/app/test/visit_hint_forms_test.dart` („Kundenhinweis“, „Einsatzhinweis bearbeiten“, „Hinweis für die Betreuungskraft“) und `apps/app/test/day_review_table_test.dart` (CSV-Kopfzeile im Test „Gefilterter Export“).
