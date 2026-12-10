# Design

## Vollzeit-Wochenstunden

**Datenmodell (Migration `080_full_time_39_5_police_certificate_file.sql`):**

- `ALTER TABLE tenants ALTER COLUMN full_time_weekly_hours SET DEFAULT 39.5`.
- `UPDATE tenants SET full_time_weekly_hours = 39.5 WHERE full_time_weekly_hours = 40`. 40 war nur die Vorgabe aus #527; ein Mandant, der ausdrücklich 40 gewählt hat, ist davon nicht zu unterscheiden. Heute läuft auf Hive nur Matthias' Mandant (und die Demo), für den 39,5 gilt. Die Migration schreibt einen Eintrag ins Änderungsprotokoll (`full_time_hours`, alter und neuer Wert, ohne Benutzer).
- In denselben Mandanten werden Kräfte mit `employment_type = 'part_time'` und `weekly_hours >= 39.5` zu `full_time`. Ehrenamt und Minijob bleiben, weil die Kästchen Vorrang haben (Anforderung „Beschäftigung aus Ehrenamt, Minijob und Wochenstunden“).

**API:** `defaultFullTimeHours = 39.5` in `employment.go`. Die Prüfung 10 bis 48 bleibt; Werte mit höchstens zwei Nachkommastellen sind zulässig (wie die Spalte `NUMERIC(4,2)`).

**App:** `defaultFullTimeHours = 39.5` in `models.dart`; die Betriebsdaten zeigen „39,5“ über `plainNumber` und lesen „39,5“ über `parseDecimal` (beides gibt es schon).

## Führungszeugnis als Datei

**Datenmodell (gleiche Migration 080):**

- neue Spalte `employee_documents.seen_only BOOLEAN NOT NULL DEFAULT false`;
- `UPDATE employee_documents SET seen_only = true WHERE data IS NULL` (nur Führungszeugnisse, die die alte Regel erlaubt hat);
- `employee_documents_file_required` wird ersetzt durch `CHECK (data IS NOT NULL OR seen_only)`;
- `seen_only` darf die Anwendung nicht schreiben: `REVOKE INSERT ON employee_documents FROM matthias_app` und `GRANT INSERT (…alle Spalten außer seen_only…)`. So kann auch ein Fehler in der API kein neues Dokument ohne Datei anlegen.

**API:** `POST /employees/{id}/documents` verlangt für jede Art eine Datei; ohne Datei antwortet die API mit `422` und `fields.file = "required"`. Die Liste liefert `seenOnly: true` für alte Einsichten, damit die App sie als „eingesehen am …“ zeigt. Die Wiedervorlage rechnet wie bisher (maßgeblich ist das Dokument mit dem spätesten Prüfdatum).

**App:** Der Dialog „Dokument hinzufügen“ verliert das Kontrollkästchen „Nur eingesehen, ohne Datei“ und den Vorschlag für das Führungszeugnis. Alte Einträge zeigt die Liste weiter mit „nur eingesehen“.

## Rechte

Unverändert: Lesen mit `personalakte.lesen`, Hochladen mit `personalakte.bearbeiten`, Betriebsdaten mit `mandant.verwalten`.

## Datenschutz und Aufbewahrung

- Ein Führungszeugnis als Datei enthält Angaben aus dem Bundeszentralregister. Es steht wie alle Mitarbeiterdokumente nur mit `personalakte.lesen` bereit, jeder Abruf landet im Zugriffsprotokoll, Assistent und MCP geben weder Datei noch Inhalt aus.
- Das Büro kann ein ersetztes Führungszeugnis löschen; Nahbar löscht es nicht von selbst. Mit der Kraft wird es gelöscht und gehört zur Datenauskunft (`datenschutz-betroffenenrechte`), wie heute.
- Backups enthalten die Datei, weil sie in Postgres liegt.

## Deployment

Migration 080, keine neue Umgebungsvariable, kein neues Volume. Der Hive-Compose-Stack bleibt unverändert.

## Tests

- Journey-Test `TestJourneyVollzeitUndFuehrungszeugnis` in `apps/api/internal/e2etest/journey_vollzeit_fuehrungszeugnis_test.go`: Matthias legt eine Kraft mit 39,5 Wochenstunden an (Vollzeit), lädt ein Führungszeugnis als PDF hoch, scheitert ohne Datei und sieht die Wiedervorlage.
- Story-Tests in `apps/api/internal/e2etest/story_vollzeit_fuehrungszeugnis_test.go` (anfangs `pending`).
