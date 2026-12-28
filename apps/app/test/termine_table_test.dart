import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/nahbar_table.dart';
import 'package:nahbar/screens/termine.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'support/csv_capture.dart';
import 'support/search_select.dart';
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

  // The demo's day: six visits from 08:30 to 17:00, 11 hours in all, three
  // of them still planned.
  const clients = [
    'Anna Berger',
    'Maria Schulte',
    'Elisabeth Hoffmann',
    'Günther Weber',
    'Ursula Klein',
    'Dieter Schmitt',
  ];

  for (final size in const [Size(390, 4000), Size(1280, 1600)]) {
    final narrow = size.width < 600;
    group('${size.width.toInt()} px', () {
      Future<void> pumpTermine(WidgetTester tester) async {
        tester.view.physicalSize = size;
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: const Scaffold(body: TerminePage()),
          ),
        );
        await tester.pumpAndSettle();
      }

      final table = find.byWidgetPredicate((w) => w is NahbarTable);
      Finder inTable(Finder finder) =>
          find.descendant(of: table, matching: finder);

      /// The clients of the rows in display order.
      List<String> listed(WidgetTester tester) => [
        for (final text in tester.widgetList<Text>(inTable(find.byType(Text))))
          if (clients.contains(text.data)) text.data!,
      ];

      Future<void> sortBy(WidgetTester tester, String column) async {
        await tester.tap(inTable(find.byKey(ValueKey('sort-$column'))));
        await tester.pumpAndSettle();
      }

      Future<void> filterBy(
        WidgetTester tester,
        String label,
        String option,
      ) async {
        await openTableFilters(tester);
        await searchAndSelect(
          tester,
          inTable(find.widgetWithText(TextField, label)),
          option,
        );
      }

      testWidgets('lists the day in time order and sums the hours', (
        tester,
      ) async {
        await pumpTermine(tester);

        expect(listed(tester), clients);
        expect(inTable(find.text('6 Termine')), findsOneWidget);
        expect(inTable(find.text('11,0 h')), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('sorts by any column, reversible and stable', (tester) async {
        await pumpTermine(tester);

        await sortBy(tester, 'client');
        expect(listed(tester), [...clients]..sort());
        await sortBy(tester, 'client');
        expect(listed(tester), ([...clients]..sort()).reversed);

        await sortBy(tester, 'duration');
        expect(listed(tester).take(2), ['Anna Berger', 'Dieter Schmitt']);
      });

      testWidgets('column filters compose and narrow the summary', (
        tester,
      ) async {
        await pumpTermine(tester);

        await filterBy(tester, 'Status', 'Geplant');
        expect(listed(tester), [
          'Günther Weber',
          'Ursula Klein',
          'Dieter Schmitt',
        ]);
        expect(inTable(find.text('3 Termine')), findsOneWidget);
        expect(inTable(find.text('5,5 h')), findsOneWidget);

        await filterBy(tester, 'Mitarbeiter:in', 'Julia Sommer');
        expect(listed(tester), ['Dieter Schmitt']);
        expect(inTable(find.text('1 Termin')), findsOneWidget);

        await filterBy(tester, 'Kunde', 'Anna Berger');
        expect(inTable(find.text('Keine Termine an diesem Tag.')), findsOne);
        await tester.tap(inTable(find.byTooltip('Kunde zurücksetzen')));
        await tester.pumpAndSettle();
        expect(listed(tester), ['Dieter Schmitt']);
      });

      testWidgets('each appointment carries its key facts and a link', (
        tester,
      ) async {
        await pumpTermine(tester);

        expect(tester.any(inTable(find.byType(MobileCard))), narrow);
        for (final fact in [
          '08:30 – 10:00',
          'Einzelbetreuung',
          'Sabine Vogt',
          'Aachener Straße 18, 40223 Düsseldorf',
          'Abgeschlossen',
          'Läuft',
        ]) {
          expect(inTable(find.text(fact)), findsWidgets, reason: fact);
        }
        expect(inTable(find.byTooltip('Einsatz öffnen')), findsNWidgets(6));
        expect(tester.takeException(), isNull);
      });

      testWidgets('another weekday lists the recurring appointments', (
        tester,
      ) async {
        await pumpTermine(tester);
        final today = DateTime.now().weekday;
        final other = appState.assignments
            .firstWhere((a) => a.weekday != today)
            .weekday;
        final slots = appState.assignments.where((a) => a.weekday == other);

        await tester.tap(
          find
              .text(['MO', 'DI', 'MI', 'DO', 'FR', 'SA', 'SO'][other - 1])
              .first,
        );
        await tester.pumpAndSettle();

        expect(inTable(find.text('${slots.length} Termine')), findsOneWidget);
        expect(inTable(find.byTooltip('Einsatz öffnen')), findsNothing);
        expect(inTable(find.text('Geplant')), findsWidgets);
      });

      testWidgets('the export holds the filtered rows in the sorted order', (
        tester,
      ) async {
        await pumpTermine(tester);

        await filterBy(tester, 'Status', 'Geplant');
        await sortBy(tester, 'client');
        await tester.tap(inTable(find.text('Export')));
        await tester.pumpAndSettle();

        final lines = csvLines(saved.single);
        expect(
          lines.first,
          'Datum;Beginn;Ende;Kunde;Leistung;Mitarbeiter:in;Adresse;Status',
        );
        expect(lines.skip(1).map((line) => line.split(';')[3]), [
          'Dieter Schmitt',
          'Günther Weber',
          'Ursula Klein',
        ]);
        expect(lines[1], endsWith(';Geplant'));
      });
    });
  }
}
