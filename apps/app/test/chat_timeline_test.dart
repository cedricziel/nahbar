import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/chat_models.dart';
import 'package:nahbar/chat_timeline.dart';
import 'package:nahbar/widgets.dart';

import 'support/chat.dart';
import 'support/text_contrast.dart';

const _nicole = ChatPerson(id: 'nh', name: 'Nicole Hartmann');
const _thomas = ChatPerson(id: 'tk', name: 'Thomas Klein');

ChatMessageView _message(
  String id, {
  ChatPerson author = _nicole,
  int day = 14,
  int hour = 7,
  int minute = 0,
  ChatDeletion? deletion,
  ChatReplies? replies,
}) => ChatMessageView(
  id: id,
  author: author,
  at: DateTime(2026, 12, day, hour, minute),
  text: 'Nachricht $id',
  deletion: deletion,
  replies: replies,
);

final _history = <ChatEntry>[
  _message('a', day: 11, hour: 16),
  _message('b', minute: 12),
  _message('c', minute: 13),
  _message('d', minute: 30),
  ChatRoomNoteView(
    id: 'note',
    at: DateTime(2026, 12, 14, 7, 31),
    text: 'Nicole hat Aylin Demir hinzugefügt',
  ),
  _message('e', minute: 32),
  _message('f', author: _thomas, minute: 33),
  _message('g', author: _thomas, minute: 34),
];

/// Which messages show their author's name.
Map<String, bool> _continued(WidgetTester tester) => {
  for (final widget in tester.widgetList<ChatMessage>(find.byType(ChatMessage)))
    widget.message.id: widget.continued,
};

List<ChatEntry> _many(int count) => [
  for (var i = 0; i < count; i++)
    _message('$i', hour: 7 + i ~/ 60, minute: i % 60),
];

