import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

/// Expects [text] in the closing row of a wide `NahbarTable`, under the sortable
/// heading of column [columnId]: its edge lines up with the heading's, left
/// for a text column and right for a numeric one.
void expectSummary(WidgetTester tester, String columnId, String text) {
  final heading = tester.getRect(find.byKey(ValueKey('sort-$columnId')));
  final candidates = find.text(text);
  expect(candidates, findsWidgets, reason: 'no "$text" for $columnId');
  final rects = [
    for (var i = 0; i < candidates.evaluate().length; i++)
      tester.getRect(candidates.at(i)),
  ];
  final bottom = rects.map((r) => r.top).reduce((a, b) => a > b ? a : b);
  final lined = rects.any(
    (r) =>
        r.top == bottom &&
        ((r.left - heading.left).abs() < 0.5 ||
            (r.right - heading.right).abs() < 0.5),
  );
  expect(
    lined,
    isTrue,
    reason: '"$text" is not under the $columnId heading: $rects vs $heading',
  );
}

/// Expects the summary of a table at one width: a narrow layout lists the
/// [flat] strings, a wide one puts each text of [columns] (column id to text)
/// under its heading.
void expectSummaryRow(
  WidgetTester tester, {
  required bool wide,
  required List<String> flat,
  required Map<String, String> columns,
}) {
  if (wide) {
    for (final MapEntry(key: id, value: text) in columns.entries) {
      expectSummary(tester, id, text);
    }
  } else {
    for (final text in flat) {
      expect(find.text(text), findsOneWidget, reason: text);
    }
  }
}
