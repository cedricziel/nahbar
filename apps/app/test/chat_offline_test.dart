import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/chat_store.dart';
import 'package:nahbar/chat_unsent.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/sign_out.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/chat.dart';
import 'support/chat_field_backend.dart';

void main() {
  late AppState original;
  late FieldChatBackend backend;
  setUpAll(initChatTests);
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    original = appState;
    backend = FieldChatBackend()
      ..messages['early'] = [chatMessageRow('m1', 'Wer hat Luft?')];
  });
  tearDown(() {
    appState.dispose();
    appState = original;
  });

  const waiting = 'Wartet – wird gesendet, sobald du online bist';

  Future<void> open(
    WidgetTester tester,
    String route, {
    Size size = const Size(390, 844),
    Brightness brightness = Brightness.light,
    double textScale = 1,
  }) async {
    appState = (await tester.runAsync(backend.signIn))!;
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = createRouter(route);
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(
        theme: buildNahbarTheme(brightness),
        routerConfig: router,
        builder: (context, child) => MediaQuery(
          data: MediaQuery.of(context)
              .copyWith(textScaler: TextScaler.linear(textScale)),
          child: child!,
        ),
      ),
    );
    await tester.pumpAndSettle();
  }

  Future<void> leave(WidgetTester tester) async {
    await tester.pumpWidget(const SizedBox());
    appState.openDemo();
  }

  Future<void> write(WidgetTester tester, String text) async {
    await tester.enterText(find.byType(TextField), text);
    await tester.pump();
    await tester.tap(find.byTooltip('Senden'));
    await tester.pumpAndSettle();
  }

  Finder shows(String text) => find.textContaining(text, findRichText: true);

  /// Everything the app keeps on the device.
  Future<String> device() async {
    final prefs = await SharedPreferences.getInstance();
    return [for (final key in prefs.getKeys()) '${prefs.get(key)}'].join();
  }

  Future<void> signIn(WidgetTester tester) async {
    await tester.runAsync(() async {
      await appState.connect('feld@matthias.de', 'demo1234');
      // The kept messages are read and sent beside the sign-in.
      await Future<void>.delayed(const Duration(milliseconds: 50));
    });
    await tester.pumpAndSettle();
  }

  // Story: chat: Nachricht im Funkloch
  testWidgets('a message written offline waits and is sent once', (
    tester,
  ) async {
    await open(tester, '/field/chat/early');
    backend.offline = true;
    await write(tester, 'Bin unterwegs');

    expect(find.text(waiting), findsOneWidget);
    expect(backend.sent, isEmpty);
    await tester.pump(chatPollInterval);
    await tester.pumpAndSettle();
    expect(shows('Keine Verbindung · Stand'), findsOneWidget);
    expect(shows('Wer hat Luft?'), findsOneWidget);

    backend.offline = false;
    await tester.pump(chatPollInterval);
    await tester.pumpAndSettle();
    await tester.pump(chatPollInterval);
    await tester.pumpAndSettle();

    expect(backend.sent, ['Bin unterwegs']);
    expect(find.text(waiting), findsNothing);
    expect(shows('Keine Verbindung'), findsNothing);
    await leave(tester);
  });

  // Story: chat: Sperre wegen Inaktivität
  testWidgets('a waiting message outlives the lock, the history does not', (
    tester,
  ) async {
    await open(tester, '/field/chat/early');
    backend.offline = true;
    await write(tester, 'Bin unterwegs');
    appState.expireSession('Abgemeldet');
    await tester.pumpAndSettle();
    expect(appState.chatStore, isNull);
    final stored = await device();
    expect(stored, contains('Bin unterwegs'));
    expect(stored, isNot(contains('Wer hat Luft?')));

    backend.offline = false;
    backend.userId = 'other';
    await signIn(tester);
    expect(backend.sent, isEmpty);
    expect(appState.chatStore!.unsentCount, 0);

    appState.expireSession('Abgemeldet');
    backend.userId = 'user';
    await signIn(tester);
    expect(backend.sent, ['Bin unterwegs']);
    await leave(tester);
  });

  for (final (name, status, reason) in [
    ('an archived room', 409, 'Der Raum ist archiviert.'),
    ('a withdrawn membership', 404, 'Du gehörst nicht mehr zu diesem Raum.'),
  ]) {
    // Story: chat: Raum inzwischen archiviert
    // Story: chat: Zugriff inzwischen entzogen
    testWidgets('$name leaves the message listed as not sent', (tester) async {
      await open(tester, '/field/chat/early');
      backend.offline = true;
      await write(tester, 'Bin unterwegs');
      appState.expireSession('Abgemeldet');
      backend
        ..offline = false
        ..refuse = status
        ..rooms.removeWhere((room) => status == 404 && room['id'] == 'early');
      await signIn(tester);
      await leave(tester);

      backend.mentions = 0;
      await open(tester, '/field');
      final handle = tester.ensureSemantics();
      await tester.pump();
      await tester.tap(find.bySemanticsLabel('Chat, Nachricht nicht gesendet'));
      await tester.pumpAndSettle();
      handle.dispose();
      final unsent = find.byType(ChatUnsentList);
      expect(unsent, findsOneWidget);
      for (final text in ['Frühdienst', 'Bin unterwegs', reason]) {
        expect(
          find.descendant(of: unsent, matching: shows(text)),
          findsOneWidget,
        );
      }

      await tester.tap(find.text('Verwerfen'));
      await tester.pumpAndSettle();
      expect(shows('Bin unterwegs'), findsNothing);
      await leave(tester);
    });
  }

  testWidgets('a manual sign-out warns and removes what waits', (tester) async {
    await open(tester, '/field/chat/early');
    backend.offline = true;
    await write(tester, 'Bin unterwegs');

    final context = tester.element(find.byType(TextField));
    signOutAndLeave(context).ignore();
    await tester.pumpAndSettle();
    expect(shows('Eine Nachricht wurde noch nicht gesendet'), findsOneWidget);
    await tester.tap(find.text('Abmelden und löschen'));
    await tester.pumpAndSettle();

    expect(await device(), isNot(contains('Bin unterwegs')));
  });

  for (final brightness in Brightness.values) {
    testWidgets('refused messages fit 320 px, ${brightness.name}, large text', (
      tester,
    ) async {
      backend.refuse = 409;
      await open(tester, '/field/chat/early');
      await write(tester, 'Ein längerer Text, der über die Zeile reicht');
      await leave(tester);
      await open(
        tester,
        '/field/chat',
        size: const Size(320, 640),
        brightness: brightness,
        textScale: 2,
      );
      expect(tester.takeException(), isNull);
      expect(find.byType(ChatUnsentList), findsOneWidget);
      await leave(tester);
    });
  }
}
