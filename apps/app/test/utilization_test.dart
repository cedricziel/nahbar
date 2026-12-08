import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/utilization.dart';
import 'package:nahbar/utilization_model.dart';

import 'support/me.dart';
import 'support/search_select.dart';

Map<String, dynamic> _row(
  String id,
  String name,
  String team,
  double target,
  double actual,
  String type,
) => {
  'employeeId': id,
  'name': name,
  'team': team,
  'location': '',
  'employmentType': type,
  'targetHours': target,
  'plannedHours': actual,
  'actualHours': actual,
  'utilization': actual / target * 100,
  'status': utilizationStatus(actual, target),
};

/// A connected [AppState] backed by canned utilization responses.
Future<({AppState state, List<RequestOptions> requests})> _connect() async {
  final requests = <RequestOptions>[];
  final dio = Dio();
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        requests.add(request);
        final team = request.queryParameters['team'];
        final Map<String, dynamic> data = switch (request.path) {
          '/auth/login' => {'token': 'token'},
          '/me' => {
            'id': 'user',
            'name': 'Sabine Weber',
            'email': 'demo@matthias.de',
            ...meAccess('office'),
            'tenantId': 'tenant',
            'tenantName': 'Testbetrieb',
            'team': '',
          },
          '/utilization' => {
            'month': '2027-02',
            'items': [
              if (team == null || team == 'Team A')
                _row('e1', 'Anna Weiss', 'Team A', 100, 60, 'part_time'),
              if (team == null || team == 'Team B')
                _row('e2', 'Ben Braun', 'Team B', 100, 105, 'full_time'),
            ],
            'totalTarget': 200.0,
            'totalPlanned': 165.0,
            'totalActual': 165.0,
            'average': 82.5,
            'teams': ['Team A', 'Team B'],
            'locations': <String>[],
            'calculatedAt': '2027-02-20T10:00:00Z',
          },
          '/utilization/e1' => {
            'employeeId': 'e1',
            'name': 'Anna Weiss',
            'month': '2027-02',
            'visits': [
              {
                'clientName': 'Karl Kunde',
                'serviceName': 'Einzelbetreuung',
                'plannedStart': '2027-02-02T08:00:00Z',
                'status': 'completed',
                'plannedHours': 2.0,
                'actualHours': 2.0,
              },
            ],
            'absences': [
              {
                'id': 'a1',
                'employeeName': 'Anna Weiss',
                'type': 'vacation',
                'startDate': '2027-02-10',
                'endDate': '2027-02-11',
                'days': 2,
                'status': 'approved',
              },
            ],
          },
          _ => {'items': []},
        };
        handler.resolve(Response(requestOptions: request, data: data));
      },
    ),
  );
  final state = AppState(
    api: ApiClient(dio: dio, baseUrl: 'http://localhost/api/v1'),
  );
  await state.connect('demo@matthias.de', 'demo1234');
  return (state: state, requests: requests);
}

Future<void> _pump(WidgetTester tester, AppState state, double width) async {
  tester.view.physicalSize = Size(width, 2400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: UtilizationPage(state: state, initialMonth: DateTime(2027, 2)),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final width in [320.0, 1280.0]) {
    group('at ${width.toInt()} px', () {
      // Story: auslastungsplanung: Überstunden im Monat
      // Story: auslastungsplanung: Unterauslastung
      // Story: auslastungsplanung: Überauslastung
      testWidgets('shows 60 percent as under-utilized', (tester) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env.state, width);

        expect(find.text('Anna Weiss'), findsWidgets);
        expect(find.text('60 %'), findsWidgets);
        expect(find.text('Unterausgelastet'), findsWidgets);
        expect(find.text('105 %'), findsWidgets);
        expect(find.text('Überausgelastet'), findsWidgets);
        if (width > 600) {
          expect(find.text('+5,0 h'), findsWidgets);
          expect(find.text('-40,0 h'), findsWidgets);
        }
        expect(find.textContaining('Februar 2027'), findsWidgets);
        expect(tester.takeException(), isNull);
      });

      testWidgets('filters by team through the API', (tester) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env.state, width);

        await searchAndSelect(
          tester,
          find.descendant(
            of: find.byKey(Key('team-filter')),
            matching: find.byType(TextField),
          ),
          'Team B',
        );

        expect(env.requests.last.path, '/utilization');
        expect(env.requests.last.queryParameters['team'], 'Team B');
        expect(env.requests.last.queryParameters['month'], '2027-02');
        expect(find.text('Anna Weiss'), findsNothing);
        expect(find.text('Ben Braun'), findsWidgets);
        expect(tester.takeException(), isNull);
      });

      testWidgets('steps to the previous month', (tester) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env.state, width);

        await tester.tap(find.byKey(const Key('month-prev')));
        await tester.pumpAndSettle();

        expect(env.requests.last.queryParameters['month'], '2027-01');
        expect(find.textContaining('Januar 2027'), findsWidgets);
      });

      testWidgets('drills down into visits and absences', (tester) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env.state, width);

        await tester.tap(find.text('Anna Weiss').first);
        await tester.pumpAndSettle();

        expect(env.requests.last.path, '/utilization/e1');
        expect(find.text('Karl Kunde'), findsOneWidget);
        expect(find.textContaining('Einzelbetreuung'), findsOneWidget);
        expect(find.textContaining('Urlaub'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    });
  }
}
