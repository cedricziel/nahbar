import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/search_select.dart';

import 'support/csv_capture.dart';
import 'support/day_review_backend.dart';
import 'support/table_summary.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  const zeitstrahl = '/day-review?date=2027-01-12&view=zeitstrahl';
  final table = find.byKey(const Key('soll-ist'));
  Finder cell(String text) =>
      find.descendant(of: table, matching: find.text(text));

  Future<void> sortDescending(WidgetTester tester, String column) async {
    for (var tap = 0; tap < 2; tap++) {
      await tester.tap(find.byKey(ValueKey('sort-$column')));
      await tester.pumpAndSettle();
    }
  }

  for (final width in [320.0, 1280.0]) {
    // Story: tagespruefung-zeitstrahl: Tabelle zu Petras Tag
    testWidgets('Tabelle zu Petras Tag at ${width.toInt()} px', (tester) async {
      await openDayReview(tester, petrasDay(), zeitstrahl, width: width);

      expect(table, findsOne);
      expect(
        find.descendant(of: table, matching: find.text('Soll und Ist')),
        findsOne,
      );
      for (final text in [
        'Frau Meier',
        '09:00',
        '10:00',
        '1:00',
        '09:05',
        '10:10',
        '1:05',
        '4,2',
        '+5',
      ]) {
        expect(cell(text), findsWidgets, reason: text);
      }
      expect(find.byKey(const Key('deviation-cell-v1')), findsNothing);
      expect(find.text('Export'), findsOne);
      if (width < 600) {
        await tester.scrollUntilVisible(
          cell('Herr Krause'),
          200,
          scrollable: find
              .descendant(of: table, matching: find.byType(Scrollable))
              .first,
        );
      }
      for (final text in [
        'Herr Krause',
        '11:00',
        '12:30',
        '1:30',
        '13:15',
        '2:15',
        '6,0',
        '+45',
      ]) {
        expect(cell(text), findsWidgets, reason: text);
      }
      expect(find.byKey(const Key('deviation-cell-v2')), findsOne);
      expectSummaryRow(
        tester,
        wide: width > 900,
        flat: [
          '2 Einsätze',
          'Soll 2:30',
          'Ist 3:20',
          '10,2 km',
          'Abweichung +50',
        ],
        columns: {
          'carer': '2 Einsätze',
          'plan-duration': '2:30',
          'actual-duration': '3:20',
          'km': '10,2',
          'deviation': '+50',
        },
      );
      expect(tester.takeException(), isNull);
    });
  }

  // Story: tagespruefung-zeitstrahl: Offene und abgesagte Einsätze in der Tabelle
  testWidgets('open and cancelled visits leave the sums of Ist and deviation', (
    tester,
  ) async {
    final backend = Backend(
      items: [
        visit('v1', petra, 'Frau Meier', '09:00-10:00', actual: '09:05-10:10'),
        visit('v2', petra, 'Herr Krause', '11:00-12:00', actual: '11:00'),
        visit(
          'v3',
          petra,
          'Frau Berger',
          '14:00-15:00',
          status: 'cancelled',
          highlights: ['cancelled'],
        ),
      ],
    );
    await openDayReview(tester, backend, zeitstrahl);

    expect(cell('offen'), findsOne);
    expect(cell('–'), findsWidgets);
    expectSummary(tester, 'carer', '3 Einsätze');
    expectSummary(tester, 'plan-duration', '3:00');
    expectSummary(tester, 'actual-duration', '1:05');
    expectSummary(tester, 'deviation', '+5');
    expect(find.textContaining('km'), findsNothing);
  });

  testWidgets(
    'the table is sorted by carer and start and sorts by any column',
    (tester) async {
      final backend = Backend(
        items: [
          visit(
            'v3',
            sandra,
            'Herr Becker',
            '08:00-09:00',
            actual: '08:00-09:00',
          ),
          visit(
            'v2',
            petra,
            'Herr Krause',
            '11:00-12:00',
            actual: '11:00-12:30',
          ),
          visit(
            'v1',
            petra,
            'Frau Meier',
            '09:00-10:00',
            actual: '09:00-10:00',
          ),
        ],
      );
      await openDayReview(tester, backend, zeitstrahl);

      double y(String text) => tester
          .getTopLeft(
            find.descendant(of: table, matching: find.text(text)).first,
          )
          .dy;
      expect(y('Frau Meier'), lessThan(y('Herr Krause')));
      expect(y('Herr Krause'), lessThan(y('Herr Becker')));

      await sortDescending(tester, 'deviation');
      expect(y('Herr Krause'), lessThan(y('Frau Meier')));
    },
  );

  // Story: tagespruefung-zeitstrahl: Gefilterter Export
  testWidgets('the export holds the filtered and sorted rows', (tester) async {
    final backend = Backend(
      items: [
        visit(
          'v1',
          petra,
          'Frau Meier',
          '09:00-10:00',
          actual: '09:05-10:10',
          km: 4.2,
        ),
        visit(
          'v2',
          petra,
          'Herr Krause',
          '11:00-12:30',
          actual: '11:00-13:15',
          km: 6.0,
        ),
        visit(
          'v3',
          sandra,
          'Herr Becker',
          '08:00-09:00',
          actual: '08:00-09:30',
        ),
      ],
    );
    await openDayReview(tester, backend, zeitstrahl);

    await tester.enterText(
      find.descendant(
        of: table,
        matching: find.descendant(
          of: find.byType(SearchSelect<String>),
          matching: find.byType(TextField),
        ),
      ),
      'Petra',
    );
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(MenuItemButton, 'Petra Beispiel'));
    await tester.pumpAndSettle();
    await sortDescending(tester, 'deviation');
    await tester.tap(find.descendant(of: table, matching: find.text('Export')));
    await tester.pumpAndSettle();

    final lines = csvLines(backend.saved.single);
    expect(
      lines.first,
      'Betreuungskraft;Kunde;Soll Beginn;Soll Ende;Soll Dauer;Ist Beginn;Ist Ende;Ist Dauer;km;Abweichung (Min.);Besonderheit',
    );
    expect(lines.sublist(1), [
      'Petra Beispiel;Herr Krause;11:00;12:30;1:30;11:00;13:15;2:15;6,0;45;',
      'Petra Beispiel;Frau Meier;09:00;10:00;1:00;09:05;10:10;1:05;4,2;5;',
    ]);
    expect(
      backend.saved.single.name,
      matches(RegExp(r'^soll-ist-\d{4}-\d{2}-\d{2}\.csv$')),
    );
  });
}
