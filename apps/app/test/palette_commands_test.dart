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

List<String> actionsFor(String role) {
  playRole(role);
  return [
    for (final hit in PaletteIndex(appState).query('>').expand((g) => g.hits))
      if (hit.item.section == PaletteSection.actions) hit.item.title,
  ];
}

Iterable<PaletteSection> sectionsOf(String query) =>
    PaletteIndex(appState)
        .query(query)
        .expand((g) => g.hits)
        .map((h) => h.item.section)
        .toSet();

Future<void> runCommand(WidgetTester tester, String query) async {
  await tester.tap(find.text('open palette'));
  await tester.pumpAndSettle();
  await tester.enterText(
    find.descendant(
      of: find.byType(PalettePanel),
      matching: find.byType(TextField),
    ),
    query,
  );
  await tester.pumpAndSettle();
  await tester.sendKeyEvent(LogicalKeyboardKey.enter);
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    playRole('office');
  });
  tearDown(() => playRole('office'));

  group('commands per role', () {
    test('the office has every action', () {
      expect(actionsFor('office'), [
        'Neuer Kunde',
        'Neue Rechnung',
        'Monat abrechnen',
        'Einsatz planen',
        'Einsatz nachtragen',
        'Urlaub eintragen',
        'Passwort ändern',
        'Abmelden',
      ]);
    });

    test('a team lead cannot create clients or invoices', () {
      expect(actionsFor('teamlead'), [
        'Einsatz planen',
        'Urlaub eintragen',
        'Passwort ändern',
        'Abmelden',
      ]);
    });
  });

  group('prefixes', () {
    test('> lists commands only, pages included', () {
      expect(sectionsOf('>'), {PaletteSection.actions, PaletteSection.pages});
      expect(sectionsOf('> kunde'), {
        PaletteSection.actions,
        PaletteSection.pages,
      });
    });

    test('@ finds people only', () {
      final client = appState.clients.first;
      final found = sectionsOf('@${client.lastName}');
      expect(found, contains(PaletteSection.clients));
      expect(found, isNot(contains(PaletteSection.invoices)));
      expect(found, isNot(contains(PaletteSection.pages)));
    });

    test('# finds invoices only', () {
      final invoice = appState.invoices.first;
      expect(sectionsOf('#${invoice.number}'), {PaletteSection.invoices});
    });

    test('a bare @ or # lists nothing until a name follows', () {
      expect(PaletteIndex(appState).query('@'), isEmpty);
      expect(PaletteIndex(appState).query('#'), isEmpty);
    });

    test('searching for a command word finds the action', () {
      final titles = PaletteIndex(appState)
          .query('anlegen')
          .expand((g) => g.hits)
          .map((h) => h.item.title);
      expect(titles, contains('Neuer Kunde'));
    });
  });

  group('running a command', () {
    testWidgets('Neuer Kunde opens the client dialog', (tester) async {
      await pumpPaletteApp(tester);
      await runCommand(tester, 'neuer kunde');
      expect(find.text('Neuen Kunden anlegen'), findsOneWidget);
    });

    testWidgets('Neue Rechnung opens the invoice dialog', (tester) async {
      await pumpPaletteApp(tester);
      await runCommand(tester, 'neue rechnung');
      expect(find.text('Rechnung erstellen'), findsWidgets);
    });

    testWidgets('Einsatz planen opens the schedule', (tester) async {
      final router = await pumpPaletteApp(tester);
      await runCommand(tester, 'einsatz planen');
      expect(locationOf(router), '/schedule');
    });

    testWidgets('Einsatz nachtragen opens the manual visit dialog', (
      tester,
    ) async {
      await pumpPaletteApp(tester);
      await runCommand(tester, 'einsatz nachtragen');
      expect(find.text('Einsatz nachtragen'), findsWidgets);
      expect(find.text('Leistung'), findsOneWidget);
    });

    testWidgets('Urlaub eintragen opens the absence form', (tester) async {
      await pumpPaletteApp(tester);
      await runCommand(tester, 'urlaub eintragen');
      expect(find.text('Abwesenheit erfassen'), findsOneWidget);
    });

    testWidgets('Passwort ändern opens the password dialog', (tester) async {
      await pumpPaletteApp(tester);
      await runCommand(tester, 'passwort');
      expect(find.text('Passwort ändern'), findsWidgets);
    });

    testWidgets('Abmelden signs out and returns to the login', (tester) async {
      final router = await pumpPaletteApp(tester);
      await runCommand(tester, 'abmelden');
      await tester.runAsync(
        () => Future<void>.delayed(const Duration(milliseconds: 200)),
      );
      await tester.pumpAndSettle();
      expect(locationOf(router), '/login');
    });
  });

  testWidgets('the palette names the prefixes', (tester) async {
    await pumpPaletteApp(tester);
    await tester.tap(find.text('open palette'));
    await tester.pumpAndSettle();

    expect(find.text('>'), findsOneWidget);
    expect(find.text('@'), findsOneWidget);
    expect(find.text('#'), findsOneWidget);
  });

  testWidgets('a tap on a prefix hint fills it in', (tester) async {
    await pumpPaletteApp(tester);
    await tester.tap(find.text('open palette'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('@'));
    await tester.pumpAndSettle();

    final field = tester.widget<TextField>(
      find.descendant(
        of: find.byType(PalettePanel),
        matching: find.byType(TextField),
      ),
    );
    expect(field.controller!.text, '@');
  });
}
