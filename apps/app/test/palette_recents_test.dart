import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/palette/palette_index.dart';
import 'package:nahbar/palette/palette_panel.dart';
import 'package:nahbar/palette/palette_recents.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/palette_app.dart';

Finder get field => find.descendant(
  of: find.byType(PalettePanel),
  matching: find.byType(TextField),
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    playRole('office');
  });
  tearDown(() => playRole('office'));

  group('storage', () {
    test('the latest entry comes first and repeats move up', () async {
      final recents = PaletteRecents();
      await recents.record('u1', '/clients');
      await recents.record('u1', '/budgets');
      await recents.record('u1', '/clients');

      expect(await recents.load('u1'), ['/clients', '/budgets']);
    });

    test('keeps the eight latest', () async {
      final recents = PaletteRecents();
      for (var i = 0; i < 12; i++) {
        await recents.record('u1', 'k$i');
      }

      final kept = await recents.load('u1');
      expect(kept, hasLength(8));
      expect(kept.first, 'k11');
    });

    test('is kept per user and survives a new instance', () async {
      await PaletteRecents().record('u1', '/clients');
      await PaletteRecents().record('u2', '/budgets');

      expect(await PaletteRecents().load('u1'), ['/clients']);
      expect(await PaletteRecents().load('u2'), ['/budgets']);
    });

    test('clearing removes every user’s entries', () async {
      final recents = PaletteRecents();
      await recents.record('u1', '/clients');
      await recents.record('u2', '/budgets');
      await SharedPreferences.getInstance().then(
        (p) => p.setString('other', 'x'),
      );

      await recents.clearAll();

      expect(await recents.load('u1'), isEmpty);
      expect(await recents.load('u2'), isEmpty);
      final prefs = await SharedPreferences.getInstance();
      expect(prefs.getString('other'), 'x');
    });
  });

  group('index', () {
    test('lists recent entries first, then pages and actions', () {
      final client = appState.clients.first;
      final groups = PaletteIndex(appState)
          .query('', recent: ['/clients/${client.id}', '/budgets']);

      expect(groups.map((g) => g.title), [
        'Zuletzt geöffnet',
        'Seiten',
        'Aktionen',
      ]);
      expect(groups.first.hits.map((h) => h.item.title), [
        client.name,
        'Budgetsteuerung',
      ]);
    });

    test('drops entries that no longer exist or the role may not open', () {
      playRole('teamlead');
      final invoice = appState.invoices.first;
      final groups = PaletteIndex(appState)
          .query('', recent: ['/invoices/${invoice.id}', '/clients/nope']);

      expect(groups.map((g) => g.title), ['Seiten', 'Aktionen']);
    });

    test('shows no recents while searching', () {
      final groups = PaletteIndex(appState)
          .query('kunden', recent: ['/budgets']);

      expect(groups.map((g) => g.title), isNot(contains('Zuletzt geöffnet')));
    });
  });

  group('in the palette', () {
    Future<void> openClient(WidgetTester tester) async {
      await tester.tap(find.text('open palette'));
      await tester.pumpAndSettle();
      await tester.enterText(field, appState.clients.first.name);
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();
    }

    testWidgets('an opened client shows up first the next time', (
      tester,
    ) async {
      await pumpPaletteApp(tester);
      await openClient(tester);

      await tester.tap(find.text('open palette'));
      await tester.pumpAndSettle();

      expect(find.text('Zuletzt geöffnet'), findsOneWidget);
      expect(find.text(appState.clients.first.name), findsOneWidget);
    });

    testWidgets('a context action remembers the entry, not the action', (
      tester,
    ) async {
      await pumpPaletteApp(tester);
      await tester.tap(find.text('open palette'));
      await tester.pumpAndSettle();
      await tester.enterText(field, appState.clients.first.name);
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.arrowRight);
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();

      await tester.tap(find.text('open palette'));
      await tester.pumpAndSettle();

      expect(find.text('Zuletzt geöffnet'), findsOneWidget);
      expect(find.text(appState.clients.first.name), findsOneWidget);
    });

    // Story: befehlspalette: Abmelden
    testWidgets('signing out clears them', (tester) async {
      await pumpPaletteApp(tester);
      await openClient(tester);
      expect(await PaletteRecents().load(paletteUser(appState)), isNotEmpty);

      await tester.tap(find.text('open palette'));
      await tester.pumpAndSettle();
      await tester.enterText(field, 'abmelden');
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();
      await tester.runAsync(
        () => Future<void>.delayed(const Duration(milliseconds: 300)),
      );
      await tester.pumpAndSettle();

      final prefs = await SharedPreferences.getInstance();
      expect(
        prefs.getKeys().where((k) => k.startsWith('nahbar.palette')),
        isEmpty,
      );
    });
  });
}
