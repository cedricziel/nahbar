# Proposal

## Why

Mitarbeitende sprechen sich heute außerhalb von Nahbar ab: Wer kann am Donnerstag übernehmen, wo steht das Auto, wann ist die Fortbildung. Diese Absprachen liegen auf privaten Geräten, neue Mitarbeitende fehlen in den Gruppen, und ausgeschiedene lesen weiter mit. Nahbar kennt bereits alle Zugänge des Personals und kann einen gemeinsamen Ort bieten, in dem jede Person ohne Einladung dabei ist.

## What Changes

- Neuer Bereich **Chat** mit dauerhaften **Räumen** in einer flachen Liste: in der Büro-App als Seite, in der Feld-App als eigener Reiter.
- Jeder Raum legt fest, wer automatisch dabei ist: **alle Mitarbeitenden**, **bestimmte Rollen** oder **bestimmte Personen**. Teams spielen dabei keine Rolle. Niemand muss eingeladen werden oder beitreten.
- Nachrichten mit Antworten, Reaktionen, Erwähnungen und Verweisen auf Einsätze. Ungelesenes und Erwähnungen sind je Raum sichtbar.
- Nachrichten lassen sich ohne Verbindung schreiben und werden später gesendet.
- Neue Berechtigungen für Lesen und Schreiben, Räume verwalten und Nachrichten löschen.
- Nachrichten bleiben unbefristet erhalten. Ein Mandant kann stattdessen eine Frist einstellen.

Nicht-Ziele: Push-Mitteilungen (Change `chat-push`), Zugriff über Assistent, MCP und Webhooks, Direktnachrichten, Dateien, Fotos und Sprachnachrichten, Anrufe, Bearbeiten gesendeter Nachrichten, Zugang für Kundinnen, Kunden und Angehörige, Räume nach Teamzugehörigkeit, inhaltliche Prüfung oder Warnungen beim Schreiben. Der Chat ersetzt weder Einsatznotizen noch Hinweise: Planänderungen meldet weiterhin nur die Glocke.

## Capabilities

### New Capabilities

- `chat`: Räume, automatische Mitgliedschaft, Nachrichten, Ungelesenes, Löschen und Aufbewahrung.

### Modified Capabilities

- `navigation-gruppen`: „Chat“ steht ungruppiert unter „Übersicht“.
- `teamuebergreifende-einsicht`: Ein Einsatzverweis im Chat zeigt Mitgliedern Tag, Uhrzeit und Leistung eines fremden Einsatzes.

Folgende Anforderungen stehen bisher nur in offenen Changes und sind dort direkt angepasst: `module-und-berechtigungen` (Standardrechte), `planveroeffentlichung` (Einsatzverweis), `feldapp` in `mvp-prototyp` (Konfliktliste), `bedienbare-oberflaeche` (Wischgesten), `implizite-protokollierung` (automatische Abfragen), `datenschutz-betroffenenrechte` (Nachrichten), `ereignisse-und-webhooks` (keine Chat-Ereignisse), `dunkles-thema` (Kernbildschirme).

## Impact

- **Backend:** neues Modul `chat`, neue Tabellen mit Mandantentrennung, neue Routen, Erweiterung von Datenauskunft und Aufbewahrungslauf.
- **Frontend:** Seite in der Büro-App, vierter Reiter in der Feld-App, neue Bausteine im Komponentenkatalog.
- **Deployment:** Migrationen und im Hive-Compose-Stack die Variable `CHAT_ENABLED` (Standard: an).
- **Datenschutz:** Räume können Gesundheitsangaben über Kundinnen und Kunden enthalten. Das Modul ist mit dem ersten Deploy für alle Mandanten aktiv; der Betreiber kann es für die ganze Installation abschalten. Die unbefristete Aufbewahrung MUST deshalb vor diesem Deploy durch die Datenschutzbeauftragte oder den Datenschutzbeauftragten bestätigt sein. Das Verarbeitungsverzeichnis erhält einen Eintrag.
