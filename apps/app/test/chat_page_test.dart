import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/chat_rooms.dart';
import 'package:nahbar/chat_timeline.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/chat.dart';
import 'support/chat_backend.dart';

void main() {
  setUpAll(() async {
    await initChatTests();
    await initializeDateFormatting('de_DE');
  });

  late AppState original;
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    original = appState;
  });
  tearDown(() => appState = original);

  Future<GoRouter> open(
    WidgetTester tester,
    String location, {
    double width = 1280,
    Brightness brightness = Brightness.light,
    String role = 'office',
    int messages = 1,
  }) async {
    final backend = ChatBackend(role: role, messages: messages);
    appState = (await tester.runAsync(backend.signIn))!;
    tester.view.physicalSize = Size(width, 800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = createRouter(location);
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(
        theme: buildNahbarTheme(brightness),
        routerConfig: router,
      ),
    );
    await tester.pumpAndSettle();
    return router;
  }

  /// Unmounts the pages, which ends the polling.
  Future<void> leave(WidgetTester tester) async {
    await tester.pumpWidget(const SizedBox());
    // Closing a room asks for the list once more.
    await tester.pumpAndSettle();
    appState.dispose();
  }

  String at(GoRouter router) =>
      router.routerDelegate.currentConfiguration.uri.path;

  Finder message(String text) => find.text(text, findRichText: true);

  for (final brightness in Brightness.values) {
    testWidgets('wide: rooms, room and replies, ${brightness.name}', (
      tester,
    ) async {
      final router = await open(tester, '/chat/a/m1', brightness: brightness);

      expect(find.text('Frühdienst'), findsOneWidget);
      expect(message('Winterreifen sind drauf.'), findsNWidgets(2));
      expect(message('Danke dir!'), findsOneWidget);
      expect(tester.takeException(), isNull);

      await tester.tap(find.byTooltip('Antworten schließen'));
      await tester.pumpAndSettle();
      expect(at(router), '/chat/a');
      expect(message('Danke dir!'), findsNothing);
      await leave(tester);
    });

    testWidgets('320 px: one at a time with a way back, ${brightness.name}', (
      tester,
    ) async {
      final router = await open(
        tester,
        '/chat',
        width: 320,
        brightness: brightness,
      );
      expect(message('Winterreifen sind drauf.'), findsNothing);

      await tester.tap(find.text('Allgemein'));
      await tester.pumpAndSettle();
      expect(at(router), '/chat/a');
      expect(find.text('Frühdienst'), findsNothing);
      expect(message('Winterreifen sind drauf.'), findsOneWidget);
      expect(tester.takeException(), isNull);

      router.go('/chat/a/m1');
      await tester.pumpAndSettle();
      expect(message('Danke dir!'), findsOneWidget);
      await tester.tap(find.byTooltip('Antworten schließen'));
      await tester.pumpAndSettle();
      await tester.tap(find.byTooltip('Zurück zu den Räumen'));
      await tester.pumpAndSettle();
      expect(at(router), '/chat');
      expect(tester.takeException(), isNull);
      await leave(tester);
    });
  }

  // Story: navigation-gruppen: Chat in der Navigation
  testWidgets('the menu carries the number of mentions under Übersicht', (
    tester,
  ) async {
    await open(tester, '/dashboard');

    final chat = find.byKey(const ValueKey('nav:/chat'));
    expect(find.descendant(of: chat, matching: find.text('1')), findsOneWidget);
    final overview = find.byKey(const ValueKey('nav:/dashboard'));
    final customers = find.byKey(const ValueKey('nav:/clients'));
    expect(
      tester.getTopLeft(chat).dy,
      allOf(
        greaterThan(tester.getTopLeft(overview).dy),
        lessThan(tester.getTopLeft(customers).dy),
      ),
    );
    await leave(tester);
  });

  testWidgets('a session without the right has no chat', (tester) async {
    final router = await open(tester, '/chat', role: 'kunde');

    expect(at(router), isNot('/chat'));
    await leave(tester);
  });

  testWidgets('a linked visit the app has not loaded does not open', (
    tester,
  ) async {
    final router = await open(tester, '/chat/a');

    await tester.tap(find.text('Erika Muster'));
    await tester.pumpAndSettle();

    expect(tester.takeException(), isNull);
    expect(at(router), '/chat/a');
    expect(
      find.text('Diesen Einsatz findest du im Einsatzplan.'),
      findsOneWidget,
    );
    await leave(tester);
  });

  testWidgets('a link without a session leads through the login to its page', (
    tester,
  ) async {
    appState = ChatBackend().api.state();
    tester.view.physicalSize = const Size(1280, 800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = createRouter('/chat/a/m1');
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
    expect(at(router), '/login');

    await tester.enterText(find.byType(TextField).at(0), 'p@x.de');
    await tester.enterText(find.byType(TextField).at(1), 'pw');
    await tester.tap(find.widgetWithText(FilledButton, 'Anmelden'));
    await tester.pumpAndSettle();

    expect(at(router), '/chat/a/m1');
    expect(message('Danke dir!'), findsOneWidget);
    await leave(tester);
  });

  test('only a chat page of this app is a place to go on to', () {
    expect(chatTarget('/chat'), '/chat');
    expect(chatTarget('/chat/a/m1'), '/chat/a/m1');
    expect(chatTarget('/field/chat/a'), '/field/chat/a');
    for (final other in [
      null,
      '/dashboard',
      '/chatter',
      '//evil.example/chat/a',
      'https://evil.example/chat/a',
      '/chat/../settings',
    ]) {
      expect(chatTarget(other), isNull, reason: '$other');
    }
  });

  testWidgets('closing the replies keeps the reading position', (tester) async {
    final router = await open(tester, '/chat/a', width: 800, messages: 60);
    await tester.drag(find.byType(ChatTimeline), const Offset(0, 600));
    await tester.pumpAndSettle();
    final shown = tester.widgetList<ChatMessage>(
      find.byType(ChatMessage).hitTestable(),
    );
    final read = message(shown.elementAt(shown.length ~/ 2).message.text);
    final top = tester.getTopLeft(read).dy;

    router.go('/chat/a/m1');
    await tester.pumpAndSettle();
    expect(read, findsNothing);
    await tester.tap(find.byTooltip('Antworten schließen'));
    await tester.pumpAndSettle();

    expect(tester.getTopLeft(read).dy, top);
    await leave(tester);
  });

  testWidgets('a narrow page shows what was last written in a room', (
    tester,
  ) async {
    await open(tester, '/chat', width: 390);
    expect(
      tester.widget<ChatRoomList>(find.byType(ChatRoomList)).style,
      ChatRoomListStyle.roomy,
    );
    await leave(tester);
  });
  testWidgets('switching the module off takes the menu entry away', (
    tester,
  ) async {
    await open(tester, '/dashboard');
    expect(find.byKey(const ValueKey('nav:/chat')), findsOneWidget);

    final user = appState.currentUser!;
    user.access = user.access.withModules(allModules.difference({'chat'}));
    // As switching a module in the settings does.
    // ignore: invalid_use_of_protected_member, invalid_use_of_visible_for_testing_member
    appState.notifyListeners();
    await tester.pumpAndSettle();

    expect(find.byKey(const ValueKey('nav:/chat')), findsNothing);
    await leave(tester);
  });
}
