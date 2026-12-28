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

List<String> actionLabels(String role, PaletteSection section, String query) {
  playRole(role);
  final hit = PaletteIndex(appState)
      .query(query)
      .expand((g) => g.hits)
      .firstWhere((h) => h.item.section == section);
  return [for (final a in hit.item.actions) a.label];
}

Finder get field => find.descendant(
  of: find.byType(PalettePanel),
  matching: find.byType(TextField),
);

Future<void> openFor(WidgetTester tester, String query) async {
  await tester.tap(find.text('open palette'));
  await tester.pumpAndSettle();
  await tester.enterText(field, query);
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

  group('actions per entry', () {
    test('a client offers open, plan and invoices', () {
      final name = appState.clients.first.name;
      expect(actionLabels('office', PaletteSection.clients, name), [
        'Öffnen',
        'Einsatz planen',
        'Rechnungen',
      ]);
    });

    test('a team lead gets no invoices action', () {
      final name = appState.clients.first.name;
      expect(actionLabels('teamlead', PaletteSection.clients, name), [
        'Öffnen',
        'Einsatz planen',
      ]);
    });

    test('an employee offers open, assign and leave', () {
      final name = appState.employees.first.name;
      expect(actionLabels('office', PaletteSection.employees, name), [
        'Öffnen',
        'Einsatz zuweisen',
        'Urlaub eintragen',
      ]);
    });

    test('a paid invoice offers only open', () {
      final number = appState.invoices
          .firstWhere((i) => i.status == 'paid')
          .number;
      expect(actionLabels('office', PaletteSection.invoices, number), [
        'Öffnen',
      ]);
    });

    test('an issued invoice offers to record a payment', () {
      final number = appState.invoices
          .firstWhere((i) => i.status == 'issued')
          .number;
      expect(actionLabels('office', PaletteSection.invoices, number), [
        'Öffnen',
        'Zahlung erfassen',
      ]);
    });

    test('pages and commands have no extra actions', () {
      playRole('office');
      final hit = PaletteIndex(appState).query('abmelden').first.hits.first;
      expect(hit.item.actions, isEmpty);
    });

    test('a draft invoice is named Entwurf, not a dash', () {
      playRole('office');
      final titles = PaletteIndex(appState)
          .query('entwurf')
          .expand((g) => g.hits)
          .where((h) => h.item.section == PaletteSection.invoices)
          .map((h) => h.item.title);
      expect(titles, isNotEmpty);
      expect(titles, everyElement(isNot('—')));
    });
  });

  group('in the palette', () {
    // Story: befehlspalette: Einsatz für einen Kunden planen
    testWidgets('→ shows the actions and Enter runs the chosen one', (
      tester,
    ) async {
      final router = await pumpPaletteApp(tester);
      final client = appState.clients.first;
      await openFor(tester, client.name);

      await press(tester, LogicalKeyboardKey.arrowRight);
      expect(find.text('← ${client.name}'), findsOneWidget);
      expect(find.text('Einsatz planen'), findsOneWidget);

      await press(tester, LogicalKeyboardKey.arrowDown);
      await press(tester, LogicalKeyboardKey.enter);

      expect(locationOf(router), '/schedule?client=${client.id}');
    });

    testWidgets('Tab opens the actions too, and Rechnungen filters by client', (
      tester,
    ) async {
      final router = await pumpPaletteApp(tester);
      final client = appState.clients.first;
      await openFor(tester, client.name);

      await press(tester, LogicalKeyboardKey.tab);
      await press(tester, LogicalKeyboardKey.end);
      await press(tester, LogicalKeyboardKey.enter);

      expect(locationOf(router), '/invoices?client=${client.id}');
    });

    testWidgets('an employee action opens the absence form for them', (
      tester,
    ) async {
      await pumpPaletteApp(tester);
      final employee = appState.employees.firstWhere((e) => e.active);
      await openFor(tester, employee.name);

      await press(tester, LogicalKeyboardKey.arrowRight);
      await press(tester, LogicalKeyboardKey.end);
      await press(tester, LogicalKeyboardKey.enter);

      expect(find.text('Abwesenheit erfassen'), findsOneWidget);
    });

    testWidgets('← and Escape go back to the hits before closing', (
      tester,
    ) async {
      await pumpPaletteApp(tester);
      await openFor(tester, appState.clients.first.name);

      await press(tester, LogicalKeyboardKey.arrowRight);
      await press(tester, LogicalKeyboardKey.arrowLeft);
      expect(find.text('Einsatz planen'), findsNothing);

      await press(tester, LogicalKeyboardKey.arrowRight);
      await press(tester, LogicalKeyboardKey.escape);
      expect(find.byType(PalettePanel), findsOneWidget);
      expect(find.text('Einsatz planen'), findsNothing);

      await press(tester, LogicalKeyboardKey.escape);
      expect(find.byType(PalettePanel), findsNothing);
    });

    testWidgets('typing while actions show searches again', (tester) async {
      final router = await pumpPaletteApp(tester);
      final client = appState.clients.first;
      final employee = appState.employees.firstWhere((e) => e.active);
      await openFor(tester, client.name);
      await press(tester, LogicalKeyboardKey.arrowRight);

      await tester.enterText(field, employee.name);
      await tester.pumpAndSettle();
      expect(find.text('← ${client.name}'), findsNothing);
      await press(tester, LogicalKeyboardKey.enter);

      expect(locationOf(router), '/employees/${employee.id}');
    });

    testWidgets('→ moves the caret while it is not at the end', (tester) async {
      await pumpPaletteApp(tester);
      await openFor(tester, appState.clients.first.name);
      final controller = tester.widget<TextField>(field).controller!;
      controller.selection = const TextSelection.collapsed(offset: 0);

      await press(tester, LogicalKeyboardKey.arrowRight);

      expect(find.text('Einsatz planen'), findsNothing);
      expect(controller.selection.baseOffset, 1);
    });

    testWidgets('an entry without actions ignores →', (tester) async {
      await pumpPaletteApp(tester);
      await openFor(tester, 'abmelden');

      await press(tester, LogicalKeyboardKey.arrowRight);

      expect(find.textContaining('←'), findsNothing);
    });
  });
}
