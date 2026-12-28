import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

import 'schedule_publish_test.dart' show makeState;
import 'support/me.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  group('mapping', () {
    test('a series without rhythm is weekly', () {
      final slot = assignmentFromJson({'id': 'a1', 'weekday': 2});
      expect(slot.intervalWeeks, 1);
      expect(slot.anchorWeek, '');
      expect(slot.fortnightly, isFalse);
    });

    test('a 14-day series carries its start week', () {
      final slot = assignmentFromJson({
        'id': 'a1',
        'weekday': 2,
        'intervalWeeks': 2,
        'anchorWeek': '2027-01-04',
      });
      expect(slot.fortnightly, isTrue);
      expect(slot.anchorWeek, '2027-01-04');
    });

    test(
      'a new series sends its rhythm and the start week of a 14-day one',
      () {
        Assignment series({int interval = 1, String anchor = ''}) => Assignment(
          id: 'n',
          clientId: 'c1',
          clientName: 'Werner Müller',
          employeeId: 'e1',
          weekday: 2,
          start: '09:00',
          end: '12:00',
          serviceName: 'Einzelbetreuung',
          color: 0xFF0F766E,
          intervalWeeks: interval,
          anchorWeek: anchor,
        );
        final validFrom = DateTime(2027, 1, 5);
        expect(
          assignmentToJson(series(), validFrom),
          containsPair('intervalWeeks', 1),
        );
        expect(
          assignmentToJson(series(), validFrom),
          containsPair('anchorWeek', null),
        );
        final fortnightly = assignmentToJson(
          series(interval: 2, anchor: '2027-01-04'),
          validFrom,
        );
        expect(fortnightly, containsPair('intervalWeeks', 2));
        expect(fortnightly, containsPair('anchorWeek', '2027-01-04'));
      },
    );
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

    Future<void> openDialog(WidgetTester tester, double width) async {
      tester.view.physicalSize = Size(width, 1200);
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
                  monday: DateTime(2027, 1, 4),
                  initialWeekday: 2,
                ),
                child: const Text('öffnen'),
              ),
            ),
          ),
        ),
      );
      await tester.tap(find.text('öffnen'));
      await tester.pumpAndSettle();
    }

    for (final width in [320.0, 1280.0]) {
      testWidgets('plans a 14-day series with a start week at $width px', (
        tester,
      ) async {
        final before = appState.assignments.length;
        await openDialog(tester, width);

        expect(
          find.text('Startwoche'),
          findsNothing,
          reason: 'weekly by default',
        );
        await tester.ensureVisible(find.text('wöchentlich'));
        await tester.tap(find.text('wöchentlich'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('14-tägig').last);
        await tester.pumpAndSettle();

        expect(
          find.text('Woche ab ${dateDe(DateTime(2027, 1, 4))}'),
          findsOneWidget,
        );

        await tester.ensureVisible(find.text('Einsatz speichern'));
        await tester.tap(find.text('Einsatz speichern'));
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 100)),
        );
        await tester.pumpAndSettle();

        expect(appState.assignments.length, before + 1);
        final saved = appState.assignments.last;
        expect(saved.intervalWeeks, 2);
        expect(saved.anchorWeek, '2027-01-04');
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('the start week only offers Mondays', (tester) async {
      await openDialog(tester, 1280);
      await tester.ensureVisible(find.text('wöchentlich'));
      await tester.tap(find.text('wöchentlich'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('14-tägig').last);
      await tester.pumpAndSettle();

      await tester.tap(find.text('Woche ab ${dateDe(DateTime(2027, 1, 4))}'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('13')); // Wednesday 13 January
      await tester.pumpAndSettle();
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();
      expect(
        find.text('Woche ab ${dateDe(DateTime(2027, 1, 4))}'),
        findsOneWidget,
        reason: 'a Wednesday cannot be picked',
      );

      await tester.tap(find.text('Woche ab ${dateDe(DateTime(2027, 1, 4))}'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('11')); // Monday 11 January
      await tester.pumpAndSettle();
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();
      expect(
        find.text('Woche ab ${dateDe(DateTime(2027, 1, 11))}'),
        findsOneWidget,
      );
    });
  });

  group('editing and display', () {
    final requests = <RequestOptions>[];

    Future<AppState> connected(Map<String, dynamic> slot) async {
      requests.clear();
      final state = makeState((request) {
        requests.add(request);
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
                  'clientName': 'Werner Müller',
                  'employeeId': 'e1',
                  'serviceTypeId': 's1',
                  'serviceName': 'Einzelbetreuung',
                  'weekday': 1,
                  'startTime': '09:00',
                  'endTime': '12:00',
                  'validFrom': '2027-01-04',
                  'validTo': '',
                  'visitId': 'v1',
                  'publishState': 'published',
                  ...slot,
                },
              ],
            };
          case '/assignments/a1':
            return {'id': 'a1', 'warnings': []};
          default:
            return {'items': []};
        }
      });
      addTearDown(state.dispose);
      expect(await state.connect('demo@matthias.de', 'demo1234'), isTrue);
      return state;
    }

    test(
      'saving the series with a new rhythm sends it, otherwise it stays out',
      () async {
        final state = await connected({
          'intervalWeeks': 2,
          'anchorWeek': '2027-01-04',
        });
        final slot = state.assignments.single;

        await state.moveAssignment(
          slot,
          date: DateTime(2027, 1, 5),
          start: '10:00',
          end: '13:00',
          employeeId: 'e1',
          scope: MoveScope.series,
        );
        final plain =
            requests.firstWhere((r) => r.path == '/assignments/a1').data as Map;
        expect(
          plain.containsKey('intervalWeeks'),
          isFalse,
          reason: 'the server keeps the rhythm',
        );

        requests.clear();
        await state.moveAssignment(
          state.assignments.single,
          date: DateTime(2027, 1, 5),
          start: '10:00',
          end: '13:00',
          employeeId: 'e1',
          scope: MoveScope.series,
          rhythm: const SeriesRhythm(1, null),
        );
        final weekly =
            requests.firstWhere((r) => r.path == '/assignments/a1').data as Map;
        expect(weekly['intervalWeeks'], 1);
        expect(weekly['anchorWeek'], isNull);
      },
    );

    testWidgets(
      'the move dialog offers the rhythm for the series and sends the start week',
      (tester) async {
        final state = await tester.runAsync(
          () => connected({'intervalWeeks': 1, 'anchorWeek': ''}),
        );
        tester.view.physicalSize = const Size(320, 1200);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: Builder(
                builder: (context) => TextButton(
                  onPressed: () => showMoveDialog(
                    context,
                    state!.assignments.single,
                    DateTime(2027, 1, 4),
                    state: state,
                  ),
                  child: const Text('öffnen'),
                ),
              ),
            ),
          ),
        );
        await tester.tap(find.text('öffnen'));
        await tester.pumpAndSettle();

        expect(
          find.text('Rhythmus'),
          findsNothing,
          reason: 'a single visit has no rhythm',
        );
        await tester.ensureVisible(find.text('Ganze Serie ab jetzt'));
        await tester.tap(find.text('Ganze Serie ab jetzt'));
        await tester.pumpAndSettle();
        await tester.ensureVisible(find.text('wöchentlich'));
        await tester.tap(find.text('wöchentlich'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('14-tägig').last);
        await tester.pumpAndSettle();
        await tester.ensureVisible(find.text('Speichern'));
        await tester.tap(find.text('Speichern'));
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 200)),
        );
        await tester.pumpAndSettle();

        final call =
            requests.singleWhere((r) => r.path == '/assignments/a1').data
                as Map;
        expect(call['intervalWeeks'], 2);
        expect(call['anchorWeek'], '2027-01-04');
        expect(tester.takeException(), isNull);
      },
    );

    for (final width in [320.0, 1280.0]) {
      for (final fortnightly in [true, false]) {
        testWidgets(
          '${fortnightly ? 'shows' : 'omits'} "alle 14 Tage" at $width px',
          (tester) async {
            final state = await tester.runAsync(
              () => connected(
                fortnightly
                    ? {'intervalWeeks': 2, 'anchorWeek': '2027-01-04'}
                    : {'intervalWeeks': 1, 'anchorWeek': ''},
              ),
            );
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
              find.textContaining('alle 14 Tage'),
              fortnightly ? findsWidgets : findsNothing,
            );
            expect(tester.takeException(), isNull);
          },
        );
      }
    }
  });
}
