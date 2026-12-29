import 'package:flutter/gestures.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/chat_message.dart';
import 'package:nahbar/chat_models.dart';
import 'package:nahbar/chat_rooms.dart';
import 'package:nahbar/chat_visit.dart';

import 'support/chat.dart';
import 'support/text_contrast.dart';

const _nicole = ChatPerson(
  id: 'nh',
  name: 'Nicole Hartmann',
  role: 'Teamleitung',
);

const _long = ChatPerson(
  id: 'xx',
  name: 'Anna-Magdalena Berger-Schulte zu Hohenfelde-Lichtenberg',
  role: 'Pflegedienstleitung und Datenschutz',
);

/// The mention of „@[name]“ in [text], the [nth] one of that name.
ChatMention _mention(
  String text,
  String name, {
  String id = 'p',
  bool isMe = false,
  int nth = 0,
  String? shown,
}) {
  var start = text.indexOf('@$name');
  for (var i = 0; i < nth; i++) {
    start = text.indexOf('@$name', start + 1);
  }
  return ChatMention(
    personId: id,
    name: shown ?? name,
    start: start,
    end: start + name.length + 1,
    isMe: isMe,
  );
}

/// The marked parts of the message text, in order, with their background.
List<(String, Color)> _marked(WidgetTester tester, String containing) {
  final marked = <(String, Color)>[];
  tester.widget<Text>(find.textContaining(containing)).textSpan!.visitChildren((
    span,
  ) {
    if (span is TextSpan && span.style?.backgroundColor != null) {
      marked.add((span.text!, span.style!.backgroundColor!));
    }
    return true;
  });
  return marked;
}

const _fullText =
    '@Petra Lindner die Handschuhe sind leer, '
    '@Nicole Hartmann-Wolkenstein-Trotzenburg weißt du mehr?';

ChatMessageView _message({
  String id = 'm1',
  ChatPerson author = _nicole,
  String text = 'Heute wird bei Bus und Bahn gestreikt.',
  List<ChatMention> mentions = const [],
  List<ChatReaction> reactions = const [],
  ChatReplies? replies,
  ChatVisitView? visit,
  ChatDelivery delivery = ChatDelivery.sent,
  String? rejection,
  ChatDeletion? deletion,
}) => ChatMessageView(
  id: id,
  author: author,
  at: DateTime(2026, 12, 14, 7, 12),
  text: text,
  mentions: mentions,
  reactions: reactions,
  replies: replies,
  visit: visit,
  delivery: delivery,
  rejection: rejection,
  deletion: deletion,
);

/// A message with everything a message can carry.
ChatMessageView _full() => _message(
  author: _long,
  text: _fullText,
  mentions: [
    _mention(_fullText, 'Petra Lindner', isMe: true),
    _mention(_fullText, 'Nicole Hartmann-Wolkenstein-Trotzenburg'),
  ],
  reactions: const [
    ChatReaction(emoji: '👍', count: 6, mine: true),
    ChatReaction(emoji: '☕', count: 2, names: ['Thomas Klein', 'Aylin Demir']),
  ],
  replies: ChatReplies(
    count: 4,
    lastAt: DateTime(2026, 12, 14, 8, 5),
    people: const [_nicole, _long],
  ),
  visit: ChatVisitView(
    id: 'v1',
    start: DateTime(2026, 12, 17, 14),
    end: DateTime(2026, 12, 17, 16),
    service: 'Hauswirtschaft',
  ),
);

Widget _show(ChatMessageView message, {ChatActions actions = _all}) =>
    SingleChildScrollView(
      child: ChatMessage(message: message, actions: actions),
    );

const _all = ChatActions(
  onReact: _ignoreReaction,
  onOpenReplies: _ignore,
  onCopyLink: _ignore,
  onDelete: _ignore,
  onDiscard: _ignore,
);

void _ignore(ChatMessageView _) {}
void _ignoreReaction(ChatMessageView _, String _) {}

