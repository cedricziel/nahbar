import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/chat.dart';
import 'support/chat_backend.dart';

void main() {
  setUpAll(initChatTests);

  late AppState original;
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    original = appState;
  });
  tearDown(() => appState = original);

  late ChatBackend backend;

  Future<GoRouter> open(
    WidgetTester tester,
    String location, {
    double width = 1280,
    Brightness brightness = Brightness.light,
    String role = 'office',
  }) async {
    backend = ChatBackend(role: role);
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

  Future<void> leave(WidgetTester tester) async {
    await tester.pumpWidget(const SizedBox());
    // Closing a room asks for the list once more.
    await tester.pumpAndSettle();
    appState.dispose();
  }

  String at(GoRouter router) =>
      router.routerDelegate.currentConfiguration.uri.path;

  Future<void> tap(WidgetTester tester, Finder finder) async {
    await tester.tap(finder);
    await tester.pumpAndSettle();
  }

  final actions = find.byTooltip('Aktionen zum Raum');

  for (final width in chatWidths) {
    for (final brightness in Brightness.values) {
      testWidgets('new room and members at $width, ${brightness.name}', (
        tester,
      ) async {
        final router = await open(
          tester,
          '/chat/f',
          width: width,
          brightness: brightness,
        );

        await tap(tester, find.text('4 Personen'));
        expect(find.text('Jonas Falk'), findsOneWidget);
        expect(find.text('Inaktiv'), findsOneWidget);
        expect(tester.takeException(), isNull);
        await tap(tester, find.byTooltip('Jonas Falk entfernen'));
        expect(backend.sent['PATCH /chat/rooms/f'], {
          'userIds': ['u'],
        });
        await tap(tester, find.text('Schließen'));

        router.go('/chat');
        await tester.pumpAndSettle();
        await tap(tester, find.text('Neuer Raum'));
        await tester.enterText(
          find.widgetWithText(TextField, 'Name'),
          'Spätdienst',
        );
        await tester.pumpAndSettle();
        await tap(tester, find.text('Alle Mitarbeitenden'));
        expect(tester.takeException(), isNull);
        await tap(tester, find.text('Raum anlegen'));
        expect(backend.sent['POST /chat/rooms'], containsPair('kind', 'alle'));
        expect(at(router), '/chat/n');
        await leave(tester);
      });
    }
  }

  testWidgets('a manager mutes, changes and archives a room', (tester) async {
    await open(tester, '/chat/f');

    await tap(tester, actions);
    await tap(tester, find.text('Stummschalten'));
    expect(backend.sent, contains('PUT /chat/rooms/f/mute'));

    await tap(tester, actions);
    await tap(tester, find.text('Raum ändern'));
    await tap(tester, find.text('Speichern'));
    expect(
      backend.sent['PATCH /chat/rooms/f'],
      containsPair('userIds', ['u', 'i']),
    );

    await tap(tester, actions);
    await tap(tester, find.text('Archivieren'));
    expect(backend.sent, isNot(contains('POST /chat/rooms/f/archive')));
    await tap(tester, find.widgetWithText(FilledButton, 'Archivieren'));
    expect(backend.sent, contains('POST /chat/rooms/f/archive'));
    await leave(tester);
  });

  testWidgets('the general room cannot be archived', (tester) async {
    await open(tester, '/chat/a');
    await tap(tester, actions);

    expect(find.text('Raum ändern'), findsOneWidget);
    expect(find.text('Archivieren'), findsNothing);
    await leave(tester);
  });

  testWidgets('without the right a room can only be muted', (tester) async {
    await open(tester, '/chat/f', role: 'field');

    expect(find.text('Neuer Raum'), findsNothing);
    expect(find.textContaining('übernehmen'), findsNothing);
    await tap(tester, actions);
    expect(find.text('Stummschalten'), findsOneWidget);
    expect(find.text('Raum ändern'), findsNothing);
    expect(find.text('Archivieren'), findsNothing);
    await leave(tester);
  });

  testWidgets('a room nobody manages is taken over after asking', (
    tester,
  ) async {
    final router = await open(tester, '/chat');

    await tap(tester, find.text('„Nachtdienst“ übernehmen'));
    expect(backend.sent, isNot(contains('POST /chat/rooms/x/takeover')));
    await tap(tester, find.widgetWithText(FilledButton, 'Übernehmen'));
    expect(backend.sent, contains('POST /chat/rooms/x/takeover'));
    expect(at(router), '/chat/x');
    await leave(tester);
  });
  testWidgets('an edited room is not created under the earlier key', (
    tester,
  ) async {
    await open(tester, '/chat/f');
    await tap(tester, find.text('Neuer Raum'));
    final name = find.widgetWithText(TextField, 'Name');
    await tester.enterText(name, 'Spätdienst');
    await tester.pumpAndSettle();
    await tap(tester, find.text('Alle Mitarbeitenden'));

    backend.refuseCreate = true;
    await tap(tester, find.text('Raum anlegen'));
    await tap(tester, find.text('Raum anlegen'));
    await tester.enterText(name, 'Nachtdienst neu');
    await tester.pumpAndSettle();
    await tap(tester, find.text('Raum anlegen'));

    final [first, again, edited] = backend.keys;
    expect(again, first);
    expect(edited, isNot(first));
    await leave(tester);
  });
}
