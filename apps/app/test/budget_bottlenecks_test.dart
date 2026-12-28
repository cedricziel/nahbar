import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/budgets.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'schedule_publish_test.dart' show makeState;
import 'support/csv_capture.dart';
import 'support/me.dart';

Map<String, Object?> _client(
  String id,
  String lastName, {
  Map<String, Object?>? forecast,
}) => {
  'id': id,
  'firstName': 'Frau',
  'lastName': lastName,
  'birthDate': '1940-01-01',
  'careLevel': 3,
  'billingMode': 'assignment',
  'budgetCents': null,
  'budgetUsedCents': 0,
  'status': 'active',
  'budget': {
    'year': 2026,
    'monthlyRateCents': 13100,
    'accruedCents': 157200,
    'billedCents': 127200,
    'availableCents': 30000,
    'verhinderungYearlyCents': 0,
    'verhinderungAvailableCents': 0,
    'forecast': ?forecast,
  },
};

Map<String, Object?> _forecast(int rest, [String? exhaustedOn]) => {
  'usedCents': 90000,
  'deliveredCents': 0,
  'plannedCents': 30000,
  'entitlementCents': 90000 + 30000 + rest,
  'restCents': rest,
  'exhaustedOn': ?exhaustedOn,
};

Future<AppState> _state(WidgetTester tester) async {
  final state = makeState(
    (request) => switch (request.uri.path.replaceFirst('/api/v1', '')) {
      '/auth/login' => {'token': 'token'},
      '/me' => {
        'id': 'user',
        'name': 'Matthias',
        'email': 'office@example.de',
        ...meAccess('office'),
        'tenantId': 'tenant',
        'tenantName': 'Testbetrieb',
        'team': '',
        'clientId': '',
      },
      '/clients' => {
        'items': [
          _client('c1', 'Meier', forecast: _forecast(-28500, '2026-11-17')),
          _client('c2', 'Albers', forecast: _forecast(6000)),
          _client('c3', 'Zorn', forecast: _forecast(-1000, '2026-09-02')),
          _client('c4', 'Nagel'),
        ],
      },
      _ => {'items': []},
    },
  );
  addTearDown(state.dispose);
  await tester.runAsync(() => state.connect('office@example.de', 'pw'));
  return state;
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  late AppState original;
  late List<Download> saved;
  setUp(() {
    final session = demoSavingFiles();
    original = session.original;
    saved = session.saved;
  });
  tearDown(() => appState = original);

  for (final width in [320.0, 1280.0]) {
    // Story: budgetprognose: Engpässe finden
    testWidgets('the budget page lists the bottlenecks, earliest first, at '
        '${width.toInt()} px', (tester) async {
      final state = await _state(tester);
      tester.view.physicalSize = Size(width, 3200);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(body: BudgetsPage(state: state)),
        ),
      );
      await tester.pumpAndSettle();

      final forecast = find.widgetWithText(
        FilterDropdown,
        'Prognose Jahresende',
      );
      await tester.tap(forecast);
      await tester.pumpAndSettle();
      await tester.tap(find.text('reicht nicht bis Jahresende').last);
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const ValueKey('sort-exhaustedOn')));
      await tester.pumpAndSettle();

      double top(String name) =>
          tester.getTopLeft(find.textContaining(name)).dy;
      expect(find.textContaining('Albers'), findsNothing);
      expect(find.textContaining('Nagel'), findsNothing);
      expect(top('Zorn'), lessThan(top('Meier')));
      expect(
        find.text(
          width < 600
              ? 'Prognose Jahresende: ${euroSigned(-29500)}'
              : euroSigned(-29500),
        ),
        findsOneWidget,
      );
      expect(
        find.text(
          width < 600 ? '2 reichen nicht bis Jahresende' : '2 reichen nicht',
        ),
        findsOneWidget,
      );

      await tester.tap(find.text('Export'));
      await tester.pumpAndSettle();
      final lines = csvLines(saved.single);
      expect(lines, hasLength(3));
      expect(lines[1], startsWith('Frau Zorn;'));
      expect(lines[1], contains(';-10,00;02.09.2026;'));
      expect(lines[2], startsWith('Frau Meier;'));
      expect(lines[2], contains(';-285,00;17.11.2026;'));
      expect(tester.takeException(), isNull);
    });
  }
}
