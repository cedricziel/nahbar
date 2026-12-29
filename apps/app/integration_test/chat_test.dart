import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/router.dart';

import 'story.dart';

void main() {
  setUpStories();

  // Story: chat: Raum mit ausgewählten Personen
  testWidgets('Raum mit ausgewählten Personen', (tester) async {
    final name = 'Frühdienst ${DateTime.now().millisecondsSinceEpoch}';
    await signIn(tester, 'demo@matthias.de');
    appRouter.go('/chat');

    final create = find.text('Neuer Raum');
    await pumpUntilFound(tester, create);
    await tester.tap(create);
    final nameField = find.widgetWithText(TextField, 'Name');
    await pumpUntilFound(tester, nameField);
    await tester.enterText(nameField, name);
    await tester.tap(find.text('Bestimmte Personen'));
    for (final person in ['Petra', 'Thomas']) {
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

    final creator = await storyApi('demo@matthias.de');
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
}
