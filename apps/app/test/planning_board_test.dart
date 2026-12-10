import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/planning_board.dart';
import 'package:nahbar/planning_board_model.dart';
import 'package:nahbar/screens/planning_board_page.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'support/me.dart';

Map<String, dynamic> _visit(
  String client,
  String start,
  String end,
  double hours,
) => {
  'assignmentId': 'a-$client',
  'visitId': null,
  'clientId': 'c-$client',
  'clientName': client,
  'start': start,
  'end': end,
  'hours': hours,
  'intervalWeeks': 1,
  'pairedWith': null,
};

List<Map<String, dynamic>> _week({
  Map<int, List<Map<String, dynamic>>> visits = const {},
  Map<int, String> blocked = const {},
}) => [
  for (var day = 1; day <= 7; day++)
    {
      'weekday': day,
      'blocked': blocked[day],
      'visits': visits[day] ?? <Map<String, dynamic>>[],
    },
];

Map<String, dynamic> _row(
  String id,
  String name, {
  required double soll,
  required double a,
  required double b,
  required String level,
  required double plusMinus,
  Map<int, List<Map<String, dynamic>>> visitsA = const {},
  Map<int, String> blockedA = const {},
  bool overMaxA = false,
}) => {
  'employeeId': id,
  'name': name,
  'team': 'Team A',
  'location': '',
  'employmentType': 'part_time',
  'editable': true,
  'weeklyHours': soll,
  'maxWeeklyHours': null,
  'unavailableWeekdays': <int>[],
  'planningNote': '',
  'a': {'istHours': a, 'overMax': overMaxA},
  'b': {'istHours': b, 'overMax': false},
  'plusMinus': plusMinus,
  'plusMinusLevel': level,
  'uneven': false,
  'days': {'a': _week(visits: visitsA, blocked: blockedA), 'b': _week()},
};

Map<String, dynamic> _card(
  String slot,
  String client,
  String label, {
  required bool draggable,
  String rhythm = 'weekly',
}) => {
  'clientId': 'c-$client',
  'clientName': client,
  'city': 'Neuss',
  'lat': 0,
  'lng': 0,
  'slotId': slot,
  'slotLabel': label,
  'timeFrom': draggable ? '10:00' : null,
  'timeTo': draggable ? '13:00' : null,
  'employeeId': null,
  'employeeName': null,
  'visits': draggable ? 1 : null,
  'intervalWeeks': draggable ? 1 : null,
  'pattern': draggable ? '' : rhythm,
  'dailyKind': draggable ? '' : 'every_n',
  'intervalDays': draggable ? null : 1,
  'minutes': draggable ? 120 : 30,
  'neededVisitsPerWeek': draggable ? 1 : 7,
  'plannedVisitsPerWeek': 0,
  'neededMinutesPerWeek': draggable ? 120 : 210,
  'plannedMinutesPerWeek': 0,
  'staff': 1,
  'incompletePairs': 0,
  'unassignedSeries': 0,
  'draggable': draggable,
};

final _petra = _row(
  'p1',
  'Petra Pfeiffer',
  soll: 20,
  a: 17,
  b: 17,
  level: 'under',
  plusMinus: -6,
  visitsA: {
    2: [_visit('Frau Meier', '08:00', '10:00', 2)],
  },
);
final _sandra = _row(
  's1',
  'Sandra Sommer',
  soll: 20,
  a: 20.5,
  b: 20,
  level: 'ok',
  plusMinus: 0.5,
  blockedA: {3: 'absent', 5: 'unavailable'},
);
final _melanie = _row(
  'm1',
  'Melanie Meyer',
  soll: 10,
  a: 14,
  b: 12,
  level: 'over',
  plusMinus: 6,
  overMaxA: true,
  visitsA: {
    6: [_visit('Herr Brandt', '09:00', '10:00', 1)],
  },
);

typedef _Env = ({AppState state, List<RequestOptions> requests});

