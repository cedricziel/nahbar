# Proposal

## Why

Nahbar speichert Gesundheitsdaten nach Art. 9 DSGVO (Pflegegrad, Notizen, Unterschriften, Fotos, Sprachmemos) von Kundinnen und Kunden sowie Daten von Mitarbeitenden. Für die Betroffenenrechte fehlen die Werkzeuge (#139):

- **Auskunft (Art. 15):** Die Daten einer Person lassen sich nicht exportieren. Auskunft wäre Handarbeit in der Datenbank.
- **Löschung (Art. 17):** Kunden und Mitarbeitende lassen sich weder löschen noch archivieren oder anonymisieren. Die Anforderung „Löschung und Aufbewahrung“ der Kundenverwaltung ist nicht umgesetzt. Der Löschjob entfernt nur Standortdaten.

## What Changes

- **Datenauskunft:** `office` und `pdl` laden für eine Kundin, einen Kunden oder eine Mitarbeiter:in ein ZIP herunter. Es enthält JSON mit Stammdaten, Kontakten, Zuordnungen, Einsätzen, Rechnungen, Mahnungen, Abwesenheiten, Fahrten, Reisekostenabrechnungen, Zugängen (ohne Passwort-Hashes, Schlüssel und Links) und den Audit-Einträgen zur Person, dazu die Dateien: Vertragsdokumente, Fotos, Sprachmemos und Unterschriften. Jeder Abruf steht im Audit-Trail.
- **Löschen oder Archivieren:** Eine Vorschau sagt, was mit dem Datensatz geschieht. Ein Datensatz ohne Belege wird endgültig gelöscht. Ein Datensatz mit Belegen wird archiviert: Er verschwindet aus Listen und Planung, ist nur noch lesbar, und alle Daten ohne Aufbewahrungspflicht werden sofort entfernt. Der Zugang wird gesperrt und pseudonymisiert. Rechnungen bleiben unverändert. Beides ist endgültig und verlangt in der App die Eingabe des vollständigen Namens.
- **Aufbewahrungsfristen je Mandant:** Pflegedokumentation (Einsatznotizen, Unterschriften, Fotos, Sprachmemos), Standard 3 Jahre, und Abrechnungsunterlagen, Standard 8 Jahre (§ 147 AO, § 257 HGB, mindestens 8; Entscheidung der Planungstafel vom 28. Dezember 2026). Mandanten von vorher behalten ihre gespeicherte Frist von 10 Jahren, bis das Büro sie ändert. Beide Fristen laufen ab dem Ende des Kalenderjahres des letzten Belegs.
- **Löschjob:** Der bestehende tägliche Job (`internal/retention`) löscht bei archivierten Kunden nach Ablauf der Pflegefrist die Pflegedokumentation und anonymisiert archivierte Kunden und Mitarbeitende nach Ablauf aller Fristen: Name, Anschrift, Geburtsdatum, Versichertennummer und Dokumente werden ersetzt oder gelöscht, Beträge bleiben. `cmd/retention` führt ihn auch von Hand aus.
- **App:** Kunden- und Mitarbeiterakte bekommen „Datenauskunft (ZIP)“ und „Löschen / Archivieren“ mit Vorschau und Namensbestätigung. Die Listen zeigen auf Wunsch das Archiv. Die Mandanteneinstellungen zeigen und ändern die Fristen.
- Verarbeitungsverzeichnis: Löschfristen und Betroffenenrechte nachgetragen.

Nicht-Ziele: Selbstauskunft durch die betroffene Person in der App, Berichtigung und Einschränkung (Art. 16, 18) als eigene Abläufe, Datenübertragbarkeit in einem Fremdformat (Art. 20), Wiederherstellen archivierter Datensätze, Löschen einzelner Einsätze oder Rechnungen, Löschfristen für Benutzerkonten ohne Kunden- oder Mitarbeiterbezug, Löschen von Einträgen aus Backups.

## Capabilities

### New Capabilities

- `datenschutz-betroffenenrechte`: Datenauskunft, Löschen und Archivieren mit Aufbewahrungsfristen, Anonymisierung nach Fristablauf.

### Modified Capabilities

Keine. Die Anforderung „Löschung und Aufbewahrung“ der Kundenverwaltung liegt noch im unarchivierten Change `mvp-prototyp`; dieser Change setzt sie um und erweitert sie auf Mitarbeitende.

## Impact

- **Backend:** neues Paket `internal/erasure`, Handler für Export und Löschung, Migration `021_data_subject_rights.sql`, neue Routen in `server.go` und in der Routentabelle der Sicherheitstests, Erweiterung von `internal/retention` und `cmd/retention`.
- **Frontend:** Kunden- und Mitarbeiterakte, Listen, Mandanteneinstellungen, `api_client.dart`.
- **Deployment:** Die Migration läuft beim Start des Hive-Stacks mit. Keine neuen Umgebungsvariablen; der Löschjob läuft mit dem bestehenden Zeitplan der API, auch wenn `RETENTION_LOCATION_DAYS=0` die Standortlöschung abschaltet.
- **Datenschutz/Aufbewahrung:** siehe `design.md`.
