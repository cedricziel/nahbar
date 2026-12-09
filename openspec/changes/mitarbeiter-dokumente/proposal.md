# Proposal

## Why

Matthias führt zu jeder Kraft Unterlagen, die er in festen Abständen neu prüfen muss (Video-Feedback vom 09.12.2026): den Führerschein alle eineinhalb bis zwei Jahre, das Führungszeugnis alle zwei Jahre, dazu Erste Hilfe und Infektionsschutzbelehrung. Heute liegen diese Unterlagen außerhalb von Nahbar, und die Wiedervorlage hängt an seinem Gedächtnis.

Nahbar kennt bisher nur Qualifikationen mit Ablaufdatum: Die Mitarbeiterliste warnt 60 Tage vor dem Ablauf (#517). Dokumente gibt es nur bei Kunden (`client_documents`). Diese Änderung führt Dokumente für Mitarbeitende ein und hängt ihre Wiedervorlage an dieselbe Warnung.

## What Changes

- **Dokumente je Kraft** mit einer Art aus fester Liste: Führerschein, Führungszeugnis, Erste Hilfe, Infektionsschutzbelehrung, Krankenversicherungskarte, Personalausweis, Berufsurkunde oder Fortbildungsnachweis, Schwerbehindertennachweis, Befreiung von der Rentenversicherung, Geburtsurkunde eines Kindes und Sonstiges. Hepatitis- und Corona-Nachweise werden nicht angeboten.
- **Wiedervorlage:** Je Art legt der Betrieb einen Prüfabstand in Monaten fest (Vorgabe: Führerschein, Führungszeugnis und Erste Hilfe je 24 Monate, sonst keiner). Die Wiedervorlage ist das Ausstellungs- oder Prüfdatum plus Abstand, oder ein eingetragenes „gültig bis“.
- **Warnung:** Die Mitarbeiterliste und die Mitarbeiterseite warnen 60 Tage vor einer Wiedervorlage und nach ihrem Ablauf, wie heute bei Qualifikationen.
- **Fehlende Nachweise:** Hat eine Kraft „Schwerbehinderung: ja“, „Basisqualifikation“ oder „Befreiung von der Rentenversicherung: ja“ (Änderung `mitarbeiter-erfassung`), fehlt aber der passende Nachweis, warnt Nahbar „Nachweis fehlt“.
- **Führungszeugnis nur einsehen:** Statt einer Datei kann das Büro „eingesehen am“ vermerken.

Nicht-Ziele: Erinnerungen per E-Mail oder Hinweis in der App, Hochladen durch die Kraft selbst in der Feld-App, Texterkennung aus dem Dokument, Versand an die Steuerberatung, Dokumentvorlagen zum Ausfüllen.

## Capabilities

### New Capabilities

- `mitarbeiter-dokumente`: Unterlagen einer Kraft mit Prüfabstand, Wiedervorlage und Hinweis auf fehlende Nachweise.

### Modified Capabilities

Keine.

## Impact

- **Voraussetzung:** Änderung `mitarbeiter-erfassung` (Berechtigungen `personalakte.lesen` und `personalakte.bearbeiten`, Felder Schwerbehinderung, Basisqualifikation, Befreiung von der Rentenversicherung).
- **Backend:** Tabellen `employee_documents` und `employee_document_intervals` (Migration), Routen zum Hochladen, Lesen, Löschen und für die Prüfabstände.
- **Frontend:** Abschnitt „Dokumente“ auf der Mitarbeiterseite, Einstellung der Prüfabstände, Warnungen in der Mitarbeiterliste.
- **Deployment:** nur die Migration; Dateien liegen in Postgres wie Kundendokumente, der Hive-Compose-Stack bleibt unverändert. Das Datenbank-Volume wächst um die Dateien.
- **Datenschutz:** siehe `design.md`.
