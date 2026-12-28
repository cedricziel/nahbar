import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/offline_queue.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

SyncConflict _conflict(String reason, {String client = 'Anna Müller'}) =>
    SyncConflict(
      mutation: QueuedMutation(
        key: 'k-$client',
        action: VisitAction.checkOut,
        visitId: 'v1',
        clientName: client,
        visitStart: DateTime(2026, 12, 7, 9),
        payload: {
          'timestamp': '2026-12-07T10:05:00Z',
          'notes': 'Spaziergang',
          'signatureData': 'sig',
        },
        queuedAt: DateTime(2026, 12, 7, 11),
      ),
      reason: reason,
      message: 'visit is already invoiced',
      detectedAt: DateTime(2026, 12, 7, 12),
    );

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));
  tearDown(() => appState.openDemo());

  test('a month released meanwhile has its own wording', () {
    expect(
      _conflict('locked').reasonLabel,
      'Der Monat wurde inzwischen zur Abrechnung freigegeben.',
    );
  });

  Future<void> openField(WidgetTester tester) async {
    tester.view.physicalSize = const Size(320, 640);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = createRouter('/field');
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
  }

  // Story: feldapp: Konfliktliste
  testWidgets('conflicts are announced and listed with their reason', (
    tester,
  ) async {
    appState.openDemo();
    appState.conflicts
      ..add(_conflict('invoiced'))
      ..add(_conflict('reassigned', client: 'Bernd Schmidt'));
    await openField(tester);

    expect(find.text('2 Sync-Konflikte'), findsOneWidget);
    await tester.tap(find.text('Ansehen'));
    await tester.pumpAndSettle();

    expect(find.text('Sync-Konflikte'), findsOneWidget);
    expect(find.text('Anna Müller'), findsOneWidget);
    expect(find.textContaining('Einsatz 07.12. 09:00'), findsNWidgets(2));
    expect(
      find.text('Der Einsatz wurde inzwischen abgerechnet.'),
      findsOneWidget,
    );
    expect(find.text('Bernd Schmidt'), findsOneWidget);
    expect(tester.takeException(), isNull, reason: 'no overflow at 320 px');
  });

  testWidgets('details show what was captured, discarding removes it', (
    tester,
  ) async {
    appState.openDemo();
    appState.conflicts.add(_conflict('invoiced'));
    await openField(tester);
    await tester.tap(find.text('Ansehen'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Details'));
    await tester.pumpAndSettle();
    expect(find.text('Spaziergang'), findsOneWidget);
    expect(find.text('Unterschrift erfasst'), findsOneWidget);
    expect(find.text('Standort fehlt'), findsOneWidget);

    await tester.tap(find.text('Verwerfen'));
    await tester.pumpAndSettle();
    expect(appState.conflicts, isEmpty);
    expect(find.text('Keine Konflikte'), findsOneWidget);
  });

  testWidgets('a refused attachment names the file, not a position', (
    tester,
  ) async {
    appState.openDemo();
    appState.conflicts.add(
      SyncConflict(
        mutation: QueuedMutation(
          key: 'k-file',
          action: VisitAction.attachment,
          visitId: 'v1',
          clientName: 'Anna Müller',
          visitStart: DateTime(2026, 12, 7, 9),
          payload: {
            'timestamp': '2026-12-07T10:05:00Z',
            'kind': 'photo',
            'filename': 'foto.jpg',
          },
          queuedAt: DateTime(2026, 12, 7, 11),
        ),
        reason: 'limit',
        message: 'a visit takes at most 20 attachments',
        detectedAt: DateTime(2026, 12, 7, 12),
      ),
    );
    await openField(tester);
    await tester.tap(find.text('Ansehen'));
    await tester.pumpAndSettle();

    expect(find.textContaining('Foto senden'), findsOneWidget);
    expect(find.textContaining('höchstens 20 Anhänge'), findsOneWidget);
    await tester.tap(find.text('Details'));
    await tester.pumpAndSettle();
    expect(find.text('foto.jpg'), findsOneWidget);
    expect(find.textContaining('Standort'), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('no banner without conflicts', (tester) async {
    appState.openDemo();
    await openField(tester);
    expect(find.textContaining('Sync-Konflikt'), findsNothing);
  });
}
