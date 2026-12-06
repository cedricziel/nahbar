import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<void> pumpPage(
    WidgetTester tester,
    Widget Function() page,
    Size size,
  ) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: AnimatedBuilder(animation: appState, builder: (_, _) => page()),
        ),
      ),
    );
  }

  group('demo mode at phone width', () {
    setUp(() => appState.openDemo());

    testWidgets('publishing turns the draft indicator into published', (
      tester,
    ) async {
      await pumpPage(tester, SchedulePage.new, const Size(320, 900));

      expect(find.text('Woche veröffentlichen'), findsOneWidget);
      expect(find.textContaining('nicht veröffentlicht'), findsOneWidget);

      await tester.tap(find.text('Woche veröffentlichen'));
      await tester.pumpAndSettle();

      expect(find.text('Woche veröffentlicht'), findsOneWidget);
      expect(find.textContaining('nicht veröffentlicht'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    for (final size in const [Size(320, 900), Size(1280, 900)]) {
      for (final reminder in const [
        '3 Einsätze noch im Entwurf, Frist: Donnerstag',
        '1 Einsatz noch im Entwurf, überfällig seit Donnerstag',
      ]) {
        testWidgets('shows the reminder "$reminder" at ${size.width} px', (
          tester,
        ) async {
          appState.planReminder = reminder;
          appState.assignments.first.publishState = 'draft';
          addTearDown(() => appState.planReminder = '');
          await pumpPage(tester, SchedulePage.new, size);

          expect(find.textContaining(reminder), findsOneWidget);
          expect(find.textContaining('nicht veröffentlicht'), findsNothing);
          expect(tester.takeException(), isNull);
        });
      }
    }

    testWidgets('a visit can be handed to a substitute', (tester) async {
      await pumpPage(tester, SchedulePage.new, const Size(320, 900));
      final slot = appState.assignments.firstWhere(
        (a) =>
            a.weekday ==
            (DateTime.now().weekday <= 5 ? DateTime.now().weekday : 1),
      );
      final original = appState.employees.firstWhere(
        (e) => e.id == slot.employeeId,
      );
      final substitute = appState.employees.firstWhere(
        (e) => e.id != slot.employeeId,
      );

      await tester.ensureVisible(find.byKey(ValueKey('slot-${slot.id}')));
      await tester.tap(find.byKey(ValueKey('slot-${slot.id}')));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Vertretung zuweisen'));
      await tester.pumpAndSettle();

      await tester.tap(find.byType(DropdownButtonFormField<Employee>));
      await tester.pumpAndSettle();
      await tester.tap(find.text(substitute.name).last);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Zuweisen'));
      await tester.pumpAndSettle();

      expect(slot.employeeId, substitute.id);
      expect(slot.originalEmployeeId, original.id);
      expect(find.text('Vertretung für ${original.name}'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  });

  testWidgets('the field app hides draft visits', (tester) async {
    appState.openDemo();
    final draft = Visit(
      id: 'draft',
      clientName: 'Entwurf Kunde',
      address: 'Weg 1',
      serviceName: 'Einzelbetreuung',
      employeeName: 'Sabine Vogt',
      start: DateTime.now(),
      end: DateTime.now().add(const Duration(hours: 1)),
      publishState: 'draft',
    );
    final changed = Visit(
      id: 'changed',
      clientName: 'Geänderter Kunde',
      address: 'Weg 2',
      serviceName: 'Einzelbetreuung',
      employeeName: 'Sabine Vogt',
      start: DateTime.now(),
      end: DateTime.now().add(const Duration(hours: 1)),
      publishState: 'changed',
    );
    appState.visits
      ..clear()
      ..addAll([draft, changed]);

    await pumpPage(tester, FieldShell.new, const Size(390, 900));

    expect(find.text('Entwurf Kunde'), findsNothing);
    expect(find.text('Geänderter Kunde'), findsOneWidget);
    expect(find.text('Geändert'), findsOneWidget);
    appState.openDemo();
  });

  group('soft warnings after saving', () {
    const warnings = [
      'Wochenstunden überschritten: 24,5 h geplant bei 20 h Vertrag',
      'Für den Mitarbeiter liegt ein offener Antrag vor (Urlaub)',
    ];
    Map<String, dynamic> respond(RequestOptions request) {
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
                'firstName': 'Erika',
                'lastName': 'Muster',
                'active': true,
              },
            ],
          };
        case '/clients':
          return {
            'items': [
              {
                'id': 'c1',
                'firstName': 'Anna',
                'lastName': 'Müller',
                'status': 'active',
                'birthDate': '1940-01-01',
              },
            ],
          };
        case '/service-types':
          return {
            'items': [
              {
                'id': 's1',
                'name': 'Einzelbetreuung',
                'category': 'einzelbetreuung',
                'active': true,
              },
            ],
          };
        case '/schedule':
          return {
            'assignments': [],
            'publication': {
              'drafts': 3,
              'reminder': '3 Einsätze noch im Entwurf, Frist: Donnerstag',
            },
          };
        case '/assignments':
          return {
            'id': 'a1',
            'clientId': 'c1',
            'clientName': 'Anna Müller',
            'employeeId': 'e1',
            'weekday': 1,
            'startTime': '09:00',
            'endTime': '10:30',
            'warnings': warnings,
          };
        default:
          return {'items': []};
      }
    }

    test('loading the schedule keeps the reminder of the API', () async {
      final state = makeState(respond);
      addTearDown(state.dispose);
      expect(await state.connect('demo@matthias.de', 'demo1234'), isTrue);
      expect(
        state.planReminder,
        '3 Einsätze noch im Entwurf, Frist: Donnerstag',
      );

      await state.loadSchedule(DateTime(2026, 12, 14));
      expect(
        state.planReminder,
        '3 Einsätze noch im Entwurf, Frist: Donnerstag',
      );
    });

    test('adding an assignment returns the warnings of the API', () async {
      final state = makeState(respond);
      addTearDown(state.dispose);
      expect(
        await state.connect('demo@matthias.de', 'demo1234'),
        isTrue,
        reason: state.error,
      );

      final result = await state.addAssignment(
        Assignment(
          id: 'new',
          clientId: 'c1',
          clientName: 'Anna Müller',
          employeeId: 'e1',
          weekday: 1,
          start: '09:00',
          end: '10:30',
          serviceName: 'Einzelbetreuung',
          color: 0xFF0F766E,
        ),
        validFrom: DateTime(2026, 11, 30),
      );

      expect(result, warnings);
    });

    testWidgets('saving a shift lists the warnings in a dismissible banner', (
      tester,
    ) async {
      final state = makeState(respond);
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
                onPressed: () => showAssignmentDialog(
                  context,
                  monday: DateTime(2026, 11, 30),
                  state: state,
                ),
                child: const Text('Einsatz planen öffnen'),
              ),
            ),
          ),
        ),
      );

      await tester.tap(find.text('Einsatz planen öffnen'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Einsatz speichern'));
      await tester.runAsync(
        () => Future<void>.delayed(const Duration(milliseconds: 200)),
      );
      await tester.pumpAndSettle();

      expect(find.text('Einsatz gespeichert.'), findsOneWidget);
      for (final warning in warnings) {
        expect(find.textContaining(warning), findsOneWidget);
      }

      await tester.tap(find.byIcon(Icons.close));
      await tester.pumpAndSettle();
      expect(find.textContaining(warnings.first), findsNothing);
    });
  });

  group('live mode', () {
    test('publishing reloads the schedule and reports counts', () async {
      var published = false;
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
                  'clientName': 'Anna Müller',
                  'employeeId': 'e1',
                  'weekday': 1,
                  'startTime': '09:00',
                  'endTime': '10:00',
                  'serviceName': 'Einzelbetreuung',
                  'visitId': 'v1',
                  'publishState': published ? 'published' : 'draft',
                },
              ],
            };
          case '/schedule/publish':
            expect(request.data, {'weekStart': '2026-11-30'});
            published = true;
            return {
              'weekStart': '2026-11-30',
              'published': 1,
              'republished': 0,
            };
          default:
            return {'items': []};
        }
      });
      addTearDown(state.dispose);
      expect(await state.connect('demo@matthias.de', 'demo1234'), isTrue);
      expect(state.assignments.single.publishState, 'draft');

      final counts = await state.publishWeek(DateTime(2026, 11, 30));

      expect(counts, (published: 1, republished: 0));
      expect(state.assignments.single.publishState, 'published');
    });
  });
}

AppState makeState(Map<String, dynamic> Function(RequestOptions) respond) {
  final dio = Dio();
  final client = ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1');
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) => handler.resolve(
        Response(requestOptions: request, data: respond(request)),
      ),
    ),
  );
  return AppState(api: client);
}
