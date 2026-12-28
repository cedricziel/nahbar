import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/nahbar_table.dart';
import 'package:nahbar/screens/travel.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'support/csv_capture.dart';
import 'support/reveal.dart';
import 'support/table_filters.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  late AppState state;
  late List<Download> saved;

  setUp(() {
    final session = demoSavingFiles();
    original = session.original;
    saved = session.saved;
    state = appState;
    final now = DateTime.now();
    Trip trip(
      String id,
      String employee,
      String to,
      double km,
      String source,
      int hour, {
      String status = 'complete',
    }) => Trip(
      id: id,
      employeeName: employee,
      date: DateTime(now.year, now.month, now.day, hour),
      from: 'Büro',
      to: to,
      km: km,
      source: source,
      status: status,
      serverAmountCents: (km * 30).round(),
    );
    state.trips
      ..clear()
      ..addAll([
        trip('t1', 'Sabine Vogt', 'Anna Berger', 4.2, 'routing', 8),
        trip(
          't2',
          'Tom Alt',
          'Cora Lenz',
          10,
          'estimate',
          11,
          status: 'incomplete',
        ),
        trip('t3', 'Sabine Vogt', 'Dora Fink', 1, 'manual', 13),
      ]);
    state.statements.clear();
  });
  tearDown(() => appState = original);

  // The narrow layout stacks a card per trip, so it gets a tall screen to
  // keep all three in the table's viewport.
  for (final size in const [Size(390, 2400), Size(1280, 900)]) {
    final narrow = size.width < 600;
    group('${size.width.toInt()} px', () {
      Future<void> pumpTrips(WidgetTester tester) async {
        tester.view.physicalSize = size;
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(body: TravelPage(state: state)),
          ),
        );
        await tester.pumpAndSettle();
      }

      final table = find.byType(NahbarTable<Trip>);
      Finder inTable(Finder finder) =>
          find.descendant(of: table, matching: finder);

      /// The kilometres of the rows in display order; the summary adds one
      /// more entry behind them.
      List<String> kilometres(WidgetTester tester) => [
        for (final text in tester.widgetList<Text>(inTable(find.byType(Text))))
          if (RegExp(r'^\d+,\d km$').hasMatch(text.data ?? '')) text.data!,
      ];

      Future<void> pickFilter(
        WidgetTester tester,
        String label,
        String option,
      ) async {
        await openTableFilters(tester, table: table);
        final filter = inTable(
          find.byWidgetPredicate(
            (w) => w is FilterDropdown && w.label == label,
          ),
        );
        await reveal(tester, filter);
        await tester.tap(filter);
        await tester.pumpAndSettle();
        await tester.tap(find.text(option).last);
        await tester.pumpAndSettle();
      }

      testWidgets('sums the month in the summary row', (tester) async {
        await pumpTrips(tester);

        expect(inTable(find.text('3 Fahrten')), findsOneWidget);
        expect(inTable(find.text('15,2 km')), findsOneWidget);
        expect(inTable(find.text(euro(456))), findsOneWidget);
        expect(kilometres(tester), ['1,0 km', '10,0 km', '4,2 km', '15,2 km']);
      });

      testWidgets('sorts by the date, newest first, then by any column', (
        tester,
      ) async {
        await pumpTrips(tester);

        // Newest first: 13:00, 11:00, 08:00.
        expect(kilometres(tester).take(3), ['1,0 km', '10,0 km', '4,2 km']);

        await tester.tap(inTable(find.byKey(const ValueKey('sort-trip-km'))));
        await tester.pumpAndSettle();
        expect(kilometres(tester).take(3), ['1,0 km', '4,2 km', '10,0 km']);

        await tester.tap(inTable(find.byKey(const ValueKey('sort-trip-km'))));
        await tester.pumpAndSettle();
        expect(kilometres(tester).take(3), ['10,0 km', '4,2 km', '1,0 km']);
      });

      testWidgets('column filters narrow the rows and the summary', (
        tester,
      ) async {
        await pumpTrips(tester);

        await pickFilter(tester, 'Quelle', 'Routing');
        expect(kilometres(tester), ['4,2 km', '4,2 km']);
        expect(inTable(find.text('1 Fahrt')), findsOneWidget);
        expect(inTable(find.text('Quelle: Routing')), findsOneWidget);

        await pickFilter(tester, 'Status', 'Prüfen');
        expect(inTable(find.text('Keine Fahrten in diesem Monat.')), findsOne);
        expect(inTable(find.text('0 Fahrten')), findsOneWidget);

        await tester.tap(inTable(find.byTooltip('Quelle zurücksetzen')));
        await tester.pumpAndSettle();
        expect(kilometres(tester), ['10,0 km', '10,0 km']);
      });

      testWidgets('each trip carries its key facts and the correction', (
        tester,
      ) async {
        await pumpTrips(tester);

        expect(tester.any(inTable(find.byType(MobileCard))), narrow);
        final first = find.text('Dora Fink');
        expect(inTable(first), findsOneWidget);
        expect(inTable(find.text('Tom Alt')), findsOneWidget);
        expect(inTable(find.text('Cora Lenz')), findsOneWidget);
        expect(inTable(find.text('Schätzung')), findsOneWidget);
        expect(inTable(find.text('Manuell')), findsOneWidget);
        expect(inTable(find.text('Routing')), findsOneWidget);
        expect(inTable(find.text('Prüfen')), findsOneWidget);
        expect(inTable(find.text('Vollständig')), findsNWidgets(2));
        expect(inTable(find.text(euro(300))), findsOneWidget);
        expect(inTable(find.text('Korrigieren')), findsNWidgets(3));
        expect(tester.takeException(), isNull);
      });

      testWidgets('the export holds the filtered rows in the sorted order', (
        tester,
      ) async {
        await pumpTrips(tester);

        await pickFilter(tester, 'Status', 'Vollständig');
        await tester.tap(inTable(find.byKey(const ValueKey('sort-trip-km'))));
        await tester.pumpAndSettle();
        await tester.tap(inTable(find.byKey(const ValueKey('sort-trip-km'))));
        await tester.pumpAndSettle();
        await reveal(tester, inTable(find.text('Fahrten exportieren')));
        await tester.tap(inTable(find.text('Fahrten exportieren')));
        await tester.pumpAndSettle();

        final lines = csvLines(saved.single);
        expect(
          lines.first,
          'Mitarbeiter:in;Datum;Von;Nach;Kilometer;Betrag (€);Quelle;Status',
        );
        expect(lines, hasLength(3));
        expect(lines[1], contains(';Anna Berger;4,2;1,26;Routing;'));
        expect(lines[2], contains(';Dora Fink;1,0;0,30;Manuell;'));
      });
    });
  }
}
