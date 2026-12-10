# Rückmeldung von Matthias aus zwei Bildschirmvideos (9. Dezember 2026)

Matthias hat Nahbar in zwei Bildschirmaufnahmen mit seinem bisherigen
Programm und seinen Excel-Listen verglichen. Die Aufnahmen zeigen Daten aus
seinem Betrieb. Diese Zusammenfassung gibt sie nur sinngemäß wieder und
enthält keine Namen, Anschriften oder Versichertennummern.

Status je Punkt:

- **vorhanden:** Nahbar kann das schon; die Fundstelle steht dabei.
- **Spec:** eine OpenSpec-Änderung beschreibt das Verhalten; Builder setzen sie
  testgetrieben um.
- **Entscheidung:** Matthias muss erst eine Frage beantworten. Die Frage steht
  unter „Fragen an Matthias“.

## Video 1: Kunden, Leistungen, Leistungsnachweis, Abrechnung

| Punkt                                                                                                                                                                                                                                                       | Status                                                                                                        |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| Geburtsdatum ohne Trennzeichen tippen (`12011936`), Kalender öffnet nahe 1940                                                                                                                                                                               | Spec `kunden-eingabehilfen` (#520)                                                                            |
| Ort aus der Postleitzahl ergänzen                                                                                                                                                                                                                           | Spec `kunden-eingabehilfen` (#520)                                                                            |
| Prüfung der Versichertennummer (ein Buchstabe, neun Ziffern)                                                                                                                                                                                                | vorhanden, bleibt                                                                                             |
| Felder der Checkliste Erstgespräch: E-Mail für Rechnungen, Wegbeschreibung, ambulanter Dienst im Haus, Hausarzt, „Was ist zu tun“, Absprachen, gesundheitliche Besonderheiten als Textbausteine, „Woher kennen Sie uns?“, privat oder gesetzlich versichert | Spec `kunden-erstgespraech` (#525)                                                                            |
| Angehörige mit vollständigen Kontaktdaten und Kennzeichen „mit Vollmacht / Betreuer“                                                                                                                                                                        | vorhanden (Bevollmächtigte, PR #518)                                                                          |
| Gewünschte Tage und Häufigkeit                                                                                                                                                                                                                              | vorhanden als Betreuungsbedarf; neue Rhythmen in `planungsrhythmus-bedarf` (#531)                             |
| Gewünschte Budgets (Privat, § 45b, § 45a, Verhinderungspflege, Vorjahr, laufendes Jahr)                                                                                                                                                                     | Entscheidung F1                                                                                               |
| Foto des Kunden                                                                                                                                                                                                                                             | Spec `kundenfoto` (#528); Rückfrage F14                                                                       |
| Rhythmen wie im bisherigen Programm: täglich, jeden n. Tag, Werktage, Sonn- und Feiertage, jede n. Woche mit Wochentagen, monatlich, nach Bedarf, „nicht an Feiertagen“                                                                                     | Specs `planungsrhythmus-serien` (#523) und `planungsrhythmus-bedarf` (#531); Entscheidungen F2, F3            |
| Anfahrtspauschale automatisch zu „Unterstützung im Alltag“                                                                                                                                                                                                  | Spec `anfahrtspauschale` (#521); Entscheidung F4                                                              |
| Meldung „Das Ende darf nicht in der Zukunft liegen“                                                                                                                                                                                                         | vorhanden, keine Beanstandung                                                                                 |
| Einsatzplanung und Dienstplanung trennen                                                                                                                                                                                                                    | später, nicht in dieser Runde                                                                                 |
| Budgetübersicht mit Prognose aus geplanten Einsätzen und Warnung vor dem Ausschöpfen vor Jahresende                                                                                                                                                         | Spec `budget-prognose` (#524); Umfang F1                                                                      |
| Budgetsteuerung als Unterpunkt beim Kunden                                                                                                                                                                                                                  | Spec `navigation-gruppen` (#522)                                                                              |
| Budgets getrennt je Kostenträger mit Finanzierungsreihenfolge („Abrechnungskaskade“)                                                                                                                                                                        | Entscheidung F1                                                                                               |
| Vertrag, Kostenvoranschlag, Abtretungserklärung und Anträge aus dem Kunden erzeugen                                                                                                                                                                         | Entscheidung F5                                                                                               |
| Leistungsnachweis als Monatsblatt mit Tagesraster, Zeile Anfahrt, Minuten, Beginn, Ende, Handzeichen, Vertragsart statt „Selbstzahler“, Versichertennummer                                                                                                  | Spec `leistungsnachweis-vordruck` (#529); Entscheidung F6                                                     |
| Kunde unterschreibt jeden Einsatz in der App                                                                                                                                                                                                                | vorhanden (Unterschrift beim Einsatz, Änderung `leistungsfreigabe`)                                           |
| Menü gruppieren: Kunde, Abrechnung, Mitarbeiter                                                                                                                                                                                                             | Spec `navigation-gruppen` (#522); Rückfrage F14                                                               |
| Tagesprüfung als Soll-Ist-Zeitstrahl je Betreuungskraft mit Tabelle                                                                                                                                                                                         | Spec `tagespruefung-zeitstrahl` (#526); Rückfrage F14                                                         |
| Teilzahlung erfassen                                                                                                                                                                                                                                        | vorhanden (Zahlungseingänge, Änderung `zahlungen-und-budgetaufteilung`)                                       |
| Zahltermin, Mahnsperre, Rest auf die Folgerechnung übertragen                                                                                                                                                                                               | Spec `rechnung-mahnsperre-uebertrag` (#534); Zahltermin bisher fest 14 Tage nach Ausstellung; Entscheidung F7 |

## Video 2: Mitarbeitende, Auslastung, Urlaub, Fahrtkosten, Feld-App

| Punkt                                                                                                                                                                                                                                  | Status                                                                                                           |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| Statt Beschäftigungsart nur Ankreuzfeld „Ehrenamt“, Wochenstunden in Prozent oder Stunden, Urlaub fest 30 Tage, Ankreuzfeld Basisqualifikation                                                                                         | Spec `mitarbeiter-erfassung` (#527); Urlaub 30 Tage ist schon vorbelegt; Entscheidung F8                         |
| Personalbogen: Geburtsname, Geschlecht, Familienstand, Geburtsort, Staatsangehörigkeit, Anschrift, Kontakt, Schwerbehinderung mit Nachweis, frühere Beschäftigung, Notfallkontakt, Versicherungsdaten, Bankverbindung, Minijob-Angaben | Spec `mitarbeiter-erfassung` (#527); Urlaub 30 Tage ist schon vorbelegt                                          |
| Dokumente mit Wiedervorlage (Führerschein, Führungszeugnis, Erste Hilfe, Infektionsschutzbelehrung, Ausweis, Krankenversicherungskarte, Berufsurkunde)                                                                                 | Spec `mitarbeiter-dokumente` (#532); Entscheidung F9                                                             |
| Vertragsdaten für die Steuerberatung (Tätigkeit, Stundenlohn, Monatsgehalt, Beginn, Probezeit, Vertragsende)                                                                                                                           | Entscheidung F10                                                                                                 |
| Auslastungsplaner wie seine Excel-Liste: gerade und ungerade Woche, Fahrzeit automatisch                                                                                                                                               | Entscheidung F11; Soll-Ist-Differenz je Kraft vorhanden (Auslastung)                                             |
| Urlaubsantrag mit Status beantragt, genehmigt, abgelehnt                                                                                                                                                                               | vorhanden                                                                                                        |
| Jahresplaner für Urlaub                                                                                                                                                                                                                | Spec `urlaub-jahresplaner` (#530)                                                                                |
| Regelwerk für die Urlaubsgenehmigung                                                                                                                                                                                                   | Entscheidung F12                                                                                                 |
| Fahrten je Mitarbeiter von Kunde zu Kunde, Abrechnung als PDF oder CSV                                                                                                                                                                 | vorhanden: Fahrten je Tag von zu Hause oder Büro über die Kunden zurück, Abrechnung mit Genehmigung, PDF und CSV |
| Fahrtkostenabrechnung nach der Genehmigung vom Mitarbeiter unterschreiben lassen                                                                                                                                                       | Spec `fahrtkostenabrechnung-unterschrift` (#533)                                                                 |
| Fahrtkosten an die Buchhaltungssoftware übergeben                                                                                                                                                                                      | Entscheidung F13                                                                                                 |
| Feld-App: Leistung, Einsatz starten, Navigation, Unterschrift, Foto                                                                                                                                                                    | vorhanden, ohne Beanstandung                                                                                     |

## Fragen an Matthias

Die Specs enthalten für jede Frage einen Vorschlag; Builder setzen ihn um,
solange Matthias nichts anderes sagt. Punkte ohne Spec warten auf die Antwort.

### F1 Budgets und Finanzierungsreihenfolge

1. Welche Budgets wollen Sie im Erstgespräch erfassen (Privat, § 45b, § 45a,
   Verhinderungspflege, Budget Vorjahr und aktuelles Jahr)?
2. In welcher Reihenfolge werden diese Töpfe verbraucht, und soll die
   Budgetprognose sie alle einbeziehen? Heute rechnet sie nur mit dem
   Entlastungsbetrag nach § 45b.
3. Welche Budgets dürfen Sie 2027 nach dem PNOG abrechnen? Matthias will das
   im Video „nächste oder übernächste Woche“ wissen; danach richten wir die
   Budgetsteuerung aus.

### F2 Planungsrhythmus

1. Zählt bei „jeden Werktag“ der Samstag mit? Vorschlag: Montag bis Freitag.
2. Passt „monatlich“ als „am 1., 2., 3., 4. oder letzten Wochentag des Monats“
   (zum Beispiel jeden 1. Montag), oder brauchen Sie einen festen Kalendertag
   wie jeden 15.?
3. Soll ein Besuch, der wegen „Nicht an Feiertagen“ ausfällt, ersatzlos
   entfallen oder auf einen anderen Tag verlegt werden? Vorschlag: ersatzlos.

### F3 Weitere Felder des bisherigen Planungsdialogs

1. Was bedeuten für Sie die Einsatz-Slots 1–4, die Preiskategorie, „Leistung
   berechnen“ und „Keine Folgeverordnung“, und brauchen Sie davon etwas?
2. Soll der Kundenimport auch „werktags“, „täglich“ oder „monatlich“ verstehen?

### F4 Anfahrtspauschale

1. Wie hoch ist die Pauschale, und ist sie mit der Pflegekasse als Teil der
   Leistung nach § 45b SGB XI vereinbart?
2. Fällt sie bei Doppelbesetzung einmal je Einsatz oder je Kraft an?
   Vorschlag: einmal je Einsatz.
3. Fällt sie bei einem Ausfall (kurzfristige Absage) an, obwohl die Kraft
   angefahren ist? Vorschlag: nein.
4. Wird eine Leistung deaktiviert, die noch als Zusatz (Anfahrt) an einer
   anderen hängt, rechnet Nahbar den Zusatz heute weiter ab. Soll das so
   bleiben, oder soll die Deaktivierung dann verweigert werden?

### F5 Dokumente aus dem Kunden erzeugen

1. Welche Dokumente soll Nahbar erzeugen (Vertrag, Kostenvoranschlag,
   Abtretungserklärung, welche Anträge), und können Sie uns Ihre aktuellen
   Vorlagen ohne Kundendaten schicken?

### F6 Leistungsnachweis

1. Darf die Unterschriftszeile der Einrichtung entfallen, oder verlangt eine
   Pflegekasse sie? Vorschlag: sie bleibt, bis Sie es bestätigen.
2. Gibt es Leistungen nach § 45a SGB XI (Umwandlungsanspruch), die als eigene
   Vertragsart im Kopf stehen müssen?

### F7 Rechnungsübertrag und Mahnsperre

1. Passt es so: Der offene Rest wird auf der alten Rechnung als „übertragen“
   ausgebucht und steht als eigene Position in der nächsten Rechnung an
   denselben Empfänger, auch bei Pflegekassen?
2. Bestätigt Ihre Steuerberatung, dass die Übertragsposition nicht erneut als
   Erlös gebucht wird?
3. Brauchen Sie die Mahnsperre auch für einen ganzen Kunden oder Kostenträger,
   nicht nur je Rechnung?

### F8 Mitarbeitende anlegen

1. Brauchen Sie die Unterscheidung „Minijob“ noch, oder reicht neben
   „Ehrenamt“ die Ableitung Voll- oder Teilzeit aus den Wochenstunden?
2. Wie viele Wochenstunden gelten bei Ihnen als Vollzeit? Vorschlag: 40.

### F9 Wiedervorlage von Dokumenten

1. Soll der Führerschein alle 18 oder alle 24 Monate wieder vorgelegt werden?
   Vorschlag: 24.
2. Brauchen Erste Hilfe und Infektionsschutzbelehrung einen festen Prüfabstand?
3. Wollen Sie Führungszeugnisse als Datei ablegen oder nur vermerken, dass Sie
   sie eingesehen haben?

### F10 Vertragsdaten für die Steuerberatung

1. Welche Vertragsdaten (Tätigkeit, Stundenlohn, Monatsgehalt, Beginn,
   Probezeit, Vertragsende) braucht Ihre Steuerberatung, und in welcher Form
   sollen sie dorthin gehen?

### F11 Auslastungsplaner

1. Soll Nahbar Ihre Excel-Planung mit gerader und ungerader Woche nachbilden,
   oder reicht der Dienstplan mit 14-tägigen Serien plus Soll-Ist-Summe je
   Kraft?
2. Welche Fahrzeit soll automatisch dazukommen: nur Büro zum ersten Kunden und
   von Kunde zu Kunde, und nach Routenplaner oder pauschal je Einsatz?

### F12 Regelwerk für die Urlaubsgenehmigung

1. Nach welchen Regeln darf ein Antrag genehmigt werden, zum Beispiel höchstens
   wie viele Kräfte eines Teams gleichzeitig, Sperrzeiten oder Vorrang für
   Eltern in den Schulferien? Offene Punkte zu Übertrag und Eintritt stehen in
   `docs/offene-entscheidungen-urlaub.md`.

### F13 Fahrtkosten an die Buchhaltung

1. Die Buchhaltung läuft über ADDISON, die Zahlungsfreigabe über ADDISON
   Connect. Welches Importformat nimmt Ihre ADDISON-Installation an (zum
   Beispiel ein Buchungsstapel als CSV), und gehen dort auch die
   Kundenrechnungen hin?
2. Darf das Büro Fahrtkosten erst exportieren oder auszahlen, wenn die Kraft
   unterschrieben hat?

### F14 Kleinere Rückfragen

1. Reicht beim Kundenfoto die Bestätigung des Büros, dass die Einwilligung
   vorliegt, oder soll die unterschriebene Einwilligung hochgeladen werden?
2. Soll die Feld-App den Hausarzt mit Telefonnummer zeigen, etwa für Notfälle?
3. Soll die Tagesprüfung geplante Dienste oder Schichten zeigen, oder reicht
   der geplante Arbeitstag vom ersten bis zum letzten Einsatz?
4. Passt die Menüzuordnung „Tagesprüfung unter Abrechnung“ und „Fahrtkosten
   unter Mitarbeiter“ zu Ihrem Ablauf im Büro?
5. Wenn das Modul Abrechnung abgeschaltet ist, verschwindet heute auch
   „Rechnungen“ aus dem Menü. Passt das?
