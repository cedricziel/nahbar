import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/session_lock.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/attachment_backend.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  late AttachmentBackend backend;
  late AppState state;
  var expired = 0;

  Future<void> openApp(WidgetTester tester, {bool loggedIn = true}) async {
    backend = AttachmentBackend();
    expired = 0;
    if (loggedIn) {
      state = (await tester.runAsync(() => signedIn(backend)))!;
    } else {
      state = AppState()..openDemo();
      addTearDown(state.dispose);
    }
    await tester.pumpWidget(
      MaterialApp(
        home: SessionLockScope(
          state: state,
          limit: const Duration(minutes: 15),
          onExpired: () => expired++,
          child: const Scaffold(body: Center(child: Text('Daten'))),
        ),
      ),
    );
  }

  // Story: feldapp: Sitzung abgelaufen
  testWidgets('inactivity signs the user out and says why', (tester) async {
    await openApp(tester);
    expect(state.visits.map((v) => v.clientName), contains('Anna Müller'));

    await tester.pump(const Duration(minutes: 14, seconds: 59));
    expect(state.connected, isTrue);

    await tester.pump(const Duration(seconds: 2));
    expect(state.connected, isFalse);
    expect(state.error, contains('15 Minuten'));
    expect(
      state.visits.map((v) => v.clientName),
      isNot(contains('Anna Müller')),
      reason: 'client data leaves the memory',
    );
    expect(expired, 1);
  });

  testWidgets('a lock clears the palette recents like a sign-out', (
    tester,
  ) async {
    SharedPreferences.setMockInitialValues({
      'nahbar.palette.recents.u1': ['/clients'],
    });
    await openApp(tester);

    await tester.pump(const Duration(minutes: 16));
    final prefs = (await tester.runAsync(SharedPreferences.getInstance))!;

    expect(
      prefs.getKeys().where((k) => k.startsWith('nahbar.palette')),
      isEmpty,
    );
  });

  testWidgets('touching the screen restarts the countdown', (tester) async {
    await openApp(tester);

    await tester.pump(const Duration(minutes: 10));
    await tester.tap(find.text('Daten'));
    await tester.pump(const Duration(minutes: 10));
    expect(state.connected, isTrue, reason: '10 min after the last touch');

    await tester.sendKeyEvent(LogicalKeyboardKey.keyA);
    await tester.pump(const Duration(minutes: 14));
    expect(state.connected, isTrue, reason: 'typing counts as activity too');

    await tester.pump(const Duration(minutes: 2));
    expect(state.connected, isFalse);
  });

  testWidgets('nothing is locked while nobody is signed in', (tester) async {
    await openApp(tester, loggedIn: false);

    await tester.pump(const Duration(hours: 1));

    expect(expired, 0);
    expect(state.error, isNull);
  });

  testWidgets('captures not yet sent survive the lock', (tester) async {
    await openApp(tester);
    backend.up = false;
    await tester.runAsync(
      () => state.attachFile(
        'v1',
        kind: AttachmentKind.photo,
        filename: 'foto.jpg',
        bytes: Uint8List.fromList([1, 2, 3]),
      ),
    );
    expect(state.pendingSync, 1);

    await tester.pump(const Duration(minutes: 16));
    expect(state.connected, isFalse);

    backend.up = true;
    final again = (await tester.runAsync(() => signedIn(backend)))!;
    expect(
      backend.uploads,
      hasLength(1),
      reason: 'sent after signing in again',
    );
    expect(again.pendingSync, 0);
  });
}
