import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/budgets.dart';
import 'package:nahbar/screens/client_home.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'schedule_publish_test.dart' show makeState;
import 'support/me.dart';

final _notice =
    '${euro(8700, precise: true)} Übertrag aus 2025 verfallen am 30.06.2026';
String _eur(int cents) => euro(cents, precise: true);

/// A live state for [role] with one client whose account holds a carry-over.
Future<AppState> _state(WidgetTester tester, String role) async {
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
            'firstName': 'Anna',
            'lastName': 'Berger',
            'birthDate': '1940-01-01',
            'careLevel': 3,
            'billingMode': 'assignment',
            'budgetCents': null,
            'budgetUsedCents': 4000,
            'status': 'active',
            'budget': {
              'year': 2026,
              'monthlyRateCents': 13100,
              'accruedCents': 39300,
              'billedCents': 26200,
              'carryOverRemainingCents': 8700,
              'carryOverExpiresOn': '2026-06-30',
              'availableCents': 21800,
              'verhinderungYearlyCents': 353900,
              'verhinderungAvailableCents': 253900,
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

Future<void> _pump(WidgetTester tester, double width, Widget page) async {
  tester.view.physicalSize = Size(width, 2400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(body: page),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  for (final width in [320.0, 1280.0]) {
    testWidgets('the budget page shows the yearly account at ${width}px', (
      tester,
    ) async {
      final state = await _state(tester, 'office');
      await _pump(tester, width, BudgetsPage(state: state));

      expect(find.text('Abgerechnet'), findsOne);
      expect(find.textContaining(euro(21800)), findsWidgets);
      if (width < 760) {
        expect(find.text(_notice), findsOne);
        expect(
          find.text('Anspruch ${euro(39300)} · abgerechnet ${euro(26200)}'),
          findsOne,
        );
      } else {
        expect(find.text('ÜBERTRAG'), findsOne);
        expect(find.byTooltip(_notice), findsOne);
      }
      expect(find.text('${_eur(353900)} / Jahr'), findsOne);
      expect(tester.takeException(), isNull);
    });

    // Story: budgetkonto: Hinweis auf verfallenden Übertrag
    testWidgets('the client detail shows the yearly account at ${width}px', (
      tester,
    ) async {
      final original = appState;
      addTearDown(() => appState = original);
      appState = await _state(tester, 'office');
      await _pump(tester, width, const ClientDetailPage(clientId: 'c1'));

      expect(find.text('Jahreskonto 2026 · Entlastungsbetrag'), findsOne);
      expect(find.text('${_eur(21800)} verfügbar'), findsOne);
      expect(find.text(_notice), findsOne);
      expect(find.text('${_eur(39300)} (${_eur(13100)} je Monat)'), findsOne);
      expect(find.text('noch ${_eur(253900)} von ${_eur(353900)}'), findsOne);
      expect(tester.takeException(), isNull);
    });

    testWidgets('Meine Betreuung shows the own account at ${width}px', (
      tester,
    ) async {
      final state = await _state(tester, 'client');
      await _pump(tester, width, ClientHomePage(state: state));

      expect(find.text('Jahreskonto 2026'), findsOne);
      expect(find.text('${_eur(21800)} verfügbar'), findsOne);
      expect(find.text(_notice), findsOne);
      expect(
        find.text('${_eur(4000)} erbracht, noch nicht abgerechnet'),
        findsOne,
      );
      expect(tester.takeException(), isNull);
    });
  }
}
