import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/chat_conversation_view.dart';
import 'package:nahbar/chat_models.dart';
import 'package:nahbar/chat_rooms.dart';
import 'package:nahbar/router.dart';
import 'package:uuid/uuid.dart';

import 'story.dart';

void main() {
  setUpStories();

  // Story: chat: Erwähnung
  testWidgets('a mention counts on the room and the chat tab', (tester) async {
    tester.view.physicalSize = const Size(390, 844);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final carer = await storyApi('feld@matthias.de');
    final me = await carer.me();
    final before = await carer.staffChat.counters();

    final lead = (await storyApi('team@matthias.de')).staffChat;
    final room = (await lead.rooms()).firstWhere((r) => r.name == 'Frühdienst');
    final text = '@${me.name} kannst du Donnerstag? ${const Uuid().v4()}';
    await lead.send(
      room.id,
      const Uuid().v4(),
      ChatDraft(
        text: text,
        mentions: [
          ChatMention(
            personId: me.id,
            name: me.name,
            start: 0,
            end: me.name.length + 1,
          ),
        ],
      ),
    );

    await signIn(tester, 'feld@matthias.de');
    appRouter.go('/field');
    final mentions = before.mentions + 1;
    await pumpUntil(
      tester,
      () => appState.chatStore!.mentions == mentions,
      'the mention count beside „Chat“',
    );
    // The bell stays as it was: the chat writes no notices.
    final notices = appState.notices.length;

    await tester.tap(find.text('Chat'));
    final entry = find.ancestor(
      of: find.text('Frühdienst'),
      matching: find.byType(ChatRoomEntry),
    );
    await pumpUntilFound(tester, entry);
    expect(
      find.descendant(
        of: entry,
        matching: find.text('${before.rooms[room.id]!.mentions + 1}'),
      ),
      findsOneWidget,
    );

    await tester.tap(entry);
    await pumpUntilFound(tester, find.byType(ChatConversationView));
    await pumpUntilFound(
      tester,
      find.textContaining('kannst du Donnerstag?', findRichText: true),
    );
    await pumpUntil(
      tester,
      () => appState.chatStore!.room(room.id)?.mentions == 0,
      'the room to be read',
    );
    expect(appState.notices, hasLength(notices));

    await tester.tap(find.byType(BackButton));
    await pumpUntilFound(tester, entry);
    expect(find.byType(ChatRoomList), findsOneWidget);
  });
}
