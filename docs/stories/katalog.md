# Story-Katalog

Jobs, User Stories und Akzeptanzkriterien (AK) aus dem Planungsboard „Nahbar“. Jedes AK wird durch ein oder mehrere OpenSpec-Szenarien beschrieben. Ein Szenario nennt seine AK in einer Zeile `- **Story:** S12 AK2`. Wie weit die AK erfüllt sind, zeigt `make score`; den Stand von `main` zeigt das Handbuch auf GitHub Pages.

Personas für Szenarien und Demodaten:

| Persona    | Rolle                           | Demo-Login          |
| ---------- | ------------------------------- | ------------------- |
| Petra      | Betreuungskraft                 | `feld@matthias.de`  |
| Nicole     | Teamleitung                     | `team@matthias.de`  |
| Matthias   | Verwaltung und Geschäftsführung | `demo@matthias.de`  |
| Frau Meier | Kundin                          | `kunde@matthias.de` |

Format: `make score` liest diese Datei. Eine Story beginnt mit `### S<Nummer>: <Titel>`, darunter folgen die Zeilen `- Phase:`, `- Jobs:` und je AK eine Zeile `- AK<Nummer>: <Text>`.

End-to-End-Abläufe je Persona stehen in [journeys.yaml](journeys.yaml). Sie verweisen auf Story und AK; `make handbook` rendert daraus die Seite „Abläufe“.

## Jobs

| Job | Rolle                  | Job to be done                                                                                                                    | Module                                    |
| --- | ---------------------- | --------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------- |
| J1  | Mitarbeiter            | Wenn ich beim Kunden ankomme, will ich den geplanten Einsatz und die Kundendaten sehen, damit ich richtig versorge.               | Einsatzplanung, Stammdaten                |
| J2  | Mitarbeiter            | Wenn ich eine Leistung erbracht habe, will ich sie mobil dokumentieren und quittieren lassen, damit sie abrechenbar ist.          | Mobile App / Leistungsdoku                |
| J3  | Mitarbeiter            | Wenn ich zwischen Kunden fahre, will ich Fahrten automatisch erfasst haben, damit meine Fahrtkosten korrekt abgerechnet werden.   | Mobile App / Leistungsdoku, Personal / HR |
| J4  | Teamleitung            | Wenn Kunden versorgt werden müssen, will ich Einsätze planen und freigeben, damit alle Termine abgedeckt sind.                    | Einsatzplanung                            |
| J5  | Verwaltung             | Wenn ein neuer Kunde kommt, will ich Kunde und Kostenträger anlegen, damit Leistungen geplant und abgerechnet werden können.      | Stammdaten                                |
| J6  | Verwaltung             | Wenn der Monat abgeschlossen ist, will ich Leistungen inkl. SGB-XI-Budget abrechnen und Rechnungen per E-Mail oder TI versenden.  | Abrechnung und Mahnwesen                  |
| J7  | Verwaltung             | Wenn Zahlungen eingehen, will ich Avise und Bankexporte automatisch zuordnen und offene Posten mahnen, damit der Cashflow stimmt. | Abrechnung und Mahnwesen                  |
| J8  | Verwaltung             | Wenn Mitarbeiter Dokumente schicken (Bescheid, Kostenzusage), will ich sie direkt beim Kunden ablegen.                            | Kommunikation / Kundenportal, Stammdaten  |
| J9  | Teamleitung/Verwaltung | Ich will Dienstpläne, Zeiterfassung, Arbeitszeitkonten und Verträge an einem Ort führen.                                          | Personal / HR                             |
| J10 | Geschäftsführung       | Ich will Produktivität, Rentabilität und Cashflow jederzeit sehen, auch unterwegs auf dem iPad.                                   | Controlling                               |
| J11 | Kunde                  | Ich will meine nächsten Termine, Rechnungen und mein SGB-XI-Budget sehen und Leistungen freigeben.                                | Kommunikation / Kundenportal              |
| J12 | Betrieb                | Ich will Zugänge sicher vergeben und entziehen, Bestandsdaten übernehmen und Daten gesichert wissen.                              | Querschnitt                               |
| J13 | Mitarbeiter            | Wenn ich mich mit Kolleginnen und Kollegen abstimmen muss, will ich das in Räumen der App tun, damit Absprachen beim Betrieb bleiben. | Chat |

