import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'schedule_publish_test.dart' show makeState;
import 'support/me.dart';

/// A live state for [role] with one client; the budget account endpoints keep
/// the adjustments like the server would, and changes land in [requests].
Future<({AppState state, List<String> requests, List<Map> bodies})> _live(
  WidgetTester tester,
  String role,
) async {
  final adjustments = <Map<String, dynamic>>[
    {
      'id': 'a1',
      'kind': 'carry_over',
      'fund': 'entlastung',
      'year': 2026,
      'amountCents': 8700,
      'note': 'Übernahme aus Papierakte',
    },
  ];
  final requests = <String>[];
  final bodies = <Map>[];
  Map<String, dynamic> account() => {
    'clientId': 'c1',
    'year': 2026,
    'adjustments': adjustments,
  };
  final state = makeState((request) {
    final path = request.uri.path.replaceFirst('/api/v1', '');
    if (path.startsWith('/clients/c1/budget-adjustments')) {
      requests.add('${request.method} $path');
      if (request.method == 'DELETE') {
        adjustments.removeWhere((a) => path.endsWith('/${a['id']}'));
      } else {
        final body = Map<String, dynamic>.from(request.data as Map);
        bodies.add(body);
        adjustments.add({...body, 'id': 'a${adjustments.length + 2}'});
      }
      return account();
    }
    return switch (path) {
      '/auth/login' => {'token': 'token'},
      '/me' => {
        'id': 'user',
        'name': 'Sabine Weber',
        'email': 'office@matthias.de',
        ...meAccess(role),
        'tenantId': 'tenant',
        'tenantName': 'Testbetrieb',
        'team': '',
      },
      '/clients' => {
        'items': [
          {
            'id': 'c1',
            'firstName': 'Anna',
            'lastName': 'Berger',
            'birthDate': '1940-01-01',
            'careLevel': 3,
            'budgetCents': null,
            'status': 'active',
            'budget': {
              'year': 2026,
              'monthlyRateCents': 13100,
              'accruedCents': 39300,
              'billedCents': 0,
              // The server takes use at other providers off the balance.
              'availableCents':
                  39300 -
                  adjustments
                      .where((a) => a['kind'] == 'external_use')
                      .fold<int>(
                        0,
                        (sum, a) => sum + (a['amountCents'] as int),
                      ),
            },
          },
        ],
      },
      '/clients/c1/budget-account' => account(),
      _ => {'items': []},
    };
  });
  addTearDown(state.dispose);
  await tester.runAsync(() => state.connect('office@matthias.de', 'pw'));
  return (state: state, requests: requests, bodies: bodies);
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  Future<({AppState state, List<String> requests, List<Map> bodies})> pump(
    WidgetTester tester,
    double width, {
    String role = 'office',
  }) async {
    final original = appState;
    addTearDown(() => appState = original);
    final live = await _live(tester, role);
    appState = live.state;
    tester.view.physicalSize = Size(width, 2400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          // The shell rebuilds its pages when the app state changes.
          body: ListenableBuilder(
            listenable: live.state,
            // Not const: an identical widget would not be rebuilt.
            // ignore: prefer_const_constructors
            builder: (_, _) => ClientDetailPage(clientId: 'c1', tab: 'budgets'),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    return live;
  }

  for (final width in [1280.0, 320.0]) {
    // Story: budgetkonto: Fremdnutzung in der App erfassen
    testWidgets('use at other providers is recorded at $width px', (
      tester,
    ) async {
      final live = await pump(tester, width);
      expect(find.text('Übertrag aus 2025'), findsWidgets);
      expect(find.text('Übernahme aus Papierakte'), findsOneWidget);

      await tester.ensureVisible(find.text('Fremdnutzung erfassen'));
      await tester.tap(find.text('Fremdnutzung erfassen'));
      await tester.pumpAndSettle();
      await tester.enterText(
        find.widgetWithText(TextField, 'Betrag (€)'),
        '120,50',
      );
      await tester.enterText(
        find.widgetWithText(TextField, 'Anbieter oder Notiz'),
        'Haushaltshilfe Müller',
      );
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();

      expect(live.requests, ['POST /clients/c1/budget-adjustments']);
      expect(live.bodies.single, {
        'kind': 'external_use',
        'fund': 'entlastung',
        'date': live.bodies.single['date'],
        'amountCents': 12050,
        'note': 'Haushaltshilfe Müller',
      });
      expect(find.text('Haushaltshilfe Müller'), findsOneWidget);
      expect(find.text(euro(12050, precise: true)), findsWidgets);
      expect(live.state.clients.single.account.availableCents, 39300 - 12050);
      expect(
        find.textContaining('${euro(39300 - 12050, precise: true)} verfügbar'),
        findsOneWidget,
      );
      expect(tester.takeException(), isNull);
    });

    testWidgets('the carry-over is set and deleted at $width px', (
      tester,
    ) async {
      final live = await pump(tester, width);

      await tester.ensureVisible(find.text('Übertrag festlegen'));
      await tester.tap(find.text('Übertrag festlegen'));
      await tester.pumpAndSettle();
      expect(find.widgetWithText(TextField, '87,00'), findsOneWidget);
      await tester.enterText(find.widgetWithText(TextField, '87,00'), '90');
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();
      expect(live.bodies.single, {
        'kind': 'carry_over',
        'fund': 'entlastung',
        'year': 2026,
        'amountCents': 9000,
        'note': 'Übernahme aus Papierakte',
      });

      await tester.ensureVisible(find.byTooltip('Eintrag löschen').first);
      await tester.tap(find.byTooltip('Eintrag löschen').first);
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(FilledButton, 'Löschen'));
      await tester.pumpAndSettle();
      expect(live.requests.last, 'DELETE /clients/c1/budget-adjustments/a1');
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('without klienten.bearbeiten the entries are read-only', (
    tester,
  ) async {
    await pump(tester, 1280, role: 'teamlead');
    expect(find.text('Übernahme aus Papierakte'), findsOneWidget);
    expect(find.text('Fremdnutzung erfassen'), findsNothing);
    expect(find.byTooltip('Eintrag löschen'), findsNothing);
  });
}
