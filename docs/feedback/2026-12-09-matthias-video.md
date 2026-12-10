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
  unter „Fragen an Matthias“; zum Beantworten stehen alle offenen Fragen im
  „Antwortbogen für Matthias“ am Ende.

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

## Antwortbogen für Matthias

Alle offenen Fragen an einer Stelle, auch die zum Urlaub und die aus früheren
Runden. Matthias hat am 10. Dezember 2026 auf dem Planungsboard geantwortet; die Antworten stehen sinngemäß hinter „Antwort:“. Wo ein Vorschlag
steht, ist Nahbar heute so gebaut; ein „passt“ genügt dann. In Klammern steht,
wo die Frage ausführlicher beschrieben ist.

Am dringendsten sind A1, A8 und A17: Ohne sie bleiben die Budgetsteuerung, die
Höhe der Anfahrtspauschale und die Vertragsdokumente offen.

### Budgets

**A1** Welche Budgets dürfen Sie 2027 nach dem PNOG abrechnen? (F1.3)

> Antwort: offen; Matthias klärt das PNOG.

**A2** Welche Töpfe erfassen Sie im Erstgespräch (Privat, § 45b, § 45a,
Verhinderungspflege, Vorjahr, laufendes Jahr), in welcher Reihenfolge werden
sie verbraucht, und soll die Prognose alle einbeziehen? Heute rechnet sie nur
mit § 45b. (F1.1, F1.2)

> Antwort: offen.

**A3** Gibt es Leistungen nach § 45a SGB XI, die als eigene Vertragsart auf dem
Leistungsnachweis stehen müssen? (F6.2)

> Antwort: Nein. Die Vertragsgrundlage muss aber auf Leistungsnachweis und Rechnung stehen.

**A4** Ein Kunde kann „Entlastungsbetrag nicht genutzt“ haben. Soll das Folgen
haben, etwa keine Budgetwarnung oder Rechnungen nur an den Kunden? Vorschlag:
keine Folgen, nur die Anzeige.

> Antwort: Genau (Vorschlag).

### Planungsrhythmus

**A5** Zählt bei „jeden Werktag“ der Samstag mit? Vorschlag: Montag bis
Freitag. (F2.1)

> Antwort: Montag bis Freitag.

**A6** Ist „monatlich“ ein Wochentag (zum Beispiel jeder 1. Montag) oder ein
fester Kalendertag (jeden 15.)? Vorschlag: Wochentag. Fällt ein Besuch am
Feiertag ersatzlos aus? Vorschlag: ja. (F2.2, F2.3)

> Antwort: Nach Wochentag. Kollidiert ein Einsatz mit einem Feiertag, wird er als ungeplanter Einsatz markiert (nicht ersatzlos gestrichen).

**A7** Brauchen Sie aus dem bisherigen Programm die Einsatz-Slots 1–4, die
Preiskategorie, „Leistung berechnen“ oder „Keine Folgeverordnung“? Soll der
Kundenimport „werktags“, „täglich“ und „monatlich“ verstehen? (F3)

> Antwort zum Feld „Einsatz“: „Das Feld Einsatz steuert im Prinzip eine
> Zuordnung zwischen Mitarbeiter und Klient, damit man sagen kann: morgens
> Mitarbeiter X, abends Mitarbeiter Y. Das wird dann über diese Einsätze
> gesteuert.“ Umgesetzt als Spec `bedarf-einsaetze`.
>
> Noch offen: Preiskategorie, „Leistung berechnen“, „Keine Folgeverordnung“
> und die Frage zum Kundenimport.

### Anfahrtspauschale

**A8** Wie hoch ist die Pauschale, und ist sie mit der Pflegekasse als Teil der
Leistung nach § 45b vereinbart? (F4.1)

> Antwort: Aktuell 5 €; die Pflegekasse zahlt sie mit.

