import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/nahbar_table.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

typedef _Row = ({String name, String note, int cents, int actions});

const _longNote =
    'Eine sehr lange Notiz, die in keine schmale Spalte passt und deshalb '
    'gekürzt werden muss';

final _rows = <_Row>[
  (name: 'Anna Berger', note: _longNote, cents: 57500, actions: 1),
  (name: 'Helmut Krause', note: 'kurz', cents: 120, actions: 2),
];

List<NahbarTableColumn<_Row>> _columns() => [
  NahbarTableColumn(
    id: 'name',
    label: 'Name',
    flex: 2,
    emphasis: true,
    compare: (a, b) => a.name.compareTo(b.name),
    cell: (_, row) => EllipsisText(row.name),
  ),
  NahbarTableColumn(
    id: 'note',
    label: 'Notiz',
    width: 120,
    cell: (_, row) => EllipsisText(row.note),
  ),
  NahbarTableColumn(
    id: 'employment',
    label: 'Beschäftigungsverhältnis',
    shortLabel: 'Beschäft.',
    width: 90,
    cell: (_, row) => const EllipsisText('Vollzeit'),
  ),
  NahbarTableColumn(
    id: 'amount',
    label: 'Betrag',
    width: 100,
    numeric: true,
    compare: (a, b) => a.cents.compareTo(b.cents),
    summary: (rows) => '${rows.fold(0, (sum, r) => sum + r.cents)} ct',
    cell: (_, row) => EllipsisText('${row.cents} ct'),
  ),
  NahbarTableColumn.actions(
    width: 120,
    cell: (_, row) => Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        for (var i = 0; i < row.actions; i++)
          IconButton(
            key: ValueKey('act-${row.name}-$i'),
            tooltip: 'Aktion $i',
            onPressed: () {},
            icon: const Icon(Icons.edit),
          ),
      ],
    ),
  ),
];

Future<void> _pump(
  WidgetTester tester,
  double width, {
  List<NahbarTableColumn<_Row>>? columns,
}) async {
  tester.view.physicalSize = Size(width, 1000);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: NahbarTable<_Row>(
          title: 'Zellen',
          columns: columns ?? _columns(),
          rows: _rows,
          summary: (rows) => ['${rows.length} Zeilen'],
          empty: const EmptyState(
            icon: Icons.inbox,
            title: 'Leer',
            message: 'Nichts da.',
          ),
          initialSort: 'name',
        ),
      ),
    ),
  );
  await tester.pump();
}

void main() {
  testWidgets('1280 px keeps a gap between cells and cuts a long text', (
    tester,
  ) async {
    await _pump(tester, 1280);

    final name = tester.getRect(find.text('Anna Berger'));
    final note = tester.getRect(find.byTooltip(_longNote));
    final employment = tester.getRect(find.text('Vollzeit').first);
    expect(note.right, lessThanOrEqualTo(employment.left - AppTable.columnGap));
    expect(name.right, lessThan(note.left - AppTable.columnGap));

    final tip = find.byTooltip(_longNote);
    expect(tip, findsOneWidget);
    expect(find.byTooltip('kurz'), findsNothing, reason: 'fits, no tooltip');
    expect(tester.getSize(tip).width, lessThanOrEqualTo(120));
    expect(tester.takeException(), isNull);
  });

  testWidgets('1280 px sets the primary column in ink and semibold', (
    tester,
  ) async {
    await _pump(tester, 1280);

    final name = tester.widget<Text>(find.text('Anna Berger'));
    final style = DefaultTextStyle.of(tester.element(find.text('Anna Berger')))
        .style;
    expect(style.fontWeight, FontWeight.w600);
    expect(style.color, buildNahbarTheme().extension<NahbarPalette>()!.ink);
    expect(name.style, isNull, reason: 'the table sets the style');
    final plain = DefaultTextStyle.of(
      tester.element(find.text('Vollzeit').first),
    ).style;
    expect(plain.fontSize, AppText.cell.fontSize);
    expect(plain.fontWeight, isNot(FontWeight.w600));
  });

  testWidgets('1280 px right-aligns a numeric heading, cell and summary', (
    tester,
  ) async {
    await _pump(tester, 1280);

    final heading = tester.getRect(find.byKey(const ValueKey('sort-amount')));
    final cell = tester.getRect(find.text('57500 ct'));
    final shorter = tester.getRect(find.text('120 ct'));
    final summary = tester.getRect(find.text('57620 ct'));
    expect(cell.right, closeTo(heading.right, 0.01));
    expect(shorter.right, closeTo(heading.right, 0.01));
    expect(summary.right, closeTo(heading.right, 0.01));
    expect(shorter.left, greaterThan(cell.left), reason: 'ends, not starts');
    final style = DefaultTextStyle.of(tester.element(find.text('57500 ct')));
    expect(
      style.style.fontFeatures,
      contains(const FontFeature.tabularFigures()),
    );
    expect(style.textAlign, TextAlign.end);
  });

  testWidgets('1280 px starts the actions at the same x in every row', (
    tester,
  ) async {
    await _pump(tester, 1280);

    final first = tester.getRect(
      find.byKey(const ValueKey('act-Anna Berger-0')),
    );
    final second = tester.getRect(
      find.byKey(const ValueKey('act-Helmut Krause-0')),
    );
    expect(first.left, closeTo(second.left, 0.01));
    expect(find.byTooltip('Aktion 0'), findsNWidgets(2));
    expect(
      find.byKey(const ValueKey('sort-actions')),
      findsNothing,
      reason: 'actions are not sortable',
    );
  });

  testWidgets('1280 px keeps a heading on one line and shortens it', (
    tester,
  ) async {
    await _pump(tester, 1280);

    expect(find.text('BESCHÄFT.'), findsOneWidget);
    expect(find.byTooltip('Beschäftigungsverhältnis'), findsOneWidget);
    expect(find.text('BESCHÄFTIGUNGSVERHÄLTNIS'), findsNothing);
    final heading = tester.widget<Text>(find.text('BESCHÄFT.'));
    expect(heading.maxLines, 1);
    expect(heading.overflow, TextOverflow.ellipsis);
  });

  testWidgets('320 px cuts a long text with a tooltip on the card', (
    tester,
  ) async {
    await _pump(tester, 320);

    expect(find.byTooltip(_longNote), findsOneWidget);
    expect(find.text('Anna Berger'), findsOneWidget);
    expect(find.text('57500 ct'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('a status chip stays on one line and names its text', (
    tester,
  ) async {
    const label = 'Eine Bezeichnung, die für den Chip zu lang ist';
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: Center(
            child: SizedBox(
              width: 90,
              child: StatusChip(label, NahbarPalette.light.amber),
            ),
          ),
        ),
      ),
    );

    final chip = tester.getSize(find.byType(StatusChip));
    final text = tester.widget<Text>(find.text(label));
    expect(text.maxLines, 1);
    expect(text.softWrap, isFalse);
    expect(text.overflow, TextOverflow.ellipsis);
    expect(chip.width, lessThanOrEqualTo(90));
    expect(chip.height, lessThan(28), reason: 'one line of 11.5 px text');
    expect(find.byTooltip(label), findsOneWidget);
  });
}
