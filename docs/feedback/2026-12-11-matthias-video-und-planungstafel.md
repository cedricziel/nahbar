# Rückmeldung von Matthias: drittes Video und Planungstafel (11. bis 15. Dezember 2026)

Matthias hat Nahbar am 11. Dezember mit der Teamleitung und der
Pflegedienstleitung der Tagespflege in einer Bildschirmaufnahme durchgesehen.
Danach hat er die Planungstafel um die Kundenakte, den Team-Chat und vier
Änderungswünsche ergänzt. Diese Zusammenfassung enthält keine Namen,
Anschriften oder Versichertennummern.

Der Ton der Aufnahme endet nach 18:26 von 32:02 Minuten. Was danach gesagt
wurde, fehlt hier.

Status je Punkt:

- **vorhanden:** Nahbar kann das schon.
- **gebaut:** eine Änderung mit Spec und Tests liegt als Pull Request vor.
- **Entscheidung:** Matthias muss erst eine Frage beantworten (siehe unten).
- **offen:** noch nicht begonnen.

## Video 3

| Punkt                                                                          | Status                                                                          |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------- |
| Anschrift bei Kontakten und Angehörigen                                        | gebaut: `kundenformular-rueckmeldung` (#777)                                    |
| „E-Mail für Rechnungen“ und „Versicherungsart“ nach oben zu den Stammdaten     | gebaut: `kundenformular-rueckmeldung` (#777)                                    |
| Versicherungsart aus dem Kostenträger ableiten                                 | Entscheidung G5                                                                 |
| Reihenfolge von Kostenträger, Abrechnungsart und Versichertennummer            | Entscheidung G5                                                                 |
| „Braucht 2 Kräfte“ nicht beim Anlegen des Kunden, sondern am einzelnen Einsatz | gebaut: `kundenformular-rueckmeldung` (#777); zweite Kraft am Einsatz vorhanden |
| Kundenseite mit Reitern, das Wichtigste auf einen Blick                        | gebaut: `kundenakte-reiter`                                                     |
| Budget-Warnungen beim Kunden und bei der Planung statt oben auf der Startseite | gebaut: `kundenakte-reiter`                                                     |
| § 45b ab 2027 nur im Quartal, Verhinderungspflege niedriger                    | gebaut: `budget-2027` (#776)                                                    |
| Tagesprüfung: Balken ziehen, um Ist-Zeiten zu korrigieren                      | gebaut: `tagespruefung-ziehen` (#779)                                           |
| Tagesprüfung: Vergleich mit den Arbeitszeiten                                  | vorhanden im Zeitstrahl; Arbeitstag per Ziehen korrigieren ist offen            |
| Dienst starten und beenden, Telefonnummern in der Feld-App                     | vorhanden; im Video lief eine ältere Version                                    |
| Planung wie die Excel-Stammtouren mit Wochenansicht                            | offen                                                                           |
| Farben je Betreuungskraft oder Kunde                                           | offen                                                                           |
| Fahrzeit vom kürzesten Startpunkt (zu Hause oder Büro) und zwischen Kunden     | offen; beantwortet A24 weitgehend                                               |
| Verträge und Schreiben aus Vorlagen                                            | offen, siehe F5                                                                 |
| Patientenverfügung im Erstgespräch                                             | Entscheidung G6                                                                 |
| Anrufe über die Telefonanlage                                                  | offen                                                                           |

## Planungstafel

| Punkt                                                                                                 | Status                                                                             |
| ----------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| Kundenakte: Übersicht, Stammdaten, Kontakte, Budgets, Dokumente, Verlauf; letzte und nächste Einsätze | gebaut: `kundenakte-reiter`                                                        |
| Kundenakte: Kundenkopf, gleich breite Reiter, Übersicht als Kacheln mit Ampel und Fristen              | gebaut: `kundenakte-kopf`                                                          |
| Kundenakte: Bereiche und Verträge, Anträge, Aufgaben, Vorlagen, Verlauf des Pflegegrads               | offen                                                                              |
| Status Interessent, Warteliste, Aktiv, Pausiert, Beendet mit Gründen                                  | offen                                                                              |
| Ablage in SharePoint                                                                                  | offen                                                                              |
| Team-Chat mit Push ohne Inhalt                                                                        | offen                                                                              |
| ÄW1 Tagespflege: Planung und Abrechnung schon in Phase 1                                              | Entscheidung G4                                                                    |
| ÄW2 Budgetregeln 2027                                                                                 | gebaut: `budget-2027` (#776); Überbrückungsbetrag und § 45a: Entscheidungen G1, G2 |
| ÄW3 Tagespflege: tägliche Unterschrift                                                                | offen, hängt an G4                                                                 |
| ÄW4 Abtretung bei der Unterschrift auf dem Leistungsnachweis                                          | gebaut: `abtretung-bei-unterschrift` (#778), ohne Tagespflege; Entscheidung G3     |

## Budgetregeln 2027

Bundestag (11. Dezember) und Bundesrat (18. Dezember) haben das
Pflegeneuordnungsgesetz (PNOG) beschlossen. Am 22. Dezember stand die
Verkündung noch aus. Die Beträge stammen aus Zusammenfassungen, nicht aus dem
Gesetzestext, und müssen nach der Verkündung geprüft werden.

| Regel                                 | Wert ab 1. Januar 2027                                     |
| ------------------------------------- | ---------------------------------------------------------- |
| Entlastungsbetrag § 45b               | 131 € je Monat, im Quartal ansparbar; Rest verfällt        |
| Rest aus 2026                         | nutzbar bis 30. Juni 2027                                  |
| Verhinderungspflege je Jahr           | PG 2: 1.100 €, PG 3: 1.650 €, PG 4: 2.375 €, PG 5: 3.000 € |
| Überbrückungsbetrag („Notfallbudget“) | bis 3.539 € je Jahr; nicht gebaut                          |

Quellen:
[VdK](https://www.vdk.de/aktuelles/aktuelle-meldungen/artikel/pnog-im-bundestag-beschlossen-schlimmste-einschnitte-wurden-verhindert/),
[pflege.de](https://www.pflege.de/pflegegesetz-pflegerecht/pflegeneuordnungsgesetz-pnog/),
[Bundesgesundheitsministerium](https://www.bundesgesundheitsministerium.de/presse/pressemitteilungen/bundestag-beschliesst-pflegeneuordnungsgesetz).

## Fragen an Matthias

- **G1 Budgets 2027:** Geklärt am 28. Dezember: Der Betrag sammelt sich mit
  131 € je Monat an, nur bis zum Quartalsende. Offen: Was gilt für Pflegegrad 1? Bisher bleibt
  dort alles, wie es ist. Wer darf den Überbrückungsbetrag abrechnen, und wird
  genutzte Verhinderungspflege davon abgezogen?
- **G2 Umwandlungsanspruch § 45a:** In A3 lautete die Antwort „nein“, ÄW2 nennt
  ihn wieder. Soll Nahbar ihn führen?
- **G3 Abtretung:** Welcher Wortlaut soll auf dem Leistungsnachweis stehen?
  Ersetzt die Auswahl die unterschriebene Abtretungserklärung? Was passiert,
  wenn der Kunde § 45b herausnimmt, die Rechnung aber an die Pflegekasse geht?
  Heute sieht die Verwaltung nur einen Hinweis.
- **G4 Tagespflege:** Bisher war sie Schritt 2, jetzt Phase 1 mit Start am
  1. Februar, spätestens 1. März. Was muss zum Start mindestens gehen, und was
     darf dafür warten?
- **G5 Kundenformular:** Welche Reihenfolge ist bei Kostenträger, Abrechnungsart
  und Versichertennummer gemeint? Soll die Versicherungsart aus dem
  Kostenträger folgen?
- **G6 Patientenverfügung:** Reicht „vorhanden ja/nein“, oder gehört das
  Dokument in die Akte?
- **G7 Hausarzt in der Feld-App:** A29 sagt „nein“, der Entwurf der Kundenakte
  zeigt mobil einen Anrufknopf. Was gilt?
- **G8 Aufbewahrung:** Die Tafel nennt 8 Jahre für Rechnungen, Nahbar erzwingt
  mindestens 10. Soll das kürzer werden?
