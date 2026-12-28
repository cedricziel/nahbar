import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/offline_queue.dart';
import 'package:nahbar/screens/travel_signature.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/statement_backend.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  Future<void> pumpCards(
    WidgetTester tester,
    AppState state, {
    Size size = const Size(320, 640),
  }) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: SingleChildScrollView(
            child: TravelSignatureCards(state: state),
          ),
        ),
      ),
    );
  }

  // Story: fahrtkosten-unterschrift: Petra erfährt von der Genehmigung
  testWidgets('the approved statement shows as a card with every trip, the '
      'sums and the signature button at 320 px', (tester) async {
    final state = (await tester.runAsync(
      () => signedInWith(StatementBackend()),
    ))!;
    await pumpCards(tester, state);

    expect(find.text('Fahrtkosten unterschreiben'), findsOneWidget);
    expect(find.textContaining('November 2026'), findsOneWidget);
    expect(find.text('Büro → Anna Müller'), findsOneWidget);
    expect(find.text('Anna Müller → Büro'), findsOneWidget);
    expect(find.text('4,2 km'), findsOneWidget);
    expect(find.text('3,8 km'), findsOneWidget);
    expect(find.text('8,0 km'), findsOneWidget);
    expect(find.textContaining('2,40'), findsOneWidget);
    expect(find.textContaining('Kilometersatz'), findsOneWidget);
    expect(find.text('Unterschreiben'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  // Story: fahrtkosten-unterschrift: Eingereichte Abrechnung
  testWidgets('a submitted or a signed statement shows no card', (
    tester,
  ) async {
    for (final backend in [
      StatementBackend(status: 'submitted', signatureState: 'not_required'),
      StatementBackend(signatureState: 'signed'),
    ]) {
      final state = (await tester.runAsync(() => signedInWith(backend)))!;
      await pumpCards(tester, state);
      expect(find.text('Fahrtkosten unterschreiben'), findsNothing);
    }
  });

  // Story: fahrtkosten-unterschrift: Petra unterschreibt
  test(
    'signing sends the signature with its key and the card is gone',
    () async {
      final backend = StatementBackend();
      final state = await signedInWith(backend);
      final statement = state.statementsToSign.single;

      await state.signStatement(statement, 'data:image/png;base64,AAAA');

      final sent = backend.signatures.single;
      expect(sent.path, '/travel-statements/s1/sign');
      expect(sent.headers['Idempotency-Key'], isNotEmpty);
      expect((sent.data as Map)['signature'], 'data:image/png;base64,AAAA');
      expect(state.statementsToSign, isEmpty);
      expect(state.statements.single.signatureState, 'signed');
      expect(state.pendingSync, 0);
    },
  );

  // Story: fahrtkosten-unterschrift: Unterschrift ohne Netz
  test('a signature taken offline is queued, survives a restart and is sent '
      'once with its original key and time', () async {
    final backend = StatementBackend();
    final first = await signedInWith(backend);
    backend.up = false;
    await first.signStatement(
      first.statementsToSign.single,
      'data:image/png;base64,AAAA',
    );
    final queued = first.queue.single;
    expect(queued.action, VisitAction.statementSignature);
    expect(first.pendingSync, 1);
    expect(first.statementsToSign, isEmpty, reason: 'the card is gone at once');
    expect(backend.signatures, isEmpty);

    backend.up = true;
    final restarted = await signedInWith(backend);
    expect(restarted.pendingSync, 0);
    final sent = backend.signatures.single;
    expect(sent.headers['Idempotency-Key'], queued.key);
    expect((sent.data as Map)['timestamp'], queued.payload['timestamp']);
    expect(restarted.statements.single.signatureState, 'signed');
  });

  test('a refused signature is thrown and the statement reloaded', () async {
    final backend = StatementBackend()..refusalReason = 'statement_signed';
    final state = await signedInWith(backend);

    await expectLater(
      state.signStatement(
        state.statementsToSign.single,
        'data:image/png;base64,AAAA',
      ),
      throwsA(
        isA<ApiError>().having((e) => e.reason, 'reason', 'statement_signed'),
      ),
    );

    expect(state.pendingSync, 0);
    expect(state.statements.single.signatureState, 'open');
  });

  test('the queued signature is labelled for the conflict list', () {
    final mutation = QueuedMutation(
      key: 'k',
      action: VisitAction.statementSignature,
      visitId: 's1',
      clientName: 'Fahrtkosten November 2026',
      visitStart: DateTime(2026, 11),
      payload: {'signature': 'x'},
      queuedAt: DateTime(2026, 12, 1),
    );
    expect(mutation.path, '/travel-statements/s1/sign');
    expect(mutation.actionLabel, 'Unterschrift senden');
  });

  testWidgets('drawing and confirming signs the statement', (tester) async {
    final backend = StatementBackend();
    final state = (await tester.runAsync(() => signedInWith(backend)))!;
    await pumpCards(tester, state, size: const Size(800, 1000));

    await tester.tap(find.text('Unterschreiben'));
    await tester.pumpAndSettle();
    final confirm = find.widgetWithText(FilledButton, 'Unterschreiben').last;
    expect(tester.widget<FilledButton>(confirm).onPressed, isNull);
    final pad = find.byWidgetPredicate(
      (w) => w.runtimeType.toString() == 'Signature',
    );
    await tester.drag(pad, const Offset(80, 30));
    await tester.pump();
    await tester.runAsync(() async {
      await tester.tap(confirm);
      await Future<void>.delayed(const Duration(milliseconds: 200));
    });
    await tester.pumpAndSettle();

    expect(backend.signatures, hasLength(1));
    expect(
      ((backend.signatures.single.data as Map)['signature'] as String),
      startsWith('data:image/png;base64,'),
    );
    expect(find.text('Fahrtkosten unterschreiben'), findsNothing);
  });
}
