import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/palette/palette_index.dart';
import 'package:nahbar/palette/palette_panel.dart';
import 'package:nahbar/palette/smart_queries.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/palette_app.dart';

// A Friday.
final now = DateTime(2026, 12, 4, 15, 30);

SmartQuery? dateOf(String text) => smartQueries(
  text,
  now: now,
).where((q) => q.path.startsWith('/schedule')).firstOrNull;

List<String> paths(String text) => [
  for (final q in smartQueries(text, now: now)) q.path,
];

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    playRole('office');
  });
  tearDown(() => playRole('office'));

  group('dates', () {
    test('words are relative to today', () {
      expect(paths('heute'), ['/schedule?date=2026-12-04']);
      expect(paths('morgen'), ['/schedule?date=2026-12-05']);
      expect(paths('übermorgen'), ['/schedule?date=2026-12-06']);
      expect(paths('uebermorgen'), ['/schedule?date=2026-12-06']);
      expect(paths('gestern'), ['/schedule?date=2026-12-03']);
    });

    test('a word is understood from its fourth letter and in any case', () {
      expect(paths('Morg'), ['/schedule?date=2026-12-05']);
      expect(paths('mor'), isEmpty);
    });

    test('numeric dates take the current year unless one is given', () {
      expect(paths('12.12.'), ['/schedule?date=2026-12-12']);
      expect(paths('12.12'), ['/schedule?date=2026-12-12']);
      expect(paths('3.1.2027'), ['/schedule?date=2027-01-03']);
      expect(paths('24.12.27'), ['/schedule?date=2027-12-24']);
    });

    test('a date long past without a year means next year', () {
      expect(paths('5.1.'), ['/schedule?date=2027-01-05']);
      expect(paths('1.11.'), ['/schedule?date=2026-11-01']);
    });

    test('impossible dates are ignored', () {
      expect(paths('31.2.'), isEmpty);
      expect(paths('0.5.'), isEmpty);
      expect(paths('12.13.'), isEmpty);
    });

    test('the title names the weekday and the date', () {
      expect(dateOf('morgen')!.title, 'Dienstplan für Sa., 05.12.2026');
      expect(dateOf('morgen')!.detail, 'Morgen');
      expect(dateOf('12.12.')!.detail, '');
    });
  });

  group('invoice status words', () {
    test('open, overdue, paid and draft open the filtered list', () {
      expect(paths('offen'), ['/invoices?status=issued']);
      expect(paths('überfällig'), ['/invoices?status=overdue']);
      expect(paths('ueberfaellig'), ['/invoices?status=overdue']);
      expect(paths('bezahlt'), ['/invoices?status=paid']);
      expect(paths('entwürfe'), ['/invoices?status=draft']);
    });

    test('a prefix of three letters is enough', () {
      expect(paths('bez'), ['/invoices?status=paid']);
      expect(paths('überf'), ['/invoices?status=overdue']);
      expect(paths('of'), isEmpty);
    });

    test('names the list in the title', () {
      final query = smartQueries('überfällig', now: now).single;
      expect(query.title, 'Rechnungen: Überfällig');
    });
  });

  test('ordinary words and blanks are not smart', () {
    expect(paths('berger'), isEmpty);
    expect(paths('  '), isEmpty);
  });

  group('in the palette', () {
    test('smart entries come first under their own heading', () {
      final groups = PaletteIndex(appState).query('morgen', now: now);

      expect(groups.first.title, 'Vorschläge');
      expect(groups.first.hits.single.item.title, startsWith('Dienstplan für'));
    });

    test('a team lead is offered the schedule but no invoice list', () {
      playRole('teamlead');
      final index = PaletteIndex(appState);

      expect(index.query('morgen', now: now).first.title, 'Vorschläge');
      expect(
        index.query('überfällig', now: now).map((g) => g.title),
        isNot(contains('Vorschläge')),
      );
    });

    test('a prefix scope turns them off', () {
      final groups = PaletteIndex(appState).query('> morgen', now: now);
      expect(groups.map((g) => g.title), isNot(contains('Vorschläge')));
    });

    testWidgets('choosing a date opens the schedule on that day', (
      tester,
    ) async {
      final router = await pumpPaletteApp(tester);
      await tester.tap(find.text('open palette'));
      await tester.pumpAndSettle();
      await tester.enterText(
        find.descendant(
          of: find.byType(PalettePanel),
          matching: find.byType(TextField),
        ),
        '12.12.',
      );
      await tester.pumpAndSettle();
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pumpAndSettle();

      expect(locationOf(router), '/schedule?date=${DateTime.now().year}-12-12');
    });
  });

  group('the pages understand the links', () {
    Future<void> pumpPage(WidgetTester tester, Widget page) async {
      tester.view.physicalSize = const Size(1400, 1600);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(body: page),
        ),
      );
      await tester.pumpAndSettle();
    }

    testWidgets('the schedule shows the week of the given date', (
      tester,
    ) async {
      appState.openDemo();
      await pumpPage(tester, const SchedulePage(query: {'date': '2027-03-17'}));

      // Wednesday 17 March 2027 is in the week of Monday 15 March.
      expect(find.textContaining('15.–21.03.2027'), findsOneWidget);
    });

    testWidgets('the schedule ignores a malformed date', (tester) async {
      appState.openDemo();
      await pumpPage(tester, const SchedulePage(query: {'date': 'soon'}));

      expect(find.textContaining('KW'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('the invoice list can show only overdue invoices', (
      tester,
    ) async {
      appState.openDemo();
      final overdue = appState.invoices
          .where((i) => i.daysOverdue > 0)
          .toList();
      expect(overdue, isNotEmpty);
      expect(overdue.length, lessThan(appState.invoices.length));

      await pumpPage(tester, const InvoicesPage(initialFilter: 'overdue'));

      for (final invoice in appState.invoices) {
        expect(
          find.text(invoice.number),
          invoice.daysOverdue > 0 ? findsWidgets : findsNothing,
          reason: invoice.number,
        );
      }
    });
  });
}
