import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/screens/two_weeks.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/two_weeks_model.dart';
import 'package:nahbar/widgets.dart';

import 'support/csv_capture.dart';
import 'support/me.dart';
import 'support/table_filters.dart';
import 'support/table_summary.dart';

Map<String, dynamic> _hours(num target, num planned, num actual) => {
  'targetHours': target,
  'plannedHours': planned,
  'actualHours': actual,
};

Map<String, dynamic> _row(
  String id,
  String name,
  String team,
  Map<String, dynamic> a,
  Map<String, dynamic> b,
  num difference,
) => {
  'employeeId': id,
  'name': name,
  'team': team,
  'location': '',
  'employmentType': 'part_time',
  'a': a,
  'b': b,
  'plannedDifference': difference,
  'uneven': difference.abs() > 2,
};

final _petra = _row(
  'p1',
  'Petra Pfeiffer',
  'Team A',
  _hours(20, 7, 0),
  _hours(20, 4, 0),
  3,
);
final _sandra = _row(
  's1',
  'Sandra Sommer',
  'Team A',
  _hours(20, 3, 0),
  _hours(20, 3, 0),
  0,
);
final _melanie = _row(
  'm1',
  'Melanie Meyer',
  'Team B',
  _hours(20, 10, 2),
  _hours(20, 8, 0),
  2,
);

String _day(DateTime d) =>
    '${d.year}-${d.month.toString().padLeft(2, '0')}-${d.day.toString().padLeft(2, '0')}';

typedef _Env = ({
  AppState state,
  List<RequestOptions> requests,
  List<Download> saved,
});

