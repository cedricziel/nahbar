# Tasks

Jeder Test wird zuerst rot geschrieben und läuft in CI. Die API-Story-Tests stehen in `apps/api/internal/e2etest/story_auslastungsplanung_test.go`, die UI-Story-Tests in `apps/app/integration_test/auslastungsplanung_test.dart`. Beide rufen anfangs `pending`.

**Abhängigkeiten.** Vor Gruppe 2 müssen gebaut sein:

- aus `zwei-wochen-planer`: Task 1.1 (Wochenpaar) und 1.2 (Soll je Woche);
- aus `bedarf-einsaetze` (Spec gemergt in #633): Task 1.1 (Migration 083), 2.2 (offener Bedarf je Einsatz) und 2.4 (Einplanen mit `slotId`).

Fehlt einer davon, wartet die Gruppe. Sie baut nichts davon nach.

**Bestehendes Verhalten.** Keine bestehende Anforderung ändert sich, und kein bestehender Test muss angepasst werden. Die folgenden Tests müssen unverändert grün bleiben:

- die Story-Tests von „Bedarf in Serien einplanen“ in `story_betreuungsbedarf_test.go` und `story_bedarf_einsaetze_test.go`, denn ohne `intervalWeeks` gilt der Rhythmus des Bedarfs wie bisher;
- `series_edit_integration_test.go`, denn `split` ändert sich nur um `?board=`;
- `story_vertretungsvorschlag_test.go`, denn die Vertretung behält ihre Rangfolge; die Tafel nutzt aus `suggestion_ranking.go` nur die Texte.

Jede Gruppe ist ein PR mit weniger als etwa 500 Zeilen.

## 1. Verfügbarkeit und Höchststunden

- [x] 1.1 Migration `086_employee_availability.sql` (`unavailable_weekdays`, `planning_note`, `max_weekly_hours`); Verifikation: Migrationstest; ein bestehender Mitarbeiter hat danach `'{}'`, `''` und `NULL`
- [x] 1.2 API für Mitarbeitende liest und schreibt die drei Felder, lehnt Höchststunden unter den Wochenstunden ab, schreibt den Änderungsverlauf, nimmt die Felder in die Datenauskunft auf; Verifikation: Story-Tests „Verfügbarkeit erfassen“ und „Höchststunden unter den Wochenstunden“
- [x] 1.3 Mitarbeiterformular in der App: Wochentage als Chips, Planungshinweis, Höchststunden; Verifikation: Widget-Test bei 320 px und 1280 px

## 2. API der Tafel

- [x] 2.1 `GET /utilization/board`: Wochenpaar und Soll aus `zwei-wochen-planer`, Ist je Woche, Plus/Minus = Ist A + Ist B − 2 × Soll, Touren je Tag, gesperrte Tage, `hiddenWeekendVisits`, `editable` je Zeile, Filter wie in der Auslastung; neue Route in `apps/api/internal/securitytest/routes_test.go` eintragen; Verifikation: Story-Tests „Tour eines Tages“, „Abwesend und nicht verfügbar“, „Plus- und Minusstunden über zwei Wochen“, „Wochenendbesuche zählen mit“, „Über Höchststunden“, „Betreuungskraft ohne Zugriff“
- [x] 2.2 `demand` aus dem offenen Bedarf je Bedarfseinsatz mit Ort und `draggable`; Verifikation: Story-Tests „Karte eines offenen Bedarfseinsatzes“ und „Täglicher Bedarf wird nicht gezogen“
- [x] 2.3 Abfragen ohne N+1: eine für Serien, eine für Einzeleinsätze, eine für Abwesenheiten; Verifikation: Test mit 30 Kräften zählt höchstens sieben Abfragen (vier für die Tafel, zwei für den offenen Bedarf)

## 3. Tafel lesen (App)

- [x] 3.1 Route `/utilization/board` mit Eintrag in `access.dart`, Umschalter „Monat | Zwei Wochen | Planungstafel“; Verifikation: Router-Test und Test in `rollenbasierte_navigation`, Petra sieht den Eintrag nicht
- [x] 3.2 `PlanningBoard` und `DemandCard` als gemeinsame Komponenten, ins Inventar von `ui-components` eintragen; Zeilenkopf mit Soll und Plus/Minus als Ampel (grün ±1,0, gelb darüber, rot darunter), je Woche das Ist; Schalter „Wochenende anzeigen“ (aus), Hinweis auf ausgeblendete Wochenendbesuche; Verifikation: Widget-Test bei 1280 px, UI-Story „Wochenende einblenden“, `design_system_lint_test.dart` bleibt im Budget
- [x] 3.3 Listenmodus unter 1280 px mit Reitern „Kräfte“ und „Offener Bedarf“, Umschalter „Woche A | Woche B“; Verifikation: Widget-Test bei 1024 px und 320 px ohne ziehbare Elemente
- [x] 3.4 CSV-Export wie die Tafel, folgt Filter und Wochenende-Schalter; Verifikation: Widget-Test prüft Kopfzeile und eine Tour

## 4. Karte ablegen legt eine Serie an

- [x] 4.1 `POST /clients/{id}/care-demand/series` nimmt `intervalWeeks` (1 oder 2, nur bei wöchentlichem oder 14-tägigem Bedarf, sonst 422) und `?board=`; Verifikation: Story-Tests „Wöchentlich in Woche A und B“, „14-tägig in der gewählten Woche“, „Wöchentlicher Bedarf nur in einer Woche“
- [x] 4.2 Lückensuche: fester Beginn, Zeitfenster, 08:00–18:00; Fahrzeit = km / 30 km/h, auf 5 Minuten aufgerundet; Verifikation: Unit-Tabellentest mit leerem Tag, Lücke zwischen zwei Besuchen, zu kleiner Lücke, Fenster ohne Platz und Fenstergrenze
- [x] 4.3 Konflikte sperren, Warnungen brauchen „Trotzdem anlegen“; Verifikation: Story-Tests „Überschneidung verhindert das Anlegen“, „Ausgeschlossene Kraft“, „Befristung und Abwesenheit“, „Teamleitung plant nur ihr Team“, „Matthias plant alle Teams“
- [x] 4.4 App: Ziehen und Ablegen, Bestätigungsleiste mit Beginn, Rhythmus, erstem Datum und Warnungen, „Rückgängig“; Auswahl per Tippen und Tastatur; Zeilen und Karten aus der Antwort ersetzen; Verifikation: Widget-Test für Ziehen, Tippen und Tastatur, Plus/Minus ändert sich ohne Neuladen

## 5. Eintrag verschieben

- [x] 5.1 `split` und `PUT /assignments/{id}` liefern mit `?board=` die geänderten Zeilen; Verifikation: Story-Tests „Ab einem Datum zu einer anderen Kraft“, „14-tägig in die andere Woche“, „Datum in der Vergangenheit“
- [x] 5.2 App: Einträge von Serien ziehbar, wenn die Zeile `editable` ist, Bestätigung „Ab wann?“ mit erstem Termin ab heute; Einzeleinsätze öffnen den Dienstplan; Verifikation: Widget-Test für Serie, Einzeleinsatz und fremdes Team

## 6. API der Angaben je Zelle

- [x] 6.1 `POST /utilization/board/suggestions` (eingetragen in `securitytest/routes_test.go`): jede Zelle mit Bekanntheit, Lücke, Umweg (Luftlinie mal Umwegfaktor), Stunden bis Soll und Warnungen; ausgeschlossene, nicht verfügbare und belegte Zellen sind gesperrt und nennen den Grund; Verifikation: Story-Tests „Angaben ohne Rangfolge“, „Wie gut die Kraft den Kunden kennt“, „Über dem Soll gleichrangig möglich“, „Weg unbekannt“, „Ausgeschlossen, nicht verfügbar oder belegt“
- [x] 6.2 Keine Rangfolge: Antwort nach Name der Kraft, Woche und Tag, ohne `rank`; nur das eigene Team für Teamleitungen; Texte aus `suggestion_ranking.go` wiederverwenden; Verifikation: Story-Tests „Angaben ohne Rangfolge“ und „Teamleitung sieht ihr Team“
- [x] 6.3 OSRM für die Strecken aller möglichen Zellen, jede Strecke einmal, höchstens 32 gleichzeitig, Budget 600 ms, Rest „≈“; Verifikation: `TestBoardSuggestionsRouteEveryPossibleCell` und `TestBoardSuggestionsUnderOneSecond` mit Router-Stub (50 ms, Story-Test „Antwortzeit bei voller Tafel“)

## 7. Hervorhebung der möglichen Zellen (App)

- [x] 7.1 Beim Aufnehmen einer Karte die Angaben laden, alle möglichen Zellen gleich hervorheben und ihre Angaben in der Zelle zeigen, gesperrte Zellen grau mit Grund; geänderter Beginn in der Bestätigungsleiste prüft neu mit `start`; Verifikation: Widget-Test mit Stub-Antwort
- [x] 7.2 Listenmodus: „Einplanen“ an der Karte zeigt alle möglichen Zellen nach Kraft und Tag, ohne Nummern, ein Tipp führt zur Bestätigung; Verifikation: UI-Story „Listenmodus auf schmalem Bildschirm“

## 8. Verifikation und Auslieferung

- [x] 8.1 Journey-Test `TestJourneyAuslastungsplanung` in `apps/api/internal/e2etest/journey_auslastungsplanung_test.go` und UI-Story „Karte in eine mögliche Zelle ziehen“; alle Story-Tests ohne `pending`; Verifikation: alle laufen in CI grün
- [x] 8.2 `verify`-Skill, `flutter analyze --no-fatal-infos`, `flutter test`, `openspec validate --all`; Verifikation: alle grün, `make score-ratchet` besteht
- [ ] 8.3 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: Migration 086 ist gelaufen, `/readyz` der neuen Version antwortet, Nicole öffnet auf Hive die Planungstafel und sieht Karten des offenen Bedarfs
