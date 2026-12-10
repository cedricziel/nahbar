import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/day_timeline.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

const petra = 'e-petra';
const sandra = 'e-sandra';

/// A local time on the reviewed day, 12 January 2027.
String at(String hhmm, {int day = 12}) {
  final [h, m] = hhmm.split(':').map(int.parse).toList();
  return DateTime(2027, 1, day, h, m).toIso8601String();
}

Map<String, dynamic> visit(
  String id,
  String employeeId,
  String client,
  String plan, {
  String? actual,
  String status = 'completed',
  double? km,
  String pairKey = '',
  bool reviewed = false,
  List<String> highlights = const [],
  int day = 12,
}) {
  final planned = plan.split('-');
  final done = actual?.split('-');
  return {
    'id': id,
    'clientName': client,
    'employeeId': employeeId,
    'employeeName': employeeId == petra
        ? 'Petra Beispiel'
        : 'Sandra Zweitkraft',
    'serviceName': 'Einzelbetreuung',
    'status': status,
    'plannedStart': at(planned[0], day: day),
    'plannedEnd': at(planned[1], day: day),
    'actualStart': done == null ? null : at(done[0], day: day),
    'actualEnd': done == null || done.length < 2 ? null : at(done[1], day: day),
    'statusReason': '',
    'deviationComment': '',
    'correctionReason': '',
    'signed': false,
    'highlights': highlights,
    'reviewedAt': reviewed ? at('14:00', day: day) : null,
    'reviewedByName': reviewed ? 'Nicole Neumann' : '',
    'km': km,
    'staffingPairKey': pairKey,
  };
}

Map<String, dynamic> workDay(String employeeId, String from, String to) => {
  'employeeId': employeeId,
  'employeeName': employeeId == petra ? 'Petra Beispiel' : 'Sandra Zweitkraft',
  'startedAt': at(from),
  'endedAt': at(to),
};

/// The day review as the API of a team lead answers it.
class Backend {
  Backend({required this.items, this.workDays = const []});

  final List<Map<String, dynamic>> items;
  final List<Map<String, dynamic>> workDays;
  final requests = <RequestOptions>[];

  AppState state() {
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          Response<dynamic> ok(dynamic data) =>
              Response(requestOptions: request, data: data);
          switch ('${request.method} ${request.path}') {
            case 'POST /auth/login':
              return handler.resolve(ok({'token': 'token'}));
            case 'GET /me':
              return handler.resolve(
                ok({
                  'id': 'user',
                  'name': 'Nicole Neumann',
                  'email': 'nicole@matthias.de',
                  ...meAccess('teamleitung'),
                  'tenantId': 'tenant',
                  'tenantName': 'Testbetrieb',
                  'team': 'Nord',
                }),
              );
            case 'GET /visit-review':
              requests.add(request);
              final date = request.queryParameters['date'] as String;
              final day = int.parse(date.substring(8));
              return handler.resolve(
                ok({
                  'date': date,
                  'items': [
                    for (final i in items)
                      if ((i['plannedStart'] as String).substring(8, 10) ==
                          '$day')
                        i,
                  ],
                  'workDays': [
                    for (final w in workDays)
                      if ((w['startedAt'] as String).substring(8, 10) == '$day')
                        w,
                  ],
                }),
              );
            case 'POST /visit-review/release':
              requests.add(request);
              final ids = (request.data['visitIds'] as List).cast<String>();
              for (final i in items.where((i) => ids.contains(i['id']))) {
                i['reviewedAt'] = at('14:00');
                i['reviewedByName'] = 'Nicole Neumann';
              }
              return handler.resolve(ok({'released': ids, 'refused': []}));
          }
          handler.resolve(ok({'items': []}));
        },
      ),
    );
    return AppState(
      api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
    );
  }
}

