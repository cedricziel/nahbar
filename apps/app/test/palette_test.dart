import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/palette/palette_index.dart';
import 'package:nahbar/palette/palette_item.dart';
import 'package:nahbar/palette/palette_panel.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/palette_app.dart';

Future<void> openPaletteIn(WidgetTester tester) async {
  await tester.tap(find.text('open palette'));
  await tester.pumpAndSettle();
}

Future<void> press(WidgetTester tester, LogicalKeyboardKey key) async {
  await tester.sendKeyEvent(key);
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    playRole('office');
  });
  tearDown(() => playRole('office'));

  testWidgets('opens with a focused search field and lists the pages', (
    tester,
  ) async {
    await pumpPaletteApp(tester);
    await openPaletteIn(tester);

    expect(find.byType(PalettePanel), findsOneWidget);
    final field = tester.widget<TextField>(
      find.descendant(
        of: find.byType(PalettePanel),
        matching: find.byType(TextField),
      ),
    );
    expect(field.focusNode?.hasFocus ?? field.autofocus, isTrue);
    expect(find.text('Seiten'), findsOneWidget);
    expect(find.text('Übersicht'), findsOneWidget);
    expect(find.text('Esc'), findsOneWidget);
  });

  testWidgets('groups hits by section and highlights the match', (
    tester,
  ) async {
    await pumpPaletteApp(tester);
    final client = appState.clients.first;
    await openPaletteIn(tester);

    await tester.enterText(
      find.descendant(
        of: find.byType(PalettePanel),
        matching: find.byType(TextField),
      ),
      client.lastName.toUpperCase(),
    );
    await tester.pumpAndSettle();

    expect(find.text('Kunden'), findsWidgets);
    final marked = <String>[];
    for (final text in tester.widgetList<RichText>(find.byType(RichText))) {
      text.text.visitChildren((span) {
        if (span is TextSpan && span.style?.fontWeight == FontWeight.w800) {
          marked.add(span.text!.toLowerCase());
        }
        return true;
      });
    }
    expect(marked, contains(client.lastName.toLowerCase()));
  });

  testWidgets('the arrow keys move the selection and Enter opens it', (
    tester,
  ) async {
    final router = await pumpPaletteApp(tester);
    await openPaletteIn(tester);

    await press(tester, LogicalKeyboardKey.arrowDown);
    await press(tester, LogicalKeyboardKey.enter);

    expect(find.byType(PalettePanel), findsNothing);
    expect(locationOf(router), '/clients');
  });

  testWidgets('Home and End jump to the first and last entry', (tester) async {
    final router = await pumpPaletteApp(tester);
    await openPaletteIn(tester);
    await tester.enterText(
      find.descendant(
        of: find.byType(PalettePanel),
        matching: find.byType(TextField),
      ),
      '>',
    );
    await tester.pumpAndSettle();

    await press(tester, LogicalKeyboardKey.end);
    await press(tester, LogicalKeyboardKey.enter);

    expect(locationOf(router), '/settings');

    await openPaletteIn(tester);
    await press(tester, LogicalKeyboardKey.end);
    await press(tester, LogicalKeyboardKey.home);
    await press(tester, LogicalKeyboardKey.enter);

    // The page opened first now heads the recents.
    expect(locationOf(router), '/settings');
    expect(find.byType(PalettePanel), findsNothing);
  });

  testWidgets('the selection never leaves the list', (tester) async {
    final router = await pumpPaletteApp(tester);
    await openPaletteIn(tester);

    await press(tester, LogicalKeyboardKey.arrowUp);
    await press(tester, LogicalKeyboardKey.enter);

    expect(locationOf(router), '/dashboard');
  });

  testWidgets('Escape closes the palette without opening anything', (
    tester,
  ) async {
    final router = await pumpPaletteApp(tester, at: '/clients/c1');
    await openPaletteIn(tester);

    await press(tester, LogicalKeyboardKey.escape);

    expect(find.byType(PalettePanel), findsNothing);
    expect(locationOf(router), '/clients/c1');
  });

  testWidgets('a tap opens a hit and a record keeps Back', (tester) async {
    final router = await pumpPaletteApp(tester);
    final client = appState.clients.first;
    await openPaletteIn(tester);
    await tester.enterText(
      find.descendant(
        of: find.byType(PalettePanel),
        matching: find.byType(TextField),
      ),
      client.lastName,
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text(client.name).first);
    await tester.pumpAndSettle();

    expect(locationOf(router), '/clients/${client.id}');
    expect(router.canPop(), isTrue);
  });

  // Story: befehlspalette: Keine Treffer
  testWidgets('says so when nothing matches', (tester) async {
    await pumpPaletteApp(tester);
    await openPaletteIn(tester);

    await tester.enterText(
      find.descendant(
        of: find.byType(PalettePanel),
        matching: find.byType(TextField),
      ),
      'qqqzzz',
    );
    await tester.pumpAndSettle();

    expect(find.text('Keine Treffer für „qqqzzz“'), findsOneWidget);
  });

  testWidgets('every entry is labelled with its section and title', (
    tester,
  ) async {
    final semantics = tester.ensureSemantics();
    await pumpPaletteApp(tester);
    await openPaletteIn(tester);

    expect(find.bySemanticsLabel(RegExp('^Seiten: Termine')), findsOneWidget);
    semantics.dispose();
  });

  // Story: befehlspalette: Rangfolge über Gruppen
  test('Mitarbeitende stehen als Gruppe vor Kunden', () {
    final groups = PaletteIndex(appState)
        .query('berger', now: DateTime(2026, 12, 7));
    final sections = [for (final group in groups) group.section];

    expect(sections, contains(PaletteSection.employees));
    expect(sections, contains(PaletteSection.clients));
    expect(
      sections.indexOf(PaletteSection.employees),
      lessThan(sections.indexOf(PaletteSection.clients)),
    );
  });
}
