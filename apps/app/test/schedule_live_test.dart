import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

import 'schedule_publish_test.dart' show makeState;
import 'support/me.dart';
import 'support/search_select.dart';

/// The schedule against a scripted API: [respond] sees every request and
/// [weeks] gives the assignments of a week by its Monday.
void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  late List<RequestOptions> requests;
  late ({int status, Map<String, dynamic> body}) Function(String path) answer;
  final thisMonday = AppState.currentMonday();
  final nextMonday = thisMonday.add(const Duration(days: 7));

  Map<String, dynamic> slot(
    String id,
    String client, {
    String visit = 'v1',
    int weekday = 1,
  }) => {
    'id': id,
    'clientId': 'c-$id',
    'clientName': client,
    'employeeId': 'e1',
    'serviceTypeId': 's1',
    'serviceName': 'Einzelbetreuung',
    'weekday': weekday,
    'startTime': '09:00',
    'endTime': '10:00',
    'validFrom': '2026-11-02',
    'validTo': '',
    'visitId': visit,
    'publishState': 'published',
  };

  Map<String, dynamic> visitJson() => {
    'id': 'v1',
    'clientId': 'c-a1',
    'clientName': 'Anna Müller',
    'employeeName': 'Hans Berger',
    'serviceName': 'Einzelbetreuung',
    'plannedStart': '2026-12-03T10:00:00Z',
    'plannedEnd': '2026-12-03T11:00:00Z',
    'status': 'planned',
    'publishState': 'changed',
  };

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
      case '/employees':
        return {
          'items': [
            {
              'id': 'e1',
              'firstName': 'Erika',
              'lastName': 'Muster',
              'active': true,
            },
            {
              'id': 'e2',
              'firstName': 'Hans',
              'lastName': 'Berger',
              'active': true,
            },
          ],
        };
      case '/schedule':
        final week = request.queryParameters['weekStart'];
        return {
          'assignments': [
            if (week == apiDate(thisMonday)) slot('a1', 'Anna Müller'),
            if (week == apiDate(nextMonday)) slot('a2', 'Berta Schmidt'),
          ],
        };
      case '/visits/v1/substitute-suggestions':
        return {
          'items': [
            {'employeeId': 'e2', 'employeeName': 'Hans Berger'},
          ],
        };
      case '/assignments/a1':
        return {'id': 'a1', 'warnings': []};
      default:
        if (request.path.startsWith('/visits/')) {
          final result = answer(request.path);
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
        }
        return {'items': []};
    }
  }

  setUp(() {
    original = appState;
    requests = [];
    answer = (_) => (status: 200, body: {});
  });
  tearDown(() => appState = original);

  Future<void> settle(WidgetTester tester) async {
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 200)),
    );
    await tester.pump();
    await tester.pumpAndSettle();
  }

  Future<AppState> connect(WidgetTester tester, double width) async {
    final state = makeState(respond);
    addTearDown(state.dispose);
    expect(
      await tester.runAsync(() => state.connect('demo@matthias.de', 'x')),
      isTrue,
    );
    appState = state;
    tester.view.physicalSize = Size(width, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    // The test font is wider than the app's.
    tester.platformDispatcher.textScaleFactorTestValue = 0.6;
    addTearDown(tester.platformDispatcher.clearAllTestValues);
    return state;
  }

  Future<void> pumpPage(WidgetTester tester, Widget Function() page) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: AnimatedBuilder(animation: appState, builder: (_, _) => page()),
        ),
      ),
    );
    await settle(tester);
  }

  Future<void> openFrom(
    WidgetTester tester,
    void Function(BuildContext) open,
  ) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: Builder(
            builder: (context) => TextButton(
              onPressed: () => open(context),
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
    group('at ${width.toInt()} px', () {
      // Story: dienstplanung: Woche wechseln
      testWidgets('the next week shows only the slots of that week', (
        tester,
      ) async {
        await connect(tester, width);
        await pumpPage(tester, SchedulePage.new);
        // The week grid labels slots by key, the day list by client name.
        Finder planned(String id, String client) => width < 900
            ? find.text(client, skipOffstage: false)
            : find.byKey(ValueKey('slot-$id'), skipOffstage: false);

        Future<void> showMonday() async {
          if (width < 900) await tester.tap(find.text('Mo').first);
          await tester.pumpAndSettle();
        }

        await showMonday();
        expect(planned('a1', 'Anna Müller'), findsOneWidget);
        expect(planned('a2', 'Berta Schmidt'), findsNothing);

        await tester.tap(find.byTooltip('Nächste Woche'));
        await settle(tester);
        await showMonday();

        expect(
          requests
              .lastWhere((r) => r.path == '/schedule')
              .queryParameters['weekStart'],
          apiDate(nextMonday),
        );
        expect(planned('a2', 'Berta Schmidt'), findsOneWidget);
        expect(planned('a1', 'Anna Müller'), findsNothing);
      });

      // Story: dienstplanung: Einsatz bearbeiten
      testWidgets('the edit dialog saves the series from now on', (
        tester,
      ) async {
        final state = await connect(tester, width);
        await tester.runAsync(() => state.loadSchedule(thisMonday));
        await openFrom(
          tester,
          (context) => showMoveDialog(
            context,
            state.assignments.single,
            thisMonday,
            state: state,
          ),
        );
        expect(find.text('Nur dieser Termin'), findsOneWidget);
        expect(find.text('Ganze Serie ab jetzt'), findsOneWidget);

        await tester.tap(find.text('Ganze Serie ab jetzt'));
        await tester.pumpAndSettle();
        await tester.enterText(
          find.widgetWithText(TextFormField, 'Von'),
          '10:30',
        );
        await tester.enterText(
          find.widgetWithText(TextFormField, 'Bis'),
          '11:30',
        );
        await tester.ensureVisible(find.text('Speichern'));
        await tester.tap(find.text('Speichern'));
        await settle(tester);

        final call = requests.singleWhere((r) => r.path == '/assignments/a1');
        expect(call.method, 'PUT');
        expect(call.data['startTime'], '10:30');
        expect(call.data['endTime'], '11:30');
        expect(requests.any((r) => r.path.startsWith('/visits/')), isFalse);
      });

      // Story: dienstplanung: Einsatz bearbeiten
      testWidgets('a hard conflict stays in the dialog without saving', (
        tester,
      ) async {
        final state = await connect(tester, width);
        await tester.runAsync(() => state.loadSchedule(thisMonday));
        answer = (_) => (
          status: 409,
          body: {
            'error': 'Mitarbeiter überschneidet sich mit einem anderen Einsatz',
            'message':
                'Mitarbeiter überschneidet sich mit einem anderen Einsatz',
          },
        );
        await openFrom(
          tester,
          (context) => showMoveDialog(
            context,
            state.assignments.single,
            thisMonday,
            state: state,
          ),
        );

        await tester.ensureVisible(find.text('Speichern'));
        await tester.tap(find.text('Speichern'));
        await settle(tester);

        expect(find.textContaining('überschneidet sich'), findsOneWidget);
        expect(find.text('Speichern'), findsOneWidget);
        expect(
          tester.widget<FilledButton>(find.byType(FilledButton)).onPressed,
          isNotNull,
        );
      });

      // Story: dienstplanung: Einsatz per Drag-and-drop verschieben
      testWidgets('a drop keeps the time and shows a hard conflict as error', (
        tester,
      ) async {
        final state = await connect(tester, width);
        await tester.runAsync(() => state.loadSchedule(thisMonday));
        answer = (_) => (
          status: 409,
          body: {
            'error': 'Mitarbeiter ist abwesend',
            'message': 'Mitarbeiter ist abwesend',
          },
        );
        await openFrom(
          tester,
          (context) => dropSlot(
            context,
            state,
            state.assignments.single,
            state.employees.first,
            thisMonday.add(const Duration(days: 2)),
          ),
        );
        await settle(tester);

        final call = requests.singleWhere(
          (r) => r.path == '/visits/v1/reschedule',
        );
        expect(call.data['startTime'], '09:00');
        expect(call.data['endTime'], '10:00');
        expect(
          call.data['date'],
          apiDate(thisMonday.add(const Duration(days: 2))),
        );
        expect(find.text('Mitarbeiter ist abwesend'), findsOneWidget);
        expect(find.text('Termin verschoben.'), findsNothing);
      });

      // Story: dienstplanung: Einsatz per Drag-and-drop verschieben
      testWidgets('a drop shows soft warnings in the dismissible notice', (
        tester,
      ) async {
        final state = await connect(tester, width);
        await tester.runAsync(() => state.loadSchedule(thisMonday));
        answer = (_) => (
          status: 200,
          body: {
            'warnings': [
              'Wochenstunden überschritten: 24,5 h bei 20 h Vertrag',
            ],
            'visit': visitJson(),
          },
        );
        await openFrom(
          tester,
          (context) => dropSlot(
            context,
            state,
            state.assignments.single,
            state.employees.first,
            thisMonday.add(const Duration(days: 2)),
          ),
        );
        await settle(tester);

        expect(find.text('Termin verschoben.'), findsOneWidget);
        expect(
          find.textContaining('Wochenstunden überschritten'),
          findsOneWidget,
        );
        await tester.tap(find.byIcon(Icons.close));
        await tester.pumpAndSettle();
        expect(
          find.textContaining('Wochenstunden überschritten'),
          findsNothing,
        );
      });

      // Story: dienstplanung: Warnungen im Dienstplan anzeigen
      testWidgets('handing over a visit lists the warnings of the API', (
        tester,
      ) async {
        final state = await connect(tester, width);
        await tester.runAsync(() => state.loadSchedule(thisMonday));
        const warnings = [
          'Wochenstunden überschritten: 24,5 h bei 20 h Vertrag',
          'Für den Mitarbeiter liegt ein offener Antrag vor (Urlaub)',
        ];
        answer = (path) =>
            (status: 200, body: {'warnings': warnings, 'visit': visitJson()});
        await openFrom(
          tester,
          (context) => showSubstituteDialog(
            context,
            state.assignments.single,
            thisMonday,
          ),
        );
        await settle(tester);

        await searchAndSelect(
          tester,
          find.widgetWithText(TextField, 'Vertretung'),
          'Hans Berger',
        );
        await tester.tap(find.text('Zuweisen'));
        await settle(tester);

        expect(find.text('Vertretung zugewiesen.'), findsOneWidget);
        for (final warning in warnings) {
          expect(find.textContaining(warning), findsOneWidget);
        }
        await tester.tap(find.byIcon(Icons.close));
        await tester.pumpAndSettle();
        expect(find.textContaining(warnings.first), findsNothing);
      });
    });
  }
}
