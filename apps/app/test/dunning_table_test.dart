import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/nahbar_table.dart';
import 'package:nahbar/screens/dunning.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'support/csv_capture.dart';
import 'support/table_filters.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  late List<Download> saved;
  setUp(() {
    final session = demoSavingFiles();
    original = session.original;
    saved = session.saved;
  });
  tearDown(() => appState = original);

  // The demo has three overdue invoices: RE-2026-0006 (47 days, level 3),
  // RE-2026-0001 (24 days, level 2) and RE-2026-0003 (8 days, level 1).
  const newest = 'RE-2026-0003';
  const middle = 'RE-2026-0001';
  const oldest = 'RE-2026-0006';

  for (final size in const [Size(390, 2400), Size(1280, 1600)]) {
    final narrow = size.width < 600;
    group('${size.width.toInt()} px', () {
      Future<void> pumpDunning(WidgetTester tester) async {
        tester.view.physicalSize = size;
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: const Scaffold(body: DunningPage()),
          ),
        );
        await tester.pumpAndSettle();
      }

      final table = find.byType(NahbarTable<DunningItem>);
      Finder inTable(Finder finder) =>
          find.descendant(of: table, matching: finder);

      /// The invoice numbers of the rows in display order.
      List<String> numbers(WidgetTester tester) => [
        for (final text in tester.widgetList<Text>(inTable(find.byType(Text))))
          if (RegExp(r'^RE-\d{4}-\d{4}$').hasMatch(text.data ?? '')) text.data!,
      ];

      Future<void> sortBy(WidgetTester tester, String column) async {
        await tester.tap(inTable(find.byKey(ValueKey('sort-$column'))));
        await tester.pumpAndSettle();
      }

      Future<void> tapChip(WidgetTester tester, String label) async {
        final chip = find.widgetWithText(StatusChip, label);
        await tester.ensureVisible(chip);
        await tester.pump();
        await tester.tap(chip);
        await tester.pumpAndSettle();
      }

      Future<void> pickLevel(WidgetTester tester, String option) async {
        await openTableFilters(tester);
        final filter = inTable(
          find.byWidgetPredicate(
            (w) => w is FilterDropdown && w.label == 'Mahnstufe',
          ),
        );
        await tester.ensureVisible(filter);
        await tester.tap(filter);
        await tester.pumpAndSettle();
        await tester.tap(find.text(option).last);
        await tester.pumpAndSettle();
      }

      testWidgets('lists the overdue invoices, longest overdue first', (
        tester,
      ) async {
        await pumpDunning(tester);

        expect(numbers(tester), [oldest, middle, newest]);
        expect(inTable(find.text('Klaus Wagner')), findsOneWidget);
        expect(inTable(find.text('Techniker Krankenkasse')), findsOneWidget);
      });

      testWidgets('sums the filtered invoices in the summary row', (
        tester,
      ) async {
        await pumpDunning(tester);

        expect(inTable(find.text('3 Rechnungen')), findsOneWidget);
        // The wide layout stacks the fees under the total, the narrow one
        // lists them as a figure of their own.
        expect(
          inTable(find.text('${euro(3 * 57500)}\n+ ${euro(2000)} Gebühren')),
          narrow ? findsNothing : findsOneWidget,
        );
        expect(
          inTable(find.text(euro(3 * 57500))),
          narrow ? findsOneWidget : findsNothing,
        );
        expect(
          inTable(find.text('${euro(2000)} Gebühren')),
          narrow ? findsOneWidget : findsNothing,
        );

        await pickLevel(tester, '1. Mahnung / 2. Erinnerung');
        expect(inTable(find.text('1 Rechnung')), findsOneWidget);
        expect(inTable(find.text(euro(57500))), findsWidgets);
      });

      testWidgets('sorts by any column, stable and reversible', (tester) async {
        await pumpDunning(tester);

        await sortBy(tester, 'days');
        expect(numbers(tester), [newest, middle, oldest]);
        await sortBy(tester, 'days');
        expect(numbers(tester), [oldest, middle, newest]);

        await sortBy(tester, 'number');
        expect(numbers(tester), [middle, newest, oldest]);
      });

      testWidgets('the column filter composes with the block chips', (
        tester,
      ) async {
        await pumpDunning(tester);

        await pickLevel(tester, '2. Mahnung / 3. Erinnerung');
        expect(numbers(tester), [oldest]);
        expect(
          inTable(find.text('Mahnstufe: 2. Mahnung / 3. Erinnerung')),
          findsOne,
        );

        await tapChip(tester, 'Gesperrt');
        expect(numbers(tester), isEmpty);
        expect(
          inTable(find.text('Keine Rechnung in dieser Auswahl.')),
          findsOne,
        );

        await tapChip(tester, 'Nicht gesperrt');
        expect(numbers(tester), [oldest]);
      });

      testWidgets('each invoice carries its key facts and its actions', (
        tester,
      ) async {
        await pumpDunning(tester);

        expect(tester.any(inTable(find.byType(MobileCard))), narrow);
        for (final fact in [
          'Anna Berger',
          'AOK Rheinland/Hamburg',
          '24',
          '${euro(57500)}'
              '',
          '+ ${euro(500)} Gebühr',
          '1. Mahnung',
        ]) {
          expect(inTable(find.text(fact)), findsWidgets, reason: fact);
        }
        expect(
          inTable(find.widgetWithText(TextButton, 'Mahnung')),
          findsNWidgets(3),
        );
        expect(tester.takeException(), isNull);
      });

      testWidgets('the export holds the filtered rows in the sorted order', (
        tester,
      ) async {
        await pumpDunning(tester);

        await sortBy(tester, 'days');
        await tester.tap(inTable(find.text('Mahnliste')));
        await tester.pumpAndSettle();
        expect(
          csvLines(saved.last).skip(1).map((line) => line.split(';').first),
          [newest, middle, oldest],
        );

        await pickLevel(tester, '1. Mahnung / 2. Erinnerung');
        await tester.ensureVisible(inTable(find.text('Mahnliste')));
        await tester.pump();
        await tester.tap(inTable(find.text('Mahnliste')));
        await tester.pumpAndSettle();
        expect(
          csvLines(saved.last).skip(1).map((line) => line.split(';').first),
          [middle],
        );
      });
    });
  }
}
