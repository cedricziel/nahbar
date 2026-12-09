# Design: Einsatzdauer in der Feld-App

## Bestand

- Die API liefert je Einsatz `plannedStart` und `plannedEnd` (`Visit` in `apps/api/internal/api/types.go`). `api_mapping.dart` liest beide in `Visit.start` und `Visit.end`; `Visit.minutes` (`models.dart`) ist schon `end - start`.
- Reiter „Woche“ (`_WeekVisitRow` in `apps/app/lib/screens/field.dart`) zeigt `'${visit.minutes} Min.'`.
- Reiter „Heute“ (`_FieldVisitCardState.build`, Zeitchip „09:00 – 10:30“) zeigt keine Dauer.
- Einsatzdetail (`VisitDetailPage`, `InfoRow` „Zeitfenster“) baut die Uhrzeit von Hand (`visit.start.hour:…`), daher „9:00“ statt „09:00“, und zeigt keine Dauer.

## Änderung

- **Formatierer:** `String minutesDe(int minutes) => '$minutes Min.'` in `models.dart` neben `timeDe`. `_WeekVisitRow`, die Karte und das Detail rufen ihn auf; der String „Min.“ steht danach nur noch an dieser Stelle. Eine Lint-Regel in `design_system_lint_test.dart` ist dafür nicht nötig, weil das Muster danach nur einmal vorkommt.
- **Heute:** Der Zeitchip der Karte zeigt `'${timeDe(visit.start)} – ${timeDe(visit.end)} · ${minutesDe(visit.minutes)}'`. Bei 320 px darf der Chip umbrechen; die Statuschips stehen schon in einem `Wrap`.
- **Detail:** `InfoRow` „Zeitfenster“ mit `'${dateDe(visit.start)} · ${timeDe(visit.start)} – ${timeDe(visit.end)} · ${minutesDe(visit.minutes)}'`. Die Handformatierung entfällt.
- Nach dem Skill `ui-components` sind keine neuen Komponenten nötig: `InfoRow` und der bestehende Chip reichen, Farben und Textstile kommen aus `theme.dart`.

`visit.start` und `visit.end` sind die geplanten Zeiten. Check-in setzt `actualStart`, nicht `start`; deshalb bleibt die Dauer beim Check-in gleich. Eine Verschiebung ändert `plannedStart`/`plannedEnd` und kommt mit dem nächsten Laden an.

## Offline

Der Tagesplan liegt nach dem Laden im lokalen Speicher (`offline_start_test.dart`). Die Dauer wird aus diesen Daten berechnet und braucht kein neues Feld im Cache.

## Datenschutz und Aufbewahrung

Keine neuen Daten, keine Standort- oder Rechnungsdaten.

## Deployment

Nur ein neues Web-Image. Keine Migration, keine Umgebungsvariable, keine Änderung am Hive-Compose-Stack.

## Risiken

- **Platz bei 320 px:** Der Chip wird länger. Der Widget-Test prüft 320 px und 1280 px ohne Überlauf.
