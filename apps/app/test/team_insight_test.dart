import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/dashboard.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/screens/utilization.dart';
import 'package:nahbar/screens/vacation.dart';
import 'package:nahbar/theme.dart';

import 'schedule_publish_test.dart' show makeState;
import 'support/me.dart';
import 'support/search_select.dart';

/// Nicole leads Team Nord and reads Team Süd of Sandra; Sandra's series and
/// vacation request are not hers to change.
void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  late List<RequestOptions> requests;
  final monday = AppState.currentMonday();

  Map<String, dynamic> slot(String id, String employee, String client) => {
    'id': id,
    'clientId': 'c-$id',
    'clientName': client,
    'employeeId': employee,
    'serviceTypeId': 's1',
    'serviceName': 'Einzelbetreuung',
    'weekday': 1,
    'startTime': '09:00',
    'endTime': '10:00',
    'validFrom': '2026-11-02',
    'validTo': '',
    'visitId': 'v-$id',
    'publishState': 'published',
  };

  Map<String, dynamic> employee(String id, String first, String team) => {
    'id': id,
    'firstName': first,
    'lastName': 'Muster',
    'team': team,
    'active': true,
  };

  Map<String, dynamic> respond(RequestOptions request) {
    requests.add(request);
    final absenceStart = apiDate(monday.add(const Duration(days: 14)));
    switch (request.path) {
      case '/auth/login':
        return {'token': 'test-token'};
      case '/me':
        return {
          'id': 'user',
          'name': 'Nicole Muster',
          'email': 'nicole@example.org',
          ...meAccess('teamlead'),
          'tenantId': 'tenant',
          'tenantName': 'Testbetrieb',
          'team': 'Team Nord',
          'employeeId': 'e1',
        };
      case '/employees':
        return {
          'items': [
            employee('e1', 'Nicole', 'Team Nord'),
            employee('e2', 'Sandra', 'Team Süd'),
          ],
        };
      case '/schedule':
        return {
          'assignments': [
            slot('a1', 'e1', 'Anna Eigen'),
            slot('a2', 'e2', 'Berta Fremd'),
          ],
        };
      case '/absences':
        return {
          'items': [
            for (final (id, who, name) in [
              ('ab1', 'e1', 'Nicole Muster'),
              ('ab2', 'e2', 'Sandra Muster'),
            ])
              {
                'id': id,
                'employeeId': who,
                'employeeName': name,
                'type': 'vacation',
                'startDate': absenceStart,
                'endDate': absenceStart,
                'days': 1,
                'status': 'requested',
              },
          ],
        };
      case '/dashboard':
        return {
          'activeClients': 4,
          'activeEmployees': 2,
          'teams': ['Team Nord', 'Team Süd'],
        };
      case '/utilization':
        return {
          'items': [
            for (final (id, name, team) in [
              ('e1', 'Nicole Muster', 'Team Nord'),
              ('e2', 'Sandra Muster', 'Team Süd'),
            ])
              {
                'employeeId': id,
                'name': name,
                'team': team,
                'employmentType': 'part_time',
                'targetHours': 100.0,
                'plannedHours': 60.0,
                'actualHours': 60.0,
                'utilization': 60.0,
                'status': 'unterausgelastet',
              },
          ],
          'teams': ['Team Nord', 'Team Süd'],
        };
      default:
        return {'items': []};
    }
  }

  setUp(() {
    original = appState;
    requests = [];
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
      await tester.runAsync(() => state.connect('nicole@example.org', 'x')),
      isTrue,
    );
    appState = state;
    tester.view.physicalSize = Size(width, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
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

  Finder slotOf(String id) =>
      find.byKey(ValueKey('slot-$id'), skipOffstage: false);

  Future<void> showMonday(WidgetTester tester, double width) async {
    if (width < 900) await tester.tap(find.text('Mo').first);
    await tester.pumpAndSettle();
  }

  Future<void> chooseTeam(WidgetTester tester, String option) =>
      searchAndSelect(tester, find.widgetWithText(TextField, 'Team'), option);

  for (final width in [320.0, 1280.0]) {
    group('at ${width.toInt()} px', () {
      // Story: teamuebergreifende-einsicht: Eigenes Team ist vorausgewählt
      testWidgets(
        'the schedule starts on the own team and shows all on request',
        (tester) async {
          await connect(tester, width);
          await pumpPage(tester, SchedulePage.new);
          await showMonday(tester, width);

          expect(slotOf('a1'), findsOneWidget);
          expect(slotOf('a2'), findsNothing);

          await chooseTeam(tester, 'Alle Teams');
          await showMonday(tester, width);

          expect(slotOf('a1'), findsOneWidget);
          expect(slotOf('a2'), findsOneWidget);
        },
      );

      testWidgets('a series of another team offers no actions', (tester) async {
        await connect(tester, width);
        await pumpPage(tester, SchedulePage.new);
        await chooseTeam(tester, 'Alle Teams');
        await showMonday(tester, width);

        await tester.tap(slotOf('a2'));
        await tester.pumpAndSettle();
        expect(find.byType(SimpleDialog), findsNothing);
        expect(find.text('Bearbeiten/Verschieben'), findsNothing);

        await tester.tap(slotOf('a1'));
        await tester.pumpAndSettle();
        expect(find.text('Bearbeiten/Verschieben'), findsOneWidget);
        expect(find.text('Vertretung zuweisen'), findsOneWidget);
      });

      testWidgets('the team pick holds for the next page', (tester) async {
        await connect(tester, width);
        await pumpPage(tester, SchedulePage.new);
        await chooseTeam(tester, 'Alle Teams');

        await pumpPage(tester, () => UtilizationPage(state: appState));

        expect(requests.where((r) => r.path == '/utilization'), isNotEmpty);
        expect(
          requests
              .lastWhere((r) => r.path == '/utilization')
              .queryParameters['team'],
          isNull,
        );
      });

      testWidgets('the dashboard starts on the own team', (tester) async {
        await connect(tester, width);
        await pumpPage(tester, () => DashboardPage(state: appState));

        expect(
          requests
              .lastWhere((r) => r.path == '/dashboard')
              .queryParameters['team'],
          'Team Nord',
        );

        await chooseTeam(tester, 'Alle Teams');

        expect(
          requests
              .lastWhere((r) => r.path == '/dashboard')
              .queryParameters['team'],
          isNull,
        );
      });

      testWidgets('the utilization starts on the own team', (tester) async {
        await connect(tester, width);
        await pumpPage(tester, () => UtilizationPage(state: appState));

        expect(
          requests
              .lastWhere((r) => r.path == '/utilization')
              .queryParameters['team'],
          'Team Nord',
        );
        expect(find.text('Nicole Muster'), findsWidgets);
      });

      testWidgets('the vacation calendar starts on the own team, requests of '
          'another team cannot be approved', (tester) async {
        await connect(tester, width);
        await pumpPage(tester, VacationPage.new);

        expect(find.text('Sandra Muster'), findsWidgets);
        expect(find.text('Genehmigen'), findsOneWidget);
        expect(find.text('Ablehnen'), findsOneWidget);
        expect(
          find.descendant(
            of: find.byKey(const ValueKey('cal-team')),
            matching: find.text('Team Nord'),
          ),
          findsOneWidget,
        );
      });
    });
  }
}
