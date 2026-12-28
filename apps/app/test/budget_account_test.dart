import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/budget_account_view.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/budgets.dart';
import 'package:nahbar/screens/client_home.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'schedule_publish_test.dart' show makeState;
import 'support/me.dart';

final _notice =
    '${euro(8700, precise: true)} Übertrag aus 2025 verfallen am 30.06.2026';
String _eur(int cents) => euro(cents, precise: true);

const _budget2026 = {
  'year': 2026,
  'monthlyRateCents': 13100,
  'accruedCents': 39300,
  'billedCents': 26200,
  'carryOverRemainingCents': 8700,
  'carryOverExpiresOn': '2026-06-30',
  'availableCents': 21800,
  'verhinderungYearlyCents': 353900,
  'verhinderungAvailableCents': 253900,
};

/// February 2027: 100,00 € are billed, 262,00 € are released, and 50,00 € are
/// left from 2026.
const _budget2027 = {
  'year': 2027,
  'monthlyRateCents': 13100,
  'accruedCents': 26200,
  'billedCents': 10000,
  'carryOverRemainingCents': 5000,
  'carryOverExpiresOn': '2027-06-30',
  'availableCents': 21200,
  'verhinderungYearlyCents': 165000,
  'verhinderungAvailableCents': 165000,
  'quarter': {
    'cents': 39300,
    'availableCents': 16200,
    'lapsedCents': 0,
    'expiresOn': '2027-03-31',
  },
};

/// A live state for [role] with one client whose account holds a carry-over.
Future<AppState> _state(
  WidgetTester tester,
  String role, {
  Map<String, Object?> budget = _budget2026,
  int careLevel = 3,
  String? careLevelSince,
}) async {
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
            'careLevel': careLevel,
            'careLevelSince': ?careLevelSince,
            'billingMode': 'assignment',
            'budgetCents': null,
            'budgetUsedCents': 4000,
            'status': 'active',
            'budget': budget,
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

      expect(find.text('Abgerechnet'), findsWidgets);
      expect(find.textContaining(euro(21800)), findsWidgets);
      expect(find.byTooltip(_notice), findsOne);
      expect(find.text(width < 760 ? 'Übertrag' : 'ÜBERTRAG'), findsWidgets);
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
      await _pump(
        tester,
        width,
        const ClientDetailPage(clientId: 'c1', tab: 'budgets'),
      );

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

    // Story: budgetkonto: Budgettexte 2027
    testWidgets('the texts follow the quarterly rule at ${width}px', (
      tester,
    ) async {
      final original = appState;
      addTearDown(() => appState = original);
      appState = await _state(tester, 'office', budget: _budget2027);
      await _pump(tester, width, BudgetsPage(state: appState));

      final release = '${_eur(13100)} je Monat, ${_eur(39300)} im Quartal';
      final rest = '${_eur(5000)} Rest aus 2026 verfallen am 30.06.2027';
      void expectAccount() {
        expect(find.text('${_eur(21200)} verfügbar'), findsOne);
        expect(find.text(release), findsOne);
        expect(
          find.text('${_eur(16200)} verfügbar, verfällt am 31.03.2027'),
          findsOne,
        );
        expect(find.text(rest), findsOne);
        expect(find.text('Rest aus 2026'), findsOne);
        expect(find.textContaining('Übertrag aus'), findsNothing);
        expect(tester.takeException(), isNull);
      }

      expect(find.text(release), findsOne);
      expect(find.byTooltip(rest), findsOne);
      expect(find.textContaining('Rest aus 2026 bis 30.06.'), findsOne);
      expect(find.textContaining('PG 3: ${euro(165000)}'), findsOne);
      expect(find.textContaining('verfällt am 31.03.2027'), findsWidgets);
      for (final old in ['Folgejahres', 'Gemeinsamer']) {
        expect(find.textContaining(old), findsNothing);
      }
      expect(tester.takeException(), isNull);

      await _pump(
        tester,
        width,
        const ClientDetailPage(clientId: 'c1', tab: 'budgets'),
      );
      expectAccount();

      final own = await _state(tester, 'client', budget: _budget2027);
      await _pump(tester, width, ClientHomePage(state: own));
      expectAccount();
    });
  }

  // Story: budgetkonto: Pflegegrad seit fehlt
  for (final width in [320.0, 1280.0]) {
    testWidgets(
      'the client page asks for the day of Pflegegrad 1 at ${width}px',
      (tester) async {
        final original = appState;
        addTearDown(() => appState = original);
        Future<void> open(int careLevel, String? since) async {
          appState = await _state(
            tester,
            'office',
            budget: _budget2027,
            careLevel: careLevel,
            careLevelSince: since,
          );
          await _pump(
            tester,
            width,
            ClientDetailPage(key: UniqueKey(), clientId: 'c1', tab: 'budgets'),
          );
          expect(tester.takeException(), isNull);
        }

        await open(1, null);
        expect(find.text('Pflegegrad seit fehlt'), findsOne);
        expect(find.text('${_eur(21200)} verfügbar'), findsOne);

        await open(1, '2026-09-01T00:00:00Z');
        expect(find.text('Pflegegrad seit fehlt'), findsNothing);
        expect(
          appState.clients.single.careLevelLabel,
          'Pflegegrad 1 seit 01.09.2026',
        );

        await open(2, null);
        expect(find.text('Pflegegrad seit fehlt'), findsNothing);
      },
    );
  }

  testWidgets('visits beyond their month count as overdrawn', (tester) async {
    final state = await _state(
      tester,
      'office',
      budget: {..._budget2027, 'overdrawnCents': 100},
    );
    expect(state.clients.single.budgetPercent, 100);
    expect(state.clients.single.budgetLabel, 'Überschritten');

    // The printed share stays what is really used: 40,00 € of 212,00 €.
    await _pump(tester, 1280, ClientBudgetHint(state.clients.single));
    expect(find.textContaining('19 % verbraucht'), findsOne);
    expect(find.byType(WarningNotice), findsOne);
    await _pump(tester, 1280, BudgetsPage(state: state));
    expect(find.textContaining('· 19 %'), findsOne);
  });
}