## Stories

### S1: Petra bekommt bis Donnerstag ihren Einsatzplan für die nächste Woche und weiß, wann sie zu Frau Meier fährt

- Phase: 1
- Jobs: J1, J4
- AK1: Plan der Folgewoche spätestens donnerstags veröffentlicht und in der App sichtbar.
- AK2: Klar erkennbar: das ist der verbindliche Plan.
- AK3: Je Einsatz Tag, Uhrzeit, Kunde, Adresse, Dauer.
- AK4: Änderungen nach Veröffentlichung lösen Hinweis aus.
- AK5: Kein PDF per WhatsApp mehr nötig.

### S2: Nicole passt den Wochenplan bis Donnerstag an (Krankheit, Urlaub, Sondereinsätze) und veröffentlicht ihn an die Mitarbeiter

- Phase: 1
- Jobs: J4
- AK1: Wochenplan als Entwurf bearbeitbar, für Mitarbeiter unsichtbar.
- AK2: Konflikte (Urlaub, Krankheit, Doppelbelegung) werden angezeigt.
- AK3: Veröffentlichen mit einem Klick.
- AK4: Nach Veröffentlichung sieht jeder Mitarbeiter nur seine eigenen Einsätze.

### S3: Petra startet ihre Arbeitszeit in der App und fährt von zu Hause zum ersten Einsatz bei Frau Meier

- Phase: 1
- Jobs: J3, J9
- AK1: Arbeitszeit mit einem Tipp starten.
- AK2: Startort wird erfasst (Zuhause oder Büro).
- AK3: Anfahrt zum ersten Kunden nach Günstigkeitsprinzip: kürzere Strecke zählt.
- AK4: Vergessener Start nachtragbar, Nachtrag für Nicole sichtbar markiert.
- AK5: Nicole kann Einträge korrigieren, jede Änderung wird dokumentiert (Audit-Log).

### S4: Petra startet bei Ankunft bei Frau Meier die Einsatzzeiterfassung in der App

- Phase: 1
- Jobs: J1, J2
- AK1: Geplanten Einsatz sehen, Start per Tipp.
- AK2: Vorher wichtige Kundenhinweise sichtbar (z. B. Tiere im Haus).
- AK3: Einsatzspezifische Hinweise der Teamleitung je Einsatz hinterlegbar (z. B. Einkaufsfahrt beim nächsten Termin), frühzeitig sichtbar.
- AK4: Funktioniert offline, Sync später.

### S5: Petra stoppt nach dem Einsatz die Einsatzzeit und fährt zum nächsten Kunden; Zeit geht je angefangene Viertelstunde in die Abrechnung

- Phase: 1
- Jobs: J2, J3
- AK1: Einsatzzeit endet per Tipp auf Stopp.
- AK2: Abrechnung je angefangene Viertelstunde, Ist-Zeit bleibt gespeichert.
- AK3: Fahrt zum nächsten Kunden läuft als Arbeitszeit weiter.
- AK4: Pflichtkommentar bei Absage/Ausfall und wenn die Ist-Zeit mehr als 30 Min. von der Planzeit abweicht (drüber oder drunter).

### S6: Petra notiert Besonderheiten zum Einsatz (Berichtswesen)

- Phase: 3
- Jobs: J2
- AK1: Optional kurzer Bericht zu Besonderheiten, am besten per Spracheingabe, kein Zwang.

### S7: Frau Meier unterschreibt mindestens monatlich den Leistungsnachweis, optional quittiert sie jeden Einsatz einzeln