> Nachtrag (über Cedric): Wohnen zwei Kunden im selben Haushalt, etwa ein
> Ehepaar, betreut eine Kraft beide nacheinander. Der erste Kunde zahlt die
> volle Pauschale von 5 €, für den zweiten legt Matthias den Betrag von Hand
> fest. „Das ist quasi eine abweichende Vereinbarung dann.“ Umgesetzt im
> Change `anfahrtspauschale-abweichend`.

**A9** Fällt sie bei Doppelbesetzung einmal je Einsatz oder je Kraft an?
Vorschlag: einmal je Einsatz. Fällt sie bei kurzfristiger Absage an?
Vorschlag: nein. (F4.2, F4.3)

> Antwort: Rückfrage: „Was meinst du?“ Frage neu stellen.

> Antwort auf R1: Bei Doppelbesetzung zweimal, je Kraft, weil beide anfahren.
> Bei kurzfristiger Absage wird der Einsatz voll berechnet, und die
> Anfahrtspauschale kommt dazu. Umgesetzt in den Changes
> `anfahrtspauschale-abweichend` und `ausfall-volle-berechnung`.

**A10** Eine deaktivierte Leistung, die noch als Anfahrt an einer anderen hängt,
wird weiter abgerechnet. Soll das so bleiben, oder soll Nahbar die
Deaktivierung verweigern? Vorschlag: so lassen. (F4.4)

> Antwort: Rückfrage: „?“ Frage neu stellen.

> Antwort auf R2: Kommt bei Matthias nicht vor; Verhalten bleibt (Zusatz wird
> weiter berechnet).

### Leistungsnachweis und Rechnungen

**A11** Darf die Unterschriftszeile der Einrichtung entfallen? Vorschlag: sie
bleibt. (F6.1)

> Antwort: Bleibt. Sie flankiert den Freigabeprozess des Leistungsnachweises bei der Abrechnung.

**A12** Der offene Rest wird auf der alten Rechnung als „übertragen“ ausgebucht
und steht als eigene Position auf der nächsten Rechnung an denselben
Empfänger, auch bei Pflegekassen. Passt das, und bestätigt Ihre
Steuerberatung, dass der Übertrag nicht noch einmal als Erlös gebucht wird?
(F7.1, F7.2)

> Antwort: Rückfrage: „?“ Frage neu stellen.

> Antwort auf R3: Passt so, auch bei Pflegekassen. Die Steuerberatung
> bestätigt, dass der Übertrag nicht erneut als Erlös gebucht wird.

**A13** Brauchen Sie die Mahnsperre auch für einen ganzen Kunden oder
Kostenträger, nicht nur je Rechnung? Vorschlag: nur je Rechnung. (F7.3)

> Antwort: Nur je Rechnung.

**A14** Gilt die Monatsunterschrift des Kunden weiter, wenn danach ein Einsatz
des Monats korrigiert wird? Vorschlag: ja, der Änderungsverlauf zeigt die
Korrektur.

> Antwort: Genau (Vorschlag).

**A15** Welches Importformat nimmt Ihr ADDISON an (zum Beispiel Buchungsstapel
als CSV), und sollen dort auch die Kundenrechnungen hin? (F13.1)

> Antwort: Muss noch geklärt werden.

**A16** Darf das Büro Fahrtkosten erst auszahlen, wenn die Kraft unterschrieben
hat? Vorschlag: ja. (F13.2)

> Antwort: Ja.

### Dokumente

**A17** Welche Dokumente soll Nahbar aus dem Kunden erzeugen (Vertrag,
Kostenvoranschlag, Abtretungserklärung, Anträge)? Bitte schicken Sie uns Ihre
Vorlagen ohne Kundendaten. (F5)

> Antwort: Genau. Vorlagen kommen, sobald klar ist, welche Budgets wie bespielt werden können.

### Mitarbeitende

**A18** Brauchen Sie „Minijob“ noch als eigene Angabe? Ab wie vielen
Wochenstunden gilt jemand als Vollzeit? Vorschlag: 40. (F8)

