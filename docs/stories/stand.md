# Stand der User Stories

Erzeugt von `make score` aus [katalog.md](katalog.md), den OpenSpec-Szenarien und den Story-Tests. Nicht von Hand bearbeiten.

Ein AK ist erfüllt, wenn jedes Szenario, das es beschreibt, einen Story-Test hat, der nicht mehr als `pending` markiert ist. Die CI führt alle API-Stories aus; UI-Stories laufen mit `make stories`.

| Status | Bedeutung |
|---|---|
| ✅ | erfüllt |
| ⏸ | Test vorbereitet, Umsetzung offen |
| ⚪ | spezifiziert, ohne Test |
| ❌ | noch nicht spezifiziert |

## Übersicht

| Bereich | Erfüllt | Anteil |
|---|---|---|
| Board, alle AK | 68/68 | 100 % |
| Board, Phase 1 | 67/67 | 100 % |
| Board, Phase 2 | 0/0 | – |
| Board, Phase 3 | 1/1 | 100 % |
| Spec-Backlog (Szenarien ohne Story-Bezug) | 647/669 | 96 % |

## Jobs

| Job | Erfüllt | Job to be done |
|---|---|---|
| J1 | 12/12 | Mitarbeiter: Wenn ich beim Kunden ankomme, will ich den geplanten Einsatz und die Kundendaten sehen, damit ich richtig versorge. |
| J2 | 13/13 | Mitarbeiter: Wenn ich eine Leistung erbracht habe, will ich sie mobil dokumentieren und quittieren lassen, damit sie abrechenbar ist. |
| J3 | 9/9 | Mitarbeiter: Wenn ich zwischen Kunden fahre, will ich Fahrten automatisch erfasst haben, damit meine Fahrtkosten korrekt abgerechnet werden. |
| J4 | 25/25 | Teamleitung: Wenn Kunden versorgt werden müssen, will ich Einsätze planen und freigeben, damit alle Termine abgedeckt sind. |
| J5 | 4/4 | Verwaltung: Wenn ein neuer Kunde kommt, will ich Kunde und Kostenträger anlegen, damit Leistungen geplant und abgerechnet werden können. |
| J6 | 8/8 | Verwaltung: Wenn der Monat abgeschlossen ist, will ich Leistungen inkl. SGB-XI-Budget abrechnen und Rechnungen per E-Mail oder TI versenden. |
| J7 | 0/0 | Verwaltung: Wenn Zahlungen eingehen, will ich Avise und Bankexporte automatisch zuordnen und offene Posten mahnen, damit der Cashflow stimmt. |
| J8 | 0/0 | Verwaltung: Wenn Mitarbeiter Dokumente schicken (Bescheid, Kostenzusage), will ich sie direkt beim Kunden ablegen. |
| J9 | 11/11 | Teamleitung/Verwaltung: Ich will Dienstpläne, Zeiterfassung, Arbeitszeitkonten und Verträge an einem Ort führen. |
| J10 | 0/0 | Geschäftsführung: Ich will Produktivität, Rentabilität und Cashflow jederzeit sehen, auch unterwegs auf dem iPad. |
| J11 | 4/4 | Kunde: Ich will meine nächsten Termine, Rechnungen und mein SGB-XI-Budget sehen und Leistungen freigeben. |
| J12 | 22/22 | Betrieb: Ich will Zugänge sicher vergeben und entziehen, Bestandsdaten übernehmen und Daten gesichert wissen. |

## Stories

### S1: Petra bekommt bis Donnerstag ihren Einsatzplan für die nächste Woche und weiß, wann sie zu Frau Meier fährt

Phase 1 · Jobs J1, J4 · 5/5 AK erfüllt

- ✅ **AK1** Plan der Folgewoche spätestens donnerstags veröffentlicht und in der App sichtbar.
  - ✅ [dienstplanung: Plan veröffentlichen](../../openspec/changes/mvp-prototyp/specs/dienstplanung/spec.md)
  - ✅ [planveroeffentlichung: Alles veröffentlicht](../../openspec/changes/planveroeffentlichung/specs/planveroeffentlichung/spec.md)
  - ✅ [planveroeffentlichung: Betreuungskräfte erhalten keine Erinnerung](../../openspec/changes/planveroeffentlichung/specs/planveroeffentlichung/spec.md)
  - ✅ [planveroeffentlichung: Erinnerung vor der Frist](../../openspec/changes/planveroeffentlichung/specs/planveroeffentlichung/spec.md)
  - ✅ [planveroeffentlichung: Frist überschritten](../../openspec/changes/planveroeffentlichung/specs/planveroeffentlichung/spec.md)
- ✅ **AK2** Klar erkennbar: das ist der verbindliche Plan.
  - ✅ [planveroeffentlichung: Plan noch nicht veröffentlicht](../../openspec/changes/planveroeffentlichung/specs/planveroeffentlichung/spec.md)
  - ✅ [planveroeffentlichung: Verbindlicher Plan erkennbar](../../openspec/changes/planveroeffentlichung/specs/planveroeffentlichung/spec.md)
- ✅ **AK3** Je Einsatz Tag, Uhrzeit, Kunde, Adresse, Dauer.
  - ✅ [planveroeffentlichung: Einsatzangaben im veröffentlichten Plan](../../openspec/changes/planveroeffentlichung/specs/planveroeffentlichung/spec.md)
  - ✅ [planveroeffentlichung: Einsatzkarte zeigt alle Angaben](../../openspec/changes/planveroeffentlichung/specs/planveroeffentlichung/spec.md)
