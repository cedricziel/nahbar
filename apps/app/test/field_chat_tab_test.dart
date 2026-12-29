import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/chat_rooms.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:nahbar/widgets.dart';

import 'support/chat.dart';
import 'support/chat_field_backend.dart';

void main() {
  late AppState original;
  setUpAll(initChatTests);
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    original = appState;
  });
  tearDown(() {
    appState.dispose();
    appState = original;
  });

  Future<GoRouter> open(
    WidgetTester tester,
    String route, {
    Size size = const Size(390, 844),
    Brightness brightness = Brightness.light,
    double textScale = 1,
    List<NavigatorObserver>? observers,
  }) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = createRouter(route, observers: observers);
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
    return router;
  }

  /// Ends the session's timers before the test ends.
  Future<void> leave(WidgetTester tester) async {
    await tester.pumpWidget(const SizedBox());
    // Closing a room asks for the list once more.
    await tester.pumpAndSettle();
    appState.openDemo();
  }

  String location(GoRouter router) =>
      router.routerDelegate.currentConfiguration.uri.path;

  testWidgets('chat is the third of four tabs and counts mentions', (
    tester,
  ) async {
    final backend = FieldChatBackend();
    appState = (await tester.runAsync(backend.signIn))!;
    final handle = tester.ensureSemantics();
    final router = await open(tester, '/field');

    final labels = ['Heute', 'Woche', 'Chat', 'Profil'];
    final centres = [
      for (final label in labels) tester.getCenter(find.text(label).last).dx,
    ];
    expect(centres, [...centres]..sort());
    expect(
      find.bySemanticsLabel(RegExp('Chat.*1 Erwähnung oder Antwort')),
      findsOneWidget,
    );

    await tester.tap(find.text('Chat'));
    await tester.pumpAndSettle();
    expect(location(router), '/field/chat');
    expect(find.byType(ChatRoomList), findsOneWidget);
    expect(find.text('Allgemein'), findsOneWidget);
    expect(find.text('Frühdienst'), findsOneWidget);
    await leave(tester);
    handle.dispose();
  });

  testWidgets('the avatar shows the signed-in person', (tester) async {
    final backend = FieldChatBackend();
    appState = (await tester.runAsync(backend.signIn))!;
    appState.userName = 'Anna Müller';
    final router = await open(tester, '/field');
    Finder avatar() => find.byWidgetPredicate(
      (widget) => widget is Avatar && widget.initials == 'AM',
    );

    expect(avatar(), findsOneWidget);
    router.go('/field/profile');
    await tester.pumpAndSettle();
    expect(avatar(), findsNWidgets(2));
    await leave(tester);
  });

  testWidgets('screen changes inside the field tabs are observed', (
    tester,
  ) async {
    final backend = FieldChatBackend();
    appState = (await tester.runAsync(backend.signIn))!;
    final seen = _Screens();
    final router = await open(tester, '/field', observers: [seen]);

    await tester.tap(find.text('Chat'));
    await tester.pumpAndSettle();
    router.go('/field/chat/early');
    await tester.pumpAndSettle();

    expect(seen.names, containsAllInOrder(['/field/chat', ':room']));
    await leave(tester);
  });

  testWidgets('counters are still asked for after switching tabs', (
    tester,
  ) async {
    final backend = FieldChatBackend();
    appState = (await tester.runAsync(backend.signIn))!;
    await open(tester, '/field');

    await tester.tap(find.text('Woche'));
    await tester.pumpAndSettle();
    backend.api.calls.clear();
    await tester.pump(const Duration(seconds: 61));

    expect(backend.api.calls, contains(endsWith('/chat/counters')));
    await leave(tester);
  });

  testWidgets('a session without chat has three tabs and no chat tab', (
    tester,
  ) async {
    appState.openDemo();
    appState = AppState()..openDemo();
    final router = await open(tester, '/field');

    expect(location(router), '/field');
    expect(find.text('Chat'), findsNothing);
    expect(find.text('Profil'), findsOneWidget);
  });

  for (final size in const [Size(320, 640), Size(430, 932)]) {
    for (final brightness in Brightness.values) {
      testWidgets('rooms fit $size ${brightness.name} with large text', (
        tester,
      ) async {
        final backend = FieldChatBackend();
        appState = (await tester.runAsync(backend.signIn))!;
        await open(
          tester,
          '/field/chat',
          size: size,
          brightness: brightness,
          textScale: 2,
        );

        expect(tester.takeException(), isNull);
        expect(find.byType(ChatRoomList), findsOneWidget);
        await leave(tester);
      });
    }
  }
}

class _Screens extends NavigatorObserver {
  final names = <String?>[];

  @override
  void didPush(Route<dynamic> route, Route<dynamic>? previousRoute) =>
      names.add(route.settings.name);

  @override
  void didReplace({Route<dynamic>? newRoute, Route<dynamic>? oldRoute}) =>
      names.add(newRoute?.settings.name);
}
