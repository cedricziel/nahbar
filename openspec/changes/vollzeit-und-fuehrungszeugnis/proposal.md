# Proposal

## Why

Matthias hat die Rückfragen A18 und A19 aus dem Antwortbogen beantwortet (`docs/feedback/2026-12-09-matthias-video.md`):

> **A18** Ab wie vielen Wochenstunden gilt jemand als Vollzeit? Vorschlag: 40.
> Antwort: „Vollzeit = 39,5 Stunden je Woche. Minijob: keine Antwort.“

> **A19** Führerschein alle 18 oder 24 Monate wieder vorlegen? Vorschlag: 24. Brauchen Erste Hilfe und Infektionsschutzbelehrung einen festen Prüfabstand? Führungszeugnis als Datei ablegen oder nur „eingesehen am“ vermerken?
> Antwort: „Führerschein 24 Monate; Erste Hilfe und Infektionsschutz prüft er noch. Führungszeugnis als Datei. Später: digitale Personalakte („digitaler Mitarbeiter“).“

Abgleich mit dem Code:

- Die Vollzeit-Wochenstunden sind je Mandant einstellbar, aber mit 40 vorgegeben (`apps/api/internal/db/migrations/071_employee_personnel.sql:16`, `apps/api/internal/api/employment.go:8`, `apps/app/lib/models.dart:74`). Die Spalte hat zwei Nachkommastellen, 39,5 ist also schon speicherbar.
- Der Führerschein hat schon 24 Monate als Vorgabe (Spec `mitarbeiter-dokumente`, Anforderung „Prüfabstand je Dokumentart“). Hier ändert sich nichts.
- Ein Führungszeugnis darf heute ohne Datei als „nur eingesehen“ gespeichert werden, und die App schlägt das sogar vor (`apps/api/internal/db/migrations/072_employee_documents.sql:25`, `apps/app/lib/screens/employee_documents.dart:262`). Matthias will die Datei ablegen.

## What Changes

- **Vollzeit 39,5 Stunden:** Die Vorgabe der Vollzeit-Wochenstunden wird 39,5. Mandanten, die noch auf der alten Vorgabe 40 stehen, bekommen mit der Migration 39,5; ihre Kräfte ohne Ehrenamt und Minijob mit 39,5 bis unter 40 Wochenstunden werden dabei Vollzeit. Ein selbst gesetzter Wert bleibt.
- **Führungszeugnis als Datei:** Auch ein Führungszeugnis braucht eine Datei. Die App bietet „nur eingesehen“ nicht mehr an. Bereits vermerkte Einsichten bleiben mit ihrer Wiedervorlage sichtbar, bis ein neues Führungszeugnis mit Datei sie ablöst.

## Nicht-Ziele

- Minijob als eigene Angabe: Matthias hat A18 dazu nicht beantwortet; Kontrollkästchen und Ableitung bleiben, wie sie sind.
- Prüfabstände für Erste Hilfe und Infektionsschutzbelehrung: Matthias prüfte sie noch, diese Änderung ließ beide unverändert (Erste Hilfe 24 Monate, Infektionsschutz keiner). Seit dem Board vom 28.12.2026 gilt auch für Infektionsschutz die Vorgabe 24 Monate.
- Der Führerschein-Abstand ändert sich nicht (24 Monate sind schon Vorgabe).
- Digitale Personalakte („digitaler Mitarbeiter“): ausdrücklich später.
- Ein Führungszeugnis hochladen durch die Kraft selbst in der Feld-App.

## Capabilities

### New Capabilities

Keine.

### Modified Capabilities

- `mitarbeiter-erfassung`: Vorgabe der Vollzeit-Wochenstunden 39,5 statt 40 und Umstellung bestehender Mandanten.
- `mitarbeiter-dokumente`: Führungszeugnis nur noch als Datei; bestehende Einsichten bleiben lesbar.

## Impact

- **Backend:** Migration 080, Konstante der Vorgabe, Ablehnung eines neuen Dokuments ohne Datei für jede Art.
- **Frontend:** Vorgabe in `models.dart`, Eingabe „39,5“ in den Betriebsdaten, Option „nur eingesehen“ entfällt im Dokumentdialog.
- **Deployment:** nur die Migration; Hive-Compose-Stack unverändert.