- ✅ **AK4** Änderungen nach Veröffentlichung lösen Hinweis aus.
  - ✅ [dienstplanung: Nach Veröffentlichung ändern](../../openspec/changes/mvp-prototyp/specs/dienstplanung/spec.md)
  - ✅ [hinweise: Entwurf ändern](../../openspec/changes/hinweise-in-der-app/specs/hinweise/spec.md)
  - ✅ [hinweise: Glocke zeigt ungelesene Hinweise](../../openspec/changes/hinweise-in-der-app/specs/hinweise/spec.md)
  - ✅ [hinweise: Verschobener Einsatz](../../openspec/changes/hinweise-in-der-app/specs/hinweise/spec.md)
  - ✅ [hinweise: Wechsel der Mitarbeiterin](../../openspec/changes/hinweise-in-der-app/specs/hinweise/spec.md)
- ✅ **AK5** Kein PDF per WhatsApp mehr nötig.
  - ✅ [dienstplanung: Plan veröffentlichen](../../openspec/changes/mvp-prototyp/specs/dienstplanung/spec.md)

### S2: Nicole passt den Wochenplan bis Donnerstag an (Krankheit, Urlaub, Sondereinsätze) und veröffentlicht ihn an die Mitarbeiter

Phase 1 · Jobs J4 · 4/4 AK erfüllt

- ✅ **AK1** Wochenplan als Entwurf bearbeitbar, für Mitarbeiter unsichtbar.
  - ✅ [planveroeffentlichung: Entwurf bleibt für Mitarbeitende unsichtbar](../../openspec/changes/planveroeffentlichung/specs/planveroeffentlichung/spec.md)
- ✅ **AK2** Konflikte (Urlaub, Krankheit, Doppelbelegung) werden angezeigt.
  - ✅ [dienstplanung: Doppelbelegung](../../openspec/changes/mvp-prototyp/specs/dienstplanung/spec.md)
  - ✅ [urlaubsplanung: Krankmeldung erfassen](../../openspec/changes/mvp-prototyp/specs/urlaubsplanung/spec.md)
  - ✅ [urlaubsplanung: Urlaub kollidiert mit Einsätzen](../../openspec/changes/mvp-prototyp/specs/urlaubsplanung/spec.md)
- ✅ **AK3** Veröffentlichen mit einem Klick.
  - ✅ [dienstplanung: Veröffentlichung pro Woche](../../openspec/changes/mvp-prototyp/specs/dienstplanung/spec.md)
- ✅ **AK4** Nach Veröffentlichung sieht jeder Mitarbeiter nur seine eigenen Einsätze.
  - ✅ [planveroeffentlichung: Mitarbeitende sehen nur eigene Einsätze](../../openspec/changes/planveroeffentlichung/specs/planveroeffentlichung/spec.md)

### S3: Petra startet ihre Arbeitszeit in der App und fährt von zu Hause zum ersten Einsatz bei Frau Meier

Phase 1 · Jobs J3, J9 · 5/5 AK erfüllt

- ✅ **AK1** Arbeitszeit mit einem Tipp starten.
  - ✅ [arbeitszeit: Arbeitstag in der App starten](../../openspec/changes/arbeitszeit/specs/arbeitszeit/spec.md)
  - ✅ [arbeitszeit: Arbeitstag mit einem Tipp starten](../../openspec/changes/arbeitszeit/specs/arbeitszeit/spec.md)
- ✅ **AK2** Startort wird erfasst (Zuhause oder Büro).
  - ✅ [arbeitszeit: Startort Büro](../../openspec/changes/arbeitszeit/specs/arbeitszeit/spec.md)
  - ✅ [arbeitszeit: Startort Zuhause](../../openspec/changes/arbeitszeit/specs/arbeitszeit/spec.md)
- ✅ **AK3** Anfahrt zum ersten Kunden nach Günstigkeitsprinzip: kürzere Strecke zählt.
  - ✅ [fahrtkosten: Büro liegt näher](../../openspec/changes/mvp-prototyp/specs/fahrtkosten/spec.md)
  - ✅ [fahrtkosten: Wohnort liegt näher](../../openspec/changes/mvp-prototyp/specs/fahrtkosten/spec.md)
- ✅ **AK4** Vergessener Start nachtragbar, Nachtrag für Nicole sichtbar markiert.
  - ✅ [arbeitszeit: Nachtrag ist für die Teamleitung markiert](../../openspec/changes/arbeitszeit/specs/arbeitszeit/spec.md)
  - ✅ [arbeitszeit: Vergessenen Start nachtragen](../../openspec/changes/arbeitszeit/specs/arbeitszeit/spec.md)
- ✅ **AK5** Nicole kann Einträge korrigieren, jede Änderung wird dokumentiert (Audit-Log).
  - ✅ [arbeitszeit: Korrektur im Audit-Protokoll](../../openspec/changes/arbeitszeit/specs/arbeitszeit/spec.md)
  - ✅ [arbeitszeit: Teamleitung korrigiert Arbeitszeit](../../openspec/changes/arbeitszeit/specs/arbeitszeit/spec.md)

