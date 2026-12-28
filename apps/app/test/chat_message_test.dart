import 'package:flutter/gestures.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/chat_message.dart';
import 'package:nahbar/chat_models.dart';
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
  text:
      '@Petra Lindner die Handschuhe sind leer, '
      '@Nicole Hartmann-Wolkenstein-Trotzenburg weißt du mehr?',
  mentions: const [
    ChatMention(name: 'Petra Lindner', isMe: true),
    ChatMention(name: 'Nicole Hartmann-Wolkenstein-Trotzenburg'),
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
    await pumpChat(
      tester,
      _show(
        _message(
          text: '@Anna und @Annabel',
          mentions: const [ChatMention(name: 'Anna')],
        ),
      ),
    );
    final text = tester.widget<Text>(find.textContaining('@Annabel'));
    var marked = 0;
    text.textSpan!.visitChildren((span) {
      if (span is TextSpan && span.style?.backgroundColor != null) marked++;
      return true;
    });
    expect(marked, 1);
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
    await pumpChat(
      tester,
      _show(
        _message(
          text: '@Petra Lindner und @Aylin Demir, seid ihr da?',
          mentions: const [
            ChatMention(name: 'Petra Lindner', isMe: true),
            ChatMention(name: 'Aylin Demir'),
          ],
        ),
      ),
    );
    final text = tester.widget<Text>(find.textContaining('seid ihr da'));
    final marked = <String, Color?>{};
    text.textSpan!.visitChildren((span) {
      if (span is TextSpan && span.style?.backgroundColor != null) {
        marked[span.text!] = span.style!.backgroundColor;
      }
      return true;
    });
    expect(marked.keys, ['@Petra Lindner', '@Aylin Demir']);
    expect(marked['@Petra Lindner'], isNot(marked['@Aylin Demir']));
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
      find.bySemanticsLabel('👍, 6 Reaktionen, deine eingeschlossen'),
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
    await tester.tap(find.byTooltip('🙏'));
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

  testWidgets('a mouse or the keyboard reaches the actions button', (
    tester,
  ) async {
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
    await tester.tap(find.text('Verwerfen'));
    await tester.pumpAndSettle();
    expect(dropped, 1);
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
