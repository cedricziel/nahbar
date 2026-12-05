# Proposal

## Why

Heute wird ein Einsatz mit einer Unterschrift beim Check-out quittiert, und das Büro stellt Rechnungen aus, sobald Einsätze `completed` sind. Dazwischen fehlt, was Nicole für ihre Arbeit braucht:

- Frau Meier kann nur auf dem Gerät der Betreuungskraft unterschreiben, direkt nach dem Einsatz. Wer dort nicht unterschreibt, wird nie wieder gefragt, und der Leistungsnachweis eines Monats bleibt lückenhaft.
- Es gibt keinen Status „Leistungsnachweis liegt vor“. Unterschriften auf Papier lassen sich nicht vermerken. Nicole sieht nirgends, bei welcher Kundin Unterschriften fehlen; nur die Rechnungsvorschau zählt sie, und das Büro darf sie dort mit `confirmUnsigned` übergehen.
- Niemand prüft am Folgetag, ob Plan- und Ist-Zeit zusammenpassen. Abweichungen fallen erst bei der Rechnung auf.
- Der Monat wird nie abgeschlossen. Bis zur Rechnung lässt sich jeder Einsatz ändern, ohne dass der Ablauf davon weiß.

Die Stories S7, S8 und S9 des Planungsboards beschreiben den Ablauf: Kundin unterschreibt, Nicole prüft täglich, Nicole gibt den Monat zur Abrechnung frei, danach ist er gesperrt.

## What Changes

- **Unterschrift der Kundin je Einsatz:** Frau Meier unterschreibt in der App jeden abgeschlossenen Einsatz jederzeit, auch Wochen später, solange der Monat nicht gesperrt ist.
- **Leistungsnachweis je Kundin und Monat mit Status** `offen`, `freigegeben` (die Kundin hat den Monat unterschrieben, jeden Einsatz einzeln unterschrieben oder die Unterschrift liegt auf Papier vor) und `gesperrt` (nach der Monatsfreigabe).
- **Monatsunterschrift** der Kundin unter dem Leistungsnachweis und **Papiermarkierung** „Unterschrift liegt in Papierform vor“ durch Nicole, mit Eintrag im Audit-Protokoll.
- **Übersicht fehlender Unterschriften** je Monat für Nicole.
- **Tagesprüfung:** Nicole sieht am Folgetag alle Einsätze ihres Teams mit Plan- und Ist-Zeit, Abweichungen und Pflichtkommentare hervorgehoben, gibt Einsätze einzeln oder gesammelt frei (Prüfstatus `geprüft`) und korrigiert Zeiten mit Grund und Audit-Eintrag.
- **Monatsfreigabe:** Anfang des Folgemonats sieht Nicole alle Einsätze des Vormonats. Das System gibt den Monat nur frei, wenn jeder Einsatz geprüft und jede Unterschrift vorhanden ist, und nennt sonst das Offene. Danach ist der Monat gesperrt.
- **Sperre:** Änderungen an Einsätzen eines gesperrten Monats verlangen eine ausdrückliche Begründung und stehen im Audit-Protokoll; Kundin und Betreuungskraft ändern dort nichts mehr.
- **Voraussetzung der Abrechnung:** Rechnungen für Einsätze eines nicht gesperrten Monats werden nicht ausgestellt, ohne Bestätigungsmöglichkeit. Die Monatsabrechnung zeigt das als Hinderungsgrund (Erweiterung des Changes `monatsabrechnung`).
- Neue Berechtigung „Leistungen prüfen und freigeben“ (Umfang alle oder Team) für Büro, Pflegedienstleitung und Teamleitung.

Nicht-Ziele:

- Keine Teilfreigabe je Kundin: Fehlt bei einer Kundin die Unterschrift, bleibt der Monat im Umfang der Freigebenden offen. Eine Teilfreigabe wäre ein eigener Change.
- Kein Entsperren eines Monats. Änderungen in einem gesperrten Monat sind mit Begründung möglich, der Status bleibt `gesperrt`.
- Keine Erinnerungen an die Kundin per E-Mail, SMS oder Push (Kommunikation ist ein eigener Change).
- Keine Arbeitszeiterfassung (Start des Arbeitstags, Anfahrt) und kein Pflichtkommentar bei Abweichungen: beides gehört zu den Stories S3 und S5. Die Tagesprüfung zeigt vorhandene Kommentare an und hebt Abweichungen hervor.
- Keine Ausfallgebühr für kurzfristige Absagen (siehe `einsatzkorrekturen`).
- Keine qualifizierte elektronische Signatur; die Unterschrift bleibt ein gezeichnetes Bild wie im Check-out.

## Capabilities

### New Capabilities

- `leistungsfreigabe`: Unterschrift der Kundin, Leistungsnachweis-Status, Tagesprüfung, Monatsfreigabe und Monatssperre.

### Modified Capabilities

Keine. Der Change `monatsabrechnung` erhält einen zusätzlichen Hinderungsgrund; `einsatzkorrekturen` (Zeitkorrektur) bleibt unverändert und wird in der Tagesprüfung wiederverwendet.

## Impact

- **Backend:** Modul `einsaetze` (Unterschrift der Kundin, Prüfstatus, Tagesprüfung), neue Berechtigung im Katalog und in den Systemrollen, Prüfung der Sperre in allen Wegen, die Einsätze ändern (Check-in und Check-out, Korrektur, Absage, Nachtrag, Umplanung, Anhänge), Prüfung der Freigabe beim Ausstellen von Rechnungen.
- **Datenbank:** Migration für die Einsatzunterschrift der Kundin (Zeitpunkt, Herkunft), den Prüfstatus je Einsatz (wer, wann) und Leistungsnachweise je Kundin und Monat (Monatsunterschrift, Papiermarkierung, Sperre); alle neuen Tabellen laufen durch den Änderungsverlauf.
- **Frontend:** Kundenansicht „Meine Betreuung“ (Unterschrift), Seiten „Tagesprüfung“ und „Monatsfreigabe“ für Berechtigte, Einträge in Navigation und Befehlspalette.
- **Datenschutz:** Unterschriften haben Gesundheitsbezug und behalten die Aufbewahrung der Leistungsnachweise. Die Papiermarkierung speichert nur Person und Zeitpunkt, nicht das Papier.
- **Deployment:** eine Migration; der Hive-Compose-Stack bleibt unverändert. Zur Behandlung bestehender Monate siehe `design.md`.
