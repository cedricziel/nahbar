import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/main.dart';
import 'package:nahbar/palette/palette_panel.dart';
import 'package:nahbar/router.dart';

import 'story.dart';

void main() {
  setUpStories();

  String location() => appRouter.state.uri.path;

  // The live client detail loads absences during build and triggers a Flutter
  // assertion. Use demo clients to exercise the palette on the same route.
  Future<void> openDemoOffice(WidgetTester tester) async {
    appState.openDemo();
    await tester.pumpWidget(const NahbarApp());
    appRouter.go('/dashboard');
    await pumpUntil(tester, () => location() == '/dashboard', 'overview');
  }

  // Story: befehlspalette: Kürzel auf einer Detailseite
  testWidgets('Kürzel auf einer Detailseite', (tester) async {
    await openDemoOffice(tester);
    appRouter.go('/clients/${appState.clients.first.id}');
    await pumpUntil(
      tester,
      () => location().startsWith('/clients/'),
      'client page',
    );

    await tester.sendKeyDownEvent(LogicalKeyboardKey.controlLeft);
    await tester.sendKeyEvent(LogicalKeyboardKey.keyK);
    await tester.sendKeyUpEvent(LogicalKeyboardKey.controlLeft);
    await pumpUntilFound(tester, find.byType(PalettePanel));
    expect(find.byType(PalettePanel), findsOneWidget);
  });

  // Story: befehlspalette: Mit der Tastatur öffnen
  testWidgets('Mit der Tastatur öffnen', (tester) async {
    await openDemoOffice(tester);
    final client = appState.clients.first;

    await tester.sendKeyEvent(LogicalKeyboardKey.slash);
    await pumpUntilFound(tester, find.byType(PalettePanel));
    await tester.enterText(find.byType(TextField).last, client.name);
    await tester.pump(const Duration(milliseconds: 300));
    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    await pumpUntil(
      tester,
      () => location().startsWith('/clients/'),
      'client page',
    );
    expect(location(), startsWith('/clients/'));
  });

  Finder inPalette(String text) =>
      find.descendant(of: find.byType(PalettePanel), matching: find.text(text));

  Future<void> openPaletteWith(WidgetTester tester, String query) async {
    await tester.sendKeyEvent(LogicalKeyboardKey.slash);
    await pumpUntilFound(tester, find.byType(PalettePanel));
    await tester.enterText(find.byType(TextField).last, query);
    await tester.pump(const Duration(milliseconds: 300));
  }

  // Story: befehlspalette: Aktion ausführen
  testWidgets('Aktion ausführen', (tester) async {
    await signIn(tester, 'demo@matthias.de');
    await pumpUntil(tester, () => appState.clients.isNotEmpty, 'clients');

    await openPaletteWith(tester, 'neuer kunde');
    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    await pumpUntilFound(tester, find.text('Neuen Kunden anlegen'));
  });

  // Story: befehlspalette: Teamleitung
  testWidgets('Teamleitung', (tester) async {
    await signIn(tester, 'team@matthias.de');
    await pumpUntil(tester, () => appState.clients.isNotEmpty, 'clients');

    await openPaletteWith(tester, 'rechnung');
    expect(inPalette('Neue Rechnung'), findsNothing);
    expect(inPalette('Abrechnung je Kostenträger'), findsNothing);
  });

  // Story: befehlspalette: Nur Befehle
  testWidgets('Nur Befehle', (tester) async {
    await signIn(tester, 'demo@matthias.de');
    await pumpUntil(tester, () => appState.clients.isNotEmpty, 'clients');

    await openPaletteWith(tester, '> kunde');
    expect(inPalette('Neuer Kunde'), findsOneWidget);
    expect(inPalette(appState.clients.first.name), findsNothing);
  });

  // Story: befehlspalette: Zuletzt geöffneten Kunden wiederfinden
  testWidgets('Zuletzt geöffneten Kunden wiederfinden', (tester) async {
    await openDemoOffice(tester);
    final client = appState.clients.first;

    await openPaletteWith(tester, client.name);
    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    await pumpUntil(
      tester,
      () => location().startsWith('/clients/'),
      'client page',
    );
    await tester.sendKeyEvent(LogicalKeyboardKey.slash);
    await pumpUntilFound(tester, find.byType(PalettePanel));
    await pumpUntilFound(tester, inPalette('Zuletzt geöffnet'));
    expect(inPalette(client.name), findsOneWidget);
  });

  // Story: befehlspalette: Morgen im Dienstplan
  testWidgets('Morgen im Dienstplan', (tester) async {
    await signIn(tester, 'demo@matthias.de');
    await pumpUntil(tester, () => appState.clients.isNotEmpty, 'clients');

    await openPaletteWith(tester, 'morgen');
    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    await pumpUntil(tester, () => location() == '/schedule', 'schedule');
    await pumpUntilFound(tester, find.text('Dienstplan'));
    expect(appRouter.state.uri.queryParameters['date'], isNotNull);
  });

  // Story: befehlspalette: Überfällige Rechnungen
  testWidgets('Überfällige Rechnungen', (tester) async {
    await signIn(tester, 'demo@matthias.de');
    await pumpUntil(tester, () => appState.clients.isNotEmpty, 'clients');

    await openPaletteWith(tester, 'überfällig');
    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    await pumpUntil(tester, () => location() == '/invoices', 'invoices');
    await pumpUntilFound(tester, find.text('Überfällig'));
    expect(
      appRouter
          .routerDelegate
          .currentConfiguration
          .uri
          .queryParameters['status'],
      'overdue',
    );
  });
}
