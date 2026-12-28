import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/connected_apps.dart';
import 'package:nahbar/widgets.dart';

import 'support/fake_api.dart';
import 'support/me.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  Map<String, dynamic> grant(String id, String app, String owner) => {
    'id': id,
    'clientId': 'c-$id',
    'clientName': app,
    'redirectHost': 'chatgpt.example',
    'userId': 'u-$id',
    'userName': owner,
    'userRole': 'field',
    'connectedAt': '2026-12-01T09:00:00Z',
    'lastUsedAt': id == 'g1' ? '2026-12-03T13:05:00Z' : null,
    'expiresAt': '2027-01-01T09:00:00Z',
  };

  AppState signedIn(FakeApi api, String role) {
    final state = api.state();
    state.currentUser = ApiUser.fromJson({
      'id': 'me',
      'name': 'Ich',
      'email': 'ich@example.invalid',
      ...meAccess(role),
      'tenantId': 't',
      'tenantName': 'Test',
      'team': '',
    });
    return state;
  }

  Future<void> show(WidgetTester tester) async {
    await tester.pumpWidget(
      const MaterialApp(home: Scaffold(body: ConnectedApps())),
    );
    await tester.pumpAndSettle();
  }

  for (final width in [320.0, 1280.0]) {
    testWidgets('shows loading before the apps arrive at ${width.toInt()} px', (
      tester,
    ) async {
      appState = signedIn(FakeApi((_) => {'items': []}), 'field');
      tester.view.physicalSize = Size(width, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);

      await tester.pumpWidget(
        const MaterialApp(home: Scaffold(body: ConnectedApps())),
      );

      final progress = find.byType(SoftProgress);
      expect(progress, findsOneWidget);
      await tester.pumpAndSettle();
      expect(progress, findsNothing);
      expect(find.textContaining('Keine App verbunden'), findsOneWidget);
    });
  }

  testWidgets('a field user sees their own apps and may disconnect one', (
    tester,
  ) async {
    var items = [grant('g1', 'Claude', 'Ich'), grant('g2', 'Mein Bot', 'Ich')];
    final api = FakeApi((request) {
      if (request.method == 'DELETE') {
        items = items
            .where((g) => request.path != '/oauth/grants/${g['id']}')
            .toList();
        return {};
      }
      return {'items': items};
    });
    appState = signedIn(api, 'field');
    await show(tester);

    expect(api.calls, ['GET /api/v1/oauth/grants']);
    expect(find.text('Claude'), findsOneWidget);
    expect(find.textContaining('Zuletzt genutzt: 03.12.2026'), findsOneWidget);
    expect(find.textContaining('Noch nie genutzt'), findsOneWidget);
    expect(find.textContaining('chatgpt.example'), findsNWidgets(2));
    expect(find.textContaining('Ich (Betreuungskraft)'), findsNothing);

    await tester.tap(find.byTooltip('App trennen').first);
    await tester.pumpAndSettle();
    expect(find.textContaining('nicht geprüft'), findsOneWidget);
    await tester.tap(find.text('Trennen'));
    await tester.pumpAndSettle();

    expect(api.calls, contains('DELETE /api/v1/oauth/grants/g1'));
    expect(find.text('Claude'), findsNothing);
    expect(find.text('Mein Bot'), findsOneWidget);
  });

  testWidgets('office asks for the whole tenant and names the owners', (
    tester,
  ) async {
    final api = FakeApi(
      (_) => {
        'items': [grant('g2', 'Mein Bot', 'Anna Beispiel')],
      },
    );
    appState = signedIn(api, 'office');
    await show(tester);

    expect(api.calls, ['GET /api/v1/oauth/grants?scope=tenant']);
    expect(
      find.textContaining('Anna Beispiel (Betreuungskraft)'),
      findsOneWidget,
    );
  });

  testWidgets('uses current system roles for the owners', (tester) async {
    final api = FakeApi(
      (_) => {
        'items': [
          {
            ...grant('g1', 'ChatGPT', 'Matthias'),
            'userRole': 'office',
            'userRoles': ['buero'],
          },
          {
            ...grant('g2', 'Claude', 'Anna'),
            'userRoles': ['geschaeftsfuehrung', 'verwaltung'],
          },
        ],
      },
    );
    appState = signedIn(api, 'office');
    await show(tester);

    expect(find.textContaining('Matthias (Admin)'), findsOneWidget);
    expect(
      find.textContaining('Anna (Geschäftsführung, Verwaltung)'),
      findsOneWidget,
    );
  });

  testWidgets('without apps it says how to connect one', (tester) async {
    appState = signedIn(FakeApi((_) => {'items': []}), 'field');
    await show(tester);

    expect(find.textContaining('Keine App verbunden'), findsOneWidget);
  });
}
