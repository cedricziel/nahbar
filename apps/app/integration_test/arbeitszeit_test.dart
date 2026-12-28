import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';

import 'story.dart';

void main() {
  setUpStories();

  // Story: arbeitszeit: Arbeitstag in der App starten
  testWidgets('Arbeitstag in der App starten', (tester) async {
    await signIn(tester, 'feld@matthias.de');
    final home = find.widgetWithText(FilledButton, 'Von zu Hause starten');
    final office = find.widgetWithText(FilledButton, 'Vom Büro starten');
    await pumpUntilFound(tester, home);
    expect(office, findsOneWidget);

    await tester.ensureVisible(home);
    await tester.tap(home);
    final running = find.textContaining('Arbeitszeit läuft seit');
    await pumpUntilFound(tester, running);
    expect(find.textContaining('(Zuhause)'), findsOneWidget);
    final end = find.widgetWithText(OutlinedButton, 'Arbeitstag beenden');
    expect(end, findsOneWidget);

    await tester.ensureVisible(end);
    await tester.tap(end);
    await pumpUntilFound(tester, find.textContaining('Arbeitstag beendet um'));
  });
}
