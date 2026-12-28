import 'dart:io';
import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/device_files.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/sign_out.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/attachment_backend.dart';

final memo = Uint8List.fromList(List.filled(300, 7));

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(
    () => SharedPreferences.setMockInitialValues({
      'nahbar.offline.someone-else': '{"queue":[],"conflicts":[]}',
    }),
  );

  late Directory root;
  setUp(() async {
    root = await Directory.systemTemp.createTemp('nahbar-test');
    addTearDown(() async {
      if (await root.exists()) await root.delete(recursive: true);
    });
  });

  /// A field user with a voice memo that could not be sent yet and a
  /// downloaded file on the device.
  Future<(AttachmentBackend, AppState)> leftovers() async {
    final backend = AttachmentBackend();
    final state = await signedIn(backend, files: DeviceFiles(root: root));
    backend.up = false;
    await state.attachFile(
      'v1',
      kind: AttachmentKind.voice,
      filename: 'memo.m4a',
      bytes: memo,
    );
    final folder = await DeviceFiles(root: root).folder();
    await File('${folder.path}/foto.jpg').writeAsBytes(memo);
    return (backend, state);
  }

  // Story: feldapp: Abmeldung auf privatem Gerät
  test('signing out removes what the user left on the device', () async {
    final (backend, state) = await leftovers();
    final prefs = await SharedPreferences.getInstance();
    expect(prefs.getKeys().where((k) => k.contains('user-1')), hasLength(2));

    await state.signOut();

    expect(state.connected, isFalse);
    expect(await root.exists(), isFalse);
    await prefs.reload();
    // The device key belongs to the device, not to the user.
    expect(prefs.getKeys(), {'nahbar.offline.someone-else', 'nahbar.deviceId'});

    backend.up = true;
    final next = await signedIn(backend);
    expect(next.pendingSync, 0);
    expect(backend.uploads, isEmpty);
  });

  // Story: feldapp: Sitzung abgelaufen
  test(
    'an expired session removes the files but keeps unsent captures',
    () async {
      final (backend, state) = await leftovers();

      state.expireSession('Abgelaufen');
      await state.signOut();

      expect(await root.exists(), isFalse);
      backend.up = true;
      final next = await signedIn(backend);
      expect(next.pendingSync, 0);
      expect(backend.uploads, hasLength(1));
    },
  );

  group('sign-out button', () {
    late AppState state;

    Future<void> openApp(WidgetTester tester) async {
      state = (await tester.runAsync(() async => (await leftovers()).$2))!;
      final router = GoRouter(
        routes: [
          GoRoute(
            path: '/',
            builder: (context, _) => Scaffold(
              body: TextButton(
                onPressed: () => signOutAndLeave(context, state: state),
                child: const Text('Abmelden'),
              ),
            ),
          ),
          GoRoute(
            path: '/login',
            builder: (_, _) => const Scaffold(body: Text('Anmeldung')),
          ),
        ],
      );
      addTearDown(router.dispose);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.tap(find.text('Abmelden'));
      await tester.pumpAndSettle();
    }

    // Story: feldapp: Abmeldung mit nicht übertragenen Erfassungen
    testWidgets('warns before deleting unsent captures', (tester) async {
      await openApp(tester);

      expect(find.textContaining('Eine Erfassung wurde noch nicht'), findsOne);
      await tester.tap(find.text('Abbrechen'));
      await tester.pumpAndSettle();
      expect(state.connected, isTrue);
      expect(find.text('Anmeldung'), findsNothing);
    });

    testWidgets('signs out once confirmed', (tester) async {
      await openApp(tester);

      await tester.tap(find.text('Abmelden und löschen'));
      // Removing the files is real disk work outside the fake clock.
      for (var i = 0; i < 5; i++) {
        await tester.pump();
        await tester.runAsync(() => Future.delayed(Duration.zero));
      }
      await tester.pumpAndSettle();
      expect(state.connected, isFalse);
      expect(find.text('Anmeldung'), findsOne);
    });
  });
}
