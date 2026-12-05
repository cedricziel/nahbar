# Proposal

## Why

Die Feld-App kennt nur Einsätze: Check-in und Check-out je Kunde. Die Arbeitszeit einer Betreuungskraft beginnt aber schon zu Hause oder im Büro und läuft über Fahrten zwischen den Einsätzen weiter. Heute gibt es keinen Arbeitstag, keinen Startort und keinen Weg, einen vergessenen Start nachzutragen. Die Teamleitung kann Zeiten nicht prüfen, und es fehlt die Grundlage für Arbeitszeitkonten (Job J9). Die Boardstory S3 („Petra startet ihre Arbeitszeit in der App und fährt von zu Hause zum ersten Einsatz bei Frau Meier“) und S5 AK3 („Fahrt zum nächsten Kunden läuft als Arbeitszeit weiter“) beschreiben das.

## What Changes

- **Arbeitstag:** Eine Betreuungskraft startet ihre Arbeitszeit mit einem Tipp und beendet sie am Tagesende. Je Mitarbeiter:in gibt es höchstens einen offenen Arbeitstag. Er läuft über alle Einsätze und Fahrten des Tages weiter; der Stopp eines Einsatzes beendet ihn nicht.
- **Startort:** Beim Start wählt die Betreuungskraft „Zuhause“ oder „Büro“. Der Startort wird am Arbeitstag gespeichert und der Teamleitung angezeigt. Die Fahrtkosten bleiben beim Günstigkeitsprinzip (`fahrtkosten`, Fahrtenlogik): maßgeblich ist die kürzere Strecke, nicht der gewählte Startort. Das AK S3 AK3 ist dort bereits spezifiziert und hier nicht neu geregelt.
- **Nachtrag:** Hat eine Betreuungskraft den Start vergessen, trägt sie ihn mit Uhrzeit und Startort nach. Der Arbeitstag ist als „nachgetragen“ gekennzeichnet, und die Teamleitung sieht das Kennzeichen in der Liste der Arbeitstage.
- **Korrektur:** Teamleitung (für ihr Team), Büro und Pflegedienstleitung korrigieren Start, Ende und Startort eines Arbeitstags mit Pflichtgrund. Jede Änderung steht mit altem und neuem Wert, Person und Grund im Audit-Protokoll und im Änderungsverlauf.
- **App:** Schaltflächen „Von zu Hause starten“ und „Vom Büro starten“ im Tagesplan, „Arbeitstag beenden“ und „Start nachtragen“; für die Teamleitung eine Liste der Arbeitstage mit den Kennzeichen „nachgetragen“ und „korrigiert“ und der Aktion „Korrigieren“.

Nicht-Ziele:

- Keine Arbeitszeitkonten, Soll-Ist-Vergleiche, Überstunden oder Pausenregeln; das folgt, wenn die Arbeitstage vorliegen.
- Keine Standortverfolgung. Der Startort ist eine Auswahl, kein Geotag; Geotagging bleibt auf Check-in und Check-out der Einsätze beschränkt (`fahrtkosten`).
- Keine Änderung der Fahrtkostenberechnung und keine Fahrten aus dem Arbeitstag.
- Keine Korrektur durch Betreuungskräfte selbst und kein Löschen von Arbeitstagen.
- Keine Freigabe der Arbeitszeit zur Abrechnung (Boardstory S8).
- Absage und Ausfall von Einsätzen gehören zu `einsatzkorrekturen`.

## Capabilities

### New Capabilities

- `arbeitszeit`: Arbeitstag mit Start, Startort, Nachtrag und Korrektur.

### Modified Capabilities

Keine.

## Impact

- **Backend:** neue Tabelle für Arbeitstage (mit Änderungsverfolgung und Audit-Protokoll), Routen unter `/work-days`, neue Berechtigung `arbeitszeit.korrigieren` (Teamleitung für das Team, Büro und Pflegedienstleitung für alle), deutsche Meldungen.
- **Frontend:** Tagesplan der Feld-App, Liste der Arbeitstage für die Teamleitung, `AppState`/`ApiClient`, Offline-Warteschlange (Start und Ende mit Idempotenzschlüssel).
- **Deployment:** nur die Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** Arbeitstage sind Beschäftigtendaten. Sie enthalten Uhrzeiten und die Auswahl „Zuhause“ oder „Büro“, aber keine Koordinaten und keine Adresse. Sie unterliegen derselben Aufbewahrung wie Einsatzzeiten; die Teamleitung sieht nur ihr Team.
