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
    expect(sent.single.mentions.map((p) => p.id), ['pl']);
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
    expect(sent.single.mentions.map((p) => p.id), ['ab']);
  });

  testWidgets('inserts an emoji', (tester) async {
    await pumpChat(tester, _composer());
    await tester.enterText(find.byType(TextField), 'Danke ');
    await tester.tap(find.byTooltip('Emoji einfügen'));
    await tester.pumpAndSettle();
    await tester.tap(find.byTooltip('🙌'));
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
