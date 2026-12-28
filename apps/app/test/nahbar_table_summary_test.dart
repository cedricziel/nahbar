import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/nahbar_table.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

typedef _Entry = ({int id, int amount});

final _columns = [
  NahbarTableColumn<_Entry>(
    id: 'name',
    label: 'Name',
    cell: (_, row) => Text('Eintrag ${row.id}'),
    compare: (a, b) => a.id.compareTo(b.id),
    summary: (rows) => '${rows.length} Einträge',
  ),
  NahbarTableColumn<_Entry>(
    id: 'amount',
    label: 'Betrag',
    cell: (_, row) => Text('${row.amount}'),
    alignment: Alignment.centerRight,
    summary: (rows) => 'Σ ${rows.fold<int>(0, (sum, row) => sum + row.amount)}',
  ),
];

const _flat = ['Gesamt: 40', 'Summe: 820'];

void main() {
  for (final width in [320.0, 1280.0]) {
    final wide = width > 900;

    testWidgets('${width.toInt()} px summary shares the card edges', (
      tester,
    ) async {
      await _pump(tester, width, count: 3);
      final card = _cardRect(tester);
      final summary = _summaryRect(tester);
      expect(summary.left, card.left);
      expect(summary.right, card.right);
      if (wide) {
        expect(
          tester.getTopLeft(find.text('3 Einträge')).dx,
          tester.getTopLeft(find.text('NAME')).dx,
        );
      }
    });

    testWidgets('${width.toInt()} px column totals sit under their columns', (
      tester,
    ) async {
      await _pump(tester, width, count: 3);
      if (!wide) {
        for (final text in _flat) {
          expect(find.text(text), findsOneWidget);
        }
        expect(find.text('3 Einträge'), findsNothing);
        return;
      }
      expect(find.text('3 Einträge'), findsOneWidget);
      expect(
        tester.getTopLeft(find.text('3 Einträge')).dx,
        tester.getTopLeft(find.text('Eintrag 1')).dx,
      );
      expect(
        tester.getTopRight(find.text('Σ 6')).dx,
        tester.getTopRight(find.text('1')).dx,
      );
      expect(find.text('Gesamt: 40'), findsNothing);
    });

    testWidgets('${width.toInt()} px summary meets the last row at the end', (
      tester,
    ) async {
      await _pump(tester, width, count: 3);
      final lastRow = tester.getRect(_row('Eintrag 3'));
      final gap = _summaryRect(tester).top - lastRow.bottom;
      expect(gap, closeTo(0, 0.01));

      await _pump(tester, width, count: 40);
      await _scrollToEnd(tester);
      expect(find.text('Eintrag 40'), findsOneWidget);
      final end =
          _summaryRect(tester).top - tester.getRect(_row('Eintrag 40')).bottom;
      expect(end, closeTo(0, 0.01));
    });

    testWidgets('${width.toInt()} px summary stays visible while scrolling', (
      tester,
    ) async {
      await _pump(tester, width, count: 40);
      final top = _summaryRect(tester).top;
      await tester.drag(find.byType(CustomScrollView), const Offset(0, -400));
      await tester.pump();
      expect(find.text('Eintrag 1'), findsNothing);
      expect(_anchor.hitTestable(), findsOneWidget);
      expect(_summaryRect(tester).top, top);
    });

    testWidgets('${width.toInt()} px no summary while loading', (tester) async {
      await _pump(tester, width, count: 3, loading: true);
      expect(_anchor, findsNothing);
    });

    testWidgets('${width.toInt()} px footer follows the summary', (
      tester,
    ) async {
      await _pump(tester, width, count: 3, footer: const Text('Fußnote'));
      final summary = _summaryRect(tester);
      expect(
        tester.getRect(_row('Eintrag 3')).bottom,
        lessThanOrEqualTo(summary.top),
      );
      expect(
        tester.getTopLeft(find.text('Fußnote')).dy,
        greaterThan(summary.bottom),
      );
    });
  }
}

/// The row of [text]: a `MobileCard` (with its margin) on a narrow layout,
/// else its `InkWell`.
Finder _row(String text) =>
    find
        .ancestor(
          of: find.text(text),
          matching: find.byWidgetPredicate(
            (widget) => widget is MobileCard,
            description: 'MobileCard',
          ),
        )
        .evaluate()
        .isNotEmpty
    ? find
          .ancestor(of: find.text(text), matching: find.byType(MobileCard))
          .first
    : find.ancestor(of: find.text(text), matching: find.byType(InkWell)).first;

/// Text inside the summary row: a column total on a wide layout, else the
/// flat list.
Finder get _anchor => find.byWidgetPredicate(
  (widget) =>
      widget is Text &&
      (widget.data == _flat.first || widget.data!.startsWith('Σ')),
);

Rect _summaryRect(WidgetTester tester) => tester.getRect(
  find.ancestor(of: _anchor, matching: find.byType(DecoratedBox)).first,
);

/// The card's outer rect: the table title sits one card inset inside it.
Rect _cardRect(WidgetTester tester) {
  final title = tester.getTopLeft(find.text('Einträge'));
  final view = tester.view.physicalSize.width;
  final left = title.dx - AppSpacing.lg;
  return Rect.fromLTRB(left, 0, view - left, 0);
}

Future<void> _scrollToEnd(WidgetTester tester) async {
  final scrollable = find.byType(Scrollable).first;
  for (var i = 0; i < 20; i++) {
    await tester.drag(scrollable, const Offset(0, -2000));
    await tester.pump();
  }
  await tester.pumpAndSettle();
}

Future<void> _pump(
  WidgetTester tester,
  double width, {
  required int count,
  bool loading = false,
  Widget? footer,
}) async {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = Size(width, 700);
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: NahbarTable<_Entry>(
          title: 'Einträge',
          columns: _columns,
          rows: [for (var i = 1; i <= count; i++) (id: i, amount: i)],
          loading: loading,
          footer: footer,
          empty: const EmptyState(
            icon: Icons.search_off,
            title: 'Keine Einträge',
            message: 'Filter ändern',
          ),
          summary: (rows) => _flat,
        ),
      ),
    ),
  );
  await tester.pump();
}
