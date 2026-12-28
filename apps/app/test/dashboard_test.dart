import 'package:dio/dio.dart';
import 'package:fl_chart/fl_chart.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/dashboard.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/utilization_model.dart';
import 'package:nahbar/widgets.dart';

import 'support/csv_capture.dart';
import 'support/me.dart';

Map<String, dynamic> _summary(
  String? team,
  List<String> locations, {
  bool empty = false,
}) => {
  'month': '2027-02',
  'activeClients': empty ? 0 : (team == null ? 12 : 4),
  'activeEmployees': empty ? 0 : (team == null ? 6 : 2),
  'absentToday': 2,
  'absentEmployees': empty
      ? []
      : [
          {'id': 'e2', 'name': 'Anna Weiss', 'type': 'sick'},
          {'id': 'e3', 'name': 'Bernd Braun', 'type': 'vacation'},
        ],
  'plannedHours': 410.5,
  'actualHours': 388.0,
  'averageUtilization': 72.0,
  'openInvoices': team == null ? 5 : 2,
  'openInvoiceCents': team == null ? 250000 : 90000,
  'pendingAbsences': 3,
  'budgetWarnings': [
    {
      'clientId': 'c1',
      'clientName': 'Karl Kunde',
      'budgetCents': 13100,
      'usedCents': 12000,
      'percent': 91.6,
    },
  ],
  'teams': ['Team A', 'Team B'],
  'locations': locations,
  'calculatedAt': '2027-02-20T10:00:00Z',
};

Map<String, dynamic> _carer(
  String id,
  String name,
  double target,
  double actual,
) {
  final percent = actual / target * 100;
  return {
    'employeeId': id,
    'name': name,
    'team': 'Team A',
    'employmentType': 'part_time',
    'targetHours': target,
    'plannedHours': target,
    'actualHours': actual,
    'utilization': percent,
    'status': utilizationStatus(actual, target),
  };
}

/// Ten carers: one at 150 h, one at 40 h, the rest around their Soll.
List<Map<String, dynamic>> _team() => [
  _carer('e1', 'Anna Weiss', 140, 150),
  _carer('e2', 'Bernd Braun', 140, 40),
  for (var i = 3; i <= 10; i++)
    _carer('e$i', 'Person$i Muster', 120, 100.0 + i),
];

Future<({AppState state, List<RequestOptions> requests})> _connect({
  String role = 'office',
  FileSaver? saver,
  List<String> locations = const [],
  List<Map<String, dynamic>> visits = const [],
  bool empty = false,
  List<Map<String, dynamic>>? utilization,
}) async {
  final requests = <RequestOptions>[];
  final dio = Dio();
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        requests.add(request);
        final team = request.queryParameters['team'] as String?;
        final Map<String, dynamic> data = switch (request.path) {
          '/auth/login' => {'token': 'token'},
          '/me' => {
            'id': 'user',
            'name': 'Sabine Weber',
            'email': 'demo@matthias.de',
            ...meAccess(role),
            'tenantId': 'tenant',
            'tenantName': 'Testbetrieb',
            'team': '',
          },
          '/dashboard' => _summary(team, locations, empty: empty),
          '/visits' => {'items': visits},
          '/utilization' => {
            'items':
                utilization ??
                [
                  {
                    ..._carer('e1', 'Anna Weiss', 100, 60),
                    'plannedHours': 60.0,
                  },
                ],
            'teams': ['Team A', 'Team B'],
          },
          _ => {'items': []},
        };
        handler.resolve(Response(requestOptions: request, data: data));
      },
    ),
  );
  final state = AppState(
    api: ApiClient(dio: dio, baseUrl: 'http://localhost/api/v1'),
    saver: saver,
  );
  await state.connect('demo@matthias.de', 'demo1234');
  return (state: state, requests: requests);
}

