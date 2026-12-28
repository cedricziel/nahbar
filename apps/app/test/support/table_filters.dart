import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/filter_bar.dart';

import 'search_select.dart';

/// Unfolds the column filters of a narrow `NahbarTable`. Does nothing when
/// they are open already or the table shows them all. [table] names one of
/// several tables on a page.
Future<void> openTableFilters(WidgetTester tester, {Finder? table}) async {
  final button = find.byKey(const Key('table-filters'));
  final folded = find.descendant(
    of: table == null ? button : find.descendant(of: table, matching: button),
    matching: find.byIcon(Icons.filter_list),
  );
  if (folded.evaluate().isEmpty) return;
  await tester.ensureVisible(folded);
  await tester.pump();
  await tester.tap(folded);
  await tester.pumpAndSettle();
}

/// Opens the filter in the heading of the column [label] of a wide table.
/// Returns the button, which holds the open filter in its subtree.
Future<Finder> openColumnFilter(
  WidgetTester tester,
  String label, {
  Finder? table,
}) async {
  final button = _in(table, _columnFilter(label));
  await Scrollable.ensureVisible(tester.element(button), alignment: 0.4);
  await tester.pumpAndSettle();
  await tester.tap(button);
  await tester.pumpAndSettle();
  return button;
}

/// Sets the filter of the column [label] to [option], in the column heading
/// or, on a narrow table, in the controls above the cards.
Future<void> filterColumn(
  WidgetTester tester,
  String label,
  String option, {
  Finder? table,
}) async {
  if (tester.any(_in(table, _columnFilter(label)))) {
    final button = await openColumnFilter(tester, label, table: table);
    final search = find.descendant(
      of: button,
      matching: find.byType(TextField),
    );
    if (tester.any(search)) {
      await tester.enterText(search, option);
      await tester.pumpAndSettle();
    }
    await tester.tap(find.widgetWithText(MenuItemButton, option).hitTestable());
    await tester.pumpAndSettle();
    return;
  }
  await openTableFilters(tester, table: table);
  final dropdown = _in(
    table,
    find.byWidgetPredicate((w) => w is FilterDropdown && w.label == label),
  );
  if (!tester.any(dropdown)) {
    await searchAndSelect(
      tester,
      _in(table, find.widgetWithText(TextField, label)),
      option,
    );
    return;
  }
  await Scrollable.ensureVisible(tester.element(dropdown), alignment: 0.4);
  await tester.pumpAndSettle();
  await tester.tap(dropdown);
  await tester.pumpAndSettle();
  await tester.tap(find.text(option).last);
  await tester.pumpAndSettle();
}

Finder _columnFilter(String label) =>
    find.byWidgetPredicate((w) => w is ColumnFilterButton && w.label == label);

Finder _in(Finder? table, Finder finder) =>
    table == null ? finder : find.descendant(of: table, matching: finder);
