import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/demo_data.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

import 'schedule_publish_test.dart' show makeState;
import 'support/me.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  group('live mode', () {
    final requests = <RequestOptions>[];
    late ({int status, Map<String, dynamic> body}) Function() answer;

    Map<String, dynamic> respond(RequestOptions request) {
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
        case '/schedule':
          return {
            'assignments': [
              {
                'id': 'a1',
                'clientId': 'c1',
                'clientName': 'Anna Müller',
                'employeeId': 'e1',
                'serviceTypeId': 's1',
                'serviceName': 'Einzelbetreuung',
                'weekday': 1,
                'startTime': '09:00',
                'endTime': '10:00',
                'validFrom': '2026-11-02',
                'validTo': '',
                'notes': 'Schlüssel beim Nachbarn',
                'visitId': 'v1',
                'publishState': 'published',
              },
            ],
          };
        case '/visits/v1/reschedule':
          final result = answer();
          if (result.status != 200) {
            throw DioException(
              requestOptions: request,
              response: Response(
                requestOptions: request,
                statusCode: result.status,
                data: result.body,
              ),
            );
          }
          return result.body;
        case '/assignments/a1':
          return {
            'id': 'a1',
            'warnings': ['Wochenstunden überschritten'],
          };
        default:
          return {'items': []};
      }
    }

    Future<AppState> connected() async {
      requests.clear();
      final state = makeState(respond);
      addTearDown(state.dispose);
      expect(await state.connect('demo@matthias.de', 'demo1234'), isTrue);
      state.scheduleWeek = DateTime(2026, 11, 30);
      return state;
    }

    test(
      'moving one visit sends the day and time and returns the warnings',
      () async {
        answer = () => (
          status: 200,
          body: {
            'warnings': ['Mitarbeiter fehlt Qualifikation: Demenz'],
            'visit': {
              'id': 'v1',
              'clientId': 'c1',
              'clientName': 'Anna Müller',
              'employeeName': 'Erika Muster',
              'serviceName': 'Einzelbetreuung',
              'plannedStart': '2026-12-03T10:00:00Z',
              'plannedEnd': '2026-12-03T11:00:00Z',
              'status': 'planned',
              'publishState': 'changed',
            },
          },
        );
        final state = await connected();
        final slot = state.assignments.single;

        final warnings = await state.moveAssignment(
          slot,
          date: DateTime(2026, 12, 3),
          start: '10:00',
          end: '11:00',
          employeeId: 'e2',
        );

        expect(warnings, ['Mitarbeiter fehlt Qualifikation: Demenz']);
        final call = requests.firstWhere(
          (r) => r.path == '/visits/v1/reschedule',
        );
        expect(call.method, 'PUT');
        expect(call.data, {
          'date': '2026-12-03',
          'startTime': '10:00',
          'endTime': '11:00',
          'employeeId': 'e2',
        });
        expect(requests.last.path, '/schedule', reason: 'the week is reloaded');
      },
    );

    test(
      'a hard conflict surfaces as an error and nothing is reloaded',
      () async {
        answer = () => (
          status: 409,
          body: {
            'error': 'Mitarbeiter überschneidet sich mit einem anderen Einsatz',
            'message':
                'Mitarbeiter überschneidet sich mit einem anderen Einsatz',
            'conflicts': [
              'Mitarbeiter überschneidet sich mit einem anderen Einsatz',
            ],
          },
        );
        final state = await connected();
        requests.clear();

        await expectLater(
          state.moveAssignment(
            state.assignments.single,
            date: DateTime(2026, 12, 3),
            start: '10:00',
            end: '11:00',
            employeeId: 'e1',
          ),
          throwsA(
            isA<ApiError>()
                .having((e) => e.status, 'status', 409)
                .having((e) => e.message, 'message', contains('überschneidet')),
          ),
        );
        expect(requests.where((r) => r.path == '/schedule'), isEmpty);
      },
    );

    test(
      'changing the series updates it with its validity and notes',
      () async {
        final state = await connected();
        final slot = state.assignments.single;

        final warnings = await state.moveAssignment(
          slot,
          date: DateTime(2026, 12, 2),
          start: '10:30',
          end: '11:30',
          employeeId: 'e1',
          scope: MoveScope.series,
        );

        expect(warnings, ['Wochenstunden überschritten']);
        final call = requests.firstWhere((r) => r.path == '/assignments/a1');
        expect(call.method, 'PUT');
        expect(call.data, {
          'clientId': 'c1',
          'employeeId': 'e1',
          'serviceTypeId': 's1',
          'weekday': 3,
          'startTime': '10:30',
          'endTime': '11:30',
          'validFrom': '2026-11-02',
          'validTo': null,
          'active': true,
          'notes': 'Schlüssel beim Nachbarn',
        });
      },
    );
  });

  testWidgets('changing from a date splits the series there', (tester) async {
    final requests = <RequestOptions>[];
    // A future week keeps the default date clear of the past.
    final now = DateTime.now();
    final monday = DateUtils.dateOnly(now)
        .add(Duration(days: 14 - now.weekday + 1));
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
        case '/schedule':
          return {
            'assignments': [
              {
                'id': 'a1',
                'clientId': 'c1',
                'clientName': 'Anna Müller',
                'employeeId': 'e1',
                'serviceTypeId': 's1',
                'serviceName': 'Einzelbetreuung',
                'weekday': 1,
                'startTime': '09:00',
                'endTime': '10:00',
                'validFrom': '2026-11-02',
                'validTo': '',
                'visitId': 'v1',
                'publishState': 'published',
              },
            ],
          };
        case '/assignments/a1/split':
          return {'id': 'a2', 'warnings': []};
        default:
          return {'items': []};
      }
    });
    addTearDown(state.dispose);
    expect(
      await tester.runAsync(
        () => state.connect('demo@matthias.de', 'demo1234'),
      ),
      isTrue,
    );
    tester.view.physicalSize = const Size(320, 900);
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
                state.assignments.single,
                monday,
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
    await tester.ensureVisible(find.text('Ab Datum ändern'));
    await tester.tap(find.text('Ab Datum ändern'));
    await tester.pumpAndSettle();
    final pick = find.text('Ab ${dateDe(monday)}');
    expect(pick, findsOneWidget);

    await tester.ensureVisible(pick);
    await tester.tap(pick);
    await tester.pumpAndSettle();
    expect(find.text('Ändern ab'), findsOneWidget);
    await tester.tap(find.text('OK'));
    await tester.pumpAndSettle();

    await tester.enterText(find.widgetWithText(TextFormField, 'Von'), '14:00');
    await tester.enterText(find.widgetWithText(TextFormField, 'Bis'), '15:00');
    await tester.ensureVisible(find.text('Speichern'));
    await tester.tap(find.text('Speichern'));
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 200)),
    );
    await tester.pumpAndSettle();

    final call = requests.singleWhere((r) => r.path == '/assignments/a1/split');
    expect(call.method, 'POST');
    expect(call.data, {
      'from': apiDate(monday),
      'employeeId': 'e1',
      'weekday': 1,
      'startTime': '14:00',
      'endTime': '15:00',
    });
    expect(tester.takeException(), isNull);
  });

  testWidgets('an undecodable answer re-enables the dialog with a message', (
    tester,
  ) async {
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
        case '/schedule':
          return {
            'assignments': [
              {
                'id': 'a1',
                'clientId': 'c1',
                'clientName': 'Anna Müller',
                'employeeId': 'e1',
                'serviceName': 'Einzelbetreuung',
                'weekday': 1,
                'startTime': '09:00',
                'endTime': '10:00',
                'visitId': 'v1',
                'publishState': 'draft',
              },
            ],
          };
        case '/visits/v1/reschedule':
          return {'unexpected': true};
        default:
          return {'items': []};
      }
    });
    addTearDown(state.dispose);
    expect(
      await tester.runAsync(
        () => state.connect('demo@matthias.de', 'demo1234'),
      ),
      isTrue,
    );
    tester.view.physicalSize = const Size(900, 1200);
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
                state.assignments.single,
                DateTime(2026, 11, 30),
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
    await tester.tap(find.text('Speichern'));
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 200)),
    );
    await tester.pumpAndSettle();

    expect(
      find.text('Der Termin konnte nicht gespeichert werden.'),
      findsOneWidget,
    );
    expect(
      tester.widget<FilledButton>(find.byType(FilledButton)).onPressed,
      isNotNull,
    );
  });

  testWidgets('a failed drop explains itself', (tester) async {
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
        case '/schedule':
          return {
            'assignments': [
              {
                'id': 'a1',
                'clientId': 'c1',
                'clientName': 'Anna Müller',
                'employeeId': 'e1',
                'serviceName': 'Einzelbetreuung',
                'weekday': 1,
                'startTime': '09:00',
                'endTime': '10:00',
                'visitId': 'v1',
                'publishState': 'draft',
              },
            ],
          };
        case '/visits/v1/reschedule':
          return {'unexpected': true};
        default:
          return {'items': []};
      }
    });
    addTearDown(state.dispose);
    expect(
      await tester.runAsync(
        () => state.connect('demo@matthias.de', 'demo1234'),
      ),
      isTrue,
    );
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: Builder(
            builder: (context) => TextButton(
              onPressed: () => dropSlot(
                context,
                state,
                state.assignments.single,
                demoEmployees().first,
                DateTime(2026, 12, 2),
              ),
              child: const Text('ablegen'),
            ),
          ),
        ),
      ),
    );

    await tester.tap(find.text('ablegen'));
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 200)),
    );
    await tester.pumpAndSettle();

    expect(
      find.text('Der Termin konnte nicht verschoben werden.'),
      findsOneWidget,
    );
  });

  group('demo mode at phone width', () {
    setUp(() => appState.openDemo());

    Future<void> pump(WidgetTester tester) async {
      tester.view.physicalSize = const Size(320, 1400);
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
    }

    testWidgets('week change, creating and moving an assignment', (
      tester,
    ) async {
      await pump(tester);
      expect(find.textContaining('KW'), findsOneWidget);
      final thisWeek = tester.widget<Text>(find.textContaining('KW')).data;

      await tester.tap(find.byIcon(Icons.chevron_right));
      await tester.pumpAndSettle();
      expect(
        tester.widget<Text>(find.textContaining('KW')).data,
        isNot(thisWeek),
      );
      await tester.tap(find.text('Heute'));
      await tester.pumpAndSettle();
      expect(tester.widget<Text>(find.textContaining('KW')).data, thisWeek);

      final before = appState.assignments.length;
      await tester.tap(find.text('Einsatz'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Einsatz speichern'));
      await tester.pumpAndSettle();
      expect(appState.assignments.length, before + 1);
      final created = appState.assignments.last;

      final day = created.weekday;
      await tester.tap(
        find
            .text(const ['Mo', 'Di', 'Mi', 'Do', 'Fr', 'Sa', 'So'][day - 1])
            .first,
      );
      await tester.pumpAndSettle();
      await tester.ensureVisible(find.byKey(ValueKey('slot-${created.id}')));
      await tester.tap(find.byKey(ValueKey('slot-${created.id}')));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Bearbeiten/Verschieben'));
      await tester.pumpAndSettle();

      final weekday = find.widgetWithText(TextField, 'Wochentag');
      await tester.showKeyboard(weekday);
      await tester.enterText(weekday, 'Freitag');
      await tester.pumpAndSettle();
      await tester.tap(find.textContaining('Freitag').last);
      await tester.pumpAndSettle();
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Von'),
        '11:00',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Bis'),
        '12:00',
      );
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();

      final moved = appState.assignments.firstWhere((a) => a.id == created.id);
      expect((moved.weekday, moved.start, moved.end), (5, '11:00', '12:00'));
      expect(tester.takeException(), isNull);
    });

    testWidgets('an end before the start is refused in the dialog', (
      tester,
    ) async {
      await pump(tester);
      final slot = appState.assignments.firstWhere(
        (a) =>
            a.weekday ==
            (DateTime.now().weekday <= 5 ? DateTime.now().weekday : 1),
      );
      await tester.ensureVisible(find.byKey(ValueKey('slot-${slot.id}')));
      await tester.tap(find.byKey(ValueKey('slot-${slot.id}')));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Bearbeiten/Verschieben'));
      await tester.pumpAndSettle();
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Bis'),
        '01:00',
      );
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();

      expect(find.textContaining('Format HH:MM'), findsOneWidget);
      expect(slot.end, isNot('01:00'));
    });
  });

  group('demo mode at desktop width', () {
    setUp(() => appState.openDemo());

    testWidgets('dragging a slot onto another day moves it', (tester) async {
      tester.view.physicalSize = const Size(1500, 1600);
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
      final first = appState.employees.first.id;
      final mine = appState.assignments.where((a) => a.employeeId == first);
      final slot = mine.first;
      final target = mine.firstWhere((a) => a.weekday != slot.weekday);
      final from = find.byKey(ValueKey('slot-${slot.id}'));
      final to = find.byKey(ValueKey('slot-${target.id}'));
      await tester.ensureVisible(from);
      await tester.pumpAndSettle();

      final gesture = await tester.startGesture(tester.getCenter(from));
      await gesture.moveTo(tester.getCenter(from) + const Offset(20, 0));
      await gesture.moveTo(tester.getCenter(to));
      await gesture.up();
      await tester.pumpAndSettle();

      final moved = appState.assignments.firstWhere((a) => a.id == slot.id);
      expect(moved.weekday, target.weekday);
      expect(moved.employeeId, first);
      expect(find.text('Termin verschoben.'), findsOneWidget);
      expect(tester.takeException(), isNull);
    }, variant: TargetPlatformVariant.only(TargetPlatform.windows));
  });
}
