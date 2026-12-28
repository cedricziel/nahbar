import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/series_pattern.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'schedule_publish_test.dart' show makeState;
import 'support/me.dart';

String _days(List<DateTime> days) => days.map(dateDe).join(', ');

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  group('holidays of NRW', () {
    // Story: planungsrhythmus: Option bei Feiertagsmustern
    test('moveable holidays follow Easter', () {
      expect(easterSunday(2027), DateTime(2027, 3, 28));
      expect(isNrwHoliday(DateTime(2027, 3, 26)), isTrue, reason: 'Karfreitag');
      expect(
        isNrwHoliday(DateTime(2027, 3, 29)),
        isTrue,
        reason: 'Ostermontag',
      );
      expect(isNrwHoliday(DateTime(2027, 5, 6)), isTrue, reason: 'Himmelfahrt');
      expect(
        isNrwHoliday(DateTime(2027, 5, 17)),
        isTrue,
        reason: 'Pfingstmontag',
      );
      expect(
        isNrwHoliday(DateTime(2027, 5, 27)),
        isTrue,
        reason: 'Fronleichnam',
      );
      expect(isNrwHoliday(DateTime(2027, 12, 26)), isTrue);
      expect(isNrwHoliday(DateTime(2027, 3, 30)), isFalse);
      expect(isNrwHoliday(DateTime(2027, 1, 6)), isFalse, reason: 'not in NRW');
    });
  });

  group('short text', () {
    final monday = DateTime(2027, 1, 4);
    final cases = <String, SeriesRhythm>{
      'wöchentlich Mo': const SeriesRhythm(1, null, weekdays: [1]),
      'wöchentlich Mo, Do': const SeriesRhythm(1, null, weekdays: [4, 1]),
      'alle 14 Tage': const SeriesRhythm(2, null, weekdays: [1]),
      'jede 3. Woche Mi': const SeriesRhythm(3, null, weekdays: [3]),
      'täglich': const SeriesRhythm(1, null, pattern: 'daily'),
      'jeden 3. Tag': const SeriesRhythm(
        1,
        null,
        pattern: 'daily',
        intervalDays: 3,
      ),
      'werktags': const SeriesRhythm(
        1,
        null,
        pattern: 'daily',
        dailyKind: dailyWorkdays,
      ),
      'sonn- und feiertags': const SeriesRhythm(
        1,
        null,
        pattern: 'daily',
        dailyKind: dailySundaysHolidays,
      ),
      'Sa, So und feiertags': const SeriesRhythm(
        1,
        null,
        pattern: 'daily',
        dailyKind: dailyWeekendHolidays,
      ),
      'monatlich am 1. Mo': const SeriesRhythm(1, null, pattern: 'monthly'),
      'monatlich am letzten Fr': const SeriesRhythm(
        1,
        null,
        pattern: 'monthly',
        monthOrdinal: -1,
        monthWeekday: 5,
      ),
      'wöchentlich Mo, ohne Feiertage': const SeriesRhythm(
        1,
        null,
        weekdays: [1],
        skipHolidays: true,
      ),
    };
    cases.forEach((text, rhythm) {
      // Story: planungsrhythmus: Kurztext im Dienstplan
      test('"$text"', () {
        expect(rhythm.shortText, text);
        expect(monday.weekday, 1);
        // Ostermontag is an unplanned visit exactly where the series skips
        // holidays and runs on the day: it is no longer dropped.
        final easterMonday = DateTime(2027, 3, 29);
        expect(
          rhythm.unplannedOn(easterMonday, monday),
          rhythm.skipHolidays,
          reason: 'Ostermontag of "$text"',
        );
      });
    });
  });

  group('days of a pattern', () {
    // Story: planungsrhythmus: Vorschau der nächsten Termine
    test('every second week counts from the start week', () {
      final rhythm = SeriesRhythm(2, DateTime(2027, 1, 4), weekdays: const [1]);
      expect(
        _days(rhythm.nextDays(DateTime(2027, 1, 4), count: 3)),
        '04.01.2027, 18.01.2027, 01.02.2027',
      );
    });

    test('holidays between the next days are listed as unplanned', () {
      const rhythm = SeriesRhythm(
        1,
        null,
        pattern: 'daily',
        dailyKind: dailyWorkdays,
        skipHolidays: true,
      );
      final preview = rhythm.preview(DateTime(2027, 3, 25));
      expect(
        preview.where((p) => !p.unplanned).map((p) => dateDe(p.day)).join(', '),
        '25.03.2027, 30.03.2027, 31.03.2027, 01.04.2027, 02.04.2027',
        reason: 'the five days do not count the holidays',
      );
      expect(
        preview
            .where((p) => p.unplanned)
            .map((p) => '${dateDe(p.day)} ${p.holidayName}')
            .toList(),
        ['26.03.2027 Karfreitag', '29.03.2027 Ostermontag'],
      );
      expect(preview.map((p) => dateDe(p.day)).toList().take(4).toList(), [
        '25.03.2027',
        '26.03.2027',
        '29.03.2027',
        '30.03.2027',
      ], reason: 'holidays sit in date order between the days');
    });

    test('the last Friday of the month', () {
      const rhythm = SeriesRhythm(
        1,
        null,
        pattern: 'monthly',
        monthOrdinal: -1,
        monthWeekday: 5,
      );
      expect(
        _days(rhythm.nextDays(DateTime(2027, 1, 1), count: 3)),
        '29.01.2027, 26.02.2027, 26.03.2027',
      );
    });
  });

  group('series dialog', () {
    late AppState original;
    setUp(() {
      original = appState;
      appState = AppState()..openDemo();
    });
    tearDown(() {
      appState.dispose();
      appState = original;
    });

    for (final width in [320.0, 1280.0]) {
      // Story: planungsrhythmus: Vorschau der nächsten Termine
      testWidgets('previews the next five days at $width px', (tester) async {
        tester.view.physicalSize = Size(width, 1600);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: Builder(
                builder: (context) => TextButton(
                  onPressed: () => showAssignmentDialog(
                    context,
                    monday: DateTime(2027, 3, 22),
                    initialWeekday: 4,
                  ),
                  child: const Text('öffnen'),
                ),
              ),
            ),
          ),
        );
        await tester.tap(find.text('öffnen'));
        await tester.pumpAndSettle();

        await tester.ensureVisible(find.text('Wöchentlich'));
        await tester.tap(find.text('Wöchentlich'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Täglich').last);
        await tester.pumpAndSettle();
        await tester.ensureVisible(find.text('In festem Abstand'));
        await tester.tap(find.text('In festem Abstand'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Jeden Werktag').last);
        await tester.pumpAndSettle();
        await tester.ensureVisible(find.text('Nicht an Feiertagen'));
        await tester.tap(find.text('Nicht an Feiertagen'));
        await tester.pumpAndSettle();

        expect(find.text('Nächste Termine'), findsOneWidget);
        for (final line in [
          'Do 25.03.2027',
          'Di 30.03.2027',
          'Mi 31.03.2027',
          'Do 01.04.2027',
          'Fr 02.04.2027',
        ]) {
          expect(find.text(line), findsOneWidget, reason: line);
        }
        expect(
          find.text('26.03.2027 Karfreitag – wird ungeplant'),
          findsOneWidget,
        );
        expect(
          find.text('29.03.2027 Ostermontag – wird ungeplant'),
          findsOneWidget,
        );
        expect(
          find.text('Fr 26.03.2027'),
          findsNothing,
          reason: 'a holiday is no sixth day',
        );
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('only the fields of the chosen kind show', (tester) async {
      tester.view.physicalSize = const Size(1280, 1600);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: Builder(
              builder: (context) => TextButton(
                onPressed: () => showAssignmentDialog(
                  context,
                  monday: DateTime(2027, 3, 22),
                  initialWeekday: 4,
                ),
                child: const Text('öffnen'),
              ),
            ),
          ),
        ),
      );
      await tester.tap(find.text('öffnen'));
      await tester.pumpAndSettle();
      expect(find.byType(StatusChip), findsNWidgets(7));
      expect(find.text('Rhythmus'), findsOneWidget);

      await tester.ensureVisible(find.text('Wöchentlich'));
      await tester.tap(find.text('Wöchentlich'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Monatlich').last);
      await tester.pumpAndSettle();
      expect(find.byType(StatusChip), findsNothing);
      expect(find.text('Rhythmus'), findsNothing);
      expect(find.text('Position im Monat'), findsOneWidget);
    });
  });

  group('week view', () {
    // Story: planungsrhythmus: Kurztext im Dienstplan
    for (final width in [320.0, 1280.0]) {
      testWidgets('shows the short text of a series at $width px', (
        tester,
      ) async {
        final state = await tester.runAsync(() async {
          final state = makeState((request) {
            switch (request.path) {
              case '/auth/login':
                return {'token': 'test-token'};
              case '/me':
                return {
                  'id': 'user',
                  'name': 'Sabine Weber',
                  'email': 'demo@matthias.de',
                  ...meAccess('office'),
                  'tenantId': 'tenant',
                  'tenantName': 'Testbetrieb',
                  'team': '',
                };
              case '/employees':
                return {
                  'items': [
                    {
                      'id': 'e1',
                      'firstName': 'Petra',
                      'lastName': 'Weber',
                      'active': true,
                    },
                  ],
                };
              case '/schedule':
                return {
                  'assignments': [
                    {
                      'id': 'a1',
                      'clientId': 'c1',
                      'clientName': 'Frau Meier',
                      'employeeId': 'e1',
                      'serviceTypeId': 's1',
                      'serviceName': 'Einzelbetreuung',
                      'weekday': 1,
                      'startTime': '09:00',
                      'endTime': '12:00',
                      'validFrom': '2027-01-04',
                      'validTo': '',
                      'pattern': 'weekly',
                      'weekdays': [1],
                      'intervalWeeks': 1,
                      'skipHolidays': true,
                      'replanReason': 'holiday',
                    },
                  ],
                  'unplannedCount': 1,
                };
              default:
                return {'items': []};
            }
          });
          addTearDown(state.dispose);
          expect(await state.connect('demo@matthias.de', 'demo1234'), isTrue);
          return state;
        });
        final original = appState;
        appState = state!;
        addTearDown(() => appState = original);
        tester.view.physicalSize = Size(width, 1400);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: AnimatedBuilder(
                animation: appState,
                builder: (_, _) => const SchedulePage(),
              ),
            ),
          ),
        );
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 200)),
        );
        await tester.pumpAndSettle();
        if (width < 900) {
          await tester.tap(find.text('Mo').first);
          await tester.pumpAndSettle();
        }
        expect(
          find.textContaining('wöchentlich Mo, ohne Feiertage'),
          findsWidgets,
        );
        expect(find.textContaining('Ungeplant – Feiertag'), findsWidgets);
        expect(find.text('1 ungeplanter Einsatz'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    }
  });
}
