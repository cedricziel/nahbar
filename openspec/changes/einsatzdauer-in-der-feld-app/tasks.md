# Tasks

Ein Build-PR genügt. Er ersetzt die `pending`-Aufrufe in `apps/app/test/field_duration_test.dart` durch echte Widget-Tests, führt `make score` aus und committet `stand.md` und `stand.json`.

## 1. Dauer anzeigen

- [ ] 1.1 `minutesDe` in `models.dart`; `_WeekVisitRow`, Karte im Reiter „Heute“ und Zeile „Zeitfenster“ im Einsatzdetail nutzen `timeDe` und `minutesDe`. Verifikation: Die vier Szenarien in `apps/app/test/field_duration_test.dart` laufen ohne `pending`, bei 320 px und 1280 px ohne Überlauf; `field_week_test.dart` bleibt grün; `flutter analyze --no-fatal-infos` sauber.

## 2. Meilenstein

- [ ] 2.1 Deploy auf Hive durch den Orchestrator und URL melden. Verifikation: Petra sieht auf der gemeldeten URL in „Heute“ und im Einsatzdetail „90 Min.“ für einen Einsatz von 09:00 bis 10:30. Bewiesen durch die Journey `apps/app/integration_test/feldapp_dauer_test.dart` (`make stories`): Petra meldet sich an, sieht im Tagesplan Beginn, Ende und Dauer ihres veröffentlichten Einsatzes und dieselben Werte im Einsatzdetail.
