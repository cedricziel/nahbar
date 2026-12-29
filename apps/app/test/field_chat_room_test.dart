import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/chat_conversation_view.dart';
import 'package:nahbar/chat_members.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/screens/field_chat.dart';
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
    double keyboard = 0,
    String role = 'field',
  }) async {
    backend = FieldChatBackend(role: role)
      ..messages['early'] = [chatMessageRow('m1', 'Wer hat Luft?')]
      ..messages['early/m1'] = [chatMessageRow('r1', 'Ich komme.')];
    appState = (await tester.runAsync(backend.signIn))!;
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    tester.view.viewInsets = FakeViewPadding(bottom: keyboard);
    // With the keyboard up the home indicator is covered.
    tester.view.padding = FakeViewPadding(
      top: 47,
      bottom: keyboard > 0 ? 0 : 34,
    );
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
    return router;
  }

  Future<void> leave(WidgetTester tester) async {
    await tester.pumpWidget(const SizedBox());
    // Closing the room asks for the list once more.
    await tester.pumpAndSettle();
    appState.openDemo();
  }

  String location(GoRouter router) =>
      router.routerDelegate.currentConfiguration.uri.path;

  Future<void> systemBack(WidgetTester tester) async {
    await tester.binding.handlePopRoute();
    await tester.pumpAndSettle();
  }

  testWidgets('a room opens from the list and back returns to it', (
    tester,
  ) async {
    final router = await open(tester, '/field/chat');

    await tester.tap(find.text('Frühdienst'));
    await tester.pumpAndSettle();
    expect(location(router), '/field/chat/early');
    expect(find.text('Wer hat Luft?', findRichText: true), findsOneWidget);
    expect(find.text('Profil'), findsNothing);

    await systemBack(tester);
    expect(location(router), '/field/chat');
    expect(find.text('Allgemein'), findsOneWidget);
    await leave(tester);
  });

  testWidgets('a linked thread has a way back to its room and the list', (
    tester,
  ) async {
    final router = await open(tester, '/field/chat/early/m1');
    expect(find.text('Ich komme.', findRichText: true), findsOneWidget);
    expect(find.text('in Frühdienst'), findsOneWidget);

    await systemBack(tester);
    expect(location(router), '/field/chat/early');
    await systemBack(tester);
    expect(location(router), '/field/chat');
    await leave(tester);
  });

  testWidgets('the page under a thread is its room', (tester) async {
    await open(tester, '/field/chat/early/m1');

    expect(
      [
        for (final page in tester.widgetList<FieldChatPage>(
          find.byType(FieldChatPage, skipOffstage: false),
        ))
          page.threadId,
      ],
      [null, 'm1'],
    );
    await leave(tester);
  });

  testWidgets('a room stays in the handset frame on a wide window', (
    tester,
  ) async {
    await open(tester, '/field/chat/early', size: const Size(1280, 900));

    final frame = find.byKey(const Key('field-preview-frame'));
    expect(
      find.descendant(of: frame, matching: find.byType(ChatConversationView)),
      findsOneWidget,
    );
    expect(tester.takeException(), isNull);
    await leave(tester);
  });

  testWidgets('a room shows its members and can be muted', (tester) async {
    await open(tester, '/field/chat/early');

    await tester.tap(find.text('2 Personen'));
    await tester.pumpAndSettle();
    expect(
      find.descendant(
        of: find.byType(ChatMemberList),
        matching: find.text('Aylin Demir'),
      ),
      findsOneWidget,
    );
    await tester.tapAt(const Offset(10, 10));
    await tester.pumpAndSettle();

    await tester.tap(find.byTooltip('Aktionen zum Raum'));
    await tester.pumpAndSettle();
    expect(find.text('Raum ändern'), findsNothing);
    backend.api.calls.clear();
    await tester.tap(find.text('Stummschalten'));
    await tester.pumpAndSettle();
    expect(backend.api.calls, contains(endsWith('/chat/rooms/early/mute')));
    await leave(tester);
  });

  testWidgets('a message is sent from the field', (tester) async {
    await open(tester, '/field/chat/early');

    await tester.enterText(find.byType(TextField), 'Bin unterwegs');
    await tester.pump();
    await tester.tap(find.byTooltip('Senden'));
    await tester.pumpAndSettle();

    expect(backend.messages['early']!.last['text'], 'Bin unterwegs');
    expect(find.byType(ChatConversationView), findsOneWidget);
    await leave(tester);
  });

  testWidgets('a room shows its members and can be muted', (tester) async {
    await open(tester, '/field/chat/early');

    await tester.tap(find.text('2 Personen'));
    await tester.pumpAndSettle();
    expect(
      find.descendant(
        of: find.byType(ChatMemberList),
        matching: find.text('Aylin Demir'),
      ),
      findsOneWidget,
    );
    await tester.tapAt(const Offset(10, 10));
    await tester.pumpAndSettle();

    await tester.tap(find.byTooltip('Aktionen zum Raum'));
    await tester.pumpAndSettle();
    expect(find.text('Raum ändern'), findsNothing);
    backend.api.calls.clear();
    await tester.tap(find.text('Stummschalten'));
    await tester.pumpAndSettle();
    expect(backend.api.calls, contains(endsWith('/chat/rooms/early/mute')));
    await leave(tester);
  });

  testWidgets('only a room manager is offered a new room', (tester) async {
    await open(tester, '/field/chat');
    expect(find.text('Neuer Raum'), findsNothing);
    await leave(tester);

    appState.dispose();
    await open(tester, '/field/chat', role: 'teamlead', textScale: 2);
    expect(find.text('Neuer Raum'), findsOneWidget);
    expect(tester.takeException(), isNull);
    await leave(tester);
  });

  test('a shared chat link leads a carer to the field app', () {
    final carer = Access.systemRole('betreuungskraft');
    expect(redirectFor(carer, '/chat'), '/field/chat');
    expect(redirectFor(carer, '/chat/early/m1'), '/field/chat/early/m1');
    final office = Access.systemRole('pdl');
    expect(redirectFor(office, '/chat/early'), isNull);
  });

  for (final size in const [Size(320, 640), Size(430, 932)]) {
    for (final brightness in Brightness.values) {
      testWidgets(
        'a room fits $size ${brightness.name}, large text, keyboard',
        (tester) async {
          await open(
            tester,
            '/field/chat/early',
            size: size,
            brightness: brightness,
            textScale: 2,
            keyboard: 280,
          );

          expect(tester.takeException(), isNull);
          expect(
            tester.getRect(find.byType(TextField)).bottom,
            lessThanOrEqualTo(size.height - 280),
          );
          expect(tester.getRect(find.byType(BackButton)).top, greaterThan(46));
          await leave(tester);
        },
      );
    }
  }
}
