import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/care_demand_model.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/open_demand_model.dart';
import 'package:nahbar/screens/open_demand.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

import 'support/csv_capture.dart';
import 'support/search_select.dart';
import 'support/table_summary.dart';
import 'support/table_filters.dart';

OpenDemand _open(
  String name,
  String city,
  CareDemand demand, {
  double planned = 0,
  double plannedMinutes = 0,
}) {
  final needed = (demand.visits ?? 0) / (demand.intervalWeeks ?? 1);
  return OpenDemand(
    clientId: 'c-$name',
    clientName: name,
    city: city,
    demand: demand,
    neededVisits: needed,
    plannedVisits: planned,
    neededMinutes: demand.minutes == null ? null : needed * demand.minutes!,
    plannedMinutes: plannedMinutes,
  );
}

class _State extends AppState {
  _State(this.rows, {List<Download>? saved})
    : super(saver: (file) async => saved?.add(file));

  final List<OpenDemand> rows;
  final weeks = <DateTime>[];

  @override
  Future<List<OpenDemand>> openDemand(DateTime monday) async {
    weeks.add(monday);
    return rows;
  }
}

Client _client(String id, String name, CareDemand? demand, {String? status}) =>
    Client(
      id: id,
      firstName: name,
      lastName: 'Test',
      birthDate: DateTime(1940),
      careLevel: 2,
      street: 'Weg 1',
      zip: '40213',
      city: 'Düsseldorf',
      phone: '',
      payer: '',
      payerId: '',
      billingMode: 'Selbstzahler',
      insuranceNumber: '',
      usedCents: 0,
      status: status ?? 'active',
      plannedHours: 0,
      actualHours: 0,
      careDemand: demand,
    );