- Phase: 1
- Jobs: J2, J11
- AK1: Kundin kann jeden Einsatz jederzeit in der App unterschreiben.
- AK2: Spätestens zum Monatsende muss der Leistungsnachweis unterschrieben sein, sonst keine Freigabe zur Abrechnung.
- AK3: Alternativ Unterschrift auf Papier: Nicole markiert „Unterschrift liegt in Papierform vor“ (im Audit-Log).
- AK4: Nicole sieht, wo Unterschriften fehlen.

### S8: Nicole prüft am Folgetag Einsatzdauer und Arbeitszeit und gibt den Einsatz zur Abrechnung frei

- Phase: 1
- Jobs: J4, J9
- AK1: Nicole sieht alle Einsätze vom Vortag mit Plan- und Ist-Zeit.
- AK2: Abweichungen und Pflichtkommentare hervorgehoben.
- AK3: Freigabe einzeln oder gesammelt.
- AK4: Zeiten korrigierbar, jede Korrektur im Audit-Log.

### S9: Anfang Folgemonat gibt Nicole die gesamte Leistungserfassung zur Abrechnung frei

- Phase: 1
- Jobs: J4, J6
- AK1: Anfang Folgemonat Übersicht aller Einsätze des Vormonats.
- AK2: Freigabe erst, wenn alle Einsätze geprüft und Unterschriften vorliegen; Offenes wird angezeigt.
- AK3: Nach Freigabe ist der Monat gesperrt; Änderungen nur mit Begründung, im Audit-Log.

### S10: Matthias prüft die Budgets, erstellt die Rechnungen und verschickt sie an die Kostenträger

- Phase: 2
- Jobs: J6

### S11: Nicole nimmt eine neue Kundin auf: Anfrage, Vor-Ort-Gespräch, Datenerfassung, Angebot, Vertrag

- Phase: 2
- Jobs: J5

### S12: Frau Meier sagt einen Einsatz ab; Nicole streicht ihn und informiert Petra; kurzfristige Absage = Ausfall mit voller Dauer

- Phase: 1
- Jobs: J4, J6
- AK1: Nicole erfasst Absage mit Datum, Uhrzeit, Grund (Pflichtkommentar) und wer abgesagt hat (Kunde oder Dienst).
- AK2: Absage durch Kunden am gleichen Tag = kurzfristig: Einsatz wird Ausfall mit der vollen geplanten Dauer und Anfahrtspauschale (Matthias, A9, 10.12.2026).
- AK3: Petra bekommt sofort einen Hinweis in der App.
- AK4: Frühere Absage: Einsatz einfach gestrichen.
- AK5: Geplante Kundenabwesenheiten im Voraus erfassbar (von/bis, Grund z. B. Urlaub, Krankenhaus); betroffene Einsätze werden automatisch ausgesetzt, Mitarbeiter informiert.

### S13: Petra meldet sich krank; Nicole findet betroffene Kunden, sucht eine Vertretung, klärt mit Mitarbeitern und dann mit Kunden

- Phase: 1
- Jobs: J4
- AK1: Petra oder Nicole erfasst Krankmeldung mit Zeitraum.
- AK2: Alle betroffenen Einsätze werden sofort angezeigt.
- AK3: Vertretungsvorschlag je Einsatz nach Verfügbarkeit, „Vertretung gewünscht“, Präferenzen (bevorzugte Vertretung des Kunden), Ausschlüssen (Mitarbeiter, die der Kunde nicht möchte, werden nie vorgeschlagen) und ob der Mitarbeiter schon bei dem Kunden im Einsatz war.
- AK4: Nach Umplanung werden Mitarbeiter und Kunden informiert.

### S14: Matthias legt einen neuen Mitarbeiter an, das System erzeugt Zugangsdaten; Nicole richtet die App mit ihm ein