/// Shows the dashboard; every other route renders its location so the test can
/// read where a tile led.
Future<GoRouter> _pump(
  WidgetTester tester,
  AppState state,
  double width,
) async {
  tester.view.physicalSize = Size(width, 2600);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final router = GoRouter(
    initialLocation: '/dashboard',
    routes: [
      GoRoute(
        path: '/dashboard',
        builder: (_, _) => Scaffold(
          body: DashboardPage(state: state, initialMonth: DateTime(2027, 2)),
        ),
      ),
      GoRoute(
        path: '/:any',
        builder: (_, s) => Scaffold(body: Text('ZIEL ${s.uri}')),
      ),
    ],
  );
  addTearDown(router.dispose);
  await tester.pumpWidget(
    MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
  );
  await tester.pumpAndSettle();
  return router;
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  testWidgets(
    'keeps the dashboard inset, card radius and icon size at both widths',
    (tester) async {
      final env = (await tester.runAsync(_connect))!;
      await _pump(tester, env.state, 320);
      final tile = find.byKey(const Key('tile-clients'));
      final icon = find.descendant(
        of: tile,
        matching: find.byIcon(Icons.people_outline),
      );
      final glyph = find.descendant(of: icon, matching: find.byType(RichText));

      void expectDashboardGeometry(double inset) {
        expect(tester.getTopLeft(tile).dx, inset);
        expect(
          tester
              .widget<InkWell>(
                find.descendant(of: tile, matching: find.byType(InkWell)),
              )
              .borderRadius,
          BorderRadius.circular(18),
        );
        expect(tester.widget<RichText>(glyph).text.style?.fontSize, 20);
        expect(tester.takeException(), isNull);
      }

      expectDashboardGeometry(AppSpacing.lg);

      tester.view.physicalSize = const Size(1280, 2600);
      await tester.pumpAndSettle();

      expectDashboardGeometry(AppSpacing.xl);
    },
  );

  testWidgets('team leads see no billing figures and request no invoices', (
    tester,
  ) async {
    final env = (await tester.runAsync(() => _connect(role: 'teamlead')))!;
    await _pump(tester, env.state, 1280);

    expect(find.byKey(const Key('tile-invoices')), findsNothing);
    expect(find.text('Offene Rechnungen'), findsNothing);
    expect(env.requests.any((r) => r.path == '/invoices'), isFalse);
    expect(find.text('Aktive Kunden'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('a client login never asks for tenant-wide dashboard figures', (
    tester,
  ) async {
    final env = (await tester.runAsync(() => _connect(role: 'client')))!;
    env.requests.clear();
    await _pump(tester, env.state, 1280);

    expect(
      env.requests.where(
        (r) =>
            const {'/dashboard', '/utilization', '/invoices'}.contains(r.path),
      ),
      isEmpty,
    );
    expect(tester.takeException(), isNull);
  });

  // Story: reporting: Abwesende Mitarbeiter
  for (final width in [320.0, 1280.0]) {
    testWidgets('names who is absent today and why at ${width.toInt()} px', (
      tester,
    ) async {
      final env = (await tester.runAsync(_connect))!;
      await _pump(tester, env.state, width);

      final card = find.byKey(const Key('absent-today'));
      expect(card, findsOneWidget);
      expect(
        find.descendant(of: card, matching: find.text('Heute abwesend')),
        findsOneWidget,
      );
      for (final line in [
        'Anna Weiss',
        'Krankmeldung',
        'Bernd Braun',
        'Urlaub',
      ]) {
        expect(
          find.descendant(of: card, matching: find.text(line)),
          findsOneWidget,
        );
      }
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('shows no absence card while nobody is absent', (tester) async {
    final env = (await tester.runAsync(() => _connect(empty: true)))!;
    await _pump(tester, env.state, 1280);

    expect(find.byKey(const Key('absent-today')), findsNothing);
  });

  // Story: kundenakte: Budget-Warnungen am Ende des Dashboards
  testWidgets('the budget warnings come last', (tester) async {
    final env = (await tester.runAsync(_connect))!;
    await _pump(tester, env.state, 1280);

    final warnings = tester.getTopLeft(find.text('Budget-Warnungen').last).dy;
    for (final title in ['Auslastung im Team', 'Heute im Einsatz']) {
      expect(warnings, greaterThan(tester.getTopLeft(find.text(title)).dy));
    }
  });

  group('a tenant without data', () {
    // Story: reporting: Keine Daten
    for (final width in [320.0, 1280.0]) {
      testWidgets('shows zeros and where to start at ${width.toInt()} px', (
        tester,
      ) async {
        final env = (await tester.runAsync(() => _connect(empty: true)))!;
        await _pump(tester, env.state, width);

        final hint = find.byKey(const Key('first-steps'));
        expect(hint, findsOneWidget);
        expect(
          find.descendant(of: hint, matching: find.text('Noch keine Daten')),
          findsOneWidget,
        );
        expect(
          find.descendant(
            of: find.byKey(const Key('tile-clients')),
            matching: find.text('0'),
          ),
          findsOneWidget,
        );
        expect(
          find.descendant(
            of: find.byKey(const Key('tile-employees')),
            matching: find.text('0'),
          ),
          findsOneWidget,
        );

        await tester.tap(find.text('Ersten Kunden anlegen'));
        await tester.pumpAndSettle();
        expect(find.text('ZIEL /clients'), findsOneWidget);
      });
    }

    testWidgets('shows no hint once there is data', (tester) async {
      final env = (await tester.runAsync(_connect))!;
      await _pump(tester, env.state, 1280);

      expect(find.byKey(const Key('first-steps')), findsNothing);
    });
  });

  group('the utilization card', () {
    for (final width in [390.0, 1100.0, 1280.0]) {
      testWidgets(
        'stays inside its card and names the cut at ${width.toInt()} px',
        (tester) async {
          final env = (await tester.runAsync(
            () => _connect(utilization: _team()),
          ))!;
          await _pump(tester, env.state, width);

          final card = tester.getRect(
            find.ancestor(
              of: find.text('Auslastung im Team'),
              matching: find.byType(SectionCard),
            ),
          );
          final subtitle = tester.getRect(
            find.text('Ist-Stunden im Verhältnis zum Monats-Soll'),
          );
          final chart = tester.getRect(find.byType(BarChart));
          expect(chart.top, greaterThan(subtitle.bottom));
          expect(chart.bottom, lessThan(card.bottom));
          expect(
            tester.widget<BarChart>(find.byType(BarChart)).data.maxY,
            greaterThanOrEqualTo(150 / 140 * 100),
          );
          expect(find.text('8 von 10'), findsOneWidget);
          expect(find.text('Alle anzeigen'), findsOneWidget);
          expect(find.text('im Zielkorridor'), findsOneWidget);
          expect(tester.takeException(), isNull);
        },
      );
    }

    testWidgets('keeps the month chip on the title row of a wide card', (
      tester,
    ) async {
      final env = (await tester.runAsync(
        () => _connect(utilization: _team()),
      ))!;
      await _pump(tester, env.state, 1100);

      final subtitle = tester.getRect(
        find.text('Ist-Stunden im Verhältnis zum Monats-Soll'),
      );
      final chip = tester.getRect(
        find.descendant(
          of: find.ancestor(
            of: find.text('Auslastung im Team'),
            matching: find.byType(SectionCard),
          ),
          matching: find.text('Februar 2027'),
        ),
      );
      expect(chip.top, lessThan(subtitle.bottom));
    });

    testWidgets('„Alle anzeigen“ opens the utilization of the month', (
      tester,
    ) async {
      final env = (await tester.runAsync(
        () => _connect(utilization: _team()),
      ))!;
      await _pump(tester, env.state, 1280);

      await tester.ensureVisible(find.text('Alle anzeigen'));
      await tester.tap(find.text('Alle anzeigen'));
      await tester.pumpAndSettle();
      expect(find.text('ZIEL /utilization?month=2027-02'), findsOneWidget);
    });
  });

  group('"Bericht"', () {
    Future<List<String>> report(
      WidgetTester tester, {
      String role = 'office',
      String? team,
    }) async {
      final saved = <Download>[];
      final env = (await tester.runAsync(
        () => _connect(role: role, saver: (file) async => saved.add(file)),
      ))!;
      await _pump(tester, env.state, 1280);
      if (team != null) {
        await tester.tap(find.byKey(const Key('team-filter')));
        await tester.pumpAndSettle();
        await tester.tap(find.text(team).last);
        await tester.pumpAndSettle();
      }
      await tester.tap(find.text('Bericht'));
      await tester.pumpAndSettle();
      expect(
        saved.single.name,
        matches(RegExp(r'^bericht-\d{4}-\d{2}-\d{2}\.csv$')),
      );
      return csvLines(saved.single);
    }

    testWidgets('saves the figures the dashboard shows', (tester) async {
      final lines = await report(tester);

      expect(
        lines,
        containsAllInOrder([
          'Bericht',
          'Kennzahl;Wert',
          'Monat;Februar 2027',
          'Team;Alle',
          'Aktive Kunden;12',
          'Mitarbeitende;6',
          'Stunden im Monat (Ist);388,0',
          'Stunden im Monat (Plan);410,5',
          'Auslastung im Monat (%);72',
          'Offene Rechnungen;5',
          'Offene Rechnungen (€);2500,00',
          'Offene Urlaubsanträge;3',
          'Budgetwarnungen;1',
          'Budget-Warnungen',
          'Kunde;Budget (€);Verbraucht (€);Auslastung (%)',
          'Karl Kunde;131,00;120,00;92',
          'Auslastung im Team',
          'Mitarbeiter:in;Team;Soll (h);Plan (h);Ist (h);Auslastung (%);Status',
          'Anna Weiss;Team A;100,0;60,0;60,0;60;Unterausgelastet',
          'Offene Rechnungen',
          'Rechnung;Kunde;Kostenträger;Fällig;Betrag (€)',
          'Heute im Einsatz',
        ]),
      );
    });

    testWidgets('names the team the figures are filtered to', (tester) async {
      final lines = await report(tester, team: 'Team B');

      expect(lines, contains('Team;Team B'));
      expect(lines, contains('Aktive Kunden;4'));
    });

    // Story: bedienbare-oberflaeche: Teamleitung exportiert den Bericht
    testWidgets('leaves out the billing figures for a team lead', (
      tester,
    ) async {
      final lines = await report(tester, role: 'teamlead');

      expect(lines, contains('Aktive Kunden;12'));
      expect(lines.where((l) => l.contains('Rechnung')), isEmpty);
    });
  });

  for (final width in [320.0, 1280.0]) {
    group('at ${width.toInt()} px', () {
      testWidgets('shows the figures of the API', (tester) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env.state, width);

        expect(find.text('Aktive Kunden'), findsOneWidget);
        expect(find.text('12'), findsOneWidget);
        expect(find.text('Offene Urlaubsanträge'), findsOneWidget);
        expect(find.text('Budgetwarnungen'), findsWidgets);
        expect(find.text('72 %'), findsOneWidget);
        expect(find.textContaining('410,5 h geplant'), findsOneWidget);
        expect(find.textContaining('Februar 2027'), findsWidgets);
        expect(find.textContaining('Stand'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('filters every figure by team', (tester) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env.state, width);

        await tester.tap(find.byKey(const Key('team-filter')));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Team B').last);
        await tester.pumpAndSettle();

        String? team(String path) => env.requests
            .lastWhere((r) => r.path == path)
            .queryParameters['team'];
        expect(team('/dashboard'), 'Team B');
        expect(team('/utilization'), 'Team B');
        expect(team('/invoices'), 'Team B');
        expect(find.text('4'), findsWidgets);
        expect(tester.takeException(), isNull);
      });

      testWidgets('steps to the previous month', (tester) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env.state, width);

        await tester.tap(find.byKey(const Key('month-prev')));
        await tester.pumpAndSettle();

        expect(
          env.requests
              .lastWhere((r) => r.path == '/dashboard')
              .queryParameters['month'],
          '2027-01',
        );
      });

      testWidgets('open invoices lead to the issued invoice list', (
        tester,
      ) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env.state, width);

        await tester.tap(find.byKey(const Key('tile-invoices')));
        await tester.pumpAndSettle();

        expect(find.text('ZIEL /invoices?status=issued'), findsOneWidget);
      });

      // Story: reporting: Offene Rechnungen öffnen
      testWidgets('open invoices carry the chosen team and location', (
        tester,
      ) async {
        final env = (await tester.runAsync(
          () => _connect(locations: ['Köln', 'Düsseldorf']),
        ))!;
        await _pump(tester, env.state, width);
        await tester.tap(find.byKey(const Key('team-filter')));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Team B').last);
        await tester.pumpAndSettle();
        await tester.tap(find.byKey(const Key('location-filter')));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Köln').last);
        await tester.pumpAndSettle();

        await tester.tap(find.byKey(const Key('tile-invoices')));
        await tester.pumpAndSettle();

        final target = Uri(
          path: '/invoices',
          queryParameters: {
            'status': 'issued',
            'team': 'Team B',
            'location': 'Köln',
          },
        );
        expect(find.text('ZIEL $target'), findsOneWidget);
      });

      // Story: reporting: Laufende Einsätze
      testWidgets('a visit under way shows "Läuft" with start and employee', (
        tester,
      ) async {
        final start = DateTime.now().subtract(const Duration(minutes: 30));
        final env = (await tester.runAsync(
          () => _connect(
            visits: [
              {
                'id': 'v-run',
                'clientId': 'c1',
                'clientName': 'Karl Kunde',
                'employeeName': 'Anna Weiss',
                'serviceName': 'Einzelbetreuung',
                'plannedStart': start.toUtc().toIso8601String(),
                'plannedEnd': start
                    .add(const Duration(hours: 1))
                    .toUtc()
                    .toIso8601String(),
                'actualStart': start.toUtc().toIso8601String(),
                'status': 'in_progress',
                'publishState': 'published',
              },
            ],
          ),
        ))!;
        await _pump(tester, env.state, width);

        expect(find.text('Läuft'), findsOneWidget);
        expect(find.text('Einzelbetreuung · Anna Weiss'), findsOneWidget);
        expect(
          find.text(timeDe(env.state.visits.single.start)),
          findsOneWidget,
        );
      });

      // Story: reporting: Laufende Einsätze
      testWidgets('a visit that began before midnight and still runs shows '
          'as "Läuft"', (tester) async {
        final midnight = DateUtils.dateOnly(DateTime.now());
        final start = midnight.subtract(const Duration(minutes: 15));
        Map<String, dynamic> visit(String id, String status) => {
          'id': id,
          'clientId': 'c1',
          'clientName': 'Karl Kunde',
          'employeeName': 'Anna Weiss',
          'serviceName': 'Einzelbetreuung',
          'plannedStart': start.toUtc().toIso8601String(),
          'plannedEnd': start
              .add(const Duration(hours: 1))
              .toUtc()
              .toIso8601String(),
          if (status == 'in_progress')
            'actualStart': start.toUtc().toIso8601String(),
          'status': status,
          'publishState': 'published',
        };
        final env = (await tester.runAsync(
          () => _connect(
            visits: [
              visit('v-run', 'in_progress'),
              visit('v-done', 'completed'),
            ],
          ),
        ))!;
        await _pump(tester, env.state, width);

        expect(find.text('Läuft'), findsOneWidget);
        expect(find.text('Abgeschlossen'), findsNothing);
      });

      testWidgets('utilization carries month and team into its view', (
        tester,
      ) async {
        final env = (await tester.runAsync(_connect))!;
        await _pump(tester, env.state, width);
        await tester.tap(find.byKey(const Key('team-filter')));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Team A').last);
        await tester.pumpAndSettle();

        await tester.tap(find.byKey(const Key('tile-utilization')));
        await tester.pumpAndSettle();

        expect(
          find.text('ZIEL /utilization?month=2027-02&team=Team+A'),
          findsOneWidget,
        );
      });

      testWidgets('budget warnings and absences lead to their lists', (
        tester,
      ) async {
        final env = (await tester.runAsync(_connect))!;
        final router = await _pump(tester, env.state, width);

        await tester.tap(find.byKey(const Key('tile-budgets')));
        await tester.pumpAndSettle();
        expect(find.text('ZIEL /budgets'), findsOneWidget);

        router.go('/dashboard');
        await tester.pumpAndSettle();
        await tester.tap(find.byKey(const Key('tile-absences')));
        await tester.pumpAndSettle();
        expect(find.text('ZIEL /vacation'), findsOneWidget);
      });
    });
  }
}
