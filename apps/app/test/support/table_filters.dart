import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';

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
