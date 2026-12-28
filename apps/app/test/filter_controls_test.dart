import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/nahbar_table.dart';
import 'package:nahbar/search_select.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'support/csv_capture.dart';
import 'support/table_filters.dart';

typedef _Row = ({String name, String city, String status});

final _rows = <_Row>[
  (name: 'Anna', city: 'Neuss', status: 'open'),
  (name: 'Berta', city: 'Köln', status: 'closed'),
];

Future<void> _pump(WidgetTester tester, double width) async {
  final session = demoSavingFiles();
  addTearDown(() => appState = session.original);
  tester.view.physicalSize = Size(width, 900);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: NahbarTable<_Row>(
          title: 'Filter',
          rows: _rows,
          summary: (rows) => ['${rows.length} Zeilen'],
          empty: const EmptyState(
            icon: Icons.inbox,
            title: 'Leer',
            message: 'Nichts da.',
          ),
          pageFilters: [
            StatusChip.filter(
              'Alle',
              NahbarPalette.light.teal,
              selected: true,
              onSelected: (_) {},
            ),
            FilterSearchField(hint: 'Name', onChanged: (_) {}),
            FilterSearchSelect(
              label: 'Team',
              value: '',
              options: const {'a': 'Team A'},
              onChanged: (_) {},
            ),
            FilterDropdown(
              label: 'Zeitraum',
              value: '',
              options: const {'week': 'Woche'},
              onChanged: (_) {},
            ),
          ],
          export: (rows) => Download(
            name: 'x.csv',
            bytes: Uint8List(0),
            mimeType: 'text/csv',
          ),
          columns: [
            NahbarTableColumn<_Row>(
              id: 'name',
              label: 'Name',
              cell: (_, r) => Text(r.name),
              filterValue: (r) => r.name,
            ),
            NahbarTableColumn<_Row>(
              id: 'status',
              label: 'Status',
              cell: (_, r) => Text(r.status),
              filterValue: (r) => r.status,
              filterOptions: const {'open': 'Offen', 'closed': 'Zu'},
            ),
          ],
        ),
      ),
    ),
  );
  await tester.pump();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final width in [320.0, 1280.0]) {
    testWidgets('${width.toInt()} px gives every filter control one height', (
      tester,
    ) async {
      await _pump(tester, width);
      await openTableFilters(tester);

      final controls = {
        'chip': find.widgetWithText(SizedBox, 'Alle').first,
        'search field': find.byType(FilterSearchField),
        'search select': find.byType(FilterSearchSelect),
        if (width == 320)
          'column search select': find.byType(SearchSelect<String>).last,
        'dropdown': find.byType(FilterDropdown),
        // The button's tap target is padded to 48 on touch platforms; its
        // painted surface is the Material inside.
        'export': find
            .descendant(
              of: find.byType(ExportButton),
              matching: find.byType(Material),
            )
            .first,
      };
      for (final MapEntry(key: name, value: finder) in controls.entries) {
        expect(finder, findsWidgets, reason: name);
        expect(
          tester.getSize(finder.first).height,
          AppControlHeight.filter,
          reason: name,
        );
      }
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('filter fields share width, icon and icon position', (
    tester,
  ) async {
    await _pump(tester, 1280);

    final looks = {
      for (final (type, icon) in [
        (FilterSearchField, Icons.search),
        (FilterSearchSelect, Icons.arrow_drop_down),
        (FilterDropdown, Icons.arrow_drop_down),
      ])
        type: () {
          final field = find.byType(type).first;
          final glyph = find
              .descendant(of: field, matching: find.byIcon(icon))
              .first;
          final theme = IconTheme.of(tester.element(glyph));
          final widget = tester.widget<Icon>(glyph);
          return (
            width: tester.getSize(field).width,
            inset: tester.getRect(field).right - tester.getCenter(glyph).dx,
            fromTop: tester.getCenter(glyph).dy - tester.getRect(field).top,
            size: widget.size ?? theme.size,
            color: widget.color ?? theme.color,
          );
        }(),
    };
    expect(looks.values.toSet(), hasLength(1), reason: '$looks');
  }, variant: TargetPlatformVariant.only(TargetPlatform.macOS));

  testWidgets('a filter dropdown renders in the theme font', (tester) async {
    await _pump(tester, 1280);

    final dropdown = tester.widget<DropdownButton<String>>(
      find.byType(DropdownButton<String>),
    );
    expect(dropdown.style!.fontFamily, 'Roboto');
    expect(dropdown.style!.fontSize, AppText.filterControl.fontSize);
  });
}
