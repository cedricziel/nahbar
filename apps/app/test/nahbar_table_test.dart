import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/csv_export.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/nahbar_table.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'support/csv_capture.dart';
import 'support/table_filters.dart';

typedef _Entry = ({int id, int amount, String group, String status});

final _columns = [
  NahbarTableColumn<_Entry>(
    id: 'amount',
    label: 'Betrag',
    cell: (_, row) => Text('Eintrag ${row.id}'),
    compare: (a, b) => a.amount.compareTo(b.amount),
  ),
  NahbarTableColumn<_Entry>(
    id: 'group',
    label: 'Gruppe',
    cell: (_, row) => Text(row.group),
    filterValue: (row) => row.group,
  ),
  NahbarTableColumn<_Entry>(
    id: 'status',
    label: 'Status',
    cell: (_, row) => Text(row.status),
    filterValue: (row) => row.status,
    filterOptions: const {'open': 'Offen', 'closed': 'Geschlossen'},
  ),
];

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  late List<Download> saved;

  setUp(() {
    final session = demoSavingFiles();
    saved = session.saved;
    addTearDown(() => appState = session.original);
  });

  for (final width in [320.0, 1280.0]) {
    testWidgets('${width.toInt()} px sorts and exports composed filters', (
      tester,
    ) async {
      await _pump(
        tester,
        width,
        rows: [
          (id: 1, amount: 40, group: 'Gruppe A', status: 'open'),
          (id: 2, amount: 20, group: 'Gruppe A', status: 'open'),
          (id: 3, amount: 20, group: 'Gruppe A', status: 'open'),
          (id: 4, amount: 30, group: 'Gruppe A', status: 'open'),
          (id: 5, amount: 50, group: 'Gruppe A', status: 'closed'),
          for (var i = 6; i <= 11; i++)
            (id: i, amount: 10 * i, group: 'Gruppe $i', status: 'open'),
        ],
      );
      final amount = find.byKey(const ValueKey('sort-amount'));
      Future<void> tap(Finder finder) async {
        await tester.tap(finder);
        await tester.pumpAndSettle();
      }

      expect(find.byIcon(Icons.arrow_upward), findsOneWidget);

      await tap(find.text('Ersten Eintrag ausblenden'));
      await openTableFilters(tester);
      await tester.enterText(
        find.descendant(
          of: find.byType(SearchSelect<String>),
          matching: find.byType(TextField),
        ),
        'Gruppe A',
      );
      await tester.pumpAndSettle();
      await tap(find.widgetWithText(MenuItemButton, 'Gruppe A'));
      await tap(find.byType(FilterDropdown));
      await tap(find.text('Offen').last);

      expect(find.text('Gesamt: 3'), findsOneWidget);
      expect(find.text('Summe: 70'), findsOneWidget);
      expect(find.text('Gruppe: Gruppe A'), findsOneWidget);
      expect(find.text('Status: Offen'), findsOneWidget);

      await tap(amount);
      expect(find.byIcon(Icons.arrow_downward), findsOneWidget);
      expect(
        tester.getTopLeft(find.text('Eintrag 4')).dy,
        lessThan(tester.getTopLeft(find.text('Eintrag 2')).dy),
      );
      await tap(find.text('Export'));
      expect(csvLines(saved.single), ['ID', '4', '2', '3']);

      await tap(find.byTooltip('Gruppe zurücksetzen'));
      expect(find.text('Gruppe: Gruppe A'), findsNothing);
      expect(find.text('Gesamt: 9'), findsOneWidget);
    });

    testWidgets(
      '${width.toInt()} px loads more matches and pins the full summary',
      (tester) async {
        await _pump(
          tester,
          width,
          rows: [
            for (var i = 1; i <= 55; i++)
              (id: i, amount: i, group: 'Gruppe A', status: 'open'),
          ],
        );
        final footer = find.text('Gesamt: 55');
        final bottom = tester.getBottomLeft(footer);
        final controller = tester
            .widget<CustomScrollView>(find.byType(CustomScrollView))
            .controller;
        final lastRow = find.text('Eintrag 55');
        expect(lastRow, findsNothing);

        await tester.tap(find.text('Export'));
        await tester.pumpAndSettle();
        expect(csvLines(saved.single).last, '55');
        await tester.scrollUntilVisible(
          lastRow,
          550,
          scrollable: find.byWidgetPredicate(
            (widget) => widget is Scrollable && widget.controller == controller,
          ),
        );
        expect(lastRow.hitTestable(), findsOneWidget);
        expect(tester.getBottomLeft(footer), bottom);
        expect(find.text('Summe: 1540'), findsOneWidget);
      },
    );

    testWidgets(
      '${width.toInt()} px renders loading, empty and retriable errors',
      (tester) async {
        final rows = <_Entry>[];
        await _pump(tester, width, rows: rows, loading: true);
        expect(find.byType(CircularProgressIndicator), findsOneWidget);

        await _pump(tester, width, rows: rows);
        expect(find.byType(EmptyState), findsOneWidget);
        expect(
          tester.widget<ExportButton>(find.byType(ExportButton)).file,
          isNull,
        );

        var retried = false;
        await _pump(
          tester,
          width,
          rows: rows,
          error: LoadError(
            title: 'Laden fehlgeschlagen',
            onRetry: () => retried = true,
          ),
        );
        expect(find.byType(LoadError), findsOneWidget);
        await tester.tap(find.text('Erneut versuchen'));
        expect(retried, isTrue);
      },
    );

    testWidgets('${width.toInt()} px puts the footer below the last row', (
      tester,
    ) async {
      await _pump(
        tester,
        width,
        rows: [
          (id: 1, amount: 10, group: 'Gruppe A', status: 'open'),
          (id: 2, amount: 20, group: 'Gruppe A', status: 'open'),
        ],
        footer: const Text('Hinweis unter der Tabelle'),
      );

      expect(
        tester.getTopLeft(find.text('Hinweis unter der Tabelle')).dy,
        greaterThan(tester.getBottomLeft(find.text('Eintrag 2')).dy),
      );
    });
  }

  group('column filters', () {
    final rows = [
      (id: 1, amount: 10, group: 'Gruppe A', status: 'open'),
      (id: 2, amount: 20, group: 'Gruppe B', status: 'closed'),
    ];
    final button = find.byKey(const Key('table-filters'));

    testWidgets('fold behind a button on a narrow table', (tester) async {
      await _pump(tester, 320, rows: rows);
      expect(find.text('Ersten Eintrag ausblenden'), findsOneWidget);
      expect(find.byType(FilterDropdown), findsNothing);
      expect(
        tester.getSemantics(button),
        isSemantics(label: 'Filter', isButton: true, isExpanded: false),
      );

      await tester.tap(button);
      await tester.pumpAndSettle();
      expect(
        tester.getSemantics(button),
        isSemantics(label: 'Filter', isButton: true, isExpanded: true),
      );
      expect(find.byType(FilterDropdown), findsOneWidget);
      expect(find.byType(SearchSelect<String>), findsOneWidget);
    });

    testWidgets('stay visible as chips and as a count once folded', (
      tester,
    ) async {
      await _pump(tester, 320, rows: rows);
      await tester.tap(button);
      await tester.pumpAndSettle();
      await tester.tap(find.byType(FilterDropdown));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Offen').last);
      await tester.pumpAndSettle();
      await tester.tap(button);
      await tester.pumpAndSettle();

      expect(find.byType(FilterDropdown), findsNothing);
      expect(find.text('Filter (1)'), findsOneWidget);
      expect(find.text('Status: Offen'), findsOneWidget);
      expect(find.text('Gesamt: 1'), findsOneWidget);
    });

    testWidgets('stay in one row where they fit', (tester) async {
      await _pump(tester, 800, rows: rows);
      expect(button, findsNothing);
      expect(find.byType(FilterDropdown), findsOneWidget);
    });

    testWidgets('never fold on a wide table', (tester) async {
      await _pump(tester, 1280, rows: rows);
      expect(button, findsNothing);
      expect(find.byType(FilterDropdown), findsOneWidget);
    });
  });
}

