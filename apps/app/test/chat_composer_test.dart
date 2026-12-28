import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/chat_composer.dart';
import 'package:nahbar/chat_models.dart';
import 'package:nahbar/widgets.dart';

import 'support/chat.dart';
import 'support/text_contrast.dart';

const _members = [
  ChatPerson(id: 'pl', name: 'Petra Lindner'),
  ChatPerson(id: 'pn', name: 'Peter Neumann'),
  ChatPerson(
    id: 'xx',
    name: 'Anna-Magdalena Berger-Schulte zu Hohenfelde-Lichtenberg',
    role: 'Pflegedienstleitung und Datenschutz',
  ),
];

final _visit = ChatVisitView(
  id: 'v1',
  start: DateTime(2026, 12, 17, 14),
  end: DateTime(2026, 12, 17, 16),
  service: 'Hauswirtschaft',
);

Future<List<ChatVisitView>> _visits() async => [_visit];

Widget _composer({
  ValueChanged<ChatDraft>? onSend,
  Future<List<ChatVisitView>> Function()? loadVisits = _visits,
  bool archived = false,
}) => Align(
  alignment: Alignment.bottomCenter,
  child: ChatComposer(
    hint: 'Nachricht an Frühdienst',
    members: _members,
    loadVisits: loadVisits,
    archived: archived,
    onSend: onSend ?? (_) {},
  ),
);

const _namesakes = [
  ChatPerson(id: 'pdl', name: 'Petra Lindner', role: 'PDL'),
  ChatPerson(id: 'bk', name: 'Petra Lindner', role: 'Betreuung'),
];

/// Who a draft mentions, and the text at each place.
List<(String, String)> _named(ChatDraft draft) => [
  for (final mention in draft.mentions)
    (mention.personId, draft.text.substring(mention.start, mention.end)),
];

/// Types [text] where the cursor stands, as a keyboard does.
Future<void> _type(WidgetTester tester, String text, {int? from, int? to}) {
  final controller = tester
      .widget<TextField>(find.byType(TextField))
      .controller!;
  final start = from ?? controller.selection.start;
  final end = to ?? from ?? controller.selection.end;
  tester.testTextInput.updateEditingValue(
    TextEditingValue(
      text: controller.text.replaceRange(start, end, text),
      selection: TextSelection.collapsed(offset: start + text.length),
    ),
  );
  return tester.pump();
}

/// Puts the cursor at [offset].
Future<void> _cursor(WidgetTester tester, int offset, [int? extent]) {
  tester.widget<TextField>(find.byType(TextField)).controller!.selection =
      TextSelection(baseOffset: offset, extentOffset: extent ?? offset);
  return tester.pump();
}

/// Picks the namesake of [role] for the „@“ at the cursor.
Future<void> _pickNamesake(WidgetTester tester, String role) async {
  await _type(tester, '@pet');
  await tester.tap(find.text(role));
  await tester.pump();
}

String _text(WidgetTester tester) =>
    tester.widget<TextField>(find.byType(TextField)).controller!.text;

bool _enabled(WidgetTester tester, String tooltip) =>
    tester
        .widget<IconButton>(
          find.ancestor(
            of: find.byTooltip(tooltip),
            matching: find.byType(IconButton),
          ),
        )
        .onPressed !=
    null;