Future<_Env> _connect({bool fail = false, bool withDemand = true}) async {
  final requests = <RequestOptions>[];
  final dio = Dio();
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        requests.add(request);
        if (request.path == '/utilization/board' && fail) {
          return handler.reject(
            DioException(
              requestOptions: request,
              response: Response(
                requestOptions: request,
                statusCode: 500,
                data: {'error': 'boom'},
              ),
              type: DioExceptionType.badResponse,
            ),
          );
        }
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
          '/utilization/board' => {
            'weekA': {'start': '2027-01-04', 'isoWeek': 1},
            'weekB': {'start': '2027-01-11', 'isoWeek': 2},
            'rows': [_petra, _sandra, _melanie],
            'demand': [
              if (withDemand) ...[
                _card('s1', 'Helga Schneider', 'vormittags', draggable: true),
                _card(
                  's2',
                  'Frau Meier',
                  'abends',
                  draggable: false,
                  rhythm: 'daily',
                ),
              ],
            ],
            'hiddenWeekendVisits': 1,
            'teams': ['Team A'],
            'locations': <String>[],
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

Future<void> _pump(WidgetTester tester, _Env env, double width) async {
  tester.view.physicalSize = Size(width, 4000);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final router = GoRouter(
    initialLocation: PlanningBoardPage.path,
    routes: [
      GoRoute(
        path: PlanningBoardPage.path,
        builder: (_, _) => Scaffold(
          body: PlanningBoardPage(
            state: env.state,
            initialWeek: DateTime(2027, 1, 4),
          ),
        ),
      ),
      GoRoute(
        path: '/utilization/two-weeks',
        builder: (_, state) => Scaffold(body: Text('ZIEL ${state.uri}')),
      ),
      GoRoute(
        path: '/schedule/open-demand/:clientId',
        builder: (_, state) => Scaffold(body: Text('ZIEL ${state.uri}')),
      ),
    ],
  );
  await tester.pumpWidget(
    MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
  );
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final width in [320.0, 1024.0, 1280.0]) {
    group('at ${width.toInt()} px', () {
      // Story: auslastungsplanung: Plus- und Minusstunden über zwei Wochen
      testWidgets('shows Soll, Ist and the traffic light of every carer', (
        tester,
      ) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env, width);

        expect(env.requests.last.queryParameters['week'], '2027-01-04');
        expect(
          tester.widget<Text>(find.byKey(const Key('hours-p1'))).data,
          'Soll 20,0 h · Ist A 17,0 h · B 17,0 h',
        );
        StatusChip chip(String id) =>
            tester.widget<StatusChip>(find.byKey(Key('plusminus-$id')));
        expect(chip('p1').label, '−6,0 Std.');
        expect(chip('p1').color, plusMinusColor(PlusMinusLevel.under));
        expect(chip('s1').label, '+0,5 Std.');
        expect(chip('s1').color, plusMinusColor(PlusMinusLevel.ok));
        expect(chip('m1').label, '+6,0 Std.');
        expect(chip('m1').color, plusMinusColor(PlusMinusLevel.over));
        expect(tester.takeException(), isNull);
      });

      // Story: auslastungsplanung: Tour eines Tages
      // Story: auslastungsplanung: Abwesend und nicht verfügbar
      testWidgets('lists the tour of a day and names blocked days', (
        tester,
      ) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env, width);

        expect(
          find.descendant(
            of: find.byKey(const Key('cell-p1-a-2')),
            matching: find.text('Frau Meier · 2,0 · 08:00–10:00'),
          ),
          findsOne,
        );
        expect(
          find.descendant(
            of: find.byKey(const Key('cell-s1-a-3')),
            matching: find.text('abwesend'),
          ),
          findsOne,
        );
        expect(
          find.descendant(
            of: find.byKey(const Key('cell-s1-a-5')),
            matching: find.text('nicht verfügbar'),
          ),
          findsOne,
        );
        expect(find.byKey(const Key('over-max-a-m1')), findsOne);
        expect(find.byKey(const Key('over-max-b-m1')), findsNothing);
      });

      // Story: auslastungsplanung: Wochenende einblenden
      testWidgets('hides the weekend until it is switched on', (tester) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env, width);

        expect(find.text('1 Besuch am Wochenende ausgeblendet'), findsOne);
        expect(find.byKey(const Key('cell-m1-a-5')), findsOne);
        expect(find.byKey(const Key('cell-m1-a-6')), findsNothing);

        await tester.ensureVisible(find.byKey(const Key('weekend-switch')));
        await tester.tap(find.byKey(const Key('weekend-switch')));
        await tester.pumpAndSettle();

        expect(find.byKey(const Key('hidden-weekend')), findsNothing);
        expect(find.byKey(const Key('cell-m1-a-7')), findsOne);
        expect(
          find.descendant(
            of: find.byKey(const Key('cell-m1-a-6')),
            matching: find.text('Herr Brandt · 1,0 · 09:00–10:00'),
          ),
          findsOne,
        );
      });

      // Story: auslastungsplanung: Karte eines offenen Bedarfseinsatzes
      // Story: auslastungsplanung: Täglicher Bedarf wird nicht gezogen
      testWidgets('shows a draggable card and a plan button for the rest', (
        tester,
      ) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env, width);

        expect(
          tester.widget<Text>(find.byKey(const Key('card-summary-s1'))).data,
          'Helga Schneider · vormittags · wöchentlich 1x · 2,0 Std. · '
          '10:00–13:00 · Neuss',
        );
        expect(
          tester.widget<Text>(find.byKey(const Key('card-coverage-s1'))).data,
          '0 von 1 Besuch',
        );
        expect(find.byKey(const Key('plan-s1')), findsNothing);
        expect(find.byIcon(Icons.drag_indicator), findsOne);

        await tester.ensureVisible(find.byKey(const Key('plan-s2')));
        await tester.tap(find.byKey(const Key('plan-s2')));
        await tester.pumpAndSettle();
        expect(find.textContaining('slot=s2'), findsOne);
      });
    });
  }

  testWidgets('shows an error with a retry and an empty demand', (
    tester,
  ) async {
    final env = (await tester.runAsync(() => _connect(fail: true)))!;
    await _pump(tester, env, 1280);
    expect(
      find.text('Die Planungstafel konnte nicht geladen werden.'),
      findsOne,
    );
  });

  testWidgets('says so without open demand', (tester) async {
    final env = (await tester.runAsync(() => _connect(withDemand: false)))!;
    await _pump(tester, env, 1280);
    expect(find.text('Kein offener Bedarf in dieser Woche.'), findsOne);
  });

  testWidgets('the switch leads to the two-week view of the same pair', (
    tester,
  ) async {
    final env = (await tester.runAsync(_connect))!;
    await _pump(tester, env, 1280);
    await tester.tap(find.text('Zwei Wochen'));
    await tester.pumpAndSettle();
    expect(find.textContaining('week=2027-01-04'), findsOne);
  });

  // Story: auslastungsplanung: Betreuungskraft ohne Zugriff
  test('the board follows the access of the schedule', () {
    for (final role in ['buero', 'pdl', 'geschaeftsfuehrung', 'teamleitung']) {
      expect(
        mayOpen(Access.systemRole(role), PlanningBoardPage.path),
        isTrue,
        reason: role,
      );
    }
    for (final role in ['betreuungskraft', 'kunde']) {
      final access = Access.systemRole(role);
      expect(mayOpen(access, PlanningBoardPage.path), isFalse, reason: role);
      expect(redirectFor(access, PlanningBoardPage.path), isNotNull);
    }
  });
}