Future<void> _pump(
  WidgetTester tester,
  double width, {
  required List<_Entry> rows,
  bool loading = false,
  LoadError? error,
  Widget? footer,
}) async {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = Size(width, 900);
  addTearDown(tester.view.reset);
  var excludeFirst = false;
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: StatefulBuilder(
          builder: (context, setState) => NahbarTable<_Entry>(
            title: 'Einträge',
            columns: _columns,
            rows: rows,
            loading: loading,
            error: error,
            footer: footer,
            empty: const EmptyState(
              icon: Icons.search_off,
              title: 'Keine Einträge',
              message: 'Filter ändern',
            ),
            pageFilters: [
              TextButton(
                onPressed: () => setState(() => excludeFirst = true),
                child: const Text('Ersten Eintrag ausblenden'),
              ),
            ],
            pageFilter: (row) => !excludeFirst || row.id != 1,
            summary: (rows) => [
              'Gesamt: ${rows.length}',
              'Summe: ${rows.fold<int>(0, (sum, row) => sum + row.amount)}',
            ],
            export: (rows) => csvDownload('eintraege', [
              CsvTable(
                ['ID'],
                [
                  for (final row in rows) [row.id],
                ],
              ),
            ]),
          ),
        ),
      ),
    ),
  );
  await tester.pump();
}