Assignment _series(
  String clientId,
  String start,
  String end, {
  int interval = 1,
  String validFrom = '2026-11-02',
  String validTo = '',
}) => Assignment(
  id: 'a-$clientId-$start-$interval',
  clientId: clientId,
  clientName: '',
  employeeId: 'e1',
  weekday: 1,
  start: start,
  end: end,
  serviceName: 'Betreuung',
  color: 0,
  validFrom: validFrom,
  validTo: validTo,
  intervalWeeks: interval,
  anchorWeek: interval == 2 ? validFrom : '',
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  group('demoOpenDemand', () {
    final monday = DateTime(2026, 12, 7);
    const twice = CareDemand(visits: 2, intervalWeeks: 1, minutes: 90);

    test('lists a client without series with nothing planned', () {
      final open = demoOpenDemand([_client('c1', 'Renate', twice)], [], monday);

      expect(open.single.plannedVisits, 0);
      expect(open.single.neededVisits, 2);
      expect(open.single.neededMinutes, 180);
      expect(visitsCoverage(open.single), '0 von 2 Besuchen je Woche');
    });

    test('counts a 14-day series half, also in the week it does not run', () {
      const fortnightly = CareDemand(visits: 1, intervalWeeks: 2, minutes: 180);
      final clients = [_client('c1', 'Werner', fortnightly)];
      final series = [_series('c1', '09:00', '12:00', interval: 2)];

      for (final week in [monday, monday.add(const Duration(days: 7))]) {
        expect(demoOpenDemand(clients, series, week), isEmpty);
      }
    });

    test('keeps a client with a series that is too short or too few', () {
      final open = demoOpenDemand(
        [
          _client('c1', 'Renate', twice),
          _client(
            'c2',
            'Helga',
            const CareDemand(visits: 1, intervalWeeks: 1, minutes: 120),
          ),
        ],
        [_series('c1', '10:00', '11:30'), _series('c2', '10:00', '11:30')],
        monday,
      );

      expect(open.map(visitsCoverage), [
        '1 von 1 Besuch je Woche',
        '1 von 2 Besuchen je Woche',
      ]);
      expect(open.map(minutesCoverage), [
        '90 von 120 Minuten je Woche',
        '90 von 180 Minuten je Woche',
      ]);
    });

    test('skips paused clients, clients without demand and ended series', () {
      final clients = [
        _client('c1', 'Gerda', twice, status: 'paused'),
        _client('c2', 'Frieda', null),
        _client('c3', 'Hans', twice),
      ];
      final series = [
        _series('c3', '10:00', '11:30'),
        _series('c3', '10:00', '11:30', validTo: '2026-11-30'),
      ];

      expect(
        demoOpenDemand(clients, series, monday).single.clientName,
        'Hans Test',
      );
      expect(demoOpenDemand(clients, series, monday).single.plannedVisits, 1);
    });

    test('shows a demand without duration and says so', () {
      final open = demoOpenDemand(
        [_client('c1', 'Hans', const CareDemand(visits: 1, intervalWeeks: 2))],
        [],
        monday,
      );

      expect(visitsCoverage(open.single), '0 von 0,5 Besuchen je Woche');
      expect(minutesCoverage(open.single), isNull);
      expect(open.single.durationKnown, isFalse);
    });
  });

  test('openDemandFromJson reads the API answer', () {
    final row = openDemandFromJson({
      'clientId': 'c1',
      'clientName': 'Renate Lange',
      'city': 'Essen',
      'visits': 2,
      'intervalWeeks': 1,
      'minutes': 90,
      'neededVisitsPerWeek': 2,
      'plannedVisitsPerWeek': 0.5,
      'neededMinutesPerWeek': 180,
      'plannedMinutesPerWeek': 45.5,
      'serviceTypeId': 't1',
      'serviceTypeName': 'Alltagsbegleitung',
    });

    expect(row.demand.serviceTypeId, 't1');
    expect(row.serviceType, 'Alltagsbegleitung');
    expect(row.clientName, 'Renate Lange');
    expect(row.demand.minutes, 90);
    expect(row.plannedVisits, 0.5);
    expect(row.missingMinutes, 134.5);
    expect(amountDe(row.plannedVisits), '0,5');
  });

  group('demoOpenDemand with patterns', () {
    final monday = DateTime(2026, 12, 7);
    const workdaysNoHolidays = CareDemand(
      pattern: 'daily',
      dailyKind: 'workdays',
      skipHolidays: true,
      minutes: 30,
    );

    Assignment series(String clientId, {String pattern = 'weekly'}) =>
        Assignment(
          id: 'a-$clientId',
          clientId: clientId,
          clientName: '',
          employeeId: 'e1',
          weekday: 1,
          start: '08:00',
          end: '08:30',
          serviceName: 'Betreuung',
          color: 0,
          validFrom: '2026-11-02',
          pattern: pattern,
          dailyKind: 'workdays',
        );

    // Story: betreuungsbedarf: Jeden dritten Tag und monatlich umgerechnet
    test('converts every third day and monthly with two decimals', () {
      final open = demoOpenDemand(
        [
          _client(
            'c1',
            'Frau',
            const CareDemand(
              pattern: 'daily',
              dailyKind: 'every_n',
              intervalDays: 3,
              minutes: 60,
            ),
          ),
          _client(
            'c2',
            'Hans',
            const CareDemand(
              pattern: 'monthly',
              monthOrdinal: 1,
              weekday: 1,
              minutes: 120,
            ),
          ),
        ],
        [],
        monday,
      );

      expect(open.map(visitsCoverage), [
        '0 von 2,33 Besuchen je Woche',
        '0 von 0,23 Besuchen je Woche',
      ]);
      expect(open.map(minutesCoverage), [
        '0 von 140 Minuten je Woche',
        '0 von 27,69 Minuten je Woche',
      ]);
    });

    // Story: betreuungsbedarf: Werktage decken keinen täglichen Bedarf
    test('workdays do not cover a daily demand', () {
      final open = demoOpenDemand(
        [
          _client(
            'c1',
            'Werner',
            const CareDemand(
              pattern: 'daily',
              dailyKind: 'every_n',
              intervalDays: 1,
              minutes: 30,
            ),
          ),
        ],
        [series('c1', pattern: 'daily')],
        monday,
      );

      expect(visitsCoverage(open.single), '5 von 7 Besuchen je Woche');
      expect(minutesCoverage(open.single), '150 von 210 Minuten je Woche');
    });

    // Story: betreuungsbedarf: Gleiches Muster deckt den Bedarf
    test('the same pattern covers the demand, holidays or not', () {
      final open = demoOpenDemand(
        [_client('c1', 'Werner', workdaysNoHolidays)],
        [series('c1', pattern: 'daily')],
        DateTime(2027, 3, 29),
      );

      expect(open, isEmpty);
    });

    // Story: betreuungsbedarf: Betreuung nach Bedarf
    test('an on-demand client is never open', () {
      expect(
        demoOpenDemand(
          [
            _client(
              'c1',
              'Hans',
              const CareDemand(pattern: 'on_demand', minutes: 60),
            ),
          ],
          [],
          monday,
        ),
        isEmpty,
      );
    });

    test('amountDe rounds to two decimals and drops trailing zeros', () {
      expect(amountDe(2.3333), '2,33');
      expect(amountDe(27.6923), '27,69');
      expect(amountDe(0.5), '0,5');
      expect(amountDe(140), '140');
    });

    test('openDemandFromJson reads the pattern and its fractions', () {
      final row = openDemandFromJson({
        'clientId': 'c1',
        'clientName': 'Frau Meier',
        'city': 'Düsseldorf',
        'visits': null,
        'intervalWeeks': null,
        'pattern': 'daily',
        'dailyKind': 'every_n',
        'intervalDays': 3,
        'minutes': 60,
        'staff': 1,
        'neededVisitsPerWeek': 2.33,
        'plannedVisitsPerWeek': 0,
        'neededMinutesPerWeek': 140.0,
        'plannedMinutesPerWeek': 0,
        'incompletePairs': 0,
      });
      expect(row.rhythm, 'jeden 3. Tag');
      expect(visitsCoverage(row), '0 von 2,33 Besuchen je Woche');
    });
  });

  group('OpenDemandPage', () {
    final renate = _open(
      'Renate Lange',
      'Essen',
      const CareDemand(visits: 2, intervalWeeks: 1, minutes: 90),
      planned: 1,
      plannedMinutes: 90,
    );
    final helga = _open(
      'Helga Schneider',
      'Düsseldorf',
      const CareDemand(visits: 1, intervalWeeks: 1, minutes: 120),
      planned: 1,
      plannedMinutes: 90,
    );
    final hans = _open(
      'Hans Becker',
      'Düsseldorf',
      const CareDemand(visits: 1, intervalWeeks: 2),
    );

    Future<_State> pump(
      WidgetTester tester,
      double width,
      List<OpenDemand> rows, {
      List<Download>? saved,
    }) async {
      tester.view.physicalSize = Size(width, 4000);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final state = _State(rows, saved: saved);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: OpenDemandPage(
              state: state,
              initialWeek: DateTime(2026, 12, 9),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      return state;
    }

    for (final width in [320.0, 1280.0]) {
      testWidgets('${width.toInt()} px lists the open clients with a summary', (
        tester,
      ) async {
        final state = await pump(tester, width, [renate, helga, hans]);

        expect(state.weeks, [DateTime(2026, 12, 7)]);
        expect(find.text('Renate Lange'), findsOneWidget);
        expect(find.text('Hans Becker'), findsOneWidget);
        expect(find.text('Dauer fehlt'), findsOneWidget);
        expectSummaryRow(
          tester,
          wide: width > 900,
          flat: [
            'Gesamt: 3 Kunden',
            'Fehlend: 120 Minuten je Woche',
            'Dauer fehlt bei 1 Kunde',
          ],
          columns: {
            'name': '3 Kunden',
            'missing': '120 Min.',
            'duration': '1 ohne Dauer',
          },
        );
      });
    }

    testWidgets('sorts by a column', (tester) async {
      await pump(tester, 1280, [renate, helga, hans]);
      double top(String name) => tester.getTopLeft(find.text(name)).dy;

      expect(top('Hans Becker'), lessThan(top('Helga Schneider')));
      await tester.tap(find.byKey(const ValueKey('sort-name')));
      await tester.pumpAndSettle();
      expect(top('Renate Lange'), lessThan(top('Helga Schneider')));
    });

    testWidgets('the summary and the export follow the city filter', (
      tester,
    ) async {
      final saved = <Download>[];
      await pump(tester, 1280, [renate, helga, hans], saved: saved);

      await searchAndSelect(
        tester,
        find.descendant(
          of: find.byKey(const ValueKey('city')),
          matching: find.byType(TextField),
        ),
        'Düsseldorf',
      );

      expect(find.text('Renate Lange'), findsNothing);
      expectSummary(tester, 'name', '2 Kunden');
      expectSummary(tester, 'missing', '30 Min.');
      await tester.tap(find.text('Export'));
      await tester.pumpAndSettle();
      expect(csvLines(saved.single), hasLength(3));
    });

    // Story: betreuungsbedarf: Leistungsart im offenen Bedarf
    testWidgets('the service type column filters, summarises and exports', (
      tester,
    ) async {
      const alltag = CareDemand(
        visits: 2,
        intervalWeeks: 1,
        minutes: 90,
        serviceTypeId: 't1',
        serviceTypeName: 'Alltagsbegleitung',
      );
      const haus = CareDemand(
        visits: 1,
        intervalWeeks: 1,
        minutes: 120,
        serviceTypeId: 't2',
        serviceTypeName: 'Hauswirtschaft',
      );
      final saved = <Download>[];
      await pump(tester, 1280, [
        _open('Renate Lange', 'Essen', alltag, planned: 1),
        _open('Helga Schneider', 'Düsseldorf', haus),
        hans,
      ], saved: saved);

      expect(find.text('Alltagsbegleitung'), findsOneWidget);
      expect(find.text('Hauswirtschaft'), findsOneWidget);
      expect(find.text('Nicht erfasst'), findsOneWidget);

      await searchAndSelect(
        tester,
        find.descendant(
          of: find.byKey(const ValueKey('serviceType')),
          matching: find.byType(TextField),
        ),
        'Alltagsbegleitung',
      );

      expect(find.text('Helga Schneider'), findsNothing);
      expect(find.text('Hans Becker'), findsNothing);
      expectSummary(tester, 'name', '1 Kunden');
      await tester.tap(find.text('Export'));
      await tester.pumpAndSettle();
      final lines = csvLines(saved.single);
      expect(lines, hasLength(2));
      expect(lines.first, contains('Leistungsart'));
      expect(
        lines[1],
        startsWith('Renate Lange;Essen;;;;0;wöchentlich 2x;Alltagsbegleitung;'),
      );
    });

    for (final width in [320.0, 1280.0]) {
      testWidgets('${width.toInt()} px shows the service type', (tester) async {
        await pump(tester, width, [
          _open(
            'Renate Lange',
            'Essen',
            const CareDemand(
              visits: 2,
              intervalWeeks: 1,
              minutes: 90,
              serviceTypeId: 't1',
              serviceTypeName: 'Alltagsbegleitung',
            ),
          ),
        ]);

        expect(find.text('Alltagsbegleitung'), findsOneWidget);
      });
    }

    OpenDemand slot(
      String client,
      String label, {
      String? from,
      String? to,
      String? carer,
      int unassigned = 0,
    }) => OpenDemand(
      clientId: 'c-$client',
      clientName: client,
      city: 'Essen',
      demand: const CareDemand(
        pattern: 'daily',
        dailyKind: 'every_n',
        intervalDays: 1,
        minutes: 45,
      ),
      neededVisits: 7,
      plannedVisits: 0,
      neededMinutes: 315,
      plannedMinutes: 0,
      slotId: 's-$client-$label',
      slotLabel: label,
      timeFrom: from,
      timeTo: to,
      employeeId: carer == null ? null : 'e-$carer',
      employeeName: carer,
      unassignedSeries: unassigned,
    );

    // Story: betreuungsbedarf: Nach Stammkraft filtern und exportieren
    for (final width in [320.0, 1280.0]) {
      testWidgets(
        '${width.toInt()} px filters by regular carer and exports the '
        'filtered Einsätze',
        (tester) async {
          final saved = <Download>[];
          await pump(tester, width, [
            slot(
              'Werner Müller',
              'morgens',
              from: '08:00',
              carer: 'Petra Kaiser',
            ),
            slot(
              'Werner Müller',
              'abends',
              from: '17:30',
              to: '19:00',
              unassigned: 1,
            ),
            slot(
              'Renate Lange',
              'morgens',
              from: '09:00',
              carer: 'Kathrin Voss',
            ),
          ], saved: saved);

          expect(find.text('morgens'), findsNWidgets(2));
          expect(find.text('ab 08:00'), findsOneWidget);
          expect(find.text('17:30–19:00'), findsOneWidget);
          expect(find.text('1 Serie ohne Einsatz'), findsOneWidget);
          expectSummaryRow(
            tester,
            wide: width > 900,
            flat: ['Gesamt: 2 Kunden · 3 Einsätze'],
            columns: {'name': '2 Kunden · 3 Einsätze'},
          );

          await openTableFilters(tester);
          await searchAndSelect(
            tester,
            find.descendant(
              of: find.byKey(const ValueKey('carer')),
              matching: find.byType(TextField),
            ),
            'Petra Kaiser',
          );

          expect(find.text('Renate Lange'), findsNothing);
          expect(find.text('abends'), findsNothing);
          expectSummaryRow(
            tester,
            wide: width > 900,
            flat: ['Gesamt: 1 Kunden'],
            columns: {'name': '1 Kunden'},
          );
          await tester.tap(find.text('Export'));
          await tester.pumpAndSettle();
          final lines = csvLines(saved.single);
          expect(lines, hasLength(2));
          expect(
            lines[1],
            startsWith('Werner Müller;Essen;morgens;ab 08:00;Petra Kaiser;0;'),
          );
        },
      );
    }

    testWidgets('shows the empty state', (tester) async {
      await pump(tester, 1280, []);

      expect(
        find.text('Alle Kunden mit Bedarf sind eingeplant.'),
        findsOneWidget,
      );
      expect(find.text('0 Kunden'), findsOneWidget);
    });

    testWidgets('the week stepper loads the next week', (tester) async {
      final state = await pump(tester, 1280, [renate]);

      await tester.tap(find.byKey(const Key('week-next')));
      await tester.pumpAndSettle();

      expect(state.weeks, [DateTime(2026, 12, 7), DateTime(2026, 12, 14)]);
      expect(find.textContaining('KW 51'), findsOneWidget);
    });

    testWidgets('the export holds the filtered rows in display order', (
      tester,
    ) async {
      final saved = <Download>[];
      await pump(tester, 1280, [renate, helga, hans], saved: saved);

      await tester.tap(find.text('Export'));
      await tester.pumpAndSettle();

      final file = saved.single;
      expect(file.name, 'offener-bedarf-2026-12-07-${_today()}.csv');
      final lines = csvLines(file);
      expect(
        lines.first,
        startsWith(
          'Kunde;Ort;Einsatz;Zeit;Stammkraft;Serien ohne Einsatz;Rhythmus;Leistungsart;Dauer je Besuch (Min.)',
        ),
      );
      expect(lines, hasLength(4));
      expect(
        lines[1],
        startsWith(
          'Hans Becker;Düsseldorf;;;;0;14-tägig;Nicht erfasst;;1;0,0;0,5;',
        ),
      );
      expect(
        lines[3],
        'Renate Lange;Essen;;;;0;wöchentlich 2x;Nicht erfasst;90;1;1,0;2,0;90,0;180,0;1,0;90,0',
      );
    });
  });

  group('the schedule', () {
    late AppState original;
    setUp(() => original = appState);
    tearDown(() => appState = original);

    testWidgets('counts the open clients in a card above the plan', (
      tester,
    ) async {
      tester.view.physicalSize = const Size(1400, 2000);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      appState = _State([
        _open('Renate', 'Essen', const CareDemand(visits: 2, intervalWeeks: 1)),
      ]);

      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: const Scaffold(body: SchedulePage()),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.byKey(const Key('open-demand-card')), findsOneWidget);
      expect(find.text('1 Kunde'), findsOneWidget);
      expect(find.text('Offener Bedarf'), findsWidgets);
    });
  });
}

String _today() => apiDate(DateTime.now());
