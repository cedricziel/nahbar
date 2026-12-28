import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/assistant.dart';
import 'package:nahbar/theme.dart';

import 'support/fake_api.dart';
import 'support/me.dart';

/// Opens the assistant of a signed-in [role] whose chat endpoint answers with [chat].
Future<void> openAssistant(
  WidgetTester tester, {
  required String role,
  required Map<String, dynamic> chat,
}) async {
  tester.view.physicalSize = const Size(900, 1200);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final api = FakeApi((request) {
    return switch ('${request.method} ${request.path}') {
      'POST /auth/login' => {'token': 'token'},
      'GET /me' => {
        'id': 'user',
        'name': 'Sabine Weber',
        'email': '$role@matthias.de',
        ...meAccess(role),
        'tenantId': 'tenant',
        'tenantName': 'Testbetrieb',
        'team': 'Team A',
      },
      'GET /assistant/capabilities' => {'mode': 'rules', 'tools': []},
      'POST /assistant/chat' => chat,
      _ => {'items': []},
    };
  });
  final previous = appState;
  appState = api.state();
  addTearDown(() {
    appState.dispose();
    appState = previous;
  });
  await tester.runAsync(() => appState.connect('$role@matthias.de', 'pw'));
  expect(appState.connected, isTrue);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: const Scaffold(body: AssistantPage()),
    ),
  );
  await tester.pump(const Duration(milliseconds: 50));
}

Future<void> ask(WidgetTester tester, String message) async {
  await tester.enterText(find.byType(TextField), message);
  await tester.tap(find.byTooltip('Senden'));
  for (var i = 0; i < 5; i++) {
    await tester.pump(const Duration(milliseconds: 50));
  }
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  // Story: assistent: Ausgeführter Aufruf
  testWidgets('an executed tool shows a card with name, status and summary', (
    tester,
  ) async {
    await openAssistant(
      tester,
      role: 'office',
      chat: {
        'reply': 'Aktuell: 12 aktive Kunden.',
        'mode': 'rules',
        'pendingActions': [],
        'toolCalls': [
          {
            'name': 'dashboard_summary',
            'arguments': {},
            'result': {'activeClients': 12, 'pendingAbsences': 3},
          },
        ],
      },
    );

    await ask(tester, 'Wie ist die Auslastung?');

    expect(find.text('dashboard_summary'), findsOneWidget);
    expect(find.text('ausgeführt'), findsOneWidget);
    expect(find.textContaining('"activeClients": 12'), findsOneWidget);
    expect(find.text('blockiert'), findsNothing);
  });

  // Story: assistent: Blockierter Aufruf
  testWidgets(
    'a tool the role may not use shows a blocked card with the reason',
    (tester) async {
      const reason =
          'tool "budget_warnings" is not available with your permissions';
      await openAssistant(
        tester,
        role: 'field',
        chat: {
          'reply': 'Das konnte ich nicht ausführen.',
          'mode': 'rules',
          'pendingActions': [],
          'toolCalls': [
            {'name': 'budget_warnings', 'arguments': {}, 'error': reason},
          ],
        },
      );

      await ask(tester, 'Zeige die Budget-Warnungen');

      expect(find.text('budget_warnings'), findsOneWidget);
      expect(find.text('blockiert'), findsOneWidget);
      expect(find.text(reason), findsOneWidget);
      expect(find.text('ausgeführt'), findsNothing);
    },
  );
}
