# Design

## Datenmodell

`employee_documents` je Mandant (RLS, Änderungsprotokoll über `track_entity`), gebaut wie `client_documents` (Migration 019):

- `employee_id`, `kind` (`fuehrerschein`, `fuehrungszeugnis`, `erste_hilfe`, `infektionsschutz`, `krankenversicherungskarte`, `personalausweis`, `berufsurkunde`, `schwerbehindertennachweis`, `rv_befreiung`, `geburtsurkunde_kind`, `sonstiges`);
- `checked_on` (Ausstellungs- oder Prüfdatum, Pflicht), `valid_until` (optional);
- Datei: `content_type`, `filename`, `size_bytes`, `data` — alle nullbar, aber nur bei `fuehrungszeugnis` darf die Datei fehlen („nur eingesehen“);
- `note`, `created_by`, `created_at`.

Erlaubte Dateien wie bei Kundendokumenten (PDF, JPEG, PNG; gleiche Größengrenze). Anders als bei Kunden darf die Anwendung Dokumente löschen, weil eine Kraft ein ersetztes Dokument nicht aufbewahren muss.

`employee_document_intervals` je Mandant: `kind`, `months` (1–120). Fehlt eine Zeile, gilt die Vorgabe: `fuehrerschein`, `fuehrungszeugnis`, `erste_hilfe` je 24 Monate, alle anderen ohne Prüfabstand.

## Wiedervorlage

Maßgeblich ist je Kraft und Art das Dokument mit dem spätesten `checked_on`; ältere bleiben als Verlauf sichtbar.

- Wiedervorlage = `valid_until`, wenn eingetragen, sonst `checked_on` + Prüfabstand, sonst keine.
- Die API liefert je Kraft `documentReminders` (Art, Wiedervorlage, Tage bis dahin). Die App zeigt sie in der Mitarbeiterliste neben den ablaufenden Qualifikationen (#517) mit derselben 60-Tage-Grenze und derselben Darstellung. Eine Abfrage `GET /employees?reminders=due` liefert alle Kräfte mit fälliger oder überfälliger Wiedervorlage.
- Ein geänderter Prüfabstand wirkt sofort auf alle Dokumente ohne `valid_until`.

## Fehlende Nachweise

Abgeleitet, nicht gespeichert: `schwerbehindertennachweis` fehlt bei Schwerbehinderung ja; `berufsurkunde` fehlt bei Basisqualifikation; `rv_befreiung` fehlt bei Minijob mit Befreiung ja. Die Art `berufsurkunde` bietet die App nur an, wenn die Kraft die Basisqualifikation hat; die API nimmt sie trotzdem an, damit ein später entferntes Kreuz kein Dokument ungültig macht.

## Rechte

Lesen mit `personalakte.lesen`, Hochladen, Ändern von Datum und Notiz sowie Löschen mit `personalakte.bearbeiten`, Prüfabstände mit dem Recht, Betriebsdaten zu pflegen. Wer nur `mitarbeitende.lesen` hat, sieht in der Liste die Warnung mit Art und Datum, aber keine Datei; so sieht eine Teamleitung, dass Petras Führerschein geprüft werden muss.

## Datenschutz und Aufbewahrung

- Führungszeugnis: Der Betrieb soll nur festhalten, dass und wann er es eingesehen hat. Die App schlägt deshalb „nur eingesehen“ vor; eine Datei ist möglich, wenn der Betrieb sie aufbewahren muss.
- Schwerbehindertennachweis ist ein Gesundheitsdatum (Art. 9 DSGVO), Personalausweis und Krankenversicherungskarte enthalten Identifikationsnummern. Alle Dokumente stehen nur mit `personalakte.lesen` bereit; jeder Abruf einer Datei landet im Zugriffsprotokoll wie bei Kundendokumenten.
- Die Dokumente gehören zur Datenauskunft und werden mit der Kraft gelöscht (`datenschutz-betroffenenrechte`). Assistent und MCP-Werkzeuge geben weder Dateien noch Inhalte aus, nur Art und Wiedervorlage.
- Backups enthalten die Dateien, weil sie in Postgres liegen; die Backup-Aufbewahrung gilt unverändert.

## Deployment

Eine Migration, keine neue Umgebungsvariable, kein neues Volume.
