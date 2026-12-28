import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/assistant.dart';

PendingAction action({Duration expiresIn = const Duration(minutes: 10)}) =>
    PendingAction(
      id: 'action-1',
      tool: 'create_client',
      arguments: const {
        'firstName': 'Anna',
        'lastName': 'Neu',
        'careLevel': 2,
        'city': 'Köln',
      },
      expiresAt: DateTime.now().add(expiresIn),
    );

Widget host(Widget child) => MaterialApp(home: Scaffold(body: child));

void main() {
  test('a pending action is read from the chat response', () {
    final parsed = PendingAction.fromJson({
      'id': 'a1',
      'tool': 'approve_absence',
      'arguments': {'employeeName': 'Sabine Vogt'},
      'expiresAt': '2030-01-01T10:00:00Z',
    });
    expect(parsed.id, 'a1');
    expect(parsed.tool, 'approve_absence');
    expect(parsed.arguments['employeeName'], 'Sabine Vogt');
    expect(parsed.expiresAt, DateTime.utc(2030, 1, 1, 10));
  });

  testWidgets('the card names the action and runs it only on confirmation', (
    tester,
  ) async {
    var confirmed = 0;
    var dismissed = 0;
    await tester.pumpWidget(
      host(
        PendingActionCard(
          action: action(),
          onConfirm: () => confirmed++,
          onDismiss: () => dismissed++,
        ),
      ),
    );

    expect(find.text('Kunden anlegen'), findsOneWidget);
    expect(find.textContaining('Anna'), findsOneWidget);
    expect(find.textContaining('Köln'), findsOneWidget);
    expect(confirmed, 0);

    await tester.tap(find.text('Bestätigen'));
    expect(confirmed, 1);
    await tester.tap(find.text('Verwerfen'));
    expect(dismissed, 1);
  });

  testWidgets('an expired action cannot be confirmed', (tester) async {
    var confirmed = 0;
    await tester.pumpWidget(
      host(
        PendingActionCard(
          action: action(expiresIn: const Duration(minutes: -1)),
          onConfirm: () => confirmed++,
          onDismiss: () {},
        ),
      ),
    );

    expect(find.text('abgelaufen'), findsOneWidget);
    await tester.tap(find.text('Bestätigen'), warnIfMissed: false);
    expect(confirmed, 0);
  });

  testWidgets('the card fits a 320 px wide phone', (tester) async {
    tester.view.physicalSize = const Size(320, 640);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      host(
        PendingActionCard(action: action(), onConfirm: () {}, onDismiss: () {}),
      ),
    );

    expect(tester.takeException(), isNull);
  });

  setUpAll(() => initializeDateFormatting('de_DE'));

  group('the offline demo assistant offers only what the role may run', () {
    tearDown(() => appState.openDemo());

    // Story: assistent: Hilfe anfordern
    test('help names only the tools and examples of the role', () {
      appState.openDemo(
        demoRole: 'Betreuungskraft',
        access: Access.systemRole('betreuungskraft'),
      );
      final reply = AssistantEngine().handle('Was kannst du?').text;

      expect(reply, contains('Welche Einsätze sind heute?'));
      expect(reply, contains('Wer bin ich?'));
      expect(reply, isNot(contains('Budget-Warnungen')));
      expect(reply, isNot(contains('Sabine Vogt')));
      expect(reply, isNot(contains('budget_warnings')));
    });

    test('the suggestion chips follow the role', () {
      appState.openDemo(
        demoRole: 'Betreuungskraft',
        access: Access.systemRole('betreuungskraft'),
      );
      expect(assistantExamples(), contains('Welche Einsätze sind heute?'));
      expect(assistantExamples(), isNot(contains('Zeige offene Rechnungen')));

      appState.openDemo();
      expect(assistantExamples(), contains('Zeige offene Rechnungen'));
      expect(assistantExamples(), contains('Zeige die Budget-Warnungen'));
    });

    test('every example triggers a tool of the same role', () {
      for (final role in ['buero', 'betreuungskraft']) {
        appState.openDemo(access: Access.systemRole(role));
        for (final example in assistantExamples()) {
          final call = AssistantEngine().handle(example).call;
          expect(call?.error, isNull, reason: '$role: $example');
        }
      }
    });
  });
}
