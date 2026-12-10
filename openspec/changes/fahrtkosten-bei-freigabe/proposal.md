# Fahrtkosten bei Arbeitszeitkontrolle und Freigabe

## Why

Die Büro-Navigation führt „Fahrtkosten“ heute in der Gruppe „Mitarbeiter“ (Capability `navigation-gruppen`, `apps/app/lib/screens/shell.dart:256`). Matthias hat am 10. Dezember 2026 auf die Frage A31 geantwortet:

> „Die Fahrtkostenabrechnung gehört thematisch zur Arbeitszeitkontrolle und Freigabe.“

Arbeitszeitkontrolle und Freigabe sind in Nahbar „Tagesprüfung“, „Unterschriften“ und „Monatsfreigabe“ in der Gruppe „Abrechnung“. Wer dort den Monat prüft und freigibt, prüft und genehmigt auch die Fahrten und Fahrtkostenabrechnungen.

## What Changes

- „Fahrtkosten“ steht in der Gruppe „Abrechnung“ direkt nach „Monatsfreigabe“ und vor „Rechnungen“.
- Die Gruppe „Mitarbeiter“ behält „Mitarbeitende“, „Dienstplan“, „Auslastung“ und „Urlaub“.
- Pfad `/travel`, Seitentitel, Untertitel und Rechte bleiben gleich. Die Teamleitung sieht „Fahrtkosten“ weiter, jetzt in „Abrechnung“.

## Nicht-Ziele

- Keine Antwort auf die Rückfrage R4 (Menüpunkt „Rechnungen“ bei abgeschaltetem Modul Abrechnung); das gebaute Verhalten bleibt.
- Keine Umbenennung der Gruppe „Abrechnung“ und keine eigene Gruppe „Freigabe“.
- Keine Änderung an der Fahrtkostenseite selbst, an Rechten oder Modulen.