/// Opens the action menu the way a finger does.
Future<void> _openMenu(WidgetTester tester) async {
  await tester.longPress(find.byType(ChatMessage));
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(initChatTests);

  for (final width in chatWidths) {
    for (final brightness in Brightness.values) {
      testWidgets('holds everything at ${width.toInt()} px in '
          '${brightness.name} with large text', (tester) async {
        await pumpChat(
          tester,
          SingleChildScrollView(
            child: Column(
              children: [
                ChatMessage(message: _full(), actions: _all),
                ChatMessage(
                  message: _message(
                    delivery: ChatDelivery.rejected,
                    rejection: 'Der Raum wurde archiviert.',
                  ),
                  actions: _all,
                ),
                ChatMessage(
                  message: _message(
                    deletion: ChatDeletion(
                      by: 'Karin Vogel',
                      role: 'PDL',
                      at: DateTime(2026, 12, 15, 9, 20),
                    ),
                  ),
                ),
              ],
            ),
          ),
          width: width,
          brightness: brightness,
          textScale: 2,
        );
        expect(tester.takeException(), isNull);
        expect(
          lowContrastTexts(
            tester,
            page: Theme.of(tester.element(find.byType(ChatMessage).first))
                .scaffoldBackgroundColor,
          ),
          isEmpty,
        );
      });
    }
  }

  testWidgets('shows author, role, time and text without a bubble', (
    tester,
  ) async {
    await pumpChat(tester, _show(_message()));
    expect(find.text('Nicole Hartmann'), findsOneWidget);
    expect(find.text('Teamleitung'), findsOneWidget);
    expect(find.text('07:12'), findsOneWidget);
    expect(find.textContaining('gestreikt'), findsOneWidget);
    expect(find.text('NH'), findsOneWidget);
    expect(
      tester.getTopLeft(find.text('Nicole Hartmann')).dx,
      tester.getTopLeft(find.textContaining('gestreikt')).dx,
    );
  });

  testWidgets('a continued message leaves name and avatar out', (tester) async {
    final semantics = tester.ensureSemantics();
    await pumpChat(tester, ChatMessage(message: _message(), continued: true));
    expect(find.text('Nicole Hartmann'), findsNothing);
    expect(find.text('NH'), findsNothing);
    expect(
      find.bySemanticsLabel(RegExp('Nicole Hartmann, 07:12')),
      findsOneWidget,
    );
    semantics.dispose();
  });

  testWidgets('does not mark a longer name that starts with a mention', (
    tester,
  ) async {
    const text = '@Anna und @Annabel';
    await pumpChat(
      tester,
      _show(_message(text: text, mentions: [_mention(text, 'Anna')])),
    );
    expect(_marked(tester, '@Annabel').map((m) => m.$1), ['@Anna']);
  });

  testWidgets('tells two mentioned people of one name apart', (tester) async {
    const text = '@Petra Lindner und @Petra Lindner';
    await pumpChat(
      tester,
      _show(
        _message(
          text: text,
          mentions: [
            _mention(text, 'Petra Lindner', id: 'me', isMe: true),
            _mention(text, 'Petra Lindner', id: 'other', nth: 1),
          ],
        ),
      ),
    );
    final marked = _marked(tester, 'und');
    expect(marked, hasLength(2));
    expect(marked[0].$2, isNot(marked[1].$2));
  });

  testWidgets('shows the name a mention has now, such as a pseudonym', (
    tester,
  ) async {
    const text = 'Danke @Jana Peters!';
    await pumpChat(
      tester,
      _show(
        _message(
          text: text,
          mentions: [
            _mention(text, 'Jana Peters', shown: 'Ehemalige Person 3'),
          ],
        ),
      ),
    );
    expect(find.text('Danke @Ehemalige Person 3!'), findsOneWidget);
  });

  testWidgets('ignores a mention that does not fit the text', (tester) async {
    await pumpChat(
      tester,
      _show(
        _message(
          text: 'Kurz',
          mentions: const [
            ChatMention(personId: 'p', name: 'Petra', start: 2, end: 40),
          ],
        ),
      ),
    );
    expect(tester.takeException(), isNull);
    expect(find.text('Kurz'), findsOneWidget);
  });

  testWidgets('dates a last reply of another day', (tester) async {
    await pumpChat(
      tester,
      _show(
        _message(
          replies: ChatReplies(count: 2, lastAt: DateTime(2026, 12, 16, 9, 5)),
        ),
      ),
    );
    expect(find.text('zuletzt 16.12.2026, 09:05'), findsOneWidget);
  });

  testWidgets('highlights mentions, the own one differently', (tester) async {
    const text = '@Petra Lindner und @Aylin Demir, seid ihr da?';
    await pumpChat(
      tester,
      _show(
        _message(
          text: text,
          mentions: [
            _mention(text, 'Petra Lindner', isMe: true),
            _mention(text, 'Aylin Demir'),
          ],
        ),
      ),
    );
    final marked = _marked(tester, 'seid ihr da');
    expect(marked.map((m) => m.$1), ['@Petra Lindner', '@Aylin Demir']);
    expect(marked[0].$2, isNot(marked[1].$2));
  });

  testWidgets('a reaction toggles and says who is in it', (tester) async {
    final semantics = tester.ensureSemantics();
    final tapped = <String>[];
    await pumpChat(
      tester,
      _show(
        _full(),
        actions: ChatActions(onReact: (_, emoji) => tapped.add(emoji)),
      ),
    );
    expect(find.byTooltip('Thomas Klein, Aylin Demir'), findsOneWidget);
    expect(
      find.bySemanticsLabel('Daumen hoch, 6 Reaktionen, deine eingeschlossen'),
      findsOneWidget,
    );
    await tester.tap(find.text('👍'));
    expect(tapped, ['👍']);
    semantics.dispose();
  });

  testWidgets('shows the replies and opens them', (tester) async {
    var opened = 0;
    await pumpChat(
      tester,
      _show(_full(), actions: ChatActions(onOpenReplies: (_) => opened++)),
    );
    expect(find.text('zuletzt 08:05'), findsOneWidget);
    await tester.tap(find.text('4 Antworten'));
    expect(opened, 1);
    expect(find.byType(ChatVisitCard), findsOneWidget);
  });

  testWidgets('offers in the menu only what the person may do', (tester) async {
    await pumpChat(
      tester,
      _show(_message(), actions: const ChatActions(onOpenReplies: _ignore)),
    );
    await _openMenu(tester);
    expect(find.text('Antworten'), findsOneWidget);
    expect(find.text('Link kopieren'), findsNothing);
    expect(find.text('Nachricht löschen'), findsNothing);
    expect(find.byType(ChatEmojiPicker), findsNothing);
  });

  testWidgets('reacts from the menu', (tester) async {
    final chosen = <String>[];
    await pumpChat(
      tester,
      _show(
        _message(),
        actions: ChatActions(onReact: (_, emoji) => chosen.add(emoji)),
      ),
    );
    await _openMenu(tester);
    await tester.tap(find.byTooltip('Gefaltete Hände'));
    await tester.pumpAndSettle();
    expect(chosen, ['🙏']);
    expect(find.byType(ChatEmojiPicker), findsNothing);
  });

  testWidgets('deletes only after a confirmation', (tester) async {
    var deleted = 0;
    await pumpChat(
      tester,
      _show(_message(), actions: ChatActions(onDelete: (_) => deleted++)),
    );
    await _openMenu(tester);
    await tester.tap(find.text('Nachricht löschen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Abbrechen'));
    await tester.pumpAndSettle();
    expect(deleted, 0);

    await _openMenu(tester);
    await tester.tap(find.text('Nachricht löschen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Löschen'));
    await tester.pumpAndSettle();
    expect(deleted, 1);
  });

  testWidgets('every emoji is a button with a German name', (tester) async {
    final semantics = tester.ensureSemantics();
    final picked = <String>[];
    await pumpChat(tester, ChatEmojiPicker(onPick: picked.add));
    for (final emoji in chatReactions) {
      final name = chatEmojiName(emoji);
      expect(name, isNot(emoji));
      expect(
        tester.getSemantics(find.bySemanticsLabel(name)),
        isSemantics(label: name, isButton: true, hasTapAction: true),
      );
    }
    tester.semantics.tap(find.semantics.byLabel('Herz'));
    expect(picked, ['\u2764\uFE0F']);
    semantics.dispose();
  });

  testWidgets('a screen reader presses the actions button while it is hidden', (
    tester,
  ) async {
    final semantics = tester.ensureSemantics();
    await pumpChat(tester, _show(_message()));
    tester.semantics.tap(
      find.semantics.byLabel('Aktionen zur Nachricht von Nicole Hartmann'),
    );
    await tester.pumpAndSettle();
    expect(find.text('Link kopieren'), findsOneWidget);
    semantics.dispose();
  });

  testWidgets('the keyboard reaches the actions button', (tester) async {
    await pumpChat(tester, _show(_message()));
    const tooltip = 'Aktionen zur Nachricht von Nicole Hartmann';
    double opacity() => tester
        .widget<Opacity>(
          find.ancestor(
            of: find.byTooltip(tooltip),
            matching: find.byType(Opacity),
          ),
        )
        .opacity;
    await tester.sendKeyEvent(LogicalKeyboardKey.tab);
    await tester.pump();
    expect(opacity(), 1);
    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    await tester.pumpAndSettle();
    expect(find.text('Link kopieren'), findsOneWidget);
  });

  testWidgets('a mouse reaches the actions button', (tester) async {
    await pumpChat(tester, _show(_message()));
    const tooltip = 'Aktionen zur Nachricht von Nicole Hartmann';
    double opacity() => tester
        .widget<Opacity>(
          find.ancestor(
            of: find.byTooltip(tooltip),
            matching: find.byType(Opacity),
          ),
        )
        .opacity;
    expect(opacity(), 0);

    final mouse = await tester.createGesture(kind: PointerDeviceKind.mouse);
    await mouse.addPointer(location: Offset.zero);
    addTearDown(mouse.removePointer);
    await mouse.moveTo(tester.getCenter(find.byType(ChatMessage)));
    await tester.pump();
    expect(opacity(), 1);
    await tester.tap(find.byTooltip(tooltip));
    await tester.pumpAndSettle();
    expect(find.text('Link kopieren'), findsOneWidget);
  });

  testWidgets('a deleted message says who deleted it and when', (tester) async {
    await pumpChat(
      tester,
      _show(
        _message(
          deletion: ChatDeletion(
            by: 'Karin Vogel',
            role: 'PDL',
            at: DateTime(2026, 12, 14, 9, 20),
          ),
          reactions: const [ChatReaction(emoji: '👍', count: 1)],
          replies: ChatReplies(count: 1, lastAt: DateTime(2026, 12, 14, 8)),
        ),
      ),
    );
    expect(
      find.text('Nachricht gelöscht von Karin Vogel (PDL), 09:20 Uhr'),
      findsOneWidget,
    );
    expect(find.text('Nicole Hartmann'), findsOneWidget);
    expect(find.textContaining('gestreikt'), findsNothing);
    expect(find.text('👍'), findsNothing);
    expect(find.text('1 Antwort'), findsOneWidget);
    await _openMenu(tester);
    expect(find.text('Nachricht löschen'), findsNothing);
  });

  testWidgets('names the day of a later deletion', (tester) async {
    await pumpChat(
      tester,
      _show(
        _message(
          deletion: ChatDeletion(
            by: 'Karin Vogel',
            at: DateTime(2026, 12, 15, 9, 20),
          ),
        ),
      ),
    );
    expect(
      find.text('Nachricht gelöscht von Karin Vogel, 15.12.2026, 09:20 Uhr'),
      findsOneWidget,
    );
  });

  testWidgets('a waiting message can be dropped before it is sent', (
    tester,
  ) async {
    var dropped = 0;
    await pumpChat(
      tester,
      _show(
        _message(delivery: ChatDelivery.waiting),
        actions: ChatActions(onDiscard: (_) => dropped++),
      ),
    );
    expect(
      find.text('Wartet – wird gesendet, sobald du online bist'),
      findsOneWidget,
    );
    await tester.tap(find.text('Nachricht verwerfen'));
    await tester.pumpAndSettle();
    // A send may be under way, or its answer may have been lost.
    expect(find.text('Sie wird nicht gesendet.'), findsNothing);
    expect(
      find.text(
        'Vielleicht ist sie schon angekommen, dann bleibt sie im Raum. '
        'Sie wird nicht erneut gesendet.',
      ),
      findsOneWidget,
    );
    await tester.tap(find.text('Verwerfen'));
    await tester.pumpAndSettle();
    expect(dropped, 1);
  });

  testWidgets('a rejected message that is dropped is not sent', (tester) async {
    await pumpChat(
      tester,
      _show(
        _message(delivery: ChatDelivery.rejected),
        actions: ChatActions(onDiscard: (_) {}),
      ),
    );
    await tester.tap(find.text('Nachricht verwerfen'));
    await tester.pumpAndSettle();
    expect(find.text('Sie wird nicht gesendet.'), findsOneWidget);
  });

  testWidgets('a rejected message gives the reason', (tester) async {
    await pumpChat(
      tester,
      _show(
        _message(
          delivery: ChatDelivery.rejected,
          rejection: 'Der Raum wurde archiviert.',
        ),
      ),
    );
    expect(
      find.text('Nicht gesendet: Der Raum wurde archiviert.'),
      findsOneWidget,
    );
    await _openMenu(tester);
    expect(find.text('Link kopieren'), findsNothing);
  });

  testWidgets('copies the text of a rejected message', (tester) async {
    final copied = <Object?>[];
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      SystemChannels.platform,
      (call) async {
        if (call.method == 'Clipboard.setData') copied.add(call.arguments);
        return null;
      },
    );
    addTearDown(
      () => tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
        SystemChannels.platform,
        null,
      ),
    );
    await pumpChat(
      tester,
      _show(
        _message(delivery: ChatDelivery.rejected),
        actions: const ChatActions(),
      ),
    );
    await tester.tap(find.text('Text kopieren'));
    await tester.pump();
    expect(copied, [
      {'text': 'Heute wird bei Bus und Bahn gestreikt.'},
    ]);
    expect(find.text('Text kopiert'), findsOneWidget);

    await pumpChat(
      tester,
      _show(_message(delivery: ChatDelivery.waiting), actions: _all),
    );
    expect(find.text('Text kopieren'), findsNothing);
  });

  testWidgets('marks a reply line with unread replies and mentions', (
    tester,
  ) async {
    Future<void> show({bool unread = false, int mentions = 0}) => pumpChat(
      tester,
      _show(
        _message(
          replies: ChatReplies(
            count: 3,
            lastAt: DateTime(2026, 12, 14, 8),
            unread: unread,
            mentions: mentions,
          ),
        ),
      ),
    );
    await show();
    expect(find.byType(ChatNewMark), findsNothing);
    await show(unread: true);
    expect(find.byTooltip('Neue Antworten'), findsOneWidget);
    await show(unread: true, mentions: 2);
    expect(find.byTooltip('2 Erwähnungen und Antworten'), findsOneWidget);
    expect(find.text('2'), findsOneWidget);
    expect(tester.getSize(find.byType(ChatNewMark)).width, lessThan(48));
  });

  testWidgets('shows a pseudonym without a role', (tester) async {
    await pumpChat(
      tester,
      _show(
        _message(
          author: const ChatPerson(
            id: 'p',
            name: 'Ehemalige Person 12',
            pseudonymised: true,
          ),
        ),
      ),
    );
    expect(find.text('Ehemalige Person 12'), findsOneWidget);
    expect(find.text('?'), findsOneWidget);
  });
}
