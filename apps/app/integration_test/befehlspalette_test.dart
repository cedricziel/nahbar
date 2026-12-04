import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/palette/palette_panel.dart';
import 'package:nahbar/router.dart';

import 'story.dart';

void main() {
  setUpStories();

  String location() => appRouter.routerDelegate.currentConfiguration.uri.path;

  // Story: befehlspalette: Kürzel auf einer Detailseite
  testWidgets('Kürzel auf einer Detailseite', (tester) async {
    await signIn(tester, 'demo@matthias.de');
    await pumpUntil(tester, () => appState.clients.isNotEmpty, 'clients');
    appRouter.go('/clients/${appState.clients.first.id}');
    await pumpUntilFound(tester, find.text(appState.clients.first.name).first);

    await tester.sendKeyDownEvent(LogicalKeyboardKey.controlLeft);
    await tester.sendKeyEvent(LogicalKeyboardKey.keyK);
    await tester.sendKeyUpEvent(LogicalKeyboardKey.controlLeft);
    await pumpUntilFound(tester, find.byType(PalettePanel));
    expect(find.byType(PalettePanel), findsOneWidget);
  });

  // Story: befehlspalette: Mit der Tastatur öffnen
  testWidgets('Mit der Tastatur öffnen', (tester) async {
    await signIn(tester, 'demo@matthias.de');
    await pumpUntil(tester, () => appState.clients.isNotEmpty, 'clients');
    final client = appState.clients.first;

    await tester.sendKeyEvent(LogicalKeyboardKey.slash);
    await pumpUntilFound(tester, find.byType(PalettePanel));
    await tester.enterText(find.byType(TextField).last, client.lastName);
    await tester.pump(const Duration(milliseconds: 300));
    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    await pumpUntil(
      tester,
      () => location().startsWith('/clients/'),
      'client page',
    );
    expect(location(), startsWith('/clients/'));
  });
}
