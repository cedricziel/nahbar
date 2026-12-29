import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/planning_board.dart';
import 'package:nahbar/planning_board_model.dart';
import 'package:nahbar/screens/planning_board_page.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'support/csv_capture.dart';
import 'support/me.dart';

Map<String, dynamic> _visit(
  String client,
  String start,
  String end,
  double hours, {
  int interval = 1,
  bool single = false,
}) => {
  'assignmentId': single ? null : 'a-$client',
  'visitId': single ? 'v-$client' : null,
  'clientId': 'c-$client',
  'clientName': client,
  'start': start,
  'end': end,
  'hours': hours,
  'intervalWeeks': interval,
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

Future<_Env> _connect({
  bool fail = false,
  bool withDemand = true,
  List<Map<String, dynamic>>? rows,
  Map<String, dynamic>? Function(RequestOptions request)? answer,
}) async {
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
        final custom = answer?.call(request);
        final Map<String, dynamic> data =
            custom ??
            switch (request.path) {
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
                'rows': rows ?? [_petra, _sandra, _melanie],
                'demand': [
                  if (withDemand) ...[
                    _card(
                      's1',
                      'Helga Schneider',
                      'vormittags',
                      draggable: true,
                    ),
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

Future<_Env?> _connectWith(
  Map<String, dynamic> check,
  Map<String, dynamic> petraAfter,
  List<Map<String, dynamic>>? rows,
) => _connect(
  rows: rows,
  answer: (request) => switch ((request.method, request.path)) {
    ('POST', '/utilization/board/suggestions') => {
      'cells': [check],
    },
    ('POST', '/clients/c-Helga Schneider/care-demand/series') => {
      'items': [
        {
          'id': 'new1',
          'clientId': 'c-Helga Schneider',
          'clientName': 'Helga Schneider',
          'employeeId': 'p1',
          'weekday': 2,
          'startTime': '10:15',
          'endTime': '12:15',
          'validFrom': '2027-01-04',
          'intervalWeeks': 1,
        },
      ],
      'warnings': <String>[],
      'board': {
        'rows': [petraAfter],
        'demand': [
          _card(
            's2',
            'Frau Meier',
            'abends',
            draggable: false,
            rhythm: 'daily',
          ),
        ],
        'hiddenWeekendVisits': 0,
      },
    },
    ('DELETE', '/assignments/new1') => <String, dynamic>{},
    _ => null,
  },
);

Future<void> _pump(
  WidgetTester tester,
  _Env env,
  double width, {
  DateTime? now,
}) async {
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
            now: () => now ?? DateTime(2026, 12, 10),
          ),
        ),
      ),
      GoRoute(
        path: '/schedule',
        builder: (_, state) => Scaffold(body: Text('ZIEL ${state.uri}')),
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

/// The cell of a carer on a weekday of week A: a grid cell from 1280 px, a
/// line of the list card below.
Key _cell(double width, String id, int weekday) => width >= boardSideBySideWidth
    ? Key('cell-$id-a-$weekday')
    : Key('list-$id-$weekday');

Future<void> _openDemandTab(WidgetTester tester, double width) async {
  if (width >= boardSideBySideWidth) return;
  await tester.tap(find.text('Offener Bedarf'));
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
        expect(
          chip('p1').color,
          plusMinusColor(NahbarPalette.light, PlusMinusLevel.under),
        );
        expect(chip('s1').label, '+0,5 Std.');
        expect(
          chip('s1').color,
          plusMinusColor(NahbarPalette.light, PlusMinusLevel.ok),
        );
        expect(chip('m1').label, '+6,0 Std.');
        expect(
          chip('m1').color,
          plusMinusColor(NahbarPalette.light, PlusMinusLevel.over),
        );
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
            of: find.byKey(_cell(width, 'p1', 2)),
            matching: find.text('Frau Meier · 2,0 · 08:00–10:00'),
          ),
          findsOne,
        );
        expect(
          find.descendant(
            of: find.byKey(_cell(width, 's1', 3)),
            matching: find.text('abwesend'),
          ),
          findsOne,
        );
        expect(
          find.descendant(
            of: find.byKey(_cell(width, 's1', 5)),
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
        expect(find.byKey(_cell(width, 'm1', 5)), findsOne);
        expect(find.byKey(_cell(width, 'm1', 6)), findsNothing);

        await tester.ensureVisible(find.byKey(const Key('weekend-switch')));
        await tester.tap(find.byKey(const Key('weekend-switch')));
        await tester.pumpAndSettle();

        expect(find.byKey(const Key('hidden-weekend')), findsNothing);
        expect(find.byKey(_cell(width, 'm1', 7)), findsOne);
        expect(
          find.descendant(
            of: find.byKey(_cell(width, 'm1', 6)),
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
        await _openDemandTab(tester, width);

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

  group('laying a card into a cell', () {
    final petraAfter = _row(
      'p1',
      'Petra Pfeiffer',
      soll: 20,
      a: 19,
      b: 19,
      level: 'under',
      plusMinus: -2,
      visitsA: {
        2: [
          _visit('Frau Meier', '08:00', '10:00', 2),
          _visit('Helga Schneider', '10:15', '12:15', 2),
        ],
      },
    );

    Map<String, dynamic> suggestion({
      bool fits = true,
      List<String> conflicts = const [],
      List<String> warnings = const [],
    }) => {
      'employeeId': 'p1',
      'week': 'a',
      'weekday': 2,
      'start': fits ? '10:15' : '',
      'end': fits ? '12:15' : '',
      'fits': fits,
      'detourKm': 4.0,
      'detourMinutes': 8,
      'distanceSource': 'haversine',
      'remainingHours': 3,
      'conflicts': conflicts,
      'warnings': warnings,
      'reasons': ['passt 10:15–12:15'],
    };

    Future<_Env> connect({
      Map<String, dynamic>? check,
      List<Map<String, dynamic>>? rows,
    }) async => (await _connectWith(check ?? suggestion(), petraAfter, rows))!;

    Future<void> dragCardOnto(WidgetTester tester, String cell) async {
      final gesture = await tester.startGesture(
        tester.getCenter(find.byKey(const Key('drag-s1'))),
      );
      await tester.pump();
      await gesture.moveBy(const Offset(0, 40));
      await tester.pump();
      await gesture.moveTo(tester.getCenter(find.byKey(Key(cell))));
      await tester.pump();
      await gesture.up();
      await tester.pumpAndSettle();
    }

    int boardLoads(_Env env) => env.requests
        .where((r) => r.path == '/utilization/board' && r.method == 'GET')
        .length;

    // Story: auslastungsplanung: Karte in eine mögliche Zelle ziehen
    // Story: auslastungsplanung: Wöchentlich in Woche A und B
    testWidgets('drag, confirm and the board changes without reloading', (
      tester,
    ) async {
      final env = await tester.runAsync(connect) as _Env;
      await _pump(tester, env, 1280);

      await dragCardOnto(tester, 'cell-p1-a-2');

      expect(find.byKey(const Key('drop-bar')), findsOne);
      expect(find.text('Helga Schneider · vormittags'), findsWidgets);
      expect(find.text('Beginn 10:15 – 12:15'), findsOne);
      expect(
        tester.widget<Text>(find.byKey(const Key('drop-first-day'))).data,
        'Erster Termin Dienstag, 05.01.2027',
      );
      final check = env.requests.lastWhere(
        (r) => r.path == '/utilization/board/suggestions',
      );
      expect(check.data, {
        'slotId': 's1',
        'week': '2027-01-04',
        'cell': {'employeeId': 'p1', 'week': 'a', 'weekday': 2},
        'intervalWeeks': 1,
      });

      await tester.tap(find.byKey(const Key('drop-confirm')));
      await tester.pumpAndSettle();

      final post = env.requests.lastWhere(
        (r) => r.method == 'POST' && r.path.endsWith('/care-demand/series'),
      );
      expect(post.queryParameters, {'board': '2027-01-04'});
      expect(post.data, {
        'slotId': 's1',
        'employeeId': 'p1',
        'serviceTypeId': null,
        'weekdays': [2],
        'startTime': '10:15',
        'endTime': '12:15',
        'validFrom': '2027-01-04',
        'intervalWeeks': 1,
      });
      expect(find.byKey(const Key('drop-bar')), findsNothing);
      expect(
        find.descendant(
          of: find.byKey(const Key('cell-p1-a-2')),
          matching: find.text('Helga Schneider · 2,0 · 10:15–12:15'),
        ),
        findsOne,
      );
      expect(
        tester.widget<StatusChip>(find.byKey(const Key('plusminus-p1'))).label,
        '−2,0 Std.',
      );
      expect(find.byKey(const Key('card-summary-s1')), findsNothing);
      expect(boardLoads(env), 1, reason: 'the board is not loaded again');

      await tester.tap(find.text('Rückgängig'));
      await tester.pumpAndSettle();
      expect(
        env.requests.any(
          (r) => r.method == 'DELETE' && r.path == '/assignments/new1',
        ),
        isTrue,
      );
      expect(boardLoads(env), 2, reason: 'undoing loads the board again');
    });

    testWidgets('a tap picks the card up and a tap on a cell drops it', (
      tester,
    ) async {
      final env = await tester.runAsync(connect) as _Env;
      await _pump(tester, env, 1280);

      await tester.tap(find.byKey(const Key('pick-s1')));
      await tester.pump();
      expect(find.byKey(const Key('pick-hint')), findsOne);

      await tester.sendKeyEvent(LogicalKeyboardKey.escape);
      await tester.pump();
      expect(find.byKey(const Key('pick-hint')), findsNothing);

      await tester.tap(find.byKey(const Key('pick-s1')));
      await tester.pump();
      await tester.tap(find.byKey(const Key('cell-p1-a-2')));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('drop-bar')), findsOne);

      await tester.tap(find.byKey(const Key('drop-cancel')));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('drop-bar')), findsNothing);
      expect(find.byKey(const Key('card-summary-s1')), findsOne);
    });

    testWidgets('the keyboard picks the card and chooses the cell', (
      tester,
    ) async {
      final env = await tester.runAsync(connect) as _Env;
      await _pump(tester, env, 1280);

      Future<void> activate(Finder finder) async {
        final element = tester.element(
          find.descendant(of: finder, matching: find.byType(Semantics)).first,
        );
        Focus.of(element).requestFocus();
        await tester.pump();
        await tester.sendKeyEvent(LogicalKeyboardKey.enter);
        await tester.pump();
      }

      await activate(find.byKey(const Key('pick-s1')));
      expect(find.byKey(const Key('pick-hint')), findsOne);
      await activate(
        find.descendant(
          of: find.byKey(const Key('cell-p1-a-2')),
          matching: find.byType(InkWell),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('drop-bar')), findsOne);
    });

    // Story: auslastungsplanung: Überschneidung verhindert das Anlegen
    testWidgets('a conflict blocks the drop and nothing is planned', (
      tester,
    ) async {
      final env = (await tester.runAsync(
        () => connect(
          check: suggestion(
            fits: false,
            conflicts: ['Petra ist um 09:00 schon eingeplant'],
          ),
        ),
      ))!;
      await _pump(tester, env, 1280);
      await dragCardOnto(tester, 'cell-p1-a-2');

      expect(find.text('Petra ist um 09:00 schon eingeplant'), findsOne);
      expect(
        tester
            .widget<FilledButton>(find.byKey(const Key('drop-confirm')))
            .onPressed,
        isNull,
      );
      await tester.tap(find.byKey(const Key('drop-cancel')));
      await tester.pumpAndSettle();
      expect(
        env.requests.any((r) => r.path.endsWith('/care-demand/series')),
        isFalse,
      );
      expect(find.byKey(const Key('card-summary-s1')), findsOne);
    });

    // Story: auslastungsplanung: Ausgeschlossene Kraft
    testWidgets('a warning asks for "Trotzdem anlegen"', (tester) async {
      final env = (await tester.runAsync(
        () => connect(
          check: suggestion(
            warnings: ['Der Kunde möchte diese Betreuungskraft nicht'],
          ),
        ),
      ))!;
      await _pump(tester, env, 1280);
      await dragCardOnto(tester, 'cell-p1-a-2');

      expect(
        find.text('Der Kunde möchte diese Betreuungskraft nicht'),
        findsOne,
      );
      expect(find.text('Trotzdem anlegen'), findsOne);
      expect(
        env.requests.any((r) => r.path.endsWith('/care-demand/series')),
        isFalse,
      );
      await tester.tap(find.text('Trotzdem anlegen'));
      await tester.pumpAndSettle();
      expect(
        env.requests.any((r) => r.path.endsWith('/care-demand/series')),
        isTrue,
      );
    });

    // Story: auslastungsplanung: 14-tägig in der gewählten Woche
    testWidgets('"nur diese Woche" plans one week in two from the cell week', (
      tester,
    ) async {
      final env = await tester.runAsync(connect) as _Env;
      await _pump(tester, env, 1280);
      await dragCardOnto(tester, 'cell-p1-a-2');

      await tester.tap(find.text('nur diese Woche'));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('drop-confirm')));
      await tester.pumpAndSettle();

      final post = env.requests.lastWhere(
        (r) => r.path.endsWith('/care-demand/series'),
      );
      expect((post.data as Map)['intervalWeeks'], 2);
      expect((post.data as Map)['anchorWeek'], '2027-01-04');
      expect(
        env.requests
            .where((r) => r.path == '/utilization/board/suggestions')
            .last
            .data,
        containsPair('intervalWeeks', 2),
      );
    });

    // Story: auslastungsplanung: Teamleitung plant nur ihr Team
    testWidgets('a carer of another team takes no card', (tester) async {
      final env = (await tester.runAsync(
        () => connect(
          rows: [
            {..._petra, 'editable': false},
            _sandra,
          ],
        ),
      ))!;
      await _pump(tester, env, 1280);

      await tester.tap(find.byKey(const Key('pick-s1')));
      await tester.pump();
      await tester.tap(
        find.byKey(const Key('cell-p1-a-2')),
        warnIfMissed: false,
      );
      await tester.pumpAndSettle();

      expect(find.byKey(const Key('drop-bar')), findsNothing);
      expect(
        env.requests.any(
          (r) =>
              r.path == '/utilization/board/suggestions' &&
              (r.data as Map).containsKey('cell'),
        ),
        isFalse,
      );
    });
  });

  group('moving a series', () {
    final petraWithout = _row(
      'p1',
      'Petra Pfeiffer',
      soll: 20,
      a: 15,
      b: 15,
      level: 'under',
      plusMinus: -10,
    );
    final sandraWith = _row(
      's1',
      'Sandra Sommer',
      soll: 20,
      a: 22.5,
      b: 22,
      level: 'over',
      plusMinus: 4.5,
      visitsA: {
        4: [_visit('Frau Meier', '08:00', '10:00', 2)],
      },
    );

    Future<_Env> connect({
      List<Map<String, dynamic>>? rows,
      bool fortnightly = false,
    }) async {
      final petra = fortnightly
          ? _row(
              'p1',
              'Petra Pfeiffer',
              soll: 20,
              a: 17,
              b: 17,
              level: 'under',
              plusMinus: -6,
              visitsA: {
                2: [_visit('Frau Meier', '08:00', '10:00', 2, interval: 2)],
              },
            )
          : _petra;
      return _connect(
        rows: rows ?? [petra, _sandra, _melanie],
        answer: (request) => switch ((request.method, request.path)) {
          ('POST', '/assignments/a-Frau Meier/split') => {
            'warnings': <String>['Sandra hat in dieser Woche schon 22 Std.'],
            'board': {
              'rows': [petraWithout, sandraWith],
              'demand': <Map<String, dynamic>>[],
              'hiddenWeekendVisits': 0,
            },
          },
          _ => null,
        },
      );
    }

    Future<void> dragEntryOnto(WidgetTester tester, String cell) async {
      final gesture = await tester.startGesture(
        tester.getCenter(find.byKey(const Key('entry-p1-a-2-a-Frau Meier'))),
      );
      await tester.pump();
      await gesture.moveBy(const Offset(0, 40));
      await tester.pump();
      await gesture.moveTo(tester.getCenter(find.byKey(Key(cell))));
      await tester.pump();
      await gesture.up();
      await tester.pumpAndSettle();
    }

    int boardLoads(_Env env) => env.requests
        .where((r) => r.path == '/utilization/board' && r.method == 'GET')
        .length;

    // Story: auslastungsplanung: Ab einem Datum zu einer anderen Kraft
    testWidgets('a weekly series moves from a chosen day on', (tester) async {
      final env = await tester.runAsync(connect) as _Env;
      await _pump(tester, env, 1280);
      final loads = boardLoads(env);

      await dragEntryOnto(tester, 'cell-s1-a-4');

      expect(find.byKey(const Key('move-bar')), findsOne);
      expect(find.text('Frau Meier verschieben'), findsOne);
      expect(
        find.text(
          'von Petra Pfeiffer, Dienstag, Woche A nach '
          'Sandra Sommer, Donnerstag, Woche A',
        ),
        findsOne,
      );
      // The first Tuesday of the series from today on.
      expect(find.textContaining('05.01.2027'), findsWidgets);

      await tester.tap(find.byKey(const Key('move-confirm')));
      await tester.pumpAndSettle();

      final move = env.requests.lastWhere(
        (r) => r.path == '/assignments/a-Frau Meier/split',
      );
      expect(move.queryParameters, {'board': '2027-01-04'});
      expect(move.data, {
        'from': '2027-01-05',
        'employeeId': 's1',
        'weekday': 4,
      });
      expect(find.byKey(const Key('move-bar')), findsNothing);
      expect(
        tester.widget<Text>(find.byKey(const Key('hours-p1'))).data,
        'Soll 20,0 h · Ist A 15,0 h · B 15,0 h',
      );
      expect(
        tester.widget<Text>(find.byKey(const Key('hours-s1'))).data,
        'Soll 20,0 h · Ist A 22,5 h · B 22,0 h',
      );
      expect(find.text('⚠ Sandra hat in dieser Woche schon 22 Std.'), findsOne);
      expect(boardLoads(env), loads);
    });

    // Story: auslastungsplanung: 14-tägig in die andere Woche
    testWidgets('a 14-day series keeps its start week from the cell', (
      tester,
    ) async {
      final env =
          await tester.runAsync(() => connect(fortnightly: true)) as _Env;
      await _pump(tester, env, 1280);

      await tester.tap(find.byKey(const Key('entry-p1-a-2-a-Frau Meier')));
      await tester.pump();
      expect(find.byKey(const Key('move-hint')), findsOne);
      await tester.tap(find.byKey(const Key('cell-s1-a-4')));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('move-confirm')));
      await tester.pumpAndSettle();

      final move = env.requests.lastWhere(
        (r) => r.path == '/assignments/a-Frau Meier/split',
      );
      expect(move.data, {
        'from': '2027-01-05',
        'employeeId': 's1',
        'weekday': 4,
        'intervalWeeks': 2,
        'anchorWeek': '2027-01-04',
      });
    });

    testWidgets('cancelling leaves the series where it is', (tester) async {
      final env = await tester.runAsync(connect) as _Env;
      await _pump(tester, env, 1280);

      await tester.tap(find.byKey(const Key('entry-p1-a-2-a-Frau Meier')));
      await tester.pump();
      await tester.tap(find.byKey(const Key('cell-s1-a-4')));
      await tester.pump();
      expect(find.byKey(const Key('move-bar')), findsOne);

      await tester.tap(find.byKey(const Key('move-cancel')));
      await tester.pumpAndSettle();

      expect(find.byKey(const Key('move-bar')), findsNothing);
      expect(env.requests.any((r) => r.path.endsWith('/split')), isFalse);
    });

    // Story: auslastungsplanung: Teamleitung plant nur ihr Team
    testWidgets('an entry of another team cannot be picked up', (tester) async {
      final env = (await tester.runAsync(
        () => connect(
          rows: [
            {..._petra, 'editable': false},
            _sandra,
          ],
        ),
      ))!;
      await _pump(tester, env, 1280);

      expect(find.byKey(const Key('entry-p1-a-2-a-Frau Meier')), findsNothing);
      expect(find.text('Frau Meier · 2,0 · 08:00–10:00'), findsOne);
      await tester.tap(find.text('Frau Meier · 2,0 · 08:00–10:00'));
      await tester.pump();

      expect(find.byKey(const Key('move-hint')), findsNothing);
      expect(find.byKey(const Key('move-bar')), findsNothing);
    });

    testWidgets('a single visit opens the schedule of its day', (tester) async {
      final env = (await tester.runAsync(
        () => connect(
          rows: [
            _row(
              'p1',
              'Petra Pfeiffer',
              soll: 20,
              a: 17,
              b: 17,
              level: 'under',
              plusMinus: -6,
              visitsA: {
                2: [_visit('Frau Meier', '08:00', '10:00', 2, single: true)],
              },
            ),
            _sandra,
          ],
        ),
      ))!;
      await _pump(tester, env, 1280);

      await tester.tap(find.byKey(const Key('entry-p1-a-2-v-Frau Meier')));
      await tester.pumpAndSettle();

      expect(find.text('ZIEL /schedule?date=2027-01-05'), findsOne);
    });
  });

  group('the cells for a picked card', () {
    Map<String, dynamic> cell(
      String id,
      String week,
      int weekday, {
      bool fits = true,
      List<String> conflicts = const [],
      List<String> warnings = const [],
    }) => {
      'employeeId': id,
      'week': week,
      'weekday': weekday,
      'start': fits ? '10:15' : '',
      'end': fits ? '12:15' : '',
      'fits': fits,
      'detourKm': fits ? 4.0 : null,
      'detourMinutes': fits ? 8 : null,
      'distanceSource': 'haversine',
      'remainingHours': 3,
      'conflicts': conflicts,
      'warnings': warnings,
      'reasons': fits
          ? [
              if (id == 's1') 'Stammkraft',
              'passt 10:15–12:15',
              '+4 km Umweg',
              '3 Std. bis Soll',
            ]
          : <String>[],
    };

    final all = [
      cell('p1', 'a', 2),
      cell('p1', 'a', 4, warnings: ['Über dem Soll']),
      cell('s1', 'a', 1),
      cell('s1', 'a', 4, fits: false, conflicts: ['Überschneidung 09:00']),
      cell('m1', 'a', 1),
      cell('m1', 'a', 2),
      cell('m1', 'a', 4),
    ];

    Future<_Env> connect() => _connect(
      answer: (request) {
        if (request.method != 'POST' ||
            request.path != '/utilization/board/suggestions') {
          return null;
        }
        final probe = (request.data as Map).containsKey('cell');
        return {
          'cells': probe ? [all.first] : all,
        };
      },
    );

    // Story: auslastungsplanung: Angaben ohne Rangfolge
    testWidgets('mark all possible cells alike and name why others are not', (
      tester,
    ) async {
      final env = await tester.runAsync(connect) as _Env;
      await _pump(tester, env, 1280);

      await tester.tap(find.byKey(const Key('pick-s1')));
      await tester.pumpAndSettle();

      final ask = env.requests.lastWhere(
        (r) => r.path == '/utilization/board/suggestions',
      );
      expect(ask.data, {'slotId': 's1', 'week': '2027-01-04'});
      Color? fill(String key) => tester
          .widget<Container>(
            find
                .descendant(
                  of: find.byKey(Key('cell-$key')),
                  matching: find.byType(Container),
                )
                .first,
          )
          .color;
      final possible = [
        'p1-a-2',
        'p1-a-4',
        's1-a-1',
        'm1-a-1',
        'm1-a-2',
        'm1-a-4',
      ];
      for (final key in possible) {
        for (final fact in [
          'passt 10:15–12:15',
          '+4 km Umweg',
          '3 Std. bis Soll',
        ]) {
          expect(
            find.descendant(
              of: find.byKey(Key('possible-$key')),
              matching: find.text(fact),
            ),
            findsOne,
            reason: '$key names $fact',
          );
        }
      }
      expect(possible.map(fill).toSet(), hasLength(1));
      expect(fill('p1-a-2'), isNot(fill('s1-a-4')));
      expect(
        find.descendant(
          of: find.byKey(const Key('possible-s1-a-1')),
          matching: find.text('Stammkraft'),
        ),
        findsOne,
      );
      expect(find.byTooltip('Über dem Soll'), findsOne);
      expect(
        tester.widget<Text>(find.byKey(const Key('blocked-s1-a-4'))).data,
        'Überschneidung 09:00',
      );
      expect(
        find.byKey(const Key('suggestions')),
        findsNothing,
        reason: 'the cells say it themselves',
      );

      await tester.sendKeyEvent(LogicalKeyboardKey.escape);
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('possible-p1-a-2')), findsNothing);
    });

    testWidgets('an absent day that is possible keeps its label', (
      tester,
    ) async {
      final env = await tester.runAsync(
        () => _connect(
          answer: (request) => request.path == '/utilization/board/suggestions'
              ? {
                  'cells': [
                    for (var day = 1; day <= 5; day++)
                      for (final week in ['a', 'b']) cell('s1', week, day),
                  ],
                }
              : null,
        ),
      ) as _Env;
      await _pump(tester, env, 1280);
      await tester.tap(find.byKey(const Key('pick-s1')));
      await tester.pumpAndSettle();

      final absent = find.ancestor(
        of: find.text('abwesend'),
        matching: find.byType(DragTarget<Object>),
      );
      expect(absent, findsWidgets);
      expect(
        find.descendant(
          of: absent.first,
          matching: find.text('passt 10:15–12:15'),
        ),
        findsOne,
      );
    });

    testWidgets('says so when no cell is possible', (tester) async {
      final env = await tester.runAsync(
        () => _connect(
          answer: (request) => request.path == '/utilization/board/suggestions'
              ? {
                  'cells': [
                    cell('p1', 'a', 2, fits: false, conflicts: ['belegt']),
                  ],
                }
              : null,
        ),
      ) as _Env;
      await _pump(tester, env, 1280);
      await tester.tap(find.byKey(const Key('pick-s1')));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('no-suggestions')), findsOne);
      expect(find.text('belegt'), findsOne);
    });

    // Story: auslastungsplanung: Karte in eine mögliche Zelle ziehen
    testWidgets('a tap on a possible cell opens the confirmation', (
      tester,
    ) async {
      final env = await tester.runAsync(connect) as _Env;
      await _pump(tester, env, 1280);

      await tester.tap(find.byKey(const Key('pick-s1')));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('cell-p1-a-2')));
      await tester.pumpAndSettle();

      expect(find.byKey(const Key('drop-bar')), findsOne);
      expect(find.text('Beginn 10:15 – 12:15'), findsOne);
      expect(find.byKey(const Key('possible-p1-a-2')), findsNothing);
    });

    // Story: auslastungsplanung: Karte in eine mögliche Zelle ziehen
    testWidgets('a changed start is checked again with that start', (
      tester,
    ) async {
      final env = await tester.runAsync(connect) as _Env;
      await _pump(tester, env, 1280);

      await tester.tap(find.byKey(const Key('pick-s1')));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('cell-p1-a-2')));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('drop-start')));
      await tester.pumpAndSettle();
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();

      final check = env.requests.lastWhere(
        (r) =>
            r.path == '/utilization/board/suggestions' &&
            (r.data as Map).containsKey('cell'),
      );
      expect((check.data as Map)['start'], '10:15');
    });

    for (final width in [320.0, 1024.0]) {
      // Story: auslastungsplanung: Listenmodus auf schmalem Bildschirm
      testWidgets('list mode at ${width.toInt()} px: Einplanen lists every '
          'possible cell and a tap confirms', (tester) async {
        final env = await tester.runAsync(connect) as _Env;
        await _pump(tester, env, width);
        await _openDemandTab(tester, width);

        expect(find.byIcon(Icons.drag_indicator), findsOne);
        await tester.ensureVisible(find.byKey(const Key('suggest-s1')));
        await tester.tap(find.byKey(const Key('suggest-s1')));
        await tester.pumpAndSettle();

        final lines = tester
            .widgetList<SuggestionDetails>(find.byType(SuggestionDetails))
            .map(
              (d) => d.suggestion.employeeName.split(' · ').take(2).join(' '),
            )
            .toList();
        expect(lines, [
          'Petra Di A',
          'Petra Do A',
          'Sandra Mo A',
          'Melanie Mo A',
          'Melanie Di A',
          'Melanie Do A',
        ], reason: 'every possible cell in the order of the answer');
        expect(
          find.text('Petra · Di A · 10:15–12:15 · +4 km · 3 Std. bis Soll'),
          findsOne,
        );

        await tester.ensureVisible(find.byKey(const Key('suggestion-m1-a-4')));
        await tester.tap(find.byKey(const Key('suggestion-m1-a-4')));
        await tester.pumpAndSettle();
        expect(find.byKey(const Key('drop-bar')), findsOne);
      });
    }
  });

  testWidgets('says so without open demand', (tester) async {
    final env = (await tester.runAsync(() => _connect(withDemand: false)))!;
    await _pump(tester, env, 1280);
    expect(find.text('Kein offener Bedarf in dieser Woche.'), findsOne);
  });

  // Story: auslastungsplanung: Listenmodus auf schmalem Bildschirm
  for (final width in [1024.0, 320.0]) {
    testWidgets('list mode at ${width.toInt()} px has tabs and no drag', (
      tester,
    ) async {
      final env = (await tester.runAsync(_connect))!;
      await _pump(tester, env, width);

      expect(find.byKey(const Key('list-tabs')), findsOne);
      expect(find.byType(PlanningBoard), findsNothing);
      expect(find.byType(Draggable), findsNothing);
      expect(find.byType(LongPressDraggable), findsNothing);
      expect(find.byKey(const Key('list-p1')), findsOne);
      expect(find.byKey(const Key('hours-p1')), findsOne);

      await tester.tap(find.text('Woche B'));
      await tester.pumpAndSettle();
      expect(find.text('Frau Meier · 2,0 · 08:00–10:00'), findsNothing);

      await tester.tap(find.text('Offener Bedarf'));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('list-p1')), findsNothing);
      expect(find.byKey(const Key('card-summary-s1')), findsOne);
      expect(find.byType(Draggable), findsNothing);
      expect(tester.takeException(), isNull);
    });
  }

  test('the export lists every tour and follows the weekend switch', () {
    final report = boardReportFromJson({
      'weekA': {'start': '2027-01-04'},
      'weekB': {'start': '2027-01-11'},
      'rows': [_petra, _sandra],
      'demand': <Map<String, dynamic>>[],
    });
    final lines = csvLines(boardCsv(report, showWeekend: false));
    expect(lines.first, contains('Woche A Mo;Woche A Di'));
    expect(lines.first, isNot(contains('Woche A Sa')));
    expect(lines[1], startsWith('Petra Pfeiffer;Team A;20,0;17,0;17,0;-6,0;'));
    expect(lines[1], contains('Frau Meier · 2,0 · 08:00–10:00'));
    expect(lines[2], contains('abwesend'));
    expect(
      csvLines(boardCsv(report, showWeekend: true)).first,
      contains('Woche B So'),
    );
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
