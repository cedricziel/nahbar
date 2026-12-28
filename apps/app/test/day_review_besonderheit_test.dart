import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';

import 'support/csv_capture.dart';
import 'support/day_review_backend.dart';

/// Petra's day of the spec for the Besonderheit: Frau Meier carries both
/// texts, Herr Krause one from the office, Frau Lange none.
Backend _besonderheitDay() => Backend(
  items: [
    visit(
      'v1',
      petra,
      'Frau Meier',
      '09:00-10:00',
      actual: '09:05-10:10',
      notes: 'Arzttermin verschoben, nur Apotheke',
      teamHint: 'Arztfahrt',
    ),
    visit(
      'v2',
      petra,
      'Herr Krause',
      '11:00-12:30',
      actual: '11:00-12:30',
      teamHint: 'Schlüssel beim Nachbarn',
    ),
    visit('v3', petra, 'Frau Lange', '13:00-14:00', actual: '13:00-14:00'),
  ],
  workDays: [workDay(petra, '08:40', '14:30')],
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  const liste = '/day-review?date=2027-01-12';
  const zeitstrahl = '$liste&view=zeitstrahl';
  final table = find.byKey(const Key('soll-ist'));
  final only = find.byKey(const Key('only-besonderheit'));

  for (final width in [320.0, 1280.0]) {
    // Story: einsatz-besonderheit: Arztfahrt in der Tagesprüfung
    testWidgets('the list marks a visit with Besonderheit and shows both texts '
        'at ${width.toInt()} px', (tester) async {
      await openDayReview(tester, _besonderheitDay(), liste, width: width);

      final marked = find.byKey(const Key('review-v1'));
      expect(
        find.descendant(of: marked, matching: find.text('Besonderheit')),
        findsOne,
      );
      expect(
        find.descendant(
          of: marked,
          matching: find.text('Besonderheit vom Büro (Nicole): Arztfahrt'),
        ),
        findsOne,
      );
      expect(
        find.descendant(
          of: marked,
          matching: find.text(
            'Besonderheit von Petra: Arzttermin verschoben, nur Apotheke',
          ),
        ),
        findsOne,
      );
      expect(
        find.descendant(
          of: find.byKey(const Key('review-v3')),
          matching: find.text('Besonderheit'),
        ),
        findsNothing,
      );
      expect(tester.takeException(), isNull);
    });
  }

  for (final width in [320.0, 1280.0]) {
    // Story: einsatz-besonderheit: Nur Einsätze mit Besonderheit
    testWidgets('the switch keeps only visits with Besonderheit in list, '
        'timeline and table, and stays in the path at ${width.toInt()} px', (
      tester,
    ) async {
      final router = await openDayReview(
        tester,
        _besonderheitDay(),
        liste,
        width: width,
      );
      expect(find.text('Frau Lange'), findsOne);

      await tester.ensureVisible(only);
      await tester.tap(only);
      await tester.pumpAndSettle();

      expect(
        router.state.uri.toString(),
        '/day-review?date=2027-01-12&besonderheit=1',
      );
      expect(find.text('Frau Meier'), findsOne);
      expect(find.text('Herr Krause'), findsOne);
      expect(find.text('Frau Lange'), findsNothing);

      await tester.tap(find.text('Zeitstrahl'));
      await tester.pumpAndSettle();
      expect(
        router.state.uri.toString(),
        '/day-review?date=2027-01-12&view=zeitstrahl&besonderheit=1',
      );
      expect(find.byKey(Key('bar-plan-v1')), findsOne);
      expect(find.byKey(Key('bar-plan-v2')), findsOne);
      expect(find.byKey(Key('bar-plan-v3')), findsNothing);
      await tester.ensureVisible(table);
      expect(
        find.descendant(of: table, matching: find.text('Frau Lange')),
        findsNothing,
      );
      if (width > 600) {
        expect(
          find.descendant(of: table, matching: find.text('Herr Krause')),
          findsOne,
        );
      }
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('a link with besonderheit=1 opens with the switch on', (
    tester,
  ) async {
    await openDayReview(tester, _besonderheitDay(), '$liste&besonderheit=1');

    expect(find.text('Frau Lange'), findsNothing);
    expect(find.text('Frau Meier'), findsOne);
  });

  // Story: einsatz-besonderheit: Markierung im Zeitstrahl
  testWidgets('the bar of a visit with Besonderheit carries a mark with both '
      'texts as its tooltip', (tester) async {
    await openDayReview(tester, _besonderheitDay(), zeitstrahl);

    final mark = find.byKey(const Key('besonderheit-v1'));
    expect(mark, findsOne);
    expect(
      find.descendant(
        of: find.byKey(const Key('bar-actual-v1')),
        matching: mark,
      ),
      findsOne,
      reason: 'the actual bar carries it when there is one',
    );
    final tooltip = tester.widget<Tooltip>(
      find.ancestor(of: mark, matching: find.byType(Tooltip)).first,
    );
    expect(
      tooltip.message,
      'Besonderheit vom Büro: Arztfahrt\n'
      'Besonderheit von Petra: Arzttermin verschoben, nur Apotheke',
    );
    expect(find.byKey(const Key('besonderheit-v3')), findsNothing);
  });

  testWidgets('a visit without actual bar carries the mark on the plan bar', (
    tester,
  ) async {
    final backend = Backend(
      items: [
        visit(
          'v9',
          petra,
          'Frau Meier',
          '09:00-10:00',
          status: 'cancelled',
          teamHint: 'Arztfahrt',
        ),
      ],
    );
    await openDayReview(tester, backend, zeitstrahl);

    expect(
      find.descendant(
        of: find.byKey(const Key('bar-plan-v9')),
        matching: find.byKey(const Key('besonderheit-v9')),
      ),
      findsOne,
    );
  });

  for (final width in [320.0, 1280.0]) {
    // Story: tagespruefung-zeitstrahl: Spalte Besonderheit
    testWidgets('the table has a Besonderheit column, empty without one, and '
        'the summary counts them at ${width.toInt()} px', (tester) async {
      await openDayReview(tester, _besonderheitDay(), zeitstrahl, width: width);

      Finder cell(String text) =>
          find.descendant(of: table, matching: find.text(text));
      await tester.ensureVisible(table);
      expect(cell('Arztfahrt · Arzttermin verschoben, nur Apotheke'), findsOne);
      if (width < 600) {
        await tester.scrollUntilVisible(
          cell('Schlüssel beim Nachbarn'),
          200,
          scrollable: find
              .descendant(of: table, matching: find.byType(Scrollable))
              .first,
        );
      }
      expect(cell('Schlüssel beim Nachbarn'), findsOne);
      expect(
        find.text(
          width < 600 ? '2 Einsätze mit Besonderheit' : '2 mit Besonderheit',
        ),
        findsOne,
      );
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('the export carries the Besonderheit column', (tester) async {
    final backend = _besonderheitDay();
    await openDayReview(tester, backend, zeitstrahl);

    await tester.tap(find.descendant(of: table, matching: find.text('Export')));
    await tester.pumpAndSettle();

    final lines = csvLines(backend.saved.single);
    expect(lines.first.split(';').last, 'Besonderheit');
    expect(lines.sublist(1).map((l) => l.split(';').last), [
      'Arztfahrt · Arzttermin verschoben, nur Apotheke',
      'Schlüssel beim Nachbarn',
      '',
    ]);
  });
}
