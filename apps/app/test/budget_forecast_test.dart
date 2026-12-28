import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/client_home.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'schedule_publish_test.dart' show makeState;
import 'support/me.dart';

/// A live state for [role] with Frau Meier, whose account carries [forecast].
Future<AppState> _state(
  WidgetTester tester,
  String role,
  Map<String, Object?>? forecast,
) async {
  final state = makeState(
    (request) => switch (request.uri.path.replaceFirst('/api/v1', '')) {
      '/auth/login' => {'token': 'token'},
      '/me' => {
        'id': 'user',
        'name': 'Anna Berger',
        'email': 'anna@example.de',
        ...meAccess(role),
        'tenantId': 'tenant',
        'tenantName': 'Testbetrieb',
        'team': '',
        'clientId': 'c1',
      },
      '/clients' => {
        'items': [
          {
            'id': 'c1',
            'firstName': 'Frau',
            'lastName': 'Meier',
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
          },
        ],
      },
      _ => {'items': []},
    },
  );
  addTearDown(state.dispose);
  await tester.runAsync(() => state.connect('anna@example.de', 'pw'));
  return state;
}

const _short = {
  'usedCents': 90000,
  'deliveredCents': 0,
  'plannedCents': 58500,
  'entitlementCents': 120000,
  'restCents': -28500,
  'exhaustedOn': '2026-11-17',
};

const _enough = {
  'usedCents': 60000,
  'deliveredCents': 0,
  'plannedCents': 54000,
  'entitlementCents': 120000,
  'restCents': 6000,
};

Future<void> _pump(WidgetTester tester, double width, Widget page) async {
  tester.view.physicalSize = Size(width, 2400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final router = GoRouter(
    routes: [
      GoRoute(
        path: '/',
        builder: (_, _) => Scaffold(body: page),
      ),
      GoRoute(
        path: '/budgets',
        builder: (_, state) =>
            Text('Budgetsteuerung ${state.uri.queryParameters['client']}'),
      ),
    ],
  );
  addTearDown(router.dispose);
  await tester.pumpWidget(
    MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
  );
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  for (final width in [320.0, 1280.0]) {
    // Story: budgetprognose: Warnung auf der Kundenseite
    testWidgets('the client page warns when the plan overdraws the year at '
        '${width.toInt()} px', (tester) async {
      final original = appState;
      addTearDown(() => appState = original);
      appState = await _state(tester, 'office', _short);
      await _pump(
        tester,
        width,
        const ClientDetailPage(clientId: 'c1', tab: 'budgets'),
      );

      expect(
        find.text('Achtung: Budget voraussichtlich am 17.11.2026 ausgeschöpft'),
        findsOne,
      );
      expect(find.text(euroSigned(-28500, precise: true)), findsOne);
      expect(tester.takeException(), isNull);

      await tester.tap(find.text(euroSigned(-28500, precise: true)));
      await tester.pumpAndSettle();
      expect(find.text('Budgetsteuerung c1'), findsOne);
    });

    // Story: budgetprognose: Ausreichendes Budget
    testWidgets('the client page shows the rest without a warning at '
        '${width.toInt()} px', (tester) async {
      final original = appState;
      addTearDown(() => appState = original);
      appState = await _state(tester, 'office', _enough);
      await _pump(
        tester,
        width,
        const ClientDetailPage(clientId: 'c1', tab: 'budgets'),
      );

      expect(
        find.text('Prognose Jahresende: ${euro(6000, precise: true)} übrig'),
        findsOne,
      );
      expect(find.textContaining('Achtung'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('the client sees no forecast on Meine Betreuung at '
        '${width.toInt()} px', (tester) async {
      final state = await _state(tester, 'client', null);
      await _pump(tester, width, ClientHomePage(state: state));

      expect(find.textContaining('Prognose'), findsNothing);
      expect(find.text('Jahreskonto 2026'), findsOne);
    });
  }
}