/// A connected [AppState] backed by canned two-week responses; [fail] answers
/// the view with a server error.
Future<_Env> _connect({
  bool fail = false,
  List<Map<String, dynamic>>? rows,
}) async {
  final requests = <RequestOptions>[];
  final saved = <Download>[];
  final dio = Dio();
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        requests.add(request);
        if (request.path == '/utilization/two-weeks' && fail) {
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
        final team = request.queryParameters['team'];
        final weekA = weekPairStart(
          DateTime.parse(
            request.queryParameters['week'] as String? ?? '2027-01-04',
          ),
        );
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
          '/utilization/two-weeks' => {
            'weekA': {'start': _day(weekA), 'isoWeek': isoWeekOf(weekA)},
            'weekB': {
              'start': _day(DateTime(weekA.year, weekA.month, weekA.day + 7)),
              'isoWeek': isoWeekOf(weekA) + 1,
            },
            'items': [
              for (final row in rows ?? [_petra, _sandra, _melanie])
                if (team == null || row['team'] == team) row,
            ],
            'teams': ['Team A', 'Team B'],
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
    saver: (file) async => saved.add(file),
  );
  await state.connect('demo@matthias.de', 'demo1234');
  return (state: state, requests: requests, saved: saved);
}

int isoWeekOf(DateTime monday) {
  final thursday = DateTime(monday.year, monday.month, monday.day + 3);
  return 1 + thursday.difference(DateTime(thursday.year)).inDays ~/ 7;
}

Future<void> _pump(
  WidgetTester tester,
  _Env env,
  double width, {
  DateTime? week,
}) async {
  tester.view.physicalSize = Size(width, 4000);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final router = GoRouter(
    initialLocation: TwoWeeksPage.path,
    routes: [
      GoRoute(
        path: TwoWeeksPage.path,
        builder: (_, _) => Scaffold(
          body: TwoWeeksPage(
            state: env.state,
            initialWeek: week ?? DateTime(2027, 1, 4),
          ),
        ),
      ),
      GoRoute(
        path: '/schedule',
        builder: (_, state) => Scaffold(body: Text('ZIEL ${state.uri}')),
      ),
      GoRoute(
        path: '/utilization',
        builder: (_, state) => Scaffold(body: Text('ZIEL ${state.uri}')),
      ),
    ],
  );
  await tester.pumpWidget(
    MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
  );
  await tester.pumpAndSettle();
}

typedef _Hours = (String target, String planned, String actual);

/// The summary of the table: a list on a narrow layout, the totals under the
/// columns on a wide one.
void _expectSummary(
  WidgetTester tester,
  double width, {
  required String forces,
  required _Hours a,
  required _Hours b,
  required String uneven,
}) {
  String flat(String week, _Hours h) =>
      '$week: Soll ${h.$1} · Plan ${h.$2} · Ist ${h.$3}';
  expectSummaryRow(
    tester,
    wide: width > 900,
    flat: [forces, flat('Woche A', a), flat('Woche B', b), uneven],
    columns: {
      'name': forces,
      'a-target': a.$1,
      'a-planned': a.$2,
      'a-actual': a.$3,
      'b-target': b.$1,
      'b-planned': b.$2,
      'b-actual': b.$3,
      'distribution': uneven,
    },
  );
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  group('week pairs', () {
    DateTime day(String s) => DateTime.parse(s);

    test('an odd week is week A, an even week leads back to it', () {
      expect(weekPairStart(day('2027-01-04')), day('2027-01-04'));
      expect(weekPairStart(day('2027-01-13')), day('2027-01-04'));
      expect(weekPairStart(day('2027-01-10')), day('2027-01-04'));
      expect(weekPairStart(day('2026-12-21')), day('2026-12-14'));
    });

    test('week 53 pairs with the following week 1', () {
      expect(weekPairStart(day('2026-12-28')), day('2026-12-28'));
      expect(weekPairStart(day('2027-01-01')), day('2026-12-28'));
    });

    test('the arrows lead from pair to pair through the year end', () {
      expect(nextWeekPair(day('2026-12-14')), day('2026-12-28'));
      expect(nextWeekPair(day('2026-12-28')), day('2027-01-04'));
      expect(previousWeekPair(day('2027-01-04')), day('2026-12-28'));
      expect(previousWeekPair(day('2026-12-28')), day('2026-12-14'));
      expect(nextWeekPair(day('2027-01-04')), day('2027-01-18'));
    });

    test('a difference is written with its sign', () {
      expect(differenceHours(3), '+3,0 Std.');
      expect(differenceHours(0), '0,0 Std.');
      expect(differenceHours(-2), '−2,0 Std.');
    });
  });

  for (final width in [320.0, 1280.0]) {
    group('at ${width.toInt()} px', () {
      Finder text(String value) => find.text(value);

      // Story: zwei-wochen-planer: Ungleich verteilt
      // Story: zwei-wochen-planer: Gleichmäßig verteilt
      // Story: zwei-wochen-planer: Grenze von 2 Stunden
      testWidgets('shows both weeks, the difference and the uneven mark', (
        tester,
      ) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env, width);

        expect(env.requests.last.queryParameters['week'], '2027-01-04');
        if (width > 600) {
          expect(text('Woche A · KW 1 (ungerade)'), findsOne);
          expect(text('Woche B · KW 2 (gerade)'), findsOne);
        } else {
          expect(text('Woche A · KW 1 (ungerade) · Plan'), findsWidgets);
        }
        expect(text('7,0 h'), findsWidgets);
        expect(text('4,0 h'), findsWidgets);
        expect(
          tester
              .widget<EllipsisText>(find.byKey(const Key('difference-p1')))
              .text,
          '+3,0 Std.',
        );
        expect(
          tester
              .widget<EllipsisText>(find.byKey(const Key('difference-s1')))
              .text,
          '0,0 Std.',
        );
        expect(
          tester
              .widget<EllipsisText>(find.byKey(const Key('difference-m1')))
              .text,
          '+2,0 Std.',
        );
        expect(find.byKey(const Key('uneven-p1')), findsOne);
        expect(find.byKey(const Key('uneven-s1')), findsNothing);
        expect(find.byKey(const Key('uneven-m1')), findsNothing);
        expect(text('Ungleich verteilt'), findsWidgets);
        expect(tester.takeException(), isNull);
      });

      testWidgets('sums Soll, Plan and Ist of both weeks over all rows', (
        tester,
      ) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env, width);

        _expectSummary(
          tester,
          width,
          forces: '3 Kräfte',
          a: ('60,0 h', '20,0 h', '2,0 h'),
          b: ('60,0 h', '15,0 h', '0,0 h'),
          uneven: '1 ungleich verteilt',
        );
      });

      // Story: zwei-wochen-planer: Summenzeile über den Filter
      testWidgets('the summary and the export follow the filters', (
        tester,
      ) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env, width);

        await tester.tap(find.byKey(const Key('team-filter')));
        await tester.pumpAndSettle();
        await tester.tap(find.widgetWithText(MenuItemButton, 'Team A'));
        await tester.pumpAndSettle();

        expect(env.requests.last.queryParameters['team'], 'Team A');
        _expectSummary(
          tester,
          width,
          forces: '2 Kräfte',
          a: ('40,0 h', '10,0 h', '0,0 h'),
          b: ('40,0 h', '7,0 h', '0,0 h'),
          uneven: '1 ungleich verteilt',
        );

        await tester.tap(find.text('Export'));
        await tester.pumpAndSettle();
        final lines = csvLines(env.saved.single);
        expect(lines.first, contains('Woche A KW 1 Soll'));
        expect(lines, hasLength(3));
        expect(lines[1], contains('Petra Pfeiffer'));
        expect(lines[1], contains('3,0'));
        expect(lines[1], contains('ungleich verteilt'));
        expect(lines[2], contains('Sandra Sommer'));
        expect(lines[2], contains('gleichmäßig'));
        expect(lines.join(), isNot(contains('Melanie')));
      });

      testWidgets('the column filter narrows summary and export', (
        tester,
      ) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env, width);

        await openTableFilters(tester);
        await tester.tap(find.byType(DropdownButton<String>).last);
        await tester.pumpAndSettle();
        await tester.tap(find.text('Ungleich verteilt').last);
        await tester.pumpAndSettle();

        expect(text('1 Kraft'), findsOne);
        expectSummaryRow(
          tester,
          wide: width > 900,
          flat: ['Woche A: Soll 20,0 h · Plan 7,0 h · Ist 0,0 h'],
          columns: {'a-planned': '7,0 h'},
        );
        expect(text('1 ungleich verteilt'), findsOne);
        await tester.tap(find.text('Export'));
        await tester.pumpAndSettle();
        expect(csvLines(env.saved.single), hasLength(2));
      });

      testWidgets('sorts by the difference', (tester) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env, width);

        double top(String name) => tester.getTopLeft(text(name)).dy;
        await tester.tap(find.byKey(const ValueKey('sort-difference')));
        await tester.pumpAndSettle();
        expect(top('Sandra Sommer'), lessThan(top('Melanie Meyer')));
        expect(top('Melanie Meyer'), lessThan(top('Petra Pfeiffer')));
        await tester.tap(find.byKey(const ValueKey('sort-difference')));
        await tester.pumpAndSettle();
        expect(top('Petra Pfeiffer'), lessThan(top('Melanie Meyer')));
        expect(top('Melanie Meyer'), lessThan(top('Sandra Sommer')));
      });

      testWidgets('the arrows page through the pairs of weeks', (tester) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env, width);

        await tester.tap(find.byKey(const Key('pair-next')));
        await tester.pumpAndSettle();
        expect(env.requests.last.queryParameters['week'], '2027-01-18');
        expect(find.textContaining('KW 3 und KW 4'), findsOne);

        await tester.tap(find.byKey(const Key('pair-prev')));
        await tester.pumpAndSettle();
        await tester.tap(find.byKey(const Key('pair-prev')));
        await tester.pumpAndSettle();
        expect(env.requests.last.queryParameters['week'], '2026-12-28');
        expect(find.textContaining('KW 53 und KW 1'), findsOne);
      });

      // Story: zwei-wochen-planer: Gerade Woche gewählt
      testWidgets('an even week is shown as week B of its pair', (
        tester,
      ) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env, width, week: DateTime(2027, 1, 13));

        expect(env.requests.last.queryParameters['week'], '2027-01-04');
        expect(find.textContaining('KW 1 und KW 2'), findsOne);
      });

      testWidgets('shows the failure and loads again on retry', (tester) async {
        final env = (await tester.runAsync(() => _connect(fail: true)))!;
        await _pump(tester, env, width);

        expect(text('Die Auslastung konnte nicht geladen werden.'), findsOne);
        expect(text('Erneut versuchen'), findsOne);
      });

      testWidgets('shows an empty state when nobody matches', (tester) async {
        final env = (await tester.runAsync(() => _connect(rows: [])))!;
        await _pump(tester, env, width);

        expect(text('Keine Mitarbeitenden'), findsOne);
      });
    });
  }

  testWidgets('a tap on a week cell opens that week of the schedule', (
    tester,
  ) async {
    final env = (await tester.runAsync(_connect))!;
    await _pump(tester, env, 1280);

    await tester.tap(find.byKey(const Key('b-planned-p1')));
    await tester.pumpAndSettle();

    expect(
      find.text('ZIEL /schedule?date=2027-01-11&employee=p1&team=Team+A'),
      findsOne,
    );
  });

  testWidgets('the switch leads back to the month with the team', (
    tester,
  ) async {
    final env = (await tester.runAsync(_connect))!;
    await _pump(tester, env, 1280);
    await tester.tap(find.byKey(const Key('team-filter')));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(MenuItemButton, 'Team A'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Monat'));
    await tester.pumpAndSettle();

    expect(find.text('ZIEL /utilization?month=2027-01&team=Team+A'), findsOne);
  });

  test('the demo computes planned hours from the series of each week', () {
    final demo = demoSavingFiles();
    addTearDown(() => appState = demo.original);
    final employees = appState.employees;
    final report = demoTwoWeeks(
      employees,
      appState.assignments,
      TwoWeeksQuery(week: DateTime(2027, 1, 13)),
    );

    expect(report.weekA, DateTime(2027, 1, 4));
    expect(report.weekB, DateTime(2027, 1, 11));
    expect(report.rows, hasLength(employees.where((e) => e.active).length));
    for (final row in report.rows) {
      expect(row.uneven, row.plannedDifference.abs() > unevenAboveHours);
    }
  });
}