void main() {
  setUpAll(initChatTests);

  for (final width in chatWidths) {
    for (final brightness in Brightness.values) {
      testWidgets('keeps apart two notes of the same moment', (tester) async {
        final at = DateTime(2026, 12, 14, 7, 31);
        await pumpChat(
          tester,
          ChatTimeline(
            entries: [
              ChatRoomNoteView(id: 'n1', at: at, text: 'Aylin kam dazu'),
              ChatRoomNoteView(id: 'n2', at: at, text: 'Thomas kam dazu'),
            ],
          ),
        );
        expect(tester.takeException(), isNull);
        expect(find.textContaining('kam dazu'), findsNWidgets(2));
      });

      testWidgets('reads at ${width.toInt()} px in ${brightness.name} with '
          'large text', (tester) async {
        await pumpChat(
          tester,
          ChatTimeline(entries: _history, firstUnreadId: 'f'),
          width: width,
          brightness: brightness,
          textScale: 2,
        );
        expect(tester.takeException(), isNull);
        expect(
          lowContrastTexts(
            tester,
            page: Theme.of(tester.element(find.byType(ChatTimeline)))
                .scaffoldBackgroundColor,
          ),
          isEmpty,
        );
      });
    }
  }

  testWidgets('groups by author until a gap, a note or a new day', (
    tester,
  ) async {
    await pumpChat(tester, ChatTimeline(entries: _history), height: 1600);
    expect(_continued(tester), {
      'a': false,
      'b': false, // another day
      'c': true, // a minute later
      'd': false, // 17 minutes later
      'e': false, // after a note
      'f': false, // another author
      'g': true,
    });
    expect(find.text('Freitag, 11.12.2026'), findsOneWidget);
    expect(find.text('Montag, 14.12.2026'), findsOneWidget);
    expect(
      find.text('Nicole hat Aylin Demir hinzugefügt · 07:31'),
      findsOneWidget,
    );
    expect(
      tester.getTopLeft(find.text('Nachricht a')).dy,
      lessThan(tester.getTopLeft(find.text('Nachricht g')).dy),
    );
  });

  testWidgets('a deleted message keeps its author visible', (tester) async {
    await pumpChat(
      tester,
      ChatTimeline(
        entries: [
          _message('a'),
          _message(
            'b',
            minute: 1,
            deletion: ChatDeletion(
              by: 'Karin Vogel',
              at: DateTime(2026, 12, 14, 9),
            ),
          ),
          _message('c', minute: 2),
        ],
      ),
    );
    expect(_continued(tester), {'a': false, 'b': false, 'c': false});
  });

  testWidgets('marks where the new messages start', (tester) async {
    final semantics = tester.ensureSemantics();
    await pumpChat(
      tester,
      ChatTimeline(entries: _history, firstUnreadId: 'g'),
      height: 1600,
    );
    expect(find.text('Neu'), findsOneWidget);
    expect(find.bySemanticsLabel('Ab hier neu'), findsOneWidget);
    expect(_continued(tester)['g'], false);
    expect(
      tester.getTopLeft(find.text('Neu')).dy,
      greaterThan(tester.getTopLeft(find.text('Nachricht f')).dy),
    );
    semantics.dispose();
  });

  testWidgets('a divider spans the whole width', (tester) async {
    for (final (divider, last) in [
      (ChatDivider.day(DateTime(2026, 12, 14)), find.byType(Divider).last),
      (const ChatDivider.unread(), find.text('Neu')),
      (const ChatDivider.replies(3), find.byType(Divider)),
    ]) {
      await pumpChat(tester, divider, width: 600);
      expect(tester.getTopRight(last).dx, 600 - 12);
    }
  });

  testWidgets('opens at the newest message', (tester) async {
    await pumpChat(tester, ChatTimeline(entries: _many(80)));
    await tester.pumpAndSettle();
    expect(find.text('Nachricht 79').hitTestable(), findsOneWidget);
    expect(find.text('Nachricht 0'), findsNothing);
  });

  testWidgets('opens at the first unread message, however far up', (
    tester,
  ) async {
    await pumpChat(
      tester,
      ChatTimeline(entries: _many(80), firstUnreadId: '20'),
    );
    await tester.pumpAndSettle();
    expect(find.text('Neu').hitTestable(), findsOneWidget);
    expect(find.text('Nachricht 20').hitTestable(), findsOneWidget);
    expect(tester.getTopLeft(find.text('Neu')).dy, lessThan(100));
  });

  testWidgets('asks for older messages near the top, once', (tester) async {
    var asked = 0;
    final controller = ScrollController();
    addTearDown(controller.dispose);
    Widget timeline({bool loading = false}) => ChatTimeline(
      entries: _many(80),
      controller: controller,
      onLoadOlder: () => asked++,
      loadingOlder: loading,
    );
    await pumpChat(tester, timeline());
    await tester.pumpAndSettle();
    expect(asked, 0);

    controller.jumpTo(controller.position.maxScrollExtent);
    await tester.pumpAndSettle();
    controller.jumpTo(controller.position.maxScrollExtent - 1);
    await tester.pumpAndSettle();
    expect(asked, 1);

    await pumpChat(tester, timeline(loading: true));
    await tester.pump();
    expect(find.byType(LoadingState), findsOneWidget);
  });

  testWidgets('a thread shows the message, its replies and no way deeper', (
    tester,
  ) async {
    await pumpChat(
      tester,
      ChatTimeline.thread(
        root: _message(
          'root',
          replies: ChatReplies(count: 2, lastAt: DateTime(2026, 12, 14, 8)),
        ),
        replies: [
          _message('r1', author: _thomas, hour: 8),
          _message('r2', author: _thomas, hour: 8, minute: 1),
        ],
        actions: ChatActions(onOpenReplies: (_) {}, onCopyLink: (_) {}),
      ),
    );
    expect(find.text('2 Antworten'), findsOneWidget);
    expect(find.text('Nachricht r2'), findsOneWidget);
    expect(_continued(tester), {'root': false, 'r1': false, 'r2': true});
    expect(tester.getTopLeft(find.text('Nachricht root')).dy, lessThan(200));
    await tester.longPress(find.text('Nachricht r1'));
    await tester.pumpAndSettle();
    expect(find.text('Link kopieren'), findsOneWidget);
    expect(find.text('Antworten'), findsNothing);
  });

  testWidgets('shows the empty, loading and failed states', (tester) async {
    await pumpChat(tester, const ChatTimeline(entries: []));
    expect(find.byType(EmptyState), findsOneWidget);
    expect(find.text('Noch keine Nachrichten'), findsOneWidget);

    await pumpChat(tester, const ChatTimeline.loading());
    expect(find.byType(LoadingState), findsOneWidget);

    var retried = 0;
    await pumpChat(tester, ChatTimeline.failed(onRetry: () => retried++));
    await tester.tap(find.text('Erneut versuchen'));
    expect(retried, 1);
  });
}