### S4: Petra startet bei Ankunft bei Frau Meier die Einsatzzeiterfassung in der App

Phase 1 · Jobs J1, J2 · 4/4 AK erfüllt

- ✅ **AK1** Geplanten Einsatz sehen, Start per Tipp.
  - ✅ [feldapp: Einsatz starten](../../openspec/changes/mvp-prototyp/specs/feldapp/spec.md)
  - ✅ [feldapp: Tagesplan öffnen](../../openspec/changes/mvp-prototyp/specs/feldapp/spec.md)
- ✅ **AK2** Vorher wichtige Kundenhinweise sichtbar (z. B. Tiere im Haus).
  - ✅ [einsatzhinweise: Kundenhinweis im Einsatz](../../openspec/changes/einsatzhinweise-und-kontakte/specs/einsatzhinweise/spec.md)
  - ✅ [einsatzhinweise: Kundenhinweis vor dem Start in der App](../../openspec/changes/einsatzhinweise-und-kontakte/specs/einsatzhinweise/spec.md)
- ✅ **AK3** Einsatzspezifische Hinweise der Teamleitung je Einsatz hinterlegbar (z. B. Einkaufsfahrt beim nächsten Termin), frühzeitig sichtbar.
  - ✅ [einsatzhinweise: Hinweis in der Wochenübersicht](../../openspec/changes/einsatzhinweise-und-kontakte/specs/einsatzhinweise/spec.md)
  - ✅ [einsatzhinweise: Teamleitung hinterlegt Hinweis zum Einsatz](../../openspec/changes/einsatzhinweise-und-kontakte/specs/einsatzhinweise/spec.md)
- ✅ **AK4** Funktioniert offline, Sync später.
  - ✅ [feldapp: Doppelte Übertragung](../../openspec/changes/mvp-prototyp/specs/feldapp/spec.md)
  - ✅ [feldapp: Einsatz im Funkloch](../../openspec/changes/mvp-prototyp/specs/feldapp/spec.md)
  - ✅ [feldapp: Zeitstempel einer Offline-Erfassung](../../openspec/changes/mvp-prototyp/specs/feldapp/spec.md)

### S5: Petra stoppt nach dem Einsatz die Einsatzzeit und fährt zum nächsten Kunden; Zeit geht je angefangene Viertelstunde in die Abrechnung

Phase 1 · Jobs J2, J3 · 4/4 AK erfüllt

- ✅ **AK1** Einsatzzeit endet per Tipp auf Stopp.
  - ✅ [feldapp: Einsatz beenden](../../openspec/changes/abrechnungstakt/specs/feldapp/spec.md)
- ✅ **AK2** Abrechnung je angefangene Viertelstunde, Ist-Zeit bleibt gespeichert.
  - ✅ [abrechnungstakt: Angefangene Viertelstunde wird berechnet](../../openspec/changes/abrechnungstakt/specs/abrechnungstakt/spec.md)
  - ✅ [abrechnungstakt: Aufrunden je Einsatz](../../openspec/changes/abrechnungstakt/specs/abrechnungstakt/spec.md)
  - ✅ [abrechnungstakt: Ist-Zeit bleibt gespeichert](../../openspec/changes/abrechnungstakt/specs/abrechnungstakt/spec.md)
  - ✅ [abrechnungstakt: Volle Viertelstunde bleibt unverändert](../../openspec/changes/abrechnungstakt/specs/abrechnungstakt/spec.md)
- ✅ **AK3** Fahrt zum nächsten Kunden läuft als Arbeitszeit weiter.
  - ✅ [arbeitszeit: Fahrt zum nächsten Kunden zählt als Arbeitszeit](../../openspec/changes/arbeitszeit/specs/arbeitszeit/spec.md)
- ✅ **AK4** Pflichtkommentar bei Absage/Ausfall und wenn die Ist-Zeit mehr als 30 Min. von der Planzeit abweicht (drüber oder drunter).
  - ✅ [feldapp: Abweichung bis 30 Minuten](../../openspec/changes/abrechnungstakt/specs/feldapp/spec.md)
  - ✅ [feldapp: Kommentar in der App abfragen](../../openspec/changes/abrechnungstakt/specs/feldapp/spec.md)
  - ✅ [feldapp: Zu kurzer Einsatz braucht einen Kommentar](../../openspec/changes/abrechnungstakt/specs/feldapp/spec.md)
  - ✅ [feldapp: Zu langer Einsatz braucht einen Kommentar](../../openspec/changes/abrechnungstakt/specs/feldapp/spec.md)

### S6: Petra notiert Besonderheiten zum Einsatz (Berichtswesen)

Phase 3 · Jobs J2 · 1/1 AK erfüllt

- ✅ **AK1** Optional kurzer Bericht zu Besonderheiten, am besten per Spracheingabe, kein Zwang.
  - ✅ [feldapp: Bericht ist optional](../../openspec/changes/abrechnungstakt/specs/feldapp/spec.md)
  - ✅ [feldapp: Sprachmemo aufnehmen](../../openspec/changes/mvp-prototyp/specs/feldapp/spec.md)

### S7: Frau Meier unterschreibt mindestens monatlich den Leistungsnachweis, optional quittiert sie jeden Einsatz einzeln

Phase 1 · Jobs J2, J11 · 4/4 AK erfüllt

