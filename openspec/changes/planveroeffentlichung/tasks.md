# Tasks

## 1. Backend

- [x] 1.1 Der Wochenplan liefert Frist (Donnerstag der Vorwoche, Ende des Tages, in der Zeitzone des Betriebs aus `TZ`), Zahl der Entwürfe im Umfang des Aufrufers und den Zeitpunkt der letzten Veröffentlichung; die Zeitquelle ist in Tests festlegbar; Verifikation: Unit-Test mit festgelegter Uhr für Dienstag, Mittwoch, Donnerstag und Freitag
- [x] 1.2 Erinnerung als Hinweis an Zugänge mit `dienstplan.bearbeiten` ab Mittwoch, höchstens einer je Woche und Zugang, keiner nach Veröffentlichung, keiner für Betreuungskräfte und Kunden; setzt `hinweise-in-der-app` voraus; Verifikation: Story-Tests „Erinnerung vor der Frist“, „Alles veröffentlicht“ und „Betreuungskräfte erhalten keine Erinnerung“ ohne `pending`
- [ ] 1.3 Die Wochenübersicht der Feld-App erhält den Veröffentlichungszeitpunkt je Woche; Verifikation: Story-Test „Verbindlicher Plan erkennbar“ ohne `pending`

## 2. App

- [ ] 2.1 Banner „n Einsätze noch im Entwurf, Frist: Donnerstag“ und „überfällig“ in der Wochenansicht des Dienstplans; Verifikation: Story-Tests „Erinnerung vor der Frist“ und „Frist überschritten“, Widget-Test bei 320 px und 1280 px
- [ ] 2.2 Label „Verbindlicher Plan, veröffentlicht am …“ und Leerzustand „Plan noch nicht veröffentlicht“ in der Wochenübersicht der Feld-App; Verifikation: UI-Stories „Verbindlicher Plan erkennbar“ und „Plan noch nicht veröffentlicht“ ohne `pending`

- [ ] 2.3 Einsatzkarte der Feld-App zeigt Zeitspanne, Dauer („90 Min.“), Kunde und Adresse; Verifikation: UI-Story „Einsatzkarte zeigt alle Angaben“ ohne `pending`

## 3. Verifikation und Auslieferung

- [ ] 3.1 `verify.sh --unit --stories`, `flutter test` und `openspec validate --all` bestehen; `make score` zeigt S1 AK1 bis AK5 und S2 AK1 bis AK4 als erfüllt
- [ ] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org)
