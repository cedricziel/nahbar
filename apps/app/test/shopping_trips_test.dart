import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/offline_queue.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/attachment_backend.dart';

void main() {
  late AppState original;
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    original = appState;
  });
  tearDown(() => appState = original);

  Future<void> openVisit(WidgetTester tester, AttachmentBackend backend) async {
    appState = (await tester.runAsync(() => signedIn(backend)))!;
    tester.view.physicalSize = const Size(320, 2200);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: const VisitDetailPage(visitId: 'v1'),
      ),
    );
    await tester.pumpAndSettle();
  }

  Future<void> enter(
    WidgetTester tester,
    String km, {
    bool companyCar = false,
  }) async {
    await tester.ensureVisible(find.text('Einkaufsfahrt eintragen'));
    await tester.tap(find.text('Einkaufsfahrt eintragen'));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.widgetWithText(TextField, 'Gefahrene Kilometer'),
      km,
    );
    if (companyCar) {
      await tester.tap(find.text('Privates Auto'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Dienstwagen').last);
      await tester.pumpAndSettle();
    }
    await tester.tap(
      find.descendant(
        of: find.byType(Dialog),
        matching: find.text('Speichern'),
      ),
    );
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 200)),
    );
    await tester.pumpAndSettle();
  }

  // Story: einkaufsfahrten: Petra trägt eine Einkaufsfahrt ein
  // Story: einkaufsfahrten: Zwei Fahrten an einem Einsatz
  testWidgets('trips entered on the running visit are sent and listed at '
      '320 px', (tester) async {
    final backend = AttachmentBackend();
    await openVisit(tester, backend);

    await enter(tester, '6,4');
    expect(backend.tripPosts.single.path, '/visits/v1/shopping-trips');
    expect(backend.tripPosts.single.data, {
      'distanceKm': 6.4,
      'companyCar': false,
    });
    expect(find.text('6,4 km · privates Auto'), findsOneWidget);

    await enter(tester, '3.1', companyCar: true);
    expect(backend.tripPosts.last.data, {
      'distanceKm': 3.1,
      'companyCar': true,
    });
    expect(find.text('6,4 km · privates Auto'), findsOneWidget);
    expect(find.text('3,1 km · Dienstwagen'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  // Story: einkaufsfahrten: Ungültige Kilometer
  testWidgets('invalid kilometres are named at the field and not sent', (
    tester,
  ) async {
    final backend = AttachmentBackend();
    await openVisit(tester, backend);

    for (final km in ['0', '-3', '301', '', 'abc']) {
      await enter(tester, km);
      expect(find.text(shoppingKmMessage), findsOneWidget, reason: '"$km"');
      await tester.tap(find.text('Abbrechen'));
      await tester.pumpAndSettle();
    }
    expect(backend.tripPosts, isEmpty);
    expect(appState.queue, isEmpty);
  });

  // Story: einkaufsfahrten: Einkaufsfahrt ohne Netz
  testWidgets('a trip entered offline waits and is stored once although it is '
      'sent twice', (tester) async {
    final backend = AttachmentBackend();
    await openVisit(tester, backend);
    backend.up = false;
    await enter(tester, '6,4');

    expect(find.text('6,4 km · privates Auto'), findsOneWidget);
    expect(find.text('Wartet auf Verbindung'), findsOneWidget);
    final queued = appState.queue.single;
    expect(queued.action, VisitAction.shoppingTrip);
    expect(
      queued.payload.keys,
      isNot(anyOf(contains('lat'), contains('lng'))),
      reason: 'no position is captured',
    );

    backend
      ..up = true
      ..loseAnswers = true;
    await tester.runAsync(appState.syncNow);
    expect(appState.pendingSync, 1, reason: 'the answer got lost');
    backend.loseAnswers = false;
    await tester.runAsync(appState.syncNow);
    await tester.pumpAndSettle();

    expect(backend.tripPosts, hasLength(2));
    expect(backend.trips.keys, [queued.key]);
    expect(appState.pendingSync, 0);
    expect(find.text('6,4 km · privates Auto'), findsOneWidget);
    expect(find.text('Wartet auf Verbindung'), findsNothing);
  });

  test('a queued trip survives a restart', () async {
    final backend = AttachmentBackend();
    final first = await signedIn(backend);
    backend.up = false;
    await first.addShoppingTrip('v1', km: 6.4, companyCar: false);
    final key = first.queue.single.key;
    backend.up = true;
    final restarted = await signedIn(backend);
    await restarted.syncNow();
    expect(backend.trips.keys, [key]);
    expect(restarted.shoppingTripsOf('v1').single.pending, isFalse);
  });

  // Story: einkaufsfahrten: Einsatz schon geprüft
  test('a trip refused after the review names the reason', () async {
    final state = await signedIn(
      AttachmentBackend()..conflictReason = 'reviewed',
    );
    await expectLater(
      state.addShoppingTrip('v1', km: 5, companyCar: false),
      throwsA(
        isA<ApiError>().having(
          (e) => e.message,
          'message',
          'Der Einsatz ist bereits geprüft.',
        ),
      ),
    );
    expect(state.shoppingTripsOf('v1'), isEmpty);
  });

  testWidgets('a visit that has not started takes no trip', (tester) async {
    await openVisit(tester, AttachmentBackend()..status = 'planned');
    expect(find.text('Einkaufsfahrten'), findsOneWidget);
    expect(find.text('Einkaufsfahrt eintragen'), findsNothing);
  });
}