void main() {
  setUpAll(initChatTests);

  for (final width in chatWidths) {
    for (final brightness in Brightness.values) {
      testWidgets('fits ${width.toInt()} px in ${brightness.name} with large '
          'text and the picker open', (tester) async {
        await pumpChat(
          tester,
          _composer(),
          width: width,
          brightness: brightness,
          textScale: 2,
        );
        await tester.enterText(find.byType(TextField), '@');
        await tester.pump();
        expect(tester.takeException(), isNull);
        expect(find.text('Petra Lindner'), findsOneWidget);
        expect(
          lowContrastTexts(
            tester,
            page: Theme.of(tester.element(find.byType(ChatComposer)))
                .scaffoldBackgroundColor,
          ),
          isEmpty,
        );
      });
    }
  }

  testWidgets('every button has a tooltip', (tester) async {
    await pumpChat(tester, _composer());
    for (final tooltip in [
      'Person erwähnen',
      'Einsatz verknüpfen',
      'Emoji einfügen',
      'Senden',
    ]) {
      expect(find.byTooltip(tooltip), findsOneWidget);
    }
  });

  testWidgets('sends the trimmed text once there is some and clears', (
    tester,
  ) async {
    final sent = <ChatDraft>[];
    await pumpChat(tester, _composer(onSend: sent.add));
    expect(_enabled(tester, 'Senden'), false);
    await tester.enterText(find.byType(TextField), '   ');
    await tester.pump();
    expect(_enabled(tester, 'Senden'), false);
    await tester.enterText(find.byType(TextField), '  Bin gleich da. ');
    await tester.pump();
    await tester.tap(find.byTooltip('Senden'));
    await tester.pump();
    expect(sent.single.text, 'Bin gleich da.');
    expect(sent.single.mentions, isEmpty);
    expect(sent.single.visit, isNull);
    expect(_text(tester), isEmpty);
  });

  testWidgets(
    'on a desktop Enter sends and Shift+Enter does not',
    variant: TargetPlatformVariant.only(TargetPlatform.macOS),
    (tester) async {
      final sent = <ChatDraft>[];
      await pumpChat(tester, _composer(onSend: sent.add));
      await tester.enterText(find.byType(TextField), 'Hallo');
      await tester.sendKeyDownEvent(LogicalKeyboardKey.shiftLeft);
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.sendKeyUpEvent(LogicalKeyboardKey.shiftLeft);
      expect(sent, isEmpty);
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pump();
      expect(sent, hasLength(1));
    },
  );

  testWidgets('on a phone Enter stays a new line', (tester) async {
    final sent = <ChatDraft>[];
    await pumpChat(tester, _composer(onSend: sent.add));
    await tester.enterText(find.byType(TextField), 'Hallo');
    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    expect(sent, isEmpty);
  });

  testWidgets('completes a mention and sends who is meant', (tester) async {
    final sent = <ChatDraft>[];
    await pumpChat(tester, _composer(onSend: sent.add));
    await tester.enterText(find.byType(TextField), 'Danke @pet');
    await tester.pump();
    expect(find.text('Petra Lindner'), findsOneWidget);
    expect(find.text('Peter Neumann'), findsOneWidget);
    await tester.tap(find.text('Petra Lindner'));
    await tester.pump();
    expect(_text(tester), 'Danke @Petra Lindner ');
    expect(find.text('Peter Neumann'), findsNothing);
    await tester.tap(find.byTooltip('Senden'));
    expect(_named(sent.single), [('pl', '@Petra Lindner')]);
  });

  testWidgets(
    'picks a mention with the keyboard',
    variant: TargetPlatformVariant.only(TargetPlatform.macOS),
    (tester) async {
      final sent = <ChatDraft>[];
      await pumpChat(tester, _composer(onSend: sent.add));
      await tester.enterText(find.byType(TextField), '@pet');
      await tester.pump();
      await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pump();
      expect(_text(tester), '@Peter Neumann ');
      expect(sent, isEmpty);
    },
  );

  testWidgets('Escape closes the picker until the next @', (tester) async {
    await pumpChat(tester, _composer());
    await tester.enterText(find.byType(TextField), '@pet');
    await tester.pump();
    await tester.sendKeyEvent(LogicalKeyboardKey.escape);
    await tester.pump();
    expect(find.text('Petra Lindner'), findsNothing);
    await tester.enterText(find.byType(TextField), '@petr');
    await tester.pump();
    expect(find.text('Petra Lindner'), findsNothing);
    await tester.enterText(find.byType(TextField), '@petr @');
    await tester.pump();
    expect(find.text('Petra Lindner'), findsOneWidget);
  });

  testWidgets('the mention button starts a mention', (tester) async {
    await pumpChat(tester, _composer());
    await tester.enterText(find.byType(TextField), 'Hallo');
    await tester.tap(find.byTooltip('Person erwähnen'));
    await tester.pump();
    expect(_text(tester), 'Hallo @');
    expect(find.text('Petra Lindner'), findsOneWidget);
  });

  testWidgets('tells apart names that start alike', (tester) async {
    final sent = <ChatDraft>[];
    await pumpChat(
      tester,
      ChatComposer(
        hint: 'Nachricht',
        members: const [
          ChatPerson(id: 'a', name: 'Anna'),
          ChatPerson(id: 'ab', name: 'Anna Berger'),
        ],
        onSend: sent.add,
      ),
    );
    await tester.enterText(
      find.byType(TextField),
      '@Anna Berger und @Annabell',
    );
    await tester.pump();
    await tester.tap(find.byTooltip('Senden'));
    expect(_named(sent.single), [('ab', '@Anna Berger')]);
  });

  Future<List<ChatDraft>> namesakes(WidgetTester tester) async {
    final sent = <ChatDraft>[];
    await pumpChat(
      tester,
      Align(
        alignment: Alignment.bottomCenter,
        child: ChatComposer(
          hint: 'Nachricht',
          members: _namesakes,
          onSend: sent.add,
        ),
      ),
    );
    await tester.tap(find.byType(TextField));
    await tester.pump();
    return sent;
  }

  testWidgets('a deleted mention leaves no trace of its person', (
    tester,
  ) async {
    final sent = await namesakes(tester);
    await _pickNamesake(tester, 'PDL');
    await _type(tester, '', from: 0, to: _text(tester).length);
    await _pickNamesake(tester, 'Betreuung');
    await tester.tap(find.byTooltip('Senden'));
    expect(_named(sent.single), [('bk', '@Petra Lindner')]);
  });

  testWidgets('keeps two of one name apart through edits', (tester) async {
    final sent = await namesakes(tester);
    await _pickNamesake(tester, 'PDL');
    await _type(tester, 'und ');
    await _pickNamesake(tester, 'Betreuung');
    await _type(tester, 'Hallo ', from: 0);
    await tester.tap(find.byTooltip('Senden'));
    final draft = sent.single;
    expect(draft.text, 'Hallo @Petra Lindner und @Petra Lindner');
    expect(_named(draft), [
      ('pdl', '@Petra Lindner'),
      ('bk', '@Petra Lindner'),
    ]);
    expect(draft.mentions.map((m) => m.start), [6, 25]);
  });

  testWidgets('deleting the first of two keeps the second person', (
    tester,
  ) async {
    final sent = await namesakes(tester);
    await _pickNamesake(tester, 'PDL');
    await _pickNamesake(tester, 'Betreuung');
    await _type(tester, '', from: 0, to: '@Petra Lindner '.length);
    await tester.tap(find.byTooltip('Senden'));
    expect(_named(sent.single), [('bk', '@Petra Lindner')]);
  });

  testWidgets('a changed or merely typed namesake mentions nobody', (
    tester,
  ) async {
    final sent = await namesakes(tester);
    await _pickNamesake(tester, 'PDL');
    await _type(tester, 'x', from: 4);
    await _type(tester, '@Petra Lindner', from: _text(tester).length);
    await tester.tap(find.byTooltip('Senden'));
    expect(sent.single.mentions, isEmpty);
  });

  testWidgets('picking another of one name drops the first', (tester) async {
    final sent = await namesakes(tester);
    await _pickNamesake(tester, 'PDL');
    // Backspace takes the space; the whole name is what is typed again.
    await _type(tester, '', from: '@Petra Lindner'.length, to: 15);
    await tester.tap(find.text('Betreuung'));
    await tester.pump();
    await tester.tap(find.byTooltip('Senden'));
    expect(_named(sent.single), [('bk', '@Petra Lindner')]);
  });

  testWidgets(
    'picking the same person again names them once',
    variant: TargetPlatformVariant.only(TargetPlatform.macOS),
    (tester) async {
      final drafts = <ChatDraft>[];
      final sent = <ChatDraft>[];
      await pumpChat(
        tester,
        ChatComposer(
          hint: 'Nachricht',
          members: _members,
          onChanged: drafts.add,
          onSend: sent.add,
        ),
      );
      await tester.enterText(find.byType(TextField), '@petr');
      await tester.pump();
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await _type(tester, '', from: '@Petra Lindner'.length, to: 15);
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pump();
      expect(_named(drafts.last), [('pl', '@Petra Lindner')]);
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      expect(_named(sent.single), [('pl', '@Petra Lindner')]);
    },
  );

  Future<(List<ChatDraft>, List<ChatDraft>)> annas(
    WidgetTester tester, {
    List<ChatPerson> longer = const [ChatPerson(id: 'ab', name: 'Anna Berger')],
  }) async {
    final drafts = <ChatDraft>[];
    final sent = <ChatDraft>[];
    await pumpChat(
      tester,
      Align(
        alignment: Alignment.bottomCenter,
        child: ChatComposer(
          hint: 'Nachricht',
          members: [
            const ChatPerson(id: 'a', name: 'Anna'),
            ...longer,
          ],
          onChanged: drafts.add,
          onSend: sent.add,
        ),
      ),
    );
    await tester.tap(find.byType(TextField));
    await _type(tester, '@Ann', from: 0);
    await tester.tap(find.text('Anna'));
    await tester.pump();
    return (drafts, sent);
  }

  testWidgets('picking a longer name over a picked one replaces it', (
    tester,
  ) async {
    final (drafts, sent) = await annas(tester);
    await _type(tester, 'B');
    await tester.tap(find.text('Anna Berger'));
    await tester.pump();
    expect(_named(drafts.last), [('ab', '@Anna Berger')]);
    await tester.tap(find.byTooltip('Senden'));
    expect(_named(sent.single), [('ab', '@Anna Berger')]);
  });

  testWidgets('a longer name typed on by hand is the one meant', (
    tester,
  ) async {
    final (drafts, sent) = await annas(tester);
    await _type(tester, 'Berger');
    // No longer Anna; the name typed by hand is resolved when sending.
    expect(drafts.last.mentions, isEmpty);
    await tester.tap(find.byTooltip('Senden'));
    expect(_named(sent.single), [('ab', '@Anna Berger')]);
  });

  testWidgets('a longer name that two have mentions nobody', (tester) async {
    final (_, sent) = await annas(
      tester,
      longer: const [
        ChatPerson(id: 'ab', name: 'Anna Berger'),
        ChatPerson(id: 'ab2', name: 'Anna Berger'),
      ],
    );
    await _type(tester, 'Berger');
    expect(find.textContaining('erwähnt niemanden'), findsNothing);
    await _type(tester, ' hallo');
    expect(find.textContaining('„@Anna Berger“ erwähnt'), findsOneWidget);
    await tester.tap(find.byTooltip('Senden'));
    expect(sent.single.mentions, isEmpty);
  });

  testWidgets('says that a name several have mentions nobody', (tester) async {
    final semantics = tester.ensureSemantics();
    await namesakes(tester);
    await _pickNamesake(tester, 'PDL');
    expect(find.textContaining('erwähnt niemanden'), findsNothing);
    // Deleted and brought back, as undo does: who was meant is gone.
    await _type(tester, '', from: 0, to: _text(tester).length);
    await _type(tester, '@Petra Lindner ');
    final note = find.textContaining('„@Petra Lindner“ erwähnt niemanden');
    expect(note, findsOneWidget);
    expect(tester.getSemantics(note), isSemantics(isLiveRegion: true));

    await _cursor(tester, '@Petra Lindner'.length);
    expect(note, findsNothing);
    await tester.tap(find.text('Betreuung'));
    await tester.pump();
    expect(note, findsNothing);
    semantics.dispose();
  });

  testWidgets('the note about a name fits a narrow window with large text', (
    tester,
  ) async {
    await pumpChat(
      tester,
      Align(
        alignment: Alignment.bottomCenter,
        child: ChatComposer(
          hint: 'Nachricht',
          members: _namesakes,
          initialDraft: const ChatDraft(text: '@Petra Lindner kommst du?'),
          onSend: (_) {},
        ),
      ),
      width: 320,
      textScale: 2,
    );
    expect(tester.takeException(), isNull);
    expect(find.textContaining('erwähnt niemanden'), findsOneWidget);
  });

  testWidgets(
    'the cursor inside a mention offers no names',
    variant: TargetPlatformVariant.only(TargetPlatform.macOS),
    (tester) async {
      final sent = <ChatDraft>[];
      await pumpChat(tester, _composer(onSend: sent.add));
      await tester.enterText(
        find.byType(TextField),
        'Hallo @Petra Lindner bitte',
      );
      // After „@Pet“, after „@Petra“ and after „@Petra “.
      for (final offset in [10, 12, 13]) {
        await _cursor(tester, offset);
        expect(find.text('Petra Lindner'), findsNothing, reason: '$offset');
      }
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      expect(sent.single.text, 'Hallo @Petra Lindner bitte');
    },
  );

  testWidgets(
    'a held Enter neither sends after picking nor sends twice',
    variant: TargetPlatformVariant.only(TargetPlatform.macOS),
    (tester) async {
      final sent = <ChatDraft>[];
      await pumpChat(tester, _composer(onSend: sent.add));
      await tester.enterText(find.byType(TextField), '@pet');
      await tester.pump();
      await tester.sendKeyDownEvent(LogicalKeyboardKey.enter);
      await tester.sendKeyRepeatEvent(LogicalKeyboardKey.enter);
      await tester.sendKeyUpEvent(LogicalKeyboardKey.enter);
      await tester.pump();
      expect(_text(tester), '@Petra Lindner ');
      expect(sent, isEmpty);

      await tester.sendKeyDownEvent(LogicalKeyboardKey.enter);
      expect(sent, hasLength(1));
      // More text while the key is still down, so a repeat has something to send.
      await tester.enterText(find.byType(TextField), 'und noch');
      await tester.pump();
      await tester.sendKeyRepeatEvent(LogicalKeyboardKey.enter);
      await tester.sendKeyUpEvent(LogicalKeyboardKey.enter);
      await tester.pump();
      expect(sent, hasLength(1));
      expect(_text(tester), 'und noch');
    },
  );

  testWidgets('the mention button keeps the selected text', (tester) async {
    await pumpChat(tester, _composer());
    await tester.enterText(find.byType(TextField), 'Hallo Welt');
    await _cursor(tester, 6, 10);
    await tester.tap(find.byTooltip('Person erwähnen'));
    await tester.pump();
    expect(_text(tester), 'Hallo Welt @');
  });

  testWidgets('takes up a draft and reports what changes', (tester) async {
    final drafts = <ChatDraft>[];
    final sent = <ChatDraft>[];
    Widget composer(ChatDraft? initial) => Align(
      alignment: Alignment.bottomCenter,
      child: ChatComposer(
        key: UniqueKey(),
        hint: 'Nachricht',
        members: _namesakes,
        initialDraft: initial,
        onChanged: drafts.add,
        onSend: sent.add,
      ),
    );
    await pumpChat(tester, composer(null));
    await tester.tap(find.byType(TextField));
    await tester.pump();
    await _pickNamesake(tester, 'Betreuung');
    expect(drafts.last.text, '@Petra Lindner ');
    expect(drafts.last.mentions.single.personId, 'bk');

    // Another room and back.
    await pumpChat(tester, composer(drafts.last));
    expect(_text(tester), '@Petra Lindner ');
    await tester.tap(find.byTooltip('Senden'));
    await tester.pump();
    expect(_named(sent.single), [('bk', '@Petra Lindner')]);
    expect(drafts.last.text, isEmpty);
    expect(drafts.last.mentions, isEmpty);
  });

  testWidgets('a draft keeps its linked visit', (tester) async {
    final drafts = <ChatDraft>[];
    await pumpChat(
      tester,
      Align(
        alignment: Alignment.bottomCenter,
        child: ChatComposer(
          hint: 'Nachricht',
          initialDraft: ChatDraft(text: 'Wer kann?', visit: _visit),
          onChanged: drafts.add,
          onSend: (_) {},
        ),
      ),
    );
    expect(find.byType(ChatVisitCard), findsOneWidget);
    await tester.tap(find.byTooltip('Einsatzverweis entfernen'));
    await tester.pump();
    expect(drafts.last.visit, isNull);
    expect(drafts.last.text, 'Wer kann?');
  });

  testWidgets('says why it locks while a message is being written', (
    tester,
  ) async {
    await pumpChat(tester, _composer());
    await tester.enterText(find.byType(TextField), 'Noch was');
    await pumpChat(tester, _composer(archived: true));
    await tester.pumpAndSettle();
    final why = find.text(
      'Dieser Raum ist archiviert. Der Verlauf bleibt lesbar.',
    );
    expect(why, findsOneWidget);
    // Its own line: a hint would be hidden behind what was typed.
    expect(
      find.ancestor(of: why, matching: find.byType(TextField)),
      findsNothing,
    );
  });

  testWidgets('inserts an emoji', (tester) async {
    await pumpChat(tester, _composer());
    await tester.enterText(find.byType(TextField), 'Danke ');
    await tester.tap(find.byTooltip('Emoji einfügen'));
    await tester.pumpAndSettle();
    await tester.tap(find.byTooltip('Erhobene Hände'));
    await tester.pumpAndSettle();
    expect(_text(tester), 'Danke 🙌');
  });

  testWidgets('links a visit, takes it back and sends it', (tester) async {
    final sent = <ChatDraft>[];
    await pumpChat(tester, _composer(onSend: sent.add));

    Future<void> link() async {
      await tester.tap(find.byTooltip('Einsatz verknüpfen'));
      await tester.pumpAndSettle();
      await tester.tap(find.byType(TextField).last);
      await tester.pumpAndSettle();
      await tester.tap(find.textContaining('Hauswirtschaft').last);
      await tester.pumpAndSettle();
    }

    await link();
    expect(find.byType(ChatVisitCard), findsOneWidget);
    await tester.tap(find.byTooltip('Einsatzverweis entfernen'));
    await tester.pump();
    expect(find.byType(ChatVisitCard), findsNothing);

    await link();
    await tester.enterText(find.byType(TextField), 'Wer kann?');
    await tester.pump();
    await tester.tap(find.byTooltip('Senden'));
    await tester.pump();
    expect(sent.single.visit, same(_visit));
    expect(find.byType(ChatVisitCard), findsNothing);
  });

  testWidgets('the visit picker retries a failed load and says when empty', (
    tester,
  ) async {
    var calls = 0;
    await pumpChat(
      tester,
      _composer(
        loadVisits: () async {
          if (calls++ == 0) throw Exception('weg');
          return const [];
        },
      ),
    );
    await tester.tap(find.byTooltip('Einsatz verknüpfen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Erneut versuchen'));
    await tester.pumpAndSettle();
    expect(find.byType(EmptyState), findsOneWidget);
  });

  testWidgets('offers no visit link without visits to choose from', (
    tester,
  ) async {
    await pumpChat(tester, _composer(loadVisits: null));
    expect(find.byTooltip('Einsatz verknüpfen'), findsNothing);
  });

  testWidgets('is disabled in an archived room', (tester) async {
    await pumpChat(tester, _composer(archived: true));
    expect(tester.widget<TextField>(find.byType(TextField)).enabled, false);
    expect(
      find.text('Dieser Raum ist archiviert. Der Verlauf bleibt lesbar.'),
      findsOneWidget,
    );
    for (final tooltip in [
      'Person erwähnen',
      'Einsatz verknüpfen',
      'Emoji einfügen',
      'Senden',
    ]) {
      expect(_enabled(tester, tooltip), false, reason: tooltip);
    }
  });
}
