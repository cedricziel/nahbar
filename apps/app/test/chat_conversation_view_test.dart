import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/chat_conversation_view.dart';
import 'package:nahbar/chat_store.dart';

import 'support/chat.dart';
import 'support/chat_fake.dart';

void main() {
  setUpAll(initChatTests);

  late FakeChatApi api;
  late ChatStore store;

  setUp(() {
    api = FakeChatApi()
      ..history('r', ['a', 'b'])
      ..roomList = const [
        ChatRoom(id: 'r', name: 'Frühdienst', membership: ChatMembership.all),
      ];
    var ids = 0;
    store = ChatStore(
      api,
      me: const ChatPerson(id: 'me', name: 'Petra'),
      newId: () => 'new${++ids}',
    );
  });

  Future<void> show(
    WidgetTester tester,
    Widget child, {
    double width = 1280,
    Brightness brightness = Brightness.light,
  }) async {
    await store.loadRooms();
    await pumpChat(tester, child, width: width, brightness: brightness);
    await tester.pumpAndSettle();
    addTearDown(store.dispose);
  }

  Widget view({
    String? threadId,
    bool canDelete = false,
    void Function(String)? onOpenReplies,
    void Function(String)? onThreadRoot,
  }) => ChatConversationView(
    key: ValueKey(('r', threadId)),
    store: store,
    roomId: 'r',
    threadId: threadId,
    canDelete: canDelete,
    onOpenReplies: onOpenReplies,
    onThreadRoot: onThreadRoot,
  );

  /// Unmounting closes the conversation and with it the polling.
  Future<void> leave(WidgetTester tester) =>
      tester.pumpWidget(const SizedBox());

  for (final width in chatWidths) {
    for (final brightness in Brightness.values) {
      testWidgets('shows and sends at $width px, ${brightness.name}', (
        tester,
      ) async {
        await show(tester, view(), width: width, brightness: brightness);
        expect(find.text('Hallo', findRichText: true), findsNWidgets(2));
        expect(find.text('Nachricht an Frühdienst'), findsOneWidget);

        await tester.enterText(find.byType(TextField), 'Bin da');
        await tester.pump();
        await tester.tap(find.byTooltip('Senden'));
        await tester.pumpAndSettle();

        expect(find.text('Bin da', findRichText: true), findsOneWidget);
        expect(api.sent.single.draft.text, 'Bin da');
        expect(tester.takeException(), isNull);
        await leave(tester);
      });
    }
  }

  testWidgets('what was typed is there again after leaving', (tester) async {
    await show(tester, view());
    await tester.enterText(find.byType(TextField), 'halb');
    await leave(tester);

    await pumpChat(tester, view());
    await tester.pumpAndSettle();

    expect(find.text('halb'), findsOneWidget);
    await leave(tester);
  });

  testWidgets('marks read what is seen, not under another page', (
    tester,
  ) async {
    await show(tester, view());
    expect(api.calls, contains('read r b'));

    final navigator = tester.state<NavigatorState>(find.byType(Navigator));
    navigator.push(MaterialPageRoute<void>(builder: (_) => const Scaffold()));
    await tester.pumpAndSettle();
    api.history('r', ['a', 'b', 'c']);
    api.calls.clear();
    await tester.pump(chatPollInterval * 2);
    expect(api.calls, isEmpty);

    navigator.pop();
    await tester.pumpAndSettle();
    expect(api.calls, contains('read r c'));
    await leave(tester);
  });

  testWidgets('a thread answers below its message', (tester) async {
    api.history('r', ['x'], threadId: 'a');
    await show(tester, view(threadId: 'a'));
    expect(find.text('1 Antwort'), findsOneWidget);

    await tester.enterText(find.byType(TextField), 'ja');
    await tester.pump();
    await tester.tap(find.byTooltip('Senden'));
    await tester.pumpAndSettle();

    expect(api.sent.single.threadId, 'a');
    await leave(tester);
  });

  testWidgets('a room the person is not in shows nothing of it', (
    tester,
  ) async {
    api.fail = const ApiError('x', status: 403);
    store = ChatStore(
      api,
      me: const ChatPerson(id: 'me', name: 'Petra'),
    );
    await pumpChat(tester, view());
    await tester.pumpAndSettle();

    expect(find.text('Nicht verfügbar'), findsOneWidget);
    expect(find.byType(TextField), findsNothing);
    await leave(tester);
  });

  testWidgets('a failed load can be tried again', (tester) async {
    await store.loadRooms();
    api.fail = offline;
    await pumpChat(tester, view());
    await tester.pumpAndSettle();
    expect(
      find.text('Nachrichten konnten nicht geladen werden.'),
      findsOneWidget,
    );

    api.fail = null;
    await tester.tap(find.text('Erneut versuchen'));
    await tester.pumpAndSettle();

    expect(find.text('Hallo', findRichText: true), findsNWidgets(2));
    await leave(tester);
    store.dispose();
  });

  testWidgets('deleting is offered only with the right', (tester) async {
    await show(tester, view(canDelete: true));
    await tester.longPress(find.text('Hallo', findRichText: true).first);
    await tester.pumpAndSettle();
    expect(find.text('Nachricht löschen'), findsOneWidget);
    await leave(tester);

    await pumpChat(tester, view());
    await tester.pumpAndSettle();
    await tester.longPress(find.text('Hallo', findRichText: true).first);
    await tester.pumpAndSettle();
    expect(find.text('Nachricht löschen'), findsNothing);
    await leave(tester);
  });

  testWidgets('an archived room takes neither messages nor reactions', (
    tester,
  ) async {
    api.roomList = const [
      ChatRoom(
        id: 'r',
        name: 'Alt',
        membership: ChatMembership.all,
        archived: true,
      ),
    ];
    await show(tester, view(onOpenReplies: (_) {}));

    expect(
      find.text('Dieser Raum ist archiviert. Der Verlauf bleibt lesbar.'),
      findsOneWidget,
    );
    await tester.longPress(find.text('Hallo', findRichText: true).first);
    await tester.pumpAndSettle();
    expect(find.text('👍'), findsNothing);
    expect(find.text('Antworten'), findsOneWidget);
    await leave(tester);
  });
  testWidgets('replies that do not fit stay unread until seen', (tester) async {
    api.history('r', ['x'], threadId: 'a');
    await show(tester, view(threadId: 'a'));
    expect(api.calls, contains('read r x'));
    final many = [for (var i = 0; i < 25; i++) 'y$i'];
    api.history('r', ['x', ...many], threadId: 'a');

    await tester.pump(chatPollInterval);
    await tester.pumpAndSettle();
    expect(api.calls, isNot(contains('read r y24')));

    await tester.tap(find.text('Neue Antworten'));
    await tester.pumpAndSettle();
    expect(api.calls, contains('read r y24'));
    await leave(tester);
  });
}