- ✅ **AK1** Kundin kann jeden Einsatz jederzeit in der App unterschreiben.
  - ✅ [leistungsfreigabe: Einsatz einer anderen Kundin](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Einsatz noch nicht abgeschlossen](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Frau Meier unterschreibt einen Einsatz](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Nachträgliche Unterschrift](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
- ✅ **AK2** Spätestens zum Monatsende muss der Leistungsnachweis unterschrieben sein, sonst keine Freigabe zur Abrechnung.
  - ✅ [leistungsfreigabe: Alle Einsätze einzeln unterschrieben](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Freigabe mit Offenem](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Monatsunterschrift](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Rechnung vor der Monatsfreigabe](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Unterschrift fehlt](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [monatsabrechnung: Monat noch nicht freigegeben](../../openspec/changes/monatsabrechnung/specs/monatsabrechnung/spec.md)
- ✅ **AK3** Alternativ Unterschrift auf Papier: Nicole markiert „Unterschrift liegt in Papierform vor“ (im Audit-Log).
  - ✅ [leistungsfreigabe: Betreuungskraft vermerkt Papier](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Nicole vermerkt Papier](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Papiervermerk zurücknehmen](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
- ✅ **AK4** Nicole sieht, wo Unterschriften fehlen.
  - ✅ [leistungsfreigabe: Kundin öffnet die Übersicht](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Nicole sieht fehlende Unterschriften](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Papier zählt als unterschrieben](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)

### S8: Nicole prüft am Folgetag Einsatzdauer und Arbeitszeit und gibt den Einsatz zur Abrechnung frei

Phase 1 · Jobs J4, J9 · 4/4 AK erfüllt

- ✅ **AK1** Nicole sieht alle Einsätze vom Vortag mit Plan- und Ist-Zeit.
  - ✅ [leistungsfreigabe: Einsätze des Vortags mit Plan und Ist](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
- ✅ **AK2** Abweichungen und Pflichtkommentare hervorgehoben.
  - ✅ [leistungsfreigabe: Abweichung hervorgehoben](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
- ✅ **AK3** Freigabe einzeln oder gesammelt.
  - ✅ [leistungsfreigabe: Betreuungskraft prüft Einsätze](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Einsatz einzeln freigeben](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Einsätze gesammelt freigeben](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Geplanter Einsatz freigeben](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Nicole prüft Einsätze eines anderen Teams](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
- ✅ **AK4** Zeiten korrigierbar, jede Korrektur im Audit-Log.
  - ✅ [leistungsfreigabe: Korrektur nach der Prüfung](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Korrektur ohne Grund](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Nicole korrigiert das Ende](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)

### S9: Anfang Folgemonat gibt Nicole die gesamte Leistungserfassung zur Abrechnung frei

Phase 1 · Jobs J4, J6 · 3/3 AK erfüllt

- ✅ **AK1** Anfang Folgemonat Übersicht aller Einsätze des Vormonats.
  - ✅ [leistungsfreigabe: Übersicht Anfang Dezember](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
- ✅ **AK2** Freigabe erst, wenn alle Einsätze geprüft und Unterschriften vorliegen; Offenes wird angezeigt.
  - ✅ [leistungsfreigabe: Alles geprüft und unterschrieben](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Freigabe mit Offenem](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Rechnung nach der Monatsfreigabe](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
- ✅ **AK3** Nach Freigabe ist der Monat gesperrt; Änderungen nur mit Begründung, im Audit-Log.
  - ✅ [leistungsfreigabe: Kundin und Betreuungskraft im gesperrten Monat](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Änderung mit Begründung](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)
  - ✅ [leistungsfreigabe: Änderung ohne Begründung](../../openspec/changes/leistungsfreigabe/specs/leistungsfreigabe/spec.md)

### S10: Matthias prüft die Budgets, erstellt die Rechnungen und verschickt sie an die Kostenträger

Phase 2 · Jobs J6 · 0/0 AK erfüllt

Noch keine Akzeptanzkriterien.

### S11: Nicole nimmt eine neue Kundin auf: Anfrage, Vor-Ort-Gespräch, Datenerfassung, Angebot, Vertrag

Phase 2 · Jobs J5 · 0/0 AK erfüllt

Noch keine Akzeptanzkriterien.

### S12: Frau Meier sagt einen Einsatz ab; Nicole streicht ihn und informiert Petra; kurzfristige Absage = 1 Stunde Ausfall

Phase 1 · Jobs J4, J6 · 5/5 AK erfüllt

- ✅ **AK1** Nicole erfasst Absage mit Datum, Uhrzeit, Grund (Pflichtkommentar) und wer abgesagt hat (Kunde oder Dienst).
  - ✅ [einsatzkorrekturen: Absagezeitpunkt liegt in der Zukunft](../../openspec/changes/einsatzkorrekturen/specs/einsatzkorrekturen/spec.md)
  - ✅ [einsatzkorrekturen: Dienst sagt ab](../../openspec/changes/einsatzkorrekturen/specs/einsatzkorrekturen/spec.md)
  - ✅ [einsatzkorrekturen: Kunde sagt ab](../../openspec/changes/einsatzkorrekturen/specs/einsatzkorrekturen/spec.md)
  - ✅ [einsatzkorrekturen: Ohne Angabe, wer abgesagt hat](../../openspec/changes/einsatzkorrekturen/specs/einsatzkorrekturen/spec.md)
  - ✅ [einsatzkorrekturen: Ohne Grund](../../openspec/changes/einsatzkorrekturen/specs/einsatzkorrekturen/spec.md)
- ✅ **AK2** Absage durch Kunden am gleichen Tag = kurzfristig: Einsatz wird Ausfall mit 1 Stunde.
  - ✅ [einsatzkorrekturen: Ausfall steht in der Rechnung](../../openspec/changes/einsatzkorrekturen/specs/einsatzkorrekturen/spec.md)
  - ✅ [einsatzkorrekturen: Ausfall zählt eine Stunde auch bei kürzerem Einsatz](../../openspec/changes/einsatzkorrekturen/specs/einsatzkorrekturen/spec.md)
  - ✅ [einsatzkorrekturen: Dienst sagt am Einsatztag ab](../../openspec/changes/einsatzkorrekturen/specs/einsatzkorrekturen/spec.md)
  - ✅ [einsatzkorrekturen: Kundin sagt am Einsatztag ab](../../openspec/changes/einsatzkorrekturen/specs/einsatzkorrekturen/spec.md)
- ✅ **AK3** Petra bekommt sofort einen Hinweis in der App.
  - ✅ [einsatzkorrekturen: Absage eines Entwurfs](../../openspec/changes/einsatzkorrekturen/specs/einsatzkorrekturen/spec.md)
  - ✅ [einsatzkorrekturen: Petra erfährt von der Absage](../../openspec/changes/einsatzkorrekturen/specs/einsatzkorrekturen/spec.md)
- ✅ **AK4** Frühere Absage: Einsatz einfach gestrichen.
  - ✅ [einsatzkorrekturen: Gestrichener Einsatz bleibt sichtbar](../../openspec/changes/einsatzkorrekturen/specs/einsatzkorrekturen/spec.md)
  - ✅ [einsatzkorrekturen: Kundin sagt am Vortag ab](../../openspec/changes/einsatzkorrekturen/specs/einsatzkorrekturen/spec.md)
- ✅ **AK5** Geplante Kundenabwesenheiten im Voraus erfassbar (von/bis, Grund z. B. Urlaub, Krankenhaus); betroffene Einsätze werden automatisch ausgesetzt, Mitarbeiter informiert.
  - ✅ [kundenabwesenheiten: Ausgesetzte Einsätze werden nicht abgerechnet](../../openspec/changes/kundenabwesenheiten/specs/kundenabwesenheiten/spec.md)
  - ✅ [kundenabwesenheiten: Einsätze werden ausgesetzt](../../openspec/changes/kundenabwesenheiten/specs/kundenabwesenheiten/spec.md)
  - ✅ [kundenabwesenheiten: Frau Meier ist im Krankenhaus](../../openspec/changes/kundenabwesenheiten/specs/kundenabwesenheiten/spec.md)
  - ✅ [kundenabwesenheiten: Petra erfährt von den ausgesetzten Einsätzen](../../openspec/changes/kundenabwesenheiten/specs/kundenabwesenheiten/spec.md)
  - ✅ [kundenabwesenheiten: Serie läuft in die Abwesenheit hinein](../../openspec/changes/kundenabwesenheiten/specs/kundenabwesenheiten/spec.md)

### S13: Petra meldet sich krank; Nicole findet betroffene Kunden, sucht eine Vertretung, klärt mit Mitarbeitern und dann mit Kunden

Phase 1 · Jobs J4 · 4/4 AK erfüllt

- ✅ **AK1** Petra oder Nicole erfasst Krankmeldung mit Zeitraum.
  - ✅ [urlaubsplanung: Krankmeldung erfassen](../../openspec/changes/mvp-prototyp/specs/urlaubsplanung/spec.md)
  - ✅ [urlaubsplanung: Selbst krankmelden](../../openspec/changes/mvp-prototyp/specs/urlaubsplanung/spec.md)
- ✅ **AK2** Alle betroffenen Einsätze werden sofort angezeigt.
  - ✅ [vertretungsvorschlag: Betroffene Einsätze sofort sichtbar](../../openspec/changes/vertretungsvorschlag/specs/vertretungsvorschlag/spec.md)
- ✅ **AK3** Vertretungsvorschlag je Einsatz nach Verfügbarkeit, „Vertretung gewünscht“, Präferenzen (bevorzugte Vertretung des Kunden), Ausschlüssen (Mitarbeiter, die der Kunde nicht möchte, werden nie vorgeschlagen) und ob der Mitarbeiter schon bei dem Kunden im Einsatz war.
  - ✅ [vertretungsvorschlag: Ausgeschlossene manuell zuweisen](../../openspec/changes/vertretungsvorschlag/specs/vertretungsvorschlag/spec.md)
  - ✅ [vertretungsvorschlag: Ausgeschlossene werden nie vorgeschlagen](../../openspec/changes/vertretungsvorschlag/specs/vertretungsvorschlag/spec.md)
  - ✅ [vertretungsvorschlag: Bekannte Betreuungskraft steht vor Unbekannten](../../openspec/changes/vertretungsvorschlag/specs/vertretungsvorschlag/spec.md)
  - ✅ [vertretungsvorschlag: Bevorzugt und ausgeschlossen zugleich](../../openspec/changes/vertretungsvorschlag/specs/vertretungsvorschlag/spec.md)
  - ✅ [vertretungsvorschlag: Bevorzugte Vertretung steht oben](../../openspec/changes/vertretungsvorschlag/specs/vertretungsvorschlag/spec.md)
  - ✅ [vertretungsvorschlag: Nur verfügbare Vertretungen](../../openspec/changes/vertretungsvorschlag/specs/vertretungsvorschlag/spec.md)
  - ✅ [vertretungsvorschlag: Vertretung nicht gewünscht](../../openspec/changes/vertretungsvorschlag/specs/vertretungsvorschlag/spec.md)
  - ✅ [vertretungsvorschlag: Wünsche am Kunden speichern](../../openspec/changes/vertretungsvorschlag/specs/vertretungsvorschlag/spec.md)
- ✅ **AK4** Nach Umplanung werden Mitarbeiter und Kunden informiert.
  - ✅ [vertretungsvorschlag: Kunde ohne App-Zugang](../../openspec/changes/vertretungsvorschlag/specs/vertretungsvorschlag/spec.md)
  - ✅ [vertretungsvorschlag: Vertretung informiert die Kundin in der App](../../openspec/changes/vertretungsvorschlag/specs/vertretungsvorschlag/spec.md)
  - ✅ [vertretungsvorschlag: Vertretung informiert die Mitarbeitenden](../../openspec/changes/vertretungsvorschlag/specs/vertretungsvorschlag/spec.md)
  - ✅ [vertretungsvorschlag: Zuweisung im Entwurf](../../openspec/changes/vertretungsvorschlag/specs/vertretungsvorschlag/spec.md)

### S14: Matthias legt einen neuen Mitarbeiter an, das System erzeugt Zugangsdaten; Nicole richtet die App mit ihm ein

Phase 1 · Jobs J9, J12 · 2/2 AK erfüllt

- ✅ **AK1** Mitarbeiterdaten per CSV-Import einpflegen.
  - ✅ [csv-import: Mitarbeitende importieren](../../openspec/changes/csv-import/specs/csv-import/spec.md)
- ✅ **AK2** Für alle importierten Mitarbeiter werden Zugangsdaten für die App erzeugt.
  - ✅ [csv-import: Einladungslinks nur einmal](../../openspec/changes/csv-import/specs/csv-import/spec.md)
  - ✅ [csv-import: Vergebene E-Mail-Adresse](../../openspec/changes/csv-import/specs/csv-import/spec.md)
  - ✅ [csv-import: Zugänge für alle importierten Mitarbeitenden](../../openspec/changes/csv-import/specs/csv-import/spec.md)

### S15: Petra sieht in der App die Kontaktdaten ihrer Kunden und deren Angehörigen und kann sie direkt anrufen

Phase 1 · Jobs J1 · 3/3 AK erfüllt

- ✅ **AK1** Kontaktdaten von Kunde und Angehörigen je Einsatz sichtbar (nur eigene Kunden).
  - ✅ [feldkontakte: Keine Kontakte fremder Kunden](../../openspec/changes/einsatzhinweise-und-kontakte/specs/feldkontakte/spec.md)
  - ✅ [feldkontakte: Kontaktanzeige in der Feld-App](../../openspec/changes/einsatzhinweise-und-kontakte/specs/feldkontakte/spec.md)
  - ✅ [feldkontakte: Kontakte im Einsatz](../../openspec/changes/einsatzhinweise-und-kontakte/specs/feldkontakte/spec.md)
- ✅ **AK2** Anruf per Tipp mit unterdrückter Nummer.
  - ✅ [feldkontakte: Anruf mit unterdrückter Nummer](../../openspec/changes/einsatzhinweise-und-kontakte/specs/feldkontakte/spec.md)
- ✅ **AK3** Ersetzt die Kontaktanzeige der alten App.
  - ✅ [feldkontakte: Kontaktanzeige in der Feld-App](../../openspec/changes/einsatzhinweise-und-kontakte/specs/feldkontakte/spec.md)

### S16: Zugang und Erst-Login

Phase 1 · Jobs J12 · 5/5 AK erfüllt

- ✅ **AK1** Einladungslink pro Mitarbeiter, einmalig und zeitlich begrenzt.
  - ✅ [benutzerverwaltung: Ablaufzeitpunkt des Einladungslinks](../../openspec/changes/benutzerverwaltung/specs/benutzerverwaltung/spec.md)
  - ✅ [benutzerverwaltung: Link zweimal verwenden](../../openspec/changes/benutzerverwaltung/specs/benutzerverwaltung/spec.md)
- ✅ **AK2** Einladung gleichzeitig über alle vorhandenen Kanäle (SMS und E-Mail).
  - ✅ [zugangsversand: Kein Kanal erreichbar](../../openspec/changes/zugangsversand/specs/zugangsversand/spec.md)
  - ✅ [zugangsversand: Nur E-Mail hinterlegt](../../openspec/changes/zugangsversand/specs/zugangsversand/spec.md)
  - ✅ [zugangsversand: Petra hat E-Mail und Mobilnummer](../../openspec/changes/zugangsversand/specs/zugangsversand/spec.md)
- ✅ **AK3** Mitarbeiter legt das Passwort selbst fest, der Arbeitgeber sieht es nie.
  - ✅ [benutzerverwaltung: Büro sieht das Passwort nie](../../openspec/changes/benutzerverwaltung/specs/benutzerverwaltung/spec.md)
  - ✅ [benutzerverwaltung: Passwort mit Einladungslink festlegen](../../openspec/changes/benutzerverwaltung/specs/benutzerverwaltung/spec.md)
- ✅ **AK4** Passwort-Reset per E-Mail oder SMS selbst auslösbar.
  - ✅ [zugangsversand: Altes Passwort bleibt gültig](../../openspec/changes/zugangsversand/specs/zugangsversand/spec.md)
  - ✅ [zugangsversand: Petra setzt ihr Passwort selbst zurück](../../openspec/changes/zugangsversand/specs/zugangsversand/spec.md)
  - ✅ [zugangsversand: Unbekannte Adresse](../../openspec/changes/zugangsversand/specs/zugangsversand/spec.md)
  - ✅ [zugangsversand: Zu viele Anforderungen](../../openspec/changes/zugangsversand/specs/zugangsversand/spec.md)
- ✅ **AK5** Teamleitung kann die Einladung erneut senden und den Zugang sperren.
  - ✅ [benutzerverwaltung: Teamleitung verwaltet Zugang ihres Teams](../../openspec/changes/benutzerverwaltung/specs/benutzerverwaltung/spec.md)
  - ✅ [zugangsversand: Gesperrter Zugang](../../openspec/changes/zugangsversand/specs/zugangsversand/spec.md)
  - ✅ [zugangsversand: Nicole sendet die Einladung erneut](../../openspec/changes/zugangsversand/specs/zugangsversand/spec.md)

### S17: Offboarding

Phase 1 · Jobs J12 · 3/3 AK erfüllt

- ✅ **AK1** Teamleitung sperrt den Zugang beim Austritt sofort, auch auf allen Geräten.
  - ✅ [benutzerverwaltung: Sperren beendet Sitzungen auf allen Geräten](../../openspec/changes/benutzerverwaltung/specs/benutzerverwaltung/spec.md)
  - ✅ [benutzerverwaltung: Teamleitung verwaltet Zugang ihres Teams](../../openspec/changes/benutzerverwaltung/specs/benutzerverwaltung/spec.md)
  - ✅ [benutzerverwaltung: Zugang sperren](../../openspec/changes/benutzerverwaltung/specs/benutzerverwaltung/spec.md)
- ✅ **AK2** Erfasste Daten (Einsätze, Zeiten, Doku) bleiben vollständig erhalten.
  - ✅ [benutzerverwaltung: Sperren erhält erfasste Daten](../../openspec/changes/benutzerverwaltung/specs/benutzerverwaltung/spec.md)
- ✅ **AK3** Ausgetretene Mitarbeiter werden in der Planung nicht mehr vorgeschlagen.
  - ✅ [mitarbeiterverwaltung: Besetzungsauswahl nach dem Austritt](../../openspec/changes/mvp-prototyp/specs/mitarbeiterverwaltung/spec.md)

### S18: Gerätewechsel

Phase 1 · Jobs J12 · 3/3 AK erfüllt

- ✅ **AK1** Anmeldung auf einem neuen Gerät erst nach Freigabe durch die Teamleitung.
  - ✅ [geraetefreigabe: Ablehnen](../../openspec/changes/geraetefreigabe/specs/geraetefreigabe/spec.md)
  - ✅ [geraetefreigabe: Anmeldung ohne Geräte-Kennung](../../openspec/changes/geraetefreigabe/specs/geraetefreigabe/spec.md)
  - ✅ [geraetefreigabe: Erstes Gerät bei der Einladung](../../openspec/changes/geraetefreigabe/specs/geraetefreigabe/spec.md)
  - ✅ [geraetefreigabe: Freigabe durch die Teamleitung](../../openspec/changes/geraetefreigabe/specs/geraetefreigabe/spec.md)
  - ✅ [geraetefreigabe: Petra meldet sich auf einem neuen Telefon an](../../openspec/changes/geraetefreigabe/specs/geraetefreigabe/spec.md)
- ✅ **AK2** Freigegebene Geräte je Mitarbeiter sichtbar.
  - ✅ [geraetefreigabe: Fremder Zugang](../../openspec/changes/geraetefreigabe/specs/geraetefreigabe/spec.md)
  - ✅ [geraetefreigabe: Nicole sieht Petras Geräte](../../openspec/changes/geraetefreigabe/specs/geraetefreigabe/spec.md)
- ✅ **AK3** Das alte Gerät wird abgemeldet.
  - ✅ [geraetefreigabe: Gerät entfernen](../../openspec/changes/geraetefreigabe/specs/geraetefreigabe/spec.md)
  - ✅ [geraetefreigabe: Gerätewechsel](../../openspec/changes/geraetefreigabe/specs/geraetefreigabe/spec.md)

### S19: Bestandsdaten aus dem Altsystem übernehmen

Phase 1 · Jobs J5, J12 · 4/4 AK erfüllt

- ✅ **AK1** Kunden per CSV-Import übernehmen, mit Feld-Mapping und Vorschau.
  - ✅ [betreuungsbedarf: Fehlende Angaben im Import](../../openspec/changes/betreuungsbedarf/specs/betreuungsbedarf/spec.md)
  - ✅ [betreuungsbedarf: Matthias' Kundenliste mit Bedarf](../../openspec/changes/betreuungsbedarf/specs/betreuungsbedarf/spec.md)
  - ✅ [betreuungsbedarf: Schreibweisen des Rhythmus](../../openspec/changes/betreuungsbedarf/specs/betreuungsbedarf/spec.md)
  - ✅ [csv-import: Angehöriger wird Kontakt des Kunden](../../openspec/changes/csv-import-angehoerige/specs/csv-import/spec.md)
  - ✅ [csv-import: Blatt der Arbeitsmappe wählen](../../openspec/changes/csv-import-excel/specs/csv-import/spec.md)
  - ✅ [csv-import: Excel-Datei hochladen](../../openspec/changes/csv-import-excel/specs/csv-import/spec.md)
  - ✅ [csv-import: Kostenträger wird zugeordnet](../../openspec/changes/csv-import-kostentraeger/specs/csv-import/spec.md)
  - ✅ [csv-import: Kunden importieren](../../openspec/changes/csv-import/specs/csv-import/spec.md)
  - ✅ [csv-import: Pflichtfeld ohne Spalte](../../openspec/changes/csv-import/specs/csv-import/spec.md)
  - ✅ [csv-import: Privatversichert ist Selbstzahler](../../openspec/changes/csv-import-kostentraeger/specs/csv-import/spec.md)
  - ✅ [csv-import: Spalten zuordnen und Vorschau](../../openspec/changes/csv-import/specs/csv-import/spec.md)
- ✅ **AK2** Laufende Einsatzpläne per CSV-Import übernehmen.
  - ✅ [csv-import: Laufende Serien importieren](../../openspec/changes/csv-import/specs/csv-import/spec.md)
- ✅ **AK3** Feld-Mappings als Preset speichern und wiederverwenden.
  - ✅ [csv-import: Preset mit fehlender Spalte](../../openspec/changes/csv-import/specs/csv-import/spec.md)
  - ✅ [csv-import: Preset speichern und wiederverwenden](../../openspec/changes/csv-import/specs/csv-import/spec.md)
- ✅ **AK4** Plausibilitätsprüfung vor dem Import; fehlerhafte Zeilen werden gemeldet, nichts wird halb importiert.
  - ✅ [betreuungsbedarf: Unbekannter Rhythmus](../../openspec/changes/betreuungsbedarf/specs/betreuungsbedarf/spec.md)
  - ✅ [betreuungsbedarf: Unplausible Dauer im Import](../../openspec/changes/betreuungsbedarf/specs/betreuungsbedarf/spec.md)
  - ✅ [csv-import: Bestehender Kunde in der Datei](../../openspec/changes/csv-import/specs/csv-import/spec.md)
  - ✅ [csv-import: Eine fehlerhafte Zeile verhindert den Import](../../openspec/changes/csv-import/specs/csv-import/spec.md)
  - ✅ [csv-import: Kontakt ohne Namen](../../openspec/changes/csv-import-angehoerige/specs/csv-import/spec.md)
  - ✅ [csv-import: Serie mit unbekanntem Kunden](../../openspec/changes/csv-import/specs/csv-import/spec.md)
  - ✅ [csv-import: Unbekannter Kostenträger](../../openspec/changes/csv-import-kostentraeger/specs/csv-import/spec.md)

### S20: Rollen und Rechte

Phase 1 · Jobs J12 · 3/3 AK erfüllt

- ✅ **AK1** Rollen Mitarbeiter, Teamleitung, Verwaltung, Geschäftsführung und Admin stehen bereit.
  - ✅ [module-und-berechtigungen: Systemrollen stehen bereit](../../openspec/changes/module-und-berechtigungen/specs/module-und-berechtigungen/spec.md)
- ✅ **AK2** Ein Login kann mehrere Rollen haben.
  - ✅ [module-und-berechtigungen: Teamleitung fährt selbst Einsätze](../../openspec/changes/module-und-berechtigungen/specs/module-und-berechtigungen/spec.md)
- ✅ **AK3** Geschäftsführung hat mehr Rechte als die Verwaltung, Admin darf alles.
  - ✅ [module-und-berechtigungen: Admin darf alles](../../openspec/changes/module-und-berechtigungen/specs/module-und-berechtigungen/spec.md)
  - ✅ [module-und-berechtigungen: Geschäftsführung hat mehr Rechte als Verwaltung](../../openspec/changes/module-und-berechtigungen/specs/module-und-berechtigungen/spec.md)

### S21: Datensicherung

Phase 1 · Jobs J12 · 2/2 AK erfüllt

- ✅ **AK1** Tägliche Vollsicherung auf Object Storage in der EU.
  - ✅ [datensicherung: S3-Ziel konfiguriert](../../openspec/changes/automatische-backups/specs/datensicherung/spec.md)
  - ✅ [datensicherung: Sicherung zur eingestellten Zeit](../../openspec/changes/automatische-backups/specs/datensicherung/spec.md)
  - ✅ [datensicherung: Ziel ohne EU-Bestätigung](../../openspec/changes/automatische-backups/specs/datensicherung/spec.md)
- ✅ **AK2** Eine Sicherung lässt sich nachweislich wiederherstellen.
  - ✅ [datensicherung: Wiederherstellbarkeit nachgewiesen](../../openspec/changes/automatische-backups/specs/datensicherung/spec.md)
  - ✅ [datensicherung: Wiederherstellung in eine neue Datenbank](../../openspec/changes/automatische-backups/specs/datensicherung/spec.md)