> Antwort: Vollzeit = 39,5 Stunden je Woche. Minijob: keine Antwort.

**A19** Führerschein alle 18 oder 24 Monate wieder vorlegen? Vorschlag: 24.
Brauchen Erste Hilfe und Infektionsschutzbelehrung einen festen Prüfabstand?
Führungszeugnis als Datei ablegen oder nur „eingesehen am“ vermerken? (F9)

> Antwort: Führerschein 24 Monate; Erste Hilfe und Infektionsschutz prüft er noch. Führungszeugnis als Datei. Später: digitale Personalakte („digitaler Mitarbeiter“).

**A20** Welche Vertragsdaten braucht Ihre Steuerberatung, und in welcher Form?
(F10)

> Antwort: Format egal; alle Daten des Personalbogens.

**A21** Nahbar speichert einen Gesamtstundenlohn. Brauchen Sie die
„Zulage § 45b“ getrennt vom Grundlohn?

> Antwort: Ja, getrennt, weil nicht alle die Zulage automatisch bekommen.

**A22** Löhne sehen Büro, Geschäftsführung und Verwaltung, nicht aber PDL,
Teamleitung und die Kraft selbst. Passt das?

> Antwort: Nein: PDL und Teamleitung dürfen Löhne auch sehen, gerade für die wirtschaftliche Auslastung.

**A23** Eine Serie über das Vertragsende einer Befristung hinaus ist nur eine
Warnung, das Austrittsdatum ist die harte Grenze. Passt das?

> Antwort: Vier Monate vor dem Vertragsende soll Nahbar die Entscheidungsfrage stellen, ob die Kraft übernommen wird.

**A24** Soll Nahbar Ihre Excel-Planung mit gerader und ungerader Woche
nachbilden, oder reichen 14-tägige Serien plus Soll-Ist je Kraft? Wie soll
die Fahrzeit dazukommen: per Routenplaner oder pauschal je Einsatz? (F11)

> Antwort: Die Excel-Planung ist schon in zwei Wochen geteilt, damit man die Wochen gleichmäßig bebuchen kann. Fahrzeit: keine Antwort.

### Urlaub

**A25** Nach welchen Regeln darf ein Antrag genehmigt werden, zum Beispiel
höchstens wie viele Kräfte eines Teams gleichzeitig, Sperrzeiten, Vorrang für
Eltern in den Schulferien? (F12)

> Antwort: Liefern wir nach.

**A26** Bis wann muss Resturlaub aus dem Vorjahr genommen sein, und wird er
zuerst verbraucht? Vorschlag: bis 31. März, je Mandant einstellbar, Übertrag
zuerst; danach verfällt er und mindert den Rest. (`docs/offene-entscheidungen-urlaub.md`)

> Antwort: Vorschlag folgen.

**A27** Wer im laufenden Jahr eintritt oder austritt: Vorschlag: ein Zwölftel
je vollem Monat (Eintritt am 1. zählt voll, sonst ab dem Folgemonat), ab einem
halben Tag aufrunden nach § 5 BUrlG, gleich für gesetzlichen und
Mehrurlaub. Eintritt am 1. Juli bei 30 Tagen ergibt 15 Tage.
(`docs/offene-entscheidungen-urlaub.md`)

> Antwort: Genau, Teilmonate zählen nicht.

### Kleinigkeiten

**A28** Kundenfoto: Reicht die Bestätigung des Büros, dass die Einwilligung
vorliegt, oder soll die unterschriebene Einwilligung hochgeladen werden?
Vorschlag: Bestätigung reicht. (F14.1)

> Antwort: Bestätigung reicht.

**A29** Soll die Feld-App den Hausarzt mit Telefonnummer zeigen? (F14.2)

> Antwort: Nein, aber die Angehörigen.

**A30** Soll die Tagesprüfung geplante Dienste zeigen, oder reicht der Tag vom
ersten bis zum letzten Einsatz? Vorschlag: der Tag reicht. (F14.3)

