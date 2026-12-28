import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/csv_export.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/nahbar_table.dart';
import 'package:nahbar/text_match.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'support/csv_capture.dart';
import 'support/table_filters.dart';

typedef _Row = ({String name, String phone, String city});

const _rows = <_Row>[
  (name: 'Anna', phone: '0170/123 45 67', city: 'Essen'),
  (name: 'Bernd', phone: '0201 998877', city: 'Essen'),
  (name: 'Clara', phone: '+49 170 1234999', city: 'Bochum'),
];

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  late List<Download> saved;

  setUp(() {
    final session = demoSavingFiles();
    saved = session.saved;
    addTearDown(() => appState = session.original);
  });

  final field = find.descendant(
    of: find.byWidgetPredicate(
      (w) =>
          w.key == const ValueKey('phone') ||
          w.key == const ValueKey('filter-phone'),
    ),
    matching: find.byType(TextField),
  );

  Future<void> openPhoneFilter(WidgetTester tester, double width) async {
    if (width < 900) return openTableFilters(tester);
    await openColumnFilter(tester, 'Telefon');
  }

  for (final width in [320.0, 1280.0]) {
    testWidgets('${width.toInt()} px filters a column by typed text', (
      tester,
    ) async {
      await _pump(tester, width);
      await openPhoneFilter(tester, width);

      await tester.enterText(field, ' +49 170 1234567 ');
      await tester.pumpAndSettle();

      expect(find.text('Gesamt: 1'), findsOneWidget);
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Export'));
      await tester.pumpAndSettle();
      expect(csvLines(saved.single), ['Name', 'Anna']);

      await tester.tap(find.byTooltip('Telefon zurücksetzen'));
      await tester.pumpAndSettle();
      expect(find.text('Gesamt: 3'), findsOneWidget);
      if (width > 900) await openPhoneFilter(tester, width);
      expect(tester.widget<TextField>(field).controller!.text, isEmpty);
    });
  }

  testWidgets('combines with an option filter', (tester) async {
    await _pump(tester, 1280, filters: {'city': 'Essen'});
    await openPhoneFilter(tester, 1280);
    await tester.enterText(field, '0170');
    await tester.pumpAndSettle();
    expect(find.text('Gesamt: 1'), findsOneWidget);
  });

  testWidgets('stays open and keeps its text when no row matches', (
    tester,
  ) async {
    await _pump(tester, 1280);
    await openPhoneFilter(tester, 1280);
    expect(tester.widget<TextField>(field).focusNode!.hasFocus, isTrue);

    await tester.enterText(field, '555');
    await tester.pumpAndSettle();
    expect(find.text('Keine Einträge'), findsOneWidget);
    expect(tester.widget<TextField>(field).controller!.text, '555');

    await tester.enterText(field, '0201');
    await tester.pumpAndSettle();
    expect(find.text('Gesamt: 1'), findsOneWidget);
  });

  testWidgets('"Ohne Angabe" keeps the rows without a value', (tester) async {
    await _pump(
      tester,
      1280,
      rows: [..._rows, (name: 'Dora', phone: '', city: '')],
    );
    await filterColumn(tester, 'Ort', 'Ohne Angabe');
    expect(find.text('Gesamt: 1'), findsOneWidget);
    expect(find.text('Ort: Ohne Angabe'), findsOneWidget);

    await filterColumn(tester, 'Ort', 'Alle');
    expect(find.text('Gesamt: 4'), findsOneWidget);
  });

  testWidgets('the search of a long list keeps a typed space', (tester) async {
    await _pump(
      tester,
      1280,
      rows: [
        for (var i = 1; i <= 6; i++)
          (name: 'N$i', phone: '', city: 'Bad Ort $i'),
      ],
    );
    final filter = await openColumnFilter(tester, 'Ort');
    final search = find.descendant(
      of: filter,
      matching: find.byType(TextField),
    );
    await tester.enterText(search, 'Bad ');
    await tester.pumpAndSettle();
    expect(tester.widget<TextField>(search).controller!.text, 'Bad ');
    expect(find.widgetWithText(MenuItemButton, 'Bad Ort 1'), findsOneWidget);
  });

  testWidgets('opening the filter does not sort the column', (tester) async {
    await _pump(tester, 1280);
    await openColumnFilter(tester, 'Ort');
    expect(
      find.descendant(
        of: find.byKey(const ValueKey('sort-name')),
        matching: find.byIcon(Icons.arrow_upward),
      ),
      findsOneWidget,
    );
    expect(
      tester.getTopLeft(find.text('Anna')).dy,
      lessThan(tester.getTopLeft(find.text('Clara')).dy),
    );
  });

  testWidgets('keeps its text while the filters are folded', (tester) async {
    await _pump(tester, 320, filters: {'phone': '0201'});
    expect(find.text('Gesamt: 1'), findsOneWidget);
    await openTableFilters(tester);
    expect(tester.widget<TextField>(field).controller!.text, '0201');
  });

  testWidgets('leaves the search shortcuts to the page search', (tester) async {
    await _pump(tester, 1280);
    await openPhoneFilter(tester, 1280);
    expect(FilterSearchField.focusOnPage(), isFalse);
  });
}

Future<void> _pump(
  WidgetTester tester,
  double width, {
  Map<String, String> filters = const {},
  List<_Row> rows = _rows,
}) async {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = Size(width, 900);
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: NahbarTable<_Row>(
          title: 'Einträge',
          rows: rows,
          initialFilters: filters,
          columns: [
            NahbarTableColumn(
              id: 'name',
              label: 'Name',
              cell: (_, row) => Text(row.name),
              compare: (a, b) => a.name.compareTo(b.name),
            ),
            NahbarTableColumn(
              id: 'phone',
              label: 'Telefon',
              cell: (_, row) => Text(row.phone),
              filterMatch: (row, query) => containsPhone(row.phone, query),
            ),
            NahbarTableColumn(
              id: 'city',
              label: 'Ort',
              cell: (_, row) => Text(row.city),
              filterValue: (row) => row.city,
              compare: (a, b) => a.city.compareTo(b.city),
            ),
          ],
          summary: (rows) => ['Gesamt: ${rows.length}'],
          empty: const EmptyState(
            icon: Icons.inbox_outlined,
            title: 'Keine Einträge',
            message: 'Kein Eintrag passt.',
          ),
          export: (rows) => csvDownload('liste', [
            CsvTable(
              ['Name'],
              [
                for (final row in rows) [row.name],
              ],
            ),
          ]),
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
}
