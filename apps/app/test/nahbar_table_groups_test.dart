import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/nahbar_table.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

typedef _Row = ({String name, int a, int b});

final _columns = [
  NahbarTableColumn<_Row>(
    id: 'name',
    label: 'Name',
    flex: 2,
    cell: (_, r) => Text(r.name),
    compare: (x, y) => x.name.compareTo(y.name),
  ),
  NahbarTableColumn<_Row>(
    id: 'soll-a',
    label: 'Soll',
    group: 'Woche A',
    cell: (_, r) => Text('${r.a}'),
    compare: (x, y) => x.a.compareTo(y.a),
  ),
  NahbarTableColumn<_Row>(
    id: 'plan-a',
    label: 'Plan',
    group: 'Woche A',
    cell: (_, r) => Text('${r.a + 1}'),
  ),
  NahbarTableColumn<_Row>(
    id: 'soll-b',
    label: 'Soll',
    group: 'Woche B',
    cell: (_, r) => Text('${r.b}'),
    compare: (x, y) => x.b.compareTo(y.b),
  ),
];

Future<void> _pump(WidgetTester tester, double width) async {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = Size(width, 900);
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: NahbarTable<_Row>(
          title: 'Gruppen',
          columns: _columns,
          rows: const [(name: 'Anna', a: 7, b: 4)],
          summary: (rows) => ['Gesamt: ${rows.length}'],
          empty: const EmptyState(
            icon: Icons.search_off,
            title: 'Keine Zeilen',
            message: '',
          ),
        ),
      ),
    ),
  );
  await tester.pump();
}

void main() {
  testWidgets('1280 px spans a heading band over each group', (tester) async {
    await _pump(tester, 1280);

    final a = tester.getRect(find.byKey(const ValueKey('group-Woche A')));
    final b = tester.getRect(find.byKey(const ValueKey('group-Woche B')));
    final soll = tester.getRect(find.byKey(const ValueKey('sort-soll-a')));
    final sollB = tester.getRect(find.byKey(const ValueKey('sort-soll-b')));
    expect(find.text('Woche A'), findsOne);
    expect(find.text('Woche B'), findsOne);
    expect(a.left, lessThanOrEqualTo(soll.left), reason: 'band starts at Soll');
    expect(
      b.left - a.right,
      closeTo(AppTable.columnGap, 0.01),
      reason: 'bands are a column gap apart',
    );
    expect(b.left, lessThanOrEqualTo(sollB.left));
    expect(a.width, greaterThan(b.width), reason: 'two columns span wider');
    expect(find.text('SOLL'), findsNWidgets(2));
  });

  testWidgets('320 px names the group on every card label', (tester) async {
    await _pump(tester, 320);

    expect(find.byKey(const ValueKey('group-Woche A')), findsNothing);
    expect(find.text('Woche A · Soll'), findsWidgets);
    expect(find.text('Woche A · Plan'), findsOne);
    expect(find.text('Woche B · Soll'), findsWidgets);
    expect(tester.takeException(), isNull);
  });

  testWidgets('a table without groups has no band', (tester) async {
    tester.view.devicePixelRatio = 1;
    tester.view.physicalSize = const Size(1280, 900);
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: NahbarTable<_Row>(
            title: 'Ohne',
            columns: [
              for (final c in _columns)
                NahbarTableColumn<_Row>(
                  id: c.id,
                  label: c.label,
                  cell: c.cell,
                  compare: c.compare,
                ),
            ],
            rows: const [(name: 'Anna', a: 7, b: 4)],
            summary: (rows) => ['Gesamt: ${rows.length}'],
            empty: const EmptyState(
              icon: Icons.search_off,
              title: 'Leer',
              message: '',
            ),
          ),
        ),
      ),
    );
    await tester.pump();

    expect(find.byKey(const ValueKey('group-Woche A')), findsNothing);
  });
}
