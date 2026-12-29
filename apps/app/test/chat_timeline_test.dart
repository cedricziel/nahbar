import 'dart:math';

import 'package:flutter/gestures.dart';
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
  ChatDelivery delivery = ChatDelivery.sent,
}) => ChatMessageView(
  id: id,
  author: author,
  at: DateTime(2026, 12, day, hour, minute),
  text: 'Nachricht $id',
  deletion: deletion,
  replies: replies,
  delivery: delivery,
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

List<ChatEntry> _many(int count, {int from = 0}) => [
  for (var i = from; i < count; i++)
    _message('$i', hour: 7 + i ~/ 60, minute: i % 60),
];

Future<void> _toOldest(WidgetTester tester) async {
  await tester.drag(find.byType(ChatTimeline), const Offset(0, 9000));
  await tester.pumpAndSettle();
}

double _top(WidgetTester tester, String text) =>
    tester.getTopLeft(find.text(text)).dy;

/// The texts of the messages in view, from the top down.
List<String> _inView(WidgetTester tester) {
  final texts = [
    for (final widget in tester.widgetList<ChatMessage>(
      find.byType(ChatMessage).hitTestable(),
    ))
      widget.message.text,
  ];
  return texts..sort((a, b) => _top(tester, a).compareTo(_top(tester, b)));
}

/// Shows [before], scrolls [up] pixels, shows [after] and expects what was in
/// view to stand where it stood.
Future<void> _expectHeld(
  WidgetTester tester,
  List<ChatEntry> before,
  List<ChatEntry> after, {
  double up = 1500,
}) async {
  await pumpChat(tester, ChatTimeline(entries: before));
  await tester.drag(find.byType(ChatTimeline), Offset(0, up));
  await tester.pumpAndSettle();
  final read = _inView(tester)[1];
  final top = _top(tester, read);

  await pumpChat(tester, ChatTimeline(entries: after));
  await tester.pumpAndSettle();
  expect(_top(tester, read), top);
}

/// A room of [total] messages whose timeline gets [page] more on each ask.
class _Pages extends StatefulWidget {
  const _Pages({required this.total, required this.page, required this.asks});

  final int total;
  final int page;

  /// Gets the oldest loaded message of every ask.
  final List<int> asks;

  @override
  State<_Pages> createState() => _PagesState();
}

class _PagesState extends State<_Pages> {
  late var _from = widget.total - widget.page;

  @override
  Widget build(BuildContext context) => ChatTimeline(
    entries: _many(widget.total, from: _from),
    onLoadOlder: _from == 0
        ? null
        : () {
            widget.asks.add(_from);
            setState(() => _from = max(0, _from - widget.page));
          },
  );
}

void main() {
  setUpAll(initChatTests);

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

  for (final width in chatWidths) {
    for (final brightness in Brightness.values) {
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
    Widget timeline({bool loading = false}) => ChatTimeline(
      entries: _many(80),
      onLoadOlder: () => asked++,
      loadingOlder: loading,
    );
    await pumpChat(tester, timeline());
    await tester.pumpAndSettle();
    expect(asked, 0);

    await _toOldest(tester);
    await tester.drag(find.byType(ChatTimeline), const Offset(0, -20));
    await _toOldest(tester);
    expect(asked, 1);

    await pumpChat(tester, timeline(loading: true));
    await tester.pump();
    expect(find.byType(LoadingState, skipOffstage: false), findsOneWidget);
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

  testWidgets('a day that appears twice keeps the list whole', (tester) async {
    // A message waiting since before midnight, below ones loaded after it.
    final entries = <ChatEntry>[
      _message('a', hour: 0, minute: 5),
      _message('w', day: 13, hour: 23, minute: 50),
      _message('b', hour: 0, minute: 10),
    ];
    await pumpChat(tester, ChatTimeline(entries: entries));
    await pumpChat(
      tester,
      ChatTimeline(entries: [...entries, _message('c', hour: 0, minute: 11)]),
    );
    expect(tester.takeException(), isNull);
    expect(find.text('Montag, 14.12.2026'), findsNWidgets(2));
    expect(find.text('Nachricht c'), findsOneWidget);
  });

  testWidgets('a rejected message keeps its own name and time', (tester) async {
    await pumpChat(
      tester,
      ChatTimeline(
        entries: [
          _message('a'),
          _message('b', minute: 1, delivery: ChatDelivery.rejected),
        ],
      ),
    );
    expect(_continued(tester), {'a': false, 'b': false});
  });

  testWidgets('an earlier time far off does not count as close', (
    tester,
  ) async {
    await pumpChat(
      tester,
      ChatTimeline(
        entries: [
          _message('a', minute: 40),
          _message('b', minute: 10, delivery: ChatDelivery.waiting),
          _message('c', minute: 8, delivery: ChatDelivery.waiting),
        ],
      ),
    );
    expect(_continued(tester), {'a': false, 'b': false, 'c': true});
  });

  testWidgets('new messages do not move what is read further up', (
    tester,
  ) async {
    await pumpChat(tester, ChatTimeline(entries: _many(80)));
    await tester.drag(find.byType(ChatTimeline), const Offset(0, 1500));
    await tester.pumpAndSettle();
    final read = tester
        .widgetList<ChatMessage>(find.byType(ChatMessage).hitTestable())
        .first
        .message
        .text;
    final before = _top(tester, read);

    await pumpChat(tester, ChatTimeline(entries: _many(83)));
    await tester.pumpAndSettle();
    expect(_top(tester, read), before);
    await pumpChat(tester, ChatTimeline(entries: _many(86)));
    await tester.pumpAndSettle();
    expect(_top(tester, read), before);

    // Scrolling down leads through what arrived. The list learns how long that
    // is as it gets there.
    for (var i = 0; i < 2; i++) {
      await tester.drag(find.byType(ChatTimeline), const Offset(0, -3000));
      await tester.pumpAndSettle();
    }
    expect(find.text('Nachricht 85').hitTestable(), findsOneWidget);
    await pumpChat(tester, ChatTimeline(entries: _many(88)));
    await tester.pumpAndSettle();
    expect(find.text('Nachricht 87').hitTestable(), findsOneWidget);
  });

  testWidgets('follows new messages at the newest one', (tester) async {
    await pumpChat(tester, ChatTimeline(entries: _many(80)));
    await tester.pumpAndSettle();
    await pumpChat(tester, ChatTimeline(entries: _many(83)));
    await tester.pumpAndSettle();
    expect(find.text('Nachricht 82').hitTestable(), findsOneWidget);
  });

  testWidgets('opens at „Neu“ once its older page arrives', (tester) async {
    var from = 40;
    var asked = 0;
    late StateSetter rebuild;
    await pumpChat(
      tester,
      StatefulBuilder(
        builder: (context, setState) {
          rebuild = setState;
          return ChatTimeline(
            entries: _many(80, from: from),
            firstUnreadId: '20',
            onLoadOlder: from == 0 ? null : () => asked++,
          );
        },
      ),
    );
    await tester.pumpAndSettle();
    expect(asked, 1);
    expect(find.text('Nachricht 79').hitTestable(), findsOneWidget);

    rebuild(() => from = 0);
    await tester.pumpAndSettle();
    expect(find.text('Neu').hitTestable(), findsOneWidget);
    expect(_top(tester, 'Neu'), lessThan(100));
  });

  testWidgets('leaves a reader who has scrolled where they are', (
    tester,
  ) async {
    var from = 40;
    late StateSetter rebuild;
    await pumpChat(
      tester,
      StatefulBuilder(
        builder: (context, setState) {
          rebuild = setState;
          return ChatTimeline(
            entries: _many(80, from: from),
            firstUnreadId: '20',
            onLoadOlder: from == 0 ? null : () {},
          );
        },
      ),
    );
    await tester.pumpAndSettle();
    await tester.drag(find.byType(ChatTimeline), const Offset(0, 300));
    await tester.pumpAndSettle();
    rebuild(() => from = 0);
    await tester.pumpAndSettle();
    expect(find.text('Neu'), findsNothing);
  });

  testWidgets('„Neu“ can stand before a room note', (tester) async {
    final entries = <ChatEntry>[
      ..._many(40),
      ChatRoomNoteView(
        id: 'joined',
        at: DateTime(2026, 12, 14, 8),
        text: 'Aylin kam dazu',
      ),
      ..._many(80, from: 40),
    ];
    await pumpChat(
      tester,
      ChatTimeline(entries: entries, firstUnreadId: 'joined'),
    );
    await tester.pumpAndSettle();
    expect(find.text('Neu').hitTestable(), findsOneWidget);
    expect(find.textContaining('kam dazu').hitTestable(), findsOneWidget);
    expect(_top(tester, 'Neu'), lessThan(100));
  });

  testWidgets('a long thread opens at its message', (tester) async {
    await pumpChat(
      tester,
      ChatTimeline.thread(
        root: _message('root'),
        replies: [
          for (var i = 0; i < 60; i++)
            _message('r$i', author: _thomas, hour: 8, minute: i),
        ],
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Nachricht root').hitTestable(), findsOneWidget);
    expect(find.text('60 Antworten'), findsOneWidget);
    expect(find.text('Nachricht r59'), findsNothing);
  });

  for (final forgets in [false, true]) {
    testWidgets('a failed older page waits for a retry'
        '${forgets ? ' even when not reported' : ''}', (tester) async {
      var asked = 0;
      var loading = false;
      var failed = false;
      late StateSetter rebuild;
      await pumpChat(
        tester,
        StatefulBuilder(
          builder: (context, setState) {
            rebuild = setState;
            return ChatTimeline(
              entries: _many(80),
              loadingOlder: loading,
              olderFailed: failed,
              onLoadOlder: () {
                asked++;
                setState(() {
                  loading = true;
                  failed = false;
                });
              },
            );
          },
        ),
      );
      await tester.pumpAndSettle();
      await tester.drag(find.byType(ChatTimeline), const Offset(0, 9000));
      await tester.pump();
      await tester.pump();
      rebuild(() {
        loading = false;
        failed = !forgets;
      });
      for (var i = 0; i < 10; i++) {
        await tester.pump(const Duration(milliseconds: 100));
      }
      expect(asked, 1);
      if (forgets) return;

      await _toOldest(tester);
      await tester.tap(find.text('Erneut versuchen'));
      await tester.pump();
      expect(asked, 2);
    });
  }

  testWidgets('the controller brings the newest message back', (tester) async {
    final controller = ChatTimelineController();
    addTearDown(controller.dispose);
    Widget timeline(int count) =>
        ChatTimeline(entries: _many(count), controller: controller);
    await pumpChat(tester, timeline(80));
    await tester.drag(find.byType(ChatTimeline), const Offset(0, 1500));
    await tester.pumpAndSettle();
    await pumpChat(tester, timeline(81));
    controller.showNewest();
    await tester.pumpAndSettle();
    expect(find.text('Nachricht 80').hitTestable(), findsOneWidget);
    await pumpChat(tester, timeline(82));
    await tester.pumpAndSettle();
    expect(find.text('Nachricht 81').hitTestable(), findsOneWidget);
  });

  testWidgets('a thread offers its older replies and follows new ones', (
    tester,
  ) async {
    var asked = 0;
    final controller = ChatTimelineController();
    addTearDown(controller.dispose);
    Widget thread({
      int replies = 40,
      bool loading = false,
      bool failed = false,
    }) => ChatTimeline.thread(
      root: _message(
        'root',
        replies: ChatReplies(count: 90, lastAt: DateTime(2026, 12, 14, 9)),
      ),
      replies: [
        for (var i = 0; i < replies; i++)
          _message('r$i', author: _thomas, hour: 8, minute: i),
      ],
      controller: controller,
      onLoadOlder: () => asked++,
      loadingOlder: loading,
      olderFailed: failed,
    );
    await pumpChat(tester, thread());
    expect(find.text('90 Antworten'), findsOneWidget);
    await tester.tap(find.text('Ältere Antworten laden'));
    expect(asked, 1);

    await pumpChat(tester, thread(loading: true));
    await tester.pump();
    expect(find.byType(LoadingState), findsOneWidget);

    await pumpChat(tester, thread(failed: true));
    await tester.tap(find.text('Erneut versuchen'));
    expect(asked, 2);

    controller.showNewest();
    await tester.pumpAndSettle();
    expect(find.text('Nachricht r39').hitTestable(), findsOneWidget);
    await pumpChat(tester, thread(replies: 41));
    await tester.pumpAndSettle();
    expect(find.text('Nachricht r40').hitTestable(), findsOneWidget);
  });

  testWidgets('a waiting message that changes its id does not move what is '
      'read', (tester) async {
    await _expectHeld(
      tester,
      [..._many(80), _message('w', hour: 9, delivery: ChatDelivery.waiting)],
      [..._many(80), _message('srv', hour: 9)],
    );
  });

  testWidgets('messages arriving above a rejected one do not move what is '
      'read', (tester) async {
    final rejected = _message('r', hour: 12, delivery: ChatDelivery.rejected);
    await _expectHeld(
      tester,
      [..._many(80), rejected],
      [..._many(83), rejected],
    );
  });

  testWidgets('a fling goes on as before when messages arrive', (tester) async {
    /// Where the fling ends: the first message in view and its place.
    Future<(String, double)> fling({required bool arrive}) async {
      final key = UniqueKey();
      await pumpChat(tester, ChatTimeline(key: key, entries: _many(80)));
      await tester.drag(find.byType(ChatTimeline), const Offset(0, 600));
      await tester.pumpAndSettle();
      await tester.fling(find.byType(ChatTimeline), const Offset(0, 200), 1500);
      for (var i = 0; i < 3; i++) {
        await tester.pump(const Duration(milliseconds: 50));
      }
      await pumpChat(
        tester,
        ChatTimeline(key: key, entries: _many(arrive ? 83 : 80)),
      );
      await tester.pumpAndSettle();
      final first = _inView(tester).first;
      return (first, _top(tester, first));
    }

    final undisturbed = await fling(arrive: false);
    final disturbed = await fling(arrive: true);
    expect(disturbed.$1, undisturbed.$1);
    expect(disturbed.$2, moreOrLessEquals(undisturbed.$2, epsilon: 8));
  });

  testWidgets('holds the place when the screen lays it out itself', (
    tester,
  ) async {
    Widget timeline(int count) => LayoutBuilder(
      builder: (context, constraints) => ChatTimeline(entries: _many(count)),
    );
    await pumpChat(tester, timeline(80));
    await tester.drag(find.byType(ChatTimeline), const Offset(0, 1500));
    await tester.pumpAndSettle();
    final read = _inView(tester)[1];
    final top = _top(tester, read);
    await pumpChat(tester, timeline(83));
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
    expect(_top(tester, read), top);
  });

  testWidgets('a reaction below the view does not move what is read', (
    tester,
  ) async {
    final entries = _many(80);
    await _expectHeld(tester, entries, up: 100, [
      ...entries.take(79),
      ChatMessageView(
        id: '79',
        author: _nicole,
        at: DateTime(2026, 12, 14, 8, 19),
        text: 'Nachricht 79',
        reactions: const [ChatReaction(emoji: '👍', count: 1)],
      ),
    ]);
    // Its neighbour below, just out of view.
    await _expectHeld(tester, entries, up: 100, [
      for (final entry in entries)
        if (entry.id == '78')
          ChatMessageView(
            id: '78',
            author: _nicole,
            at: entry.at,
            text: 'Nachricht 78',
            reactions: const [ChatReaction(emoji: '👍', count: 1)],
          )
        else
          entry,
    ]);
  });

  testWidgets('keeps the menu of a message open while others arrive', (
    tester,
  ) async {
    Widget timeline(int count) => ChatTimeline(
      entries: _many(count),
      actions: ChatActions(onCopyLink: (_) {}),
    );
    await pumpChat(tester, timeline(80));
    await tester.drag(find.byType(ChatTimeline), const Offset(0, 1500));
    await tester.pumpAndSettle();
    final read = _inView(tester)[3];
    await tester.longPress(find.text(read));
    await tester.pumpAndSettle();
    await pumpChat(tester, timeline(83));
    await tester.pumpAndSettle();
    expect(find.text('Link kopieren'), findsOneWidget);
  });

  testWidgets('pages on while the loaded messages do not fill the window', (
    tester,
  ) async {
    final asks = <int>[];
    await pumpChat(
      tester,
      _Pages(total: 200, page: 3, asks: asks),
      height: 1400,
    );
    await tester.pumpAndSettle();
    expect(asks.length, greaterThan(3));
    expect(asks.toSet().length, asks.length);
    expect(
      find.text('Nachricht ${asks.last - 3}', skipOffstage: false),
      findsOneWidget,
    );
    final filled = asks.length;
    await tester.pump(const Duration(seconds: 1));
    expect(asks.length, filled);
  });

  testWidgets('asks again once a failure is cleared without a page', (
    tester,
  ) async {
    var asked = 0;
    Widget timeline({required bool failed}) => ChatTimeline(
      entries: _many(3),
      olderFailed: failed,
      onLoadOlder: () => asked++,
    );
    await pumpChat(tester, timeline(failed: false));
    await tester.pumpAndSettle();
    expect(asked, 1);
    await pumpChat(tester, timeline(failed: true));
    await tester.pumpAndSettle();
    expect(asked, 1);
    await pumpChat(tester, timeline(failed: false));
    await tester.pumpAndSettle();
    expect(asked, 2);
    await pumpChat(tester, timeline(failed: false));
    await tester.pumpAndSettle();
    expect(asked, 2);
  });

  testWidgets('a note and a message of one id get one „Neu“', (tester) async {
    await pumpChat(
      tester,
      ChatTimeline(
        entries: [
          _message('a'),
          ChatRoomNoteView(
            id: '7',
            at: DateTime(2026, 12, 14, 7, 1),
            text: 'Aylin kam dazu',
          ),
          _message('7', minute: 2),
        ],
        firstUnreadId: '7',
      ),
    );
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
    expect(find.text('Neu'), findsOneWidget);
  });

  testWidgets('scrolling up after a poll leaves nothing blank above', (
    tester,
  ) async {
    Widget room() => ChatTimeline(entries: _many(60), firstUnreadId: '5');
    await pumpChat(tester, room());
    await tester.pumpAndSettle();
    // A poll with nothing new.
    await pumpChat(tester, room());
    await tester.pumpAndSettle();

    final pointer = TestPointer(1, PointerDeviceKind.mouse)
      ..hover(tester.getCenter(find.byType(ChatTimeline)));
    for (var i = 0; i < 20; i++) {
      await tester.sendEventToBinding(pointer.scroll(const Offset(0, -200)));
      await tester.pumpAndSettle();
    }

    final top = tester.getTopLeft(find.byType(ChatTimeline)).dy;
    // The first day of the room stands at the very top.
    expect(_top(tester, 'Montag, 14.12.2026') - top, lessThan(30));
  });

  group('tells whether the newest message is in view', () {
    Future<List<bool>> show(
      WidgetTester tester,
      List<ChatEntry> entries, {
      String? firstUnreadId,
      List<bool>? into,
    }) async {
      final seen = into ?? <bool>[];
      await pumpChat(
        tester,
        ChatTimeline(
          entries: entries,
          firstUnreadId: firstUnreadId,
          onAtEnd: seen.add,
        ),
      );
      await tester.pumpAndSettle();
      return seen;
    }

    testWidgets('as the reader scrolls', (tester) async {
      final seen = await show(tester, _many(60));
      expect(seen, [true]);

      await tester.drag(find.byType(ChatTimeline), const Offset(0, 600));
      await tester.pumpAndSettle();
      expect(seen.last, isFalse);

      await tester.drag(find.byType(ChatTimeline), const Offset(0, -900));
      await tester.pumpAndSettle();
      expect(seen.last, isTrue);
    });

    testWidgets('never while it opens at an unread message far up', (
      tester,
    ) async {
      final seen = await show(tester, _many(60), firstUnreadId: '10');
      expect(seen, [false]);
    });

    testWidgets('and offers to jump to what arrives below', (tester) async {
      final seen = await show(tester, _many(60));
      await show(tester, _many(61), into: seen);
      expect(find.text('Neue Nachrichten'), findsNothing);

      await tester.drag(find.byType(ChatTimeline), const Offset(0, 600));
      await tester.pumpAndSettle();
      expect(find.text('Neue Nachrichten'), findsNothing);
      await show(tester, _many(62), into: seen);
      await tester.tap(find.text('Neue Nachrichten'));
      await tester.pumpAndSettle();

      expect(find.text('Nachricht 61'), findsOneWidget);
      expect(find.text('Neue Nachrichten'), findsNothing);
      expect(seen.last, isTrue);
    });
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
  group('a reply that is out of view', () {
    ChatTimeline thread(List<ChatMessageView> replies, List<bool> seen) =>
        ChatTimeline.thread(
          root: _message('root'),
          replies: replies,
          onAtEnd: seen.add,
        );

    Future<void> expectUnseen(
      WidgetTester tester,
      List<ChatMessageView> added,
    ) async {
      final seen = <bool>[];
      final first = [_message('1', minute: 1)];
      await pumpChat(tester, thread(first, seen));
      await tester.pumpAndSettle();
      expect(seen, [true]);

      await pumpChat(tester, thread([...first, ...added], seen));
      await tester.pumpAndSettle();
      expect(seen.last, isFalse);

      await tester.tap(find.text('Neue Antworten'));
      await tester.pumpAndSettle();
      expect(seen.last, isTrue);
      expect(find.text('Neue Antworten'), findsNothing);
    }

    testWidgets('is offered when many arrive in a thread that fitted', (
      tester,
    ) async {
      await expectUnseen(tester, [
        for (var i = 2; i < 27; i++) _message('$i', minute: i),
      ]);
    });

    testWidgets('is offered when one long one arrives', (tester) async {
      await expectUnseen(tester, [
        ChatMessageView(
          id: 'long',
          author: _thomas,
          at: DateTime(2026, 12, 14, 8),
          text: List.filled(80, 'Zeile').join('\n'),
        ),
      ]);
    });

    testWidgets('does not exist for a reader barely scrolled up', (
      tester,
    ) async {
      final seen = <bool>[];
      Widget room(int count) =>
          ChatTimeline(entries: _many(count), onAtEnd: seen.add);
      await pumpChat(tester, room(60));
      await tester.pumpAndSettle();
      await tester.drag(find.byType(ChatTimeline), const Offset(0, 30));
      await tester.pumpAndSettle();
      final position = tester
          .widget<CustomScrollView>(find.byType(CustomScrollView))
          .controller!
          .position;
      position.jumpTo(10);
      await tester.pumpAndSettle();

      await pumpChat(tester, room(61));
      await tester.pumpAndSettle();

      expect(find.text('Nachricht 60').hitTestable(), findsOneWidget);
      expect(seen.last, isTrue);
    });
  });
  testWidgets('offers what arrives above a message that was refused', (
    tester,
  ) async {
    final refused = _message(
      'refused',
      hour: 23,
      delivery: ChatDelivery.rejected,
    );
    Widget room(int count) => ChatTimeline(entries: [..._many(count), refused]);
    await pumpChat(tester, room(60));
    await tester.pumpAndSettle();
    await tester.drag(find.byType(ChatTimeline), const Offset(0, 600));
    await tester.pumpAndSettle();

    await pumpChat(tester, room(61));
    await tester.pumpAndSettle();

    expect(find.text('Neue Nachrichten'), findsOneWidget);
  });
}