/// Petra's day of the spec: Frau Meier and Herr Krause.
Backend petrasDay() => Backend(
  items: [
    visit(
      'v1',
      petra,
      'Frau Meier',
      '09:00-10:00',
      actual: '09:05-10:10',
      km: 4.2,
    ),
    visit(
      'v2',
      petra,
      'Herr Krause',
      '11:00-12:30',
      actual: '11:00-13:15',
      km: 6.0,
      highlights: ['deviation'],
    ),
  ],
  workDays: [workDay(petra, '08:40', '13:30')],
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  /// Opens [location] through the real router with [backend] behind it.
  Future<GoRouter> open(
    WidgetTester tester,
    Backend backend,
    String location, {
    double width = 1280,
  }) async {
    tester.view.physicalSize = Size(width, 2400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    // The test font is wider than the app's; the pages' own rows then fit.
    tester.platformDispatcher.textScaleFactorTestValue = 0.6;
    addTearDown(tester.platformDispatcher.clearAllTestValues);
    appState = backend.state();
    addTearDown(appState.dispose);
    await tester.runAsync(() => appState.connect('nicole@matthias.de', 'pw'));
    final router = createRouter(location);
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
    return router;
  }

  final timeline = find.byKey(const Key('timeline'));
  Finder key(String name) => find.byKey(Key(name));

  /// Left edge of the 09:00 tick and the width of one hour on the axis.
  ({double x, double hour}) axis(WidgetTester tester) {
    final nine = tester.getTopLeft(key('axis-9')).dx;
    return (x: nine, hour: tester.getTopLeft(key('axis-10')).dx - nine);
  }

  /// The horizontal extent of [bar] as hours since 09:00 on the axis.
  (double, double) span(WidgetTester tester, Finder bar) {
    final a = axis(tester);
    final rect = tester.getRect(bar);
    return ((rect.left - a.x) / a.hour, (rect.right - a.x) / a.hour);
  }

  void expectSpan(WidgetTester tester, Finder bar, String from, String to) {
    double hours(String hhmm) {
      final [h, m] = hhmm.split(':').map(int.parse).toList();
      return h - 9 + m / 60;
    }

    final (left, right) = span(tester, bar);
    expect(left, closeTo(hours(from), 0.02), reason: 'start of $bar');
    expect(right, closeTo(hours(to), 0.02), reason: 'end of $bar');
  }

  group('Ansicht Zeitstrahl', () {
    // Story: tagespruefung-zeitstrahl: Zeitstrahl öffnen
    testWidgets(
      'choosing Zeitstrahl keeps the view in the path and over days',
      (tester) async {
        final backend = petrasDay();
        final router = await open(
          tester,
          backend,
          '/day-review?date=2027-01-12',
        );
        expect(timeline, findsNothing);

        await tester.tap(find.text('Zeitstrahl'));
        await tester.pumpAndSettle();
        expect(
          router.state.uri.toString(),
          '/day-review?date=2027-01-12&view=zeitstrahl',
        );
        expect(timeline, findsOne);

        await tester.tap(find.byKey(const Key('day-prev')));
        await tester.pumpAndSettle();
        expect(
          router.state.uri.toString(),
          '/day-review?date=2027-01-11&view=zeitstrahl',
        );
        expect(backend.requests.last.queryParameters['date'], '2027-01-11');
        expect(find.text('Keine Einsätze'), findsOne);

        await tester.tap(find.text('Liste'));
        await tester.pumpAndSettle();
        expect(router.state.uri.toString(), '/day-review?date=2027-01-11');
      },
    );

    // Story: tagespruefung-zeitstrahl: Direktlink auf den Zeitstrahl
    testWidgets('a link opens the timeline of that day with the team only', (
      tester,
    ) async {
      final backend = petrasDay();
      await open(
        tester,
        backend,
        '/day-review?date=2027-01-12&view=zeitstrahl',
      );

      expect(backend.requests.single.queryParameters['date'], '2027-01-12');
      expect(timeline, findsOne);
      expect(key('timeline-row-$petra'), findsOne);
      expect(key('timeline-row-$sandra'), findsNothing);
      expect(find.byKey(const Key('release-all')), findsOne);
    });

    testWidgets('the list stays the default', (tester) async {
      await open(tester, petrasDay(), '/day-review?date=2027-01-12');
      expect(timeline, findsNothing);
      expect(find.text('Frau Meier'), findsOne);
    });
  });

  group('Zeile je Betreuungskraft', () {
    for (final width in [320.0, 1280.0]) {
      // Story: tagespruefung-zeitstrahl: Petras Tag
      testWidgets('Petras Tag at ${width.toInt()} px', (tester) async {
        await open(
          tester,
          petrasDay(),
          '/day-review?date=2027-01-12&view=zeitstrahl',
          width: width,
        );

        expect(
          find.descendant(
            of: key('timeline-name-$petra'),
            matching: find.text('Petra Beispiel'),
          ),
          findsOne,
        );
        expectSpan(tester, key('bar-work-plan-$petra'), '09:00', '12:30');
        expectSpan(tester, key('bar-work-actual-$petra-0'), '08:40', '13:30');
        expectSpan(tester, key('bar-plan-v1'), '09:00', '10:00');
        expectSpan(tester, key('bar-plan-v2'), '11:00', '12:30');
        expectSpan(tester, key('bar-actual-v1'), '09:05', '10:10');
        expectSpan(tester, key('bar-actual-v2'), '11:00', '13:15');
        expect(
          find.descendant(
            of: key('bar-plan-v1'),
            matching: find.text('Frau Meier'),
          ),
          findsOne,
        );
        expect(
          find.descendant(
            of: key('bar-plan-v2'),
            matching: find.text('Herr Krause'),
          ),
          findsOne,
        );
        expect(key('deviation-v1'), findsNothing);
        expect(key('deviation-v2'), findsOne);
        expect(tester.takeException(), isNull);
      });
    }

    // Story: tagespruefung-zeitstrahl: Ohne erfassten Arbeitstag
    testWidgets('a carer without a work day shows the planned day only', (
      tester,
    ) async {
      final backend = Backend(
        items: [
          ...petrasDay().items,
          visit(
            'v3',
            sandra,
            'Herr Becker',
            '10:00-11:00',
            actual: '10:00-11:00',
          ),
        ],
        workDays: [workDay(petra, '08:40', '13:30')],
      );
      await open(
        tester,
        backend,
        '/day-review?date=2027-01-12&view=zeitstrahl',
      );

      expect(key('bar-work-plan-$sandra'), findsOne);
      expect(
        find.byWidgetPredicate(
          (w) => w.key.toString().contains('bar-work-actual-$sandra'),
        ),
        findsNothing,
      );
      expect(key('bar-work-actual-$petra-0'), findsOne);
    });

    testWidgets('the rows are sorted by last name', (tester) async {
      final backend = Backend(
        items: [
          visit(
            'v3',
            sandra,
            'Herr Becker',
            '10:00-11:00',
            actual: '10:00-11:00',
          ),
          ...petrasDay().items,
        ],
      );
      await open(
        tester,
        backend,
        '/day-review?date=2027-01-12&view=zeitstrahl',
      );
      expect(
        tester.getTopLeft(key('timeline-row-$petra')).dy,
        lessThan(tester.getTopLeft(key('timeline-row-$sandra')).dy),
      );
    });

    // Story: tagespruefung-zeitstrahl: Frühe Einsätze erweitern die Achse
    testWidgets('an early visit widens the axis for every row', (tester) async {
      final backend = Backend(
        items: [
          ...petrasDay().items,
          visit(
            'v3',
            sandra,
            'Herr Becker',
            '05:30-06:30',
            actual: '05:30-06:30',
          ),
        ],
      );
      await open(
        tester,
        backend,
        '/day-review?date=2027-01-12&view=zeitstrahl',
      );
      expect(key('axis-5'), findsOne);
      expect(key('axis-4'), findsNothing);
      expect(key('axis-20'), findsOne);

      final plain = petrasDay();
      await open(tester, plain, '/day-review?date=2027-01-12&view=zeitstrahl');
      expect(key('axis-5'), findsNothing);
      expect(key('axis-6'), findsOne);
      expect(key('axis-20'), findsOne);
      expect(key('axis-21'), findsNothing);
    });
  });

  group('Sonderfälle im Zeitstrahl', () {
    // Story: tagespruefung-zeitstrahl: Check-out vergessen
    testWidgets('a missing check-out draws the actual bar open to the plan', (
      tester,
    ) async {
      final backend = Backend(
        items: [
          visit('v1', petra, 'Frau Meier', '09:00-10:00', actual: '09:05'),
        ],
      );
      await open(
        tester,
        backend,
        '/day-review?date=2027-01-12&view=zeitstrahl',
      );

      expectSpan(tester, key('bar-actual-v1'), '09:05', '10:00');
      expect(
        find.descendant(
          of: key('bar-actual-v1'),
          matching: find.text('Ist offen'),
        ),
        findsOne,
      );
    });

    // Story: tagespruefung-zeitstrahl: Abgesagter Einsatz
    testWidgets('a cancelled visit is greyed out and leaves the working day', (
      tester,
    ) async {
      final backend = Backend(
        items: [
          visit(
            'v1',
            petra,
            'Frau Meier',
            '09:00-10:00',
            actual: '09:05-10:10',
          ),
          visit(
            'v2',
            petra,
            'Herr Krause',
            '11:00-12:30',
            actual: '11:00-12:30',
          ),
          visit(
            'v3',
            petra,
            'Frau Meier',
            '14:00-15:00',
            status: 'cancelled',
            highlights: ['cancelled'],
          ),
        ],
      );
      await open(
        tester,
        backend,
        '/day-review?date=2027-01-12&view=zeitstrahl',
      );

      expect(
        find.descendant(
          of: key('bar-plan-v3'),
          matching: find.text('Abgesagt'),
        ),
        findsOne,
      );
      expectSpan(tester, key('bar-plan-v3'), '14:00', '15:00');
      expect(key('bar-actual-v3'), findsNothing);
      expectSpan(tester, key('bar-work-plan-$petra'), '09:00', '12:30');
      final grey = tester.widget<Material>(key('bar-plan-v3')).color;
      expect(grey, NahbarColors.border);
      expect(tester.widget<Material>(key('bar-plan-v1')).color, isNot(grey));
    });

    testWidgets('a visit that did not take place says so', (tester) async {
      final backend = Backend(
        items: [
          visit('v1', petra, 'Frau Meier', '09:00-10:00', status: 'missed'),
        ],
      );
      await open(
        tester,
        backend,
        '/day-review?date=2027-01-12&view=zeitstrahl',
      );
      expect(
        find.descendant(
          of: key('bar-plan-v1'),
          matching: find.text('Nicht stattgefunden'),
        ),
        findsOne,
      );
      expect(key('bar-work-plan-$petra'), findsNothing);
    });

    // Story: tagespruefung-zeitstrahl: Doppelbesetzung im Zeitstrahl
    testWidgets('a double-staffed visit stands in both rows with the partner', (
      tester,
    ) async {
      final backend = Backend(
        items: [
          visit(
            'v1',
            petra,
            'Herr Krause',
            '10:00-12:00',
            actual: '10:00-12:00',
            pairKey: 'k1',
          ),
          visit(
            'v2',
            sandra,
            'Herr Krause',
            '10:00-12:00',
            actual: '10:00-12:00',
            pairKey: 'k1',
          ),
        ],
      );
      await open(
        tester,
        backend,
        '/day-review?date=2027-01-12&view=zeitstrahl',
      );

      expect(
        find.descendant(
          of: key('timeline-row-$petra'),
          matching: find.text('2 Kräfte · Sandra'),
        ),
        findsOne,
      );
      expect(
        find.descendant(
          of: key('timeline-row-$sandra'),
          matching: find.text('2 Kräfte · Petra'),
        ),
        findsOne,
      );
      expect(key('bar-plan-v1'), findsOne);
      expect(key('bar-plan-v2'), findsOne);
    });

    // Story: tagespruefung-zeitstrahl: Tag ohne Einsätze
    testWidgets('a day without visits and work days says Keine Einsätze', (
      tester,
    ) async {
      await open(
        tester,
        petrasDay(),
        '/day-review?date=2027-01-10&view=zeitstrahl',
      );
      expect(find.text('Keine Einsätze'), findsOne);
      expect(timeline, findsNothing);
    });

    testWidgets('a work day without visits still gets a row', (tester) async {
      final backend = Backend(
        items: [],
        workDays: [workDay(sandra, '08:00', '12:00')],
      );
      await open(
        tester,
        backend,
        '/day-review?date=2027-01-12&view=zeitstrahl',
      );
      expect(find.text('Keine Einsätze'), findsNothing);
      expect(key('timeline-row-$sandra'), findsOne);
      expectSpan(tester, key('bar-work-actual-$sandra-0'), '08:00', '12:00');
    });
  });

  group('Balken antippen', () {
    // Story: tagespruefung-zeitstrahl: Balken antippen
    testWidgets('tapping an actual bar opens the visit and releases it', (
      tester,
    ) async {
      final backend = petrasDay();
      await open(
        tester,
        backend,
        '/day-review?date=2027-01-12&view=zeitstrahl',
      );
      expect(key('reviewed-v2'), findsNothing);

      await tester.tap(key('bar-actual-v2'));
      await tester.pumpAndSettle();
      expect(find.text('Zeiten korrigieren'), findsOne);
      expect(find.textContaining('Einzelbetreuung'), findsOne);
      await tester.tap(find.byKey(const Key('release-v2')));
      await tester.pumpAndSettle();

      final post = backend.requests.firstWhere((r) => r.method == 'POST');
      expect(post.data, {
        'visitIds': ['v2'],
      });
      expect(key('reviewed-v2'), findsOne);
      expect(find.byTooltip('Geprüft'), findsOne);
      expect(key('reviewed-v1'), findsNothing);
    });
  });

  group('Zeitstrahl auf schmalen Bildschirmen', () {
    // Story: tagespruefung-zeitstrahl: Zeitstrahl auf dem Handy
    testWidgets('the name stands above the row and the axis scrolls to 20:00', (
      tester,
    ) async {
      await open(
        tester,
        petrasDay(),
        '/day-review?date=2027-01-12&view=zeitstrahl',
        width: 320,
      );

      final name = tester.getRect(key('timeline-name-$petra'));
      expect(
        name.bottom,
        lessThanOrEqualTo(tester.getTopLeft(key('bar-plan-v1')).dy),
      );
      expect(tester.getRect(timeline).right, lessThanOrEqualTo(320));
      expect(tester.getTopLeft(key('axis-20')).dx, greaterThan(320));

      await tester.drag(timeline, const Offset(-2000, 0));
      await tester.pumpAndSettle();
      expect(tester.getTopLeft(key('axis-20')).dx, lessThan(320));
      expect(tester.getRect(key('timeline-name-$petra')).left, name.left);
      expect(find.byType(DayTimeline), findsOne);
      expect(tester.takeException(), isNull);
    });
  });
}