> Antwort: Vorschlag.

**A31** Passen „Tagesprüfung unter Abrechnung“ und „Fahrtkosten unter
Mitarbeiter“ im Menü? Ist es richtig, dass mit dem Modul Abrechnung auch
„Rechnungen“ aus dem Menü verschwindet? (F14.4, F14.5)

> Antwort: Rückfrage zu „Rechnungen verschwinden“. Die Fahrtkostenabrechnung gehört thematisch zur Arbeitszeitkontrolle und Freigabe.

**A32** Soll eine Serie mit einer anderen Leistung als der des Bedarfs den
Bedarf trotzdem decken? Vorschlag: ja.

> Antwort: Rückfrage: „hä?“ Frage neu stellen.

> Antwort auf R5: Es gibt praktisch nur eine Zeitleistung, Unterstützung im
> Alltag. Die Frage stellt sich nicht; das Verhalten bleibt (jede Serie deckt
> den Bedarf, unabhängig von der Leistung).

**A33** Reicht in der Feld-App die Dauer in Minuten („150 Min.“), oder lieber
„2 Std. 30 Min.“? Vorschlag: Minuten.

> Antwort: Minuten.

## Rückfragen, zweite Runde

Fünf Antworten waren Rückfragen. Hier sind die Fragen einfacher gestellt. R1, R2, R3 und R5 sind beantwortet.

**R1 (zu A9)** Zwei Kräfte besuchen einen Kunden gemeinsam. Berechnet Nahbar
die Anfahrt von 5 € einmal oder zweimal? Und: Der Kunde sagt kurzfristig ab,
die Kraft ist schon unterwegs. Berechnet Nahbar dann die 5 €?

> Antwort: Zweimal, je Kraft. Bei kurzfristiger Absage volle Berechnung des
> Einsatzes plus Anfahrtspauschale. Beantwortet, siehe A9.

**R2 (zu A10)** Sie schalten im Leistungskatalog die Leistung „Anfahrt“ ab.
Soll sie danach trotzdem automatisch an Einsätzen „Unterstützung im Alltag“
erscheinen und abgerechnet werden?

> Antwort: Kommt bei Matthias nicht vor; Verhalten bleibt. Beantwortet, siehe A10.

**R3 (zu A12)** Eine Rechnung über 100 € wird nur mit 80 € bezahlt. Was soll
mit den 20 € passieren: auf dieser Rechnung offen lassen und mahnen, oder auf
die nächste Monatsrechnung übernehmen?

> Antwort: Passt so, auch bei Pflegekassen; der Rest geht auf die nächste
> Rechnung. Beantwortet, siehe A12.

**R4 (zu A31)** In Nahbar lässt sich das Modul Abrechnung pro Betrieb
abschalten; dann fehlt auch der Menüpunkt „Rechnungen“. Ist das für Sie
egal, weil Sie das Modul immer nutzen?

> Antwort:

**R5 (zu A32)** Ein Kunde hat als Bedarf „Unterstützung im Alltag, zweimal
pro Woche“. Das Büro plant einen Einsatz mit einer anderen Leistung, zum
Beispiel Begleitung. Zählt dieser Einsatz für den Bedarf mit?

> Antwort: Stellt sich nicht; das Verhalten bleibt. Beantwortet, siehe A32.

## Nachtrag 10. Dezember 2026: Besonderheiten am Einsatz

Cedric (Produktverantwortung) zu F14: „Am Einsatz sollen Besonderheiten
(z. B. ‚heute Arztfahrt‘) festgehalten werden können … oder halt das Büro
vorher.“ Das Büro vermerkt eine Besonderheit vorab, die Betreuungskraft meldet
nach dem Einsatz, was anders war. Der Kundenhinweis heißt künftig
„Besonderheiten des Kunden“ (Grundbotschaft). Spezifiziert im Change
`einsatz-besonderheit` (Boardstory S6).
