import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/palette/palette_panel.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:nahbar/screens/global_search.dart';
import 'package:nahbar/screens/shell.dart';
import 'package:nahbar/theme.dart';

import 'support/palette_app.dart';

Future<void> chord(WidgetTester tester, LogicalKeyboardKey modifier) async {
  await tester.sendKeyDownEvent(modifier);
  await tester.sendKeyEvent(LogicalKeyboardKey.keyK);
  await tester.sendKeyUpEvent(modifier);
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    playRole('office');
  });
  tearDown(() => playRole('office'));

  group('shortcuts', () {
    testWidgets('Ctrl+K opens the palette', (tester) async {
      await pumpPaletteApp(tester);
      await chord(tester, LogicalKeyboardKey.controlLeft);
      expect(find.byType(PalettePanel), findsOneWidget);
    });

    testWidgets('⌘K opens the palette', (tester) async {
      await pumpPaletteApp(tester);
      await chord(tester, LogicalKeyboardKey.metaLeft);
      expect(find.byType(PalettePanel), findsOneWidget);
    });

    testWidgets('a slash opens it when no text field has focus', (
      tester,
    ) async {
      await pumpPaletteApp(tester);
      await tester.sendKeyEvent(LogicalKeyboardKey.slash);
      await tester.pumpAndSettle();
      expect(find.byType(PalettePanel), findsOneWidget);
    });

    // Story: befehlspalette: Schrägstrich beim Tippen
    testWidgets('a slash in a text field stays a character', (tester) async {
      await pumpPaletteApp(tester);
      await tester.tap(find.byKey(const Key('page-field')));
      await tester.pump();

      await tester.sendKeyEvent(LogicalKeyboardKey.slash);
      await tester.pumpAndSettle();

      expect(find.byType(PalettePanel), findsNothing);
    });

    testWidgets('works on a detail page too', (tester) async {
      await pumpPaletteApp(tester, at: '/clients/c1');
      await chord(tester, LogicalKeyboardKey.controlLeft);
      expect(find.byType(PalettePanel), findsOneWidget);
    });

    testWidgets('a second press while it is open opens nothing more', (
      tester,
    ) async {
      await pumpPaletteApp(tester);
      await chord(tester, LogicalKeyboardKey.controlLeft);
      await chord(tester, LogicalKeyboardKey.controlLeft);
      expect(find.byType(PalettePanel), findsOneWidget);
    });

    testWidgets('stays closed on the login page', (tester) async {
      await pumpPaletteApp(tester, at: '/login');
      await chord(tester, LogicalKeyboardKey.controlLeft);
      expect(find.byType(PalettePanel), findsNothing);
    });

    for (final (role, path) in [('field', '/field'), ('field', '/visits/v3')]) {
      testWidgets('stays closed for $role on $path', (tester) async {
        playRole(role);
        await pumpPaletteApp(tester, at: path);
        await chord(tester, LogicalKeyboardKey.controlLeft);
        expect(find.byType(PalettePanel), findsNothing);
      });
    }
  });

  group('top bar', () {
    Future<void> showShell(WidgetTester tester, double width) async {
      tester.view.physicalSize = Size(width, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: const AdminShell(location: '/dashboard', child: SizedBox()),
        ),
      );
    }

    testWidgets('the search field opens the palette and names the shortcut', (
      tester,
    ) async {
      await showShell(tester, 1400);
      expect(find.text('Strg K'), findsOneWidget);

      await tester.tap(find.byType(GlobalSearch));
      await tester.pumpAndSettle();

      expect(find.byType(PalettePanel), findsOneWidget);
    });

    testWidgets('a compact top bar has a search icon instead', (tester) async {
      await showShell(tester, 700);
      expect(find.byType(GlobalSearch), findsNothing);

      await tester.tap(find.byTooltip('Suche'));
      await tester.pumpAndSettle();

      expect(find.byType(PalettePanel), findsOneWidget);
    });
  });
}
