# Design

## Inhalt

Die Abschnitte und Felder sind dieselben im PDF und im CSV. Ein leeres Feld steht im PDF als „–“, im CSV als leere Zelle.

1. **Stammdaten:** Vorname, Nachname, Geburtsdatum, Anschrift, Telefon, E-Mail, Team, Standort.
2. **Vertrag:** Eintritt, befristet bis, Austritt, Beschäftigungsart (Vollzeit, Teilzeit, Minijob, Ehrenamt), Wochenstunden, Anteil an der Vollzeit, Urlaubstage, Basisqualifikation.
3. **Personalangaben** (alle Felder der Anforderung „Personalangaben“): Geburtsname, Geschlecht, Familienstand, Geburtsort, Staatsangehörigkeit, private Anschrift, privates Telefon, private E-Mail, Notfallkontakt, Schwerbehinderung mit Grad, frühere Beschäftigung, Krankenkasse, Sozialversicherungsnummer, Steuer-ID, IBAN, Kontoinhaber. Bei Minijob kommen „Weiterer Minijob“ und „Befreiung von der Rentenversicherung“ hinzu.
4. **Lohn:** Der heute gültige Eintrag mit Grundlohn, Zulage § 45b, Gesamtstundenlohn und Monatsgehalt, jeweils mit „gültig ab“. Das PDF zeigt dazu die ganze Historie, das CSV nur den gültigen Eintrag. Die Zulage kommt aus der Änderung `lohn-zulage-und-einsicht`; ist sie noch nicht gebaut, fehlen Zulage und Gesamtstundenlohn.

## API

- `GET /employees/{id}/personnel-sheet.pdf` liefert `application/pdf`, Dateiname `Personalbogen_<Nachname>_<Vorname>_<JJJJ-MM-TT>.pdf`. Gebaut wird es mit dem PDF-Paket, das Rechnungen und Mahnungen nutzt (`writePDF`, `handlers_invoice.go:889`).
- `GET /employees/personnel-sheets.csv` nimmt dieselben Filter wie die Mitarbeiterliste (Team, Standort, Beschäftigungsart, aktiv/ausgeschieden, Suche). Das Format ist UTF-8 mit BOM, Semikolon als Trenner, Beträge mit Dezimalkomma und Daten als TT.MM.JJJJ, wie die anderen CSV-Exporte. Der Dateiname lautet `Personalboegen_<JJJJ-MM-TT>.csv`. Eine Spalte „Stand“ trägt das Exportdatum.
- Beide Antworten tragen `Cache-Control: no-store`. Nahbar speichert die erzeugten Dateien nicht.

## Rechte

- Neue Berechtigung `personalbogen.exportieren` im Modul `kern`, ohne Reichweite. Die Vorlagen Büro, Geschäftsführung und Verwaltung haben sie, PDL, Teamleitung, Betreuungskraft und Kunde nicht.
- Zusätzlich verlangt die Route je Kraft `personalakte.lesen` und `verguetung.lesen` mit einer Reichweite, die die Kraft umfasst. Fehlt eines davon, antwortet die API mit `403`; beim CSV geschieht das, sobald eine Kraft der Auswahl nicht erlaubt ist. Ein Personalbogen ohne Lohn oder ohne Personalangaben wäre für die Steuerberatung unvollständig und soll nicht unbemerkt entstehen.
- Die App zeigt die Schaltflächen nur mit `personalbogen.exportieren`.

## Zugriffsprotokoll

Jeder Export erzeugt einen Eintrag im Zugriffsprotokoll mit Benutzer, Rolle, Zeitpunkt, Route, `Entity = "personnel_sheet"`, `EntityIDs` = den exportierten Kräften und Status. Fehlgeschlagene Versuche mit `403` stehen ebenfalls darin. Das Zugriffsprotokoll lässt sich nach `personnel_sheet` filtern, und die Mitarbeiterseite verlinkt auf die gefilterte Ansicht dieser Kraft. Das Protokoll gibt es schon (`accesslog.Entry` hat `EntityIDs`), es braucht keine neue Tabelle.

## Datenschutz und Aufbewahrung

- Der Export enthält Sozialversicherungsnummer, Steuer-ID, IBAN und gegebenenfalls ein Gesundheitsdatum (Schwerbehinderung). Rechtsgrundlage ist die Lohnabrechnung durch die Steuerberatung als Auftragsverarbeiterin des Betriebs. Dafür ist der Betrieb verantwortlich, nicht Nahbar.
- Nahbar hält keine Kopie. Die Datei existiert nur im Browser des Exportierenden. Die Einträge im Zugriffsprotokoll folgen dessen Aufbewahrung.
- Assistent, MCP und Webhooks bieten den Export nicht an (Anforderung „Personalangaben verlassen Nahbar nicht über Schnittstellen“).

## Deployment

Keine Migration, keine neue Umgebungsvariable. Der Hive-Compose-Stack bleibt unverändert.

## Tests

- Journey-Test `TestJourneyPersonalbogenExport` in `apps/api/internal/e2etest/journey_personalbogen_export_test.go`: Matthias (demo@) erfasst für Petra Personalangaben und Lohn, exportiert ihren Personalbogen als PDF und Team A als CSV und findet beide Exporte im Zugriffsprotokoll. Die PDL bekommt `403`.
- Story-Tests in `apps/api/internal/e2etest/story_personalbogen_export_test.go` (anfangs `pending`).
