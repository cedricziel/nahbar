# Design

## Kontext

Kundendokumente liegen in `client_documents` (Migration 019) als `BYTEA` in Postgres. Die Anwendungsrolle darf dort nur einfügen und lesen; Dokumente sind unveränderlich. Einsatzanhänge prüfen den Dateityp über die ersten Bytes (`handlers_attachments.go`). Der gemeinsame `Avatar` in `apps/app/lib/widgets.dart` zeigt Initialen und wird in Kundenliste, Kundenseite und Feld-App genutzt.

## Entscheidungen

### Eigene Tabelle statt Dokumentart

Ein Foto wird ersetzt und entfernt, ein Vertragsdokument nicht. Eine neue Dokumentart in `client_documents` würde `DELETE`/`UPDATE` für die ganze Tabelle verlangen. Deshalb eine eigene Tabelle nach demselben Muster:

`client_photos (tenant_id, client_id PRIMARY KEY mit tenant_id, content_type, size_bytes, data BYTEA, consent_confirmed_by, created_at)` mit RLS wie `client_documents`, Fremdschlüssel auf `clients` mit `ON DELETE CASCADE`, Rechte `SELECT, INSERT, UPDATE, DELETE` für `matthias_app`. Ersetzen ist ein Upsert. Der Änderungsverlauf erfasst die Zeile über `track_entity` ohne die Spalte `data` (nur Zeitpunkt, Größe und wer).

### Routen und Rechte

- `PUT /api/v1/clients/{id}/photo` (multipart, Feld `photo`, Feld `consent=true` Pflicht): Recht `kundendokumente.hochladen`.
- `GET /api/v1/clients/{id}/photo`: `klienten.lesen` im eigenen Umfang oder Feldkraft mit eigenem veröffentlichtem Einsatz bei diesem Kunden; sonst `404` (kein Hinweis, ob ein Foto existiert). Antwort mit `Cache-Control: private, max-age=300` und `ETag`.
- `DELETE /api/v1/clients/{id}/photo`: `kundendokumente.hochladen`.
- Kundenantworten tragen `hasPhoto` und `photoVersion` (für den Cache der App).

### Grenzen

JPEG oder PNG, erkannt an den ersten Bytes; höchstens 5 MB. Größere oder andere Dateien → `422` mit deutscher Meldung. Kein serverseitiges Verkleinern in dieser Änderung; die App zeigt das Bild skaliert. Sollte die Ladezeit in der Feld-App stören, folgt ein Vorschaubild als eigene Änderung.

### Datenschutz und Aufbewahrung

- Ein Foto ist personenbezogen, aber kein Gesundheitsdatum. Rechtsgrundlage ist die Einwilligung der Kundin; das Büro bestätigt sie beim Hochladen, Nahbar speichert, wer sie bestätigt hat. Widerruft die Kundin, entfernt das Büro das Foto.
- Kundenzugänge erhalten das Foto nicht (Nicht-Ziel), Feldkräfte nur bei eigenem veröffentlichtem Einsatz.
- Auskunft (Art. 15) legt das Foto als Datei ins ZIP. Löschen und Anonymisieren des Kunden entfernen die Zeile; der Änderungsverlauf enthält nie den Bildinhalt.
- Abrufe des Fotos stehen nicht einzeln im Zugriffsprotokoll; das Öffnen der Kundenseite steht dort bereits.

## Deployment

Eine Migration. Fotos vergrößern die Datenbank um höchstens 5 MB je Kunde, bei 60 Kunden also höchstens 300 MB; die Sicherung (`automatische-backups`) erfasst sie mit.
