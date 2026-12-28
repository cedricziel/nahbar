import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/palette/palette_panel.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:nahbar/screens/global_search.dart';
import 'package:nahbar/screens/shell.dart';
import 'package:nahbar/theme.dart';

import 'support/palette_app.dart';

Future<void> chord(
  WidgetTester tester,
  LogicalKeyboardKey modifier, [
  LogicalKeyboardKey key = LogicalKeyboardKey.keyK,
]) async {
  await tester.sendKeyDownEvent(modifier);
  await tester.sendKeyEvent(key);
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

    group('on a page with a table search', () {
      EditableText search(WidgetTester tester) => tester.widget(
        find.descendant(
          of: find.byType(FilterSearchField),
          matching: find.byType(EditableText),
        ),
      );

      // Story: befehlspalette: Tabellensuche fokussieren
      testWidgets('a slash focuses the table search', (tester) async {
        await pumpPaletteApp(tester, at: '/clients');
        await tester.sendKeyEvent(LogicalKeyboardKey.slash);
        await tester.pumpAndSettle();
        expect(search(tester).focusNode.hasFocus, isTrue);
        expect(find.byType(PalettePanel), findsNothing);
      });

      for (final modifier in [
        LogicalKeyboardKey.controlLeft,
        LogicalKeyboardKey.metaLeft,
      ]) {
        testWidgets('${modifier.keyLabel}+F focuses it and selects its text', (
          tester,
        ) async {
          await pumpPaletteApp(tester, at: '/clients');
          await tester.enterText(find.byType(FilterSearchField), 'berger');
          await tester.tap(find.byKey(const Key('page-field')));
          await tester.pump();
          await chord(tester, modifier, LogicalKeyboardKey.keyF);
          expect(search(tester).focusNode.hasFocus, isTrue);
          expect(
            search(tester).controller.selection,
            const TextSelection(baseOffset: 0, extentOffset: 6),
          );
        });
      }

      testWidgets('Ctrl+K still opens the palette', (tester) async {
        await pumpPaletteApp(tester, at: '/clients');
        await chord(tester, LogicalKeyboardKey.controlLeft);
        expect(find.byType(PalettePanel), findsOneWidget);
      });

      testWidgets('a covered table keeps its focus out of reach', (
        tester,
      ) async {
        final router = await pumpPaletteApp(tester, at: '/clients');
        router.push('/clients/c1');
        await tester.pumpAndSettle();
        await tester.sendKeyEvent(LogicalKeyboardKey.slash);
        await tester.pumpAndSettle();
        expect(find.byType(PalettePanel), findsOneWidget);
      });
    });

    testWidgets('Ctrl+F stays unhandled without a table search', (
      tester,
    ) async {
      await pumpPaletteApp(tester);
      await tester.sendKeyDownEvent(LogicalKeyboardKey.controlLeft);
      expect(await tester.sendKeyEvent(LogicalKeyboardKey.keyF), isFalse);
      await tester.sendKeyUpEvent(LogicalKeyboardKey.controlLeft);
      expect(find.byType(PalettePanel), findsNothing);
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