- Phase: 1
- Jobs: J9, J12
- AK1: Mitarbeiterdaten per CSV-Import einpflegen.
- AK2: Für alle importierten Mitarbeiter werden Zugangsdaten für die App erzeugt.

### S15: Petra sieht in der App die Kontaktdaten ihrer Kunden und deren Angehörigen und kann sie direkt anrufen

- Phase: 1
- Jobs: J1
- AK1: Kontaktdaten von Kunde und Angehörigen je Einsatz sichtbar (nur eigene Kunden).
- AK2: Anruf per Tipp mit unterdrückter Nummer.
- AK3: Ersetzt die Kontaktanzeige der alten App.

### S16: Zugang und Erst-Login

- Phase: 1
- Jobs: J12
- AK1: Einladungslink pro Mitarbeiter, einmalig und zeitlich begrenzt.
- AK2: Einladung gleichzeitig über alle vorhandenen Kanäle (SMS und E-Mail).
- AK3: Mitarbeiter legt das Passwort selbst fest, der Arbeitgeber sieht es nie.
- AK4: Passwort-Reset per E-Mail oder SMS selbst auslösbar.
- AK5: Teamleitung kann die Einladung erneut senden und den Zugang sperren.

### S17: Offboarding

- Phase: 1
- Jobs: J12
- AK1: Teamleitung sperrt den Zugang beim Austritt sofort, auch auf allen Geräten.
- AK2: Erfasste Daten (Einsätze, Zeiten, Doku) bleiben vollständig erhalten.
- AK3: Ausgetretene Mitarbeiter werden in der Planung nicht mehr vorgeschlagen.

### S18: Gerätewechsel

- Phase: 1
- Jobs: J12
- AK1: Anmeldung auf einem neuen Gerät erst nach Freigabe durch die Teamleitung.
- AK2: Freigegebene Geräte je Mitarbeiter sichtbar.
- AK3: Das alte Gerät wird abgemeldet.

### S19: Bestandsdaten aus dem Altsystem übernehmen

- Phase: 1
- Jobs: J5, J12
- AK1: Kunden per CSV-Import übernehmen, mit Feld-Mapping und Vorschau.
- AK2: Laufende Einsatzpläne per CSV-Import übernehmen.
- AK3: Feld-Mappings als Preset speichern und wiederverwenden.
- AK4: Plausibilitätsprüfung vor dem Import; fehlerhafte Zeilen werden gemeldet, nichts wird halb importiert.

### S20: Rollen und Rechte

- Phase: 1
- Jobs: J12
- AK1: Rollen Mitarbeiter, Teamleitung, Verwaltung, Geschäftsführung und Admin stehen bereit.
- AK2: Ein Login kann mehrere Rollen haben.
- AK3: Geschäftsführung hat mehr Rechte als die Verwaltung, Admin darf alles.

### S21: Datensicherung

- Phase: 1
- Jobs: J12
- AK1: Tägliche Vollsicherung auf Object Storage in der EU.
- AK2: Eine Sicherung lässt sich nachweislich wiederherstellen.

### S22: Nicole richtet für Absprachen Räume ein, etwa „Frühdienst“

- Phase: 1
- Jobs: J13
- AK1: Raum für alle Mitarbeitenden, bestimmte Rollen oder ausgewählte Personen anlegen, nur mit der Berechtigung dazu; Teams gibt es nicht zur Auswahl.
- AK2: Räume ändern, für alle öffnen, archivieren und übernehmen; ohne Mitgliedschaft bleibt der Verlauf verschlossen.

### S23: Petra spricht sich mit Nicole und den Kolleginnen im Chat ab

- Phase: 1
- Jobs: J13
- AK1: Im Raum schreiben, auf eine Nachricht antworten und mit Emojis reagieren; keine Nachricht kommt doppelt an.
- AK2: Ungelesenes und Erwähnungen sind am Raum und an der Navigation zu sehen und auf allen Geräten gleich.
- AK3: Ohne Verbindung geschriebene Nachrichten gehen nicht verloren.
