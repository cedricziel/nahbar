import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/chat_store.dart';
import 'package:nahbar/router.dart';

import 'story.dart';

void main() {
  setUpStories();

  // Story: chat: Raum mit ausgewählten Personen
  testWidgets('Raum mit ausgewählten Personen', (tester) async {
    final name = 'Frühdienst ${DateTime.now().millisecondsSinceEpoch}';
    await signIn(tester, 'team@matthias.de');
    appRouter.go('/chat');

    final create = find.text('Neuer Raum');
    await pumpUntilFound(tester, create);
    await tester.tap(create);
    final nameField = find.widgetWithText(TextField, 'Name');
    await pumpUntilFound(tester, nameField);
    await tester.enterText(nameField, name);
    await tester.tap(find.text('Bestimmte Personen'));
    for (final person in ['Petra', 'Demo']) {
      final search = find.widgetWithText(TextField, 'Person suchen');
      await pumpUntilFound(tester, search);
      await tester.ensureVisible(search);
      await tester.tap(search);
      await tester.enterText(search, person);
      final option = find
          .ancestor(
            of: find.textContaining('$person '),
            matching: find.byType(MenuItemButton),
          )
          .hitTestable();
      await pumpUntilFound(tester, option);
      await tester.tap(option.first);
      await tester.pump(const Duration(milliseconds: 500));
    }
    await pumpUntilFound(tester, find.textContaining('3 Personen sind sofort'));
    await tester.tap(find.text('Raum anlegen'));
    await pumpUntilFound(tester, find.text('3 Personen'));

    final creator = await storyApi('team@matthias.de');
    final rooms = await creator.staffChat.rooms();
    final room = rooms.singleWhere((room) => room.name == name);
    final members = await creator.staffChat.members(room.id);
    expect(members, hasLength(3));

    final others = await storyApi('feld@matthias.de');
    expect(
      (await others.staffChat.rooms()).map((room) => room.name),
      isNot(contains(name)),
    );
  });

  // Story: chat: Keine Teams zur Auswahl
  testWidgets('Keine Teams zur Auswahl', (tester) async {
    await signIn(tester, 'team@matthias.de');
    appRouter.go('/chat');
    final create = find.text('Neuer Raum');
    await pumpUntilFound(tester, create);
    await tester.tap(create);
    await pumpUntilFound(tester, find.text('Wer ist automatisch dabei?'));

    for (final kind in [
      'Alle Mitarbeitenden',
      'Bestimmte Rollen',
      'Bestimmte Personen',
    ]) {
      expect(find.text(kind), findsOneWidget);
    }
    expect(find.byType(RadioListTile<ChatMembership>), findsNWidgets(3));
    expect(find.textContaining('Teams'), findsNothing);
  });

  // Story: chat: Betreuungskraft legt einen Raum an
  testWidgets('Betreuungskraft legt einen Raum an', (tester) async {
    await signIn(tester, 'feld@matthias.de');
    appRouter.go('/chat');
    await pumpUntilFound(tester, find.text('Allgemein'));
    expect(find.text('Neuer Raum'), findsNothing);

    final api = await storyApi('feld@matthias.de');
    await expectLater(
      api.staffChat.createRoom(
        const ChatRoomDraft(name: 'Ohne Recht', membership: ChatMembership.all),
      ),
      throwsA(isA<ApiError>().having((e) => e.status, 'status', 403)),
    );
  });

  // Story: chat: Raum für alle öffnen
  testWidgets('Raum für alle öffnen', (tester) async {
    final nicole = await storyApi('team@matthias.de');
    final id = await nicole.staffChat.createRoom(
      ChatRoomDraft(
        name: 'Frühdienst ${DateTime.now().millisecondsSinceEpoch}',
        membership: ChatMembership.people,
        personIds: const [],
      ),
    );
    await signIn(tester, 'team@matthias.de');
    appRouter.go('/chat/$id');

    final menu = find.byTooltip('Aktionen zum Raum');
    await pumpUntilFound(tester, menu);
    await tester.tap(menu);
    await pumpUntilFound(tester, find.text('Raum ändern'));
    await tester.tap(find.text('Raum ändern'));
    final everyone = find.text('Alle Mitarbeitenden');
    await pumpUntilFound(tester, everyone);
    await tester.tap(everyone);
    await tester.pump();
    await tester.tap(find.text('Speichern'));
    await pumpUntilFound(
      tester,
      find.text('Alle Mitarbeitenden sehen dann den bisherigen Verlauf.'),
    );
    await tester.tap(find.text('Für alle öffnen'));

    final opened =
        '${appState.chatStore!.me.name} hat den Raum für alle Mitarbeitenden '
        'geöffnet';
    await pumpUntilFound(tester, find.textContaining(opened));
    final page = await nicole.staffChat.messages(id);
    expect(page.entries.whereType<ChatRoomNoteView>().last.text, opened);
    expect(
      (await nicole.staffChat.rooms())
          .singleWhere((room) => room.id == id)
          .membership,
      ChatMembership.all,
    );
  });
}
