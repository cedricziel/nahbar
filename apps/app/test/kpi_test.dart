import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/kpi.dart';
import 'package:nahbar/theme.dart';

const _icon = Icons.people_outline;

List<KpiCard> _cards(int count) => [
  for (var i = 0; i < count; i++)
    KpiCard(
      key: Key('card-$i'),
      label: 'Karte $i',
      value: '${i + 1}',
      icon: _icon,
      color: NahbarPalette.light.teal,
      // Every other card has a footnote, so the natural heights differ.
      footnote: i.isEven ? 'Fußnote $i' : null,
    ),
];

Future<void> _pump(WidgetTester tester, Widget child, double width) async {
  tester.view.physicalSize = Size(width, 900);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: SingleChildScrollView(
          child: SizedBox(width: width, child: child),
        ),
      ),
    ),
  );
}

Future<void> _pumpGrid(WidgetTester tester, int count, double width) =>
    _pump(tester, KpiGrid(cards: _cards(count)), width);

int _columns(WidgetTester tester, int count) {
  final firstRowTop = tester.getTopLeft(find.byKey(const Key('card-0'))).dy;
  var columns = 0;
  for (var i = 0; i < count; i++) {
    if (tester.getTopLeft(find.byKey(Key('card-$i'))).dy == firstRowTop) {
      columns++;
    }
  }
  return columns;
}

Color? _textColor(WidgetTester tester, String text) =>
    tester.widget<Text>(find.text(text)).style?.color;

void main() {
  group('KpiGrid', () {
    for (final (width, columns) in [
      (320.0, 2),
      (700.0, 3),
      (800.0, 4),
      (1280.0, 4),
    ]) {
      testWidgets('lays out $columns columns at $width px without overflow', (
        tester,
      ) async {
        await _pumpGrid(tester, 7, width);
        expect(tester.takeException(), isNull);
        expect(_columns(tester, 7), columns);
      });
    }

    testWidgets('drops a column when cards would get too narrow', (
      tester,
    ) async {
      await _pumpGrid(tester, 4, 280);
      expect(tester.takeException(), isNull);
      expect(_columns(tester, 4), 1);
    });

    for (final width in [320.0, 800.0, 1280.0]) {
      testWidgets('gives the cards of a row the same height at $width px', (
        tester,
      ) async {
        await _pumpGrid(tester, 7, width);
        final columns = _columns(tester, 7);
        for (var start = 0; start < 7; start += columns) {
          final heights = {
            for (var i = start; i < start + columns && i < 7; i++)
              tester.getSize(find.byKey(Key('card-$i'))).height,
          };
          expect(heights, hasLength(1), reason: 'row at card $start');
        }
        // The two natural heights really differ, or the test proves nothing.
        await _pump(
          tester,
          Column(children: [for (final c in _cards(2)) c]),
          width,
        );
        expect(
          tester.getSize(find.byKey(const Key('card-0'))).height,
          greaterThan(tester.getSize(find.byKey(const Key('card-1'))).height),
        );
      });
    }

    testWidgets('keeps the column width in a short last row', (tester) async {
      await _pumpGrid(tester, 5, 1280);
      expect(
        tester.getSize(find.byKey(const Key('card-4'))).width,
        tester.getSize(find.byKey(const Key('card-0'))).width,
      );
    });

    testWidgets('stacks the cards from the wide width on', (tester) async {
      await _pumpGrid(tester, 4, 900);
      final icon = tester.getCenter(find.byIcon(_icon).first);
      final value = tester.getCenter(find.text('1'));
      expect(icon.dy, lessThan(value.dy));
    });

    for (final width in [360.0, 896.0]) {
      testWidgets('turns the cards compact at $width px', (tester) async {
        await _pumpGrid(tester, 4, width);
        final icon = tester.getRect(find.byIcon(_icon).first);
        final value = tester.getRect(find.text('1'));
        expect(icon.right, lessThan(value.left));
        expect(icon.bottom, greaterThan(value.top));
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('renders nothing without cards', (tester) async {
      await _pumpGrid(tester, 0, 800);
      expect(find.byType(KpiCard), findsNothing);
    });
  });

  group('KpiCard', () {
    testWidgets('shows no icon tile without an icon', (tester) async {
      await _pump(tester, const KpiCard(label: 'Aktiv', value: '3'), 320);
      expect(find.byType(Icon), findsNothing);
      expect(find.text('3'), findsOneWidget);
    });

    testWidgets('an explicit layout beats the grid', (tester) async {
      await _pump(
        tester,
        const KpiGrid(
          cards: [
            KpiCard(
              label: 'Aktiv',
              value: '3',
              icon: _icon,
              layout: KpiLayout.stacked,
            ),
          ],
        ),
        360,
      );
      expect(
        tester.getCenter(find.byIcon(_icon)).dy,
        lessThan(tester.getCenter(find.text('3')).dy),
      );
    });

    for (final width in [320.0, 800.0, 1280.0]) {
      testWidgets('shows the info tooltip at $width px', (tester) async {
        await _pump(
          tester,
          const KpiCard(
            label: 'Auslastung',
            value: '82 %',
            icon: _icon,
            info: 'Ist-Stunden im Verhältnis zum Soll',
          ),
          width,
        );
        expect(find.byIcon(Icons.info_outline), findsOneWidget);
        expect(
          find.byTooltip('Ist-Stunden im Verhältnis zum Soll'),
          findsOneWidget,
        );
        expect(
          find.bySemanticsLabel(RegExp('Erläuterung zu Auslastung')),
          findsOne,
        );
        await tester.tap(find.byIcon(Icons.info_outline));
        await tester.pump();
        expect(find.text('Ist-Stunden im Verhältnis zum Soll'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('has no info icon without info', (tester) async {
      await _pump(
        tester,
        const KpiCard(label: 'Aktiv', value: '3', icon: _icon),
        320,
      );
      expect(find.byIcon(Icons.info_outline), findsNothing);
    });

    testWidgets('colours the delta by direction and goodWhenUp', (
      tester,
    ) async {
      final deltas = [
        (
          'up good',
          KpiDelta(text: '+1', direction: KpiDirection.up),
          NahbarPalette.light.green,
          NahbarPalette.light.greenSoft,
          Icons.arrow_upward,
        ),
        (
          'up bad',
          KpiDelta(text: '+2', direction: KpiDirection.up, goodWhenUp: false),
          NahbarPalette.light.rose,
          NahbarPalette.light.roseSoft,
          Icons.arrow_upward,
        ),
        (
          'down good',
          KpiDelta(text: '-3', direction: KpiDirection.down, goodWhenUp: false),
          NahbarPalette.light.green,
          NahbarPalette.light.greenSoft,
          Icons.arrow_downward,
        ),
        (
          'down bad',
          KpiDelta(text: '-4', direction: KpiDirection.down),
          NahbarPalette.light.rose,
          NahbarPalette.light.roseSoft,
          Icons.arrow_downward,
        ),
        (
          'flat',
          KpiDelta(text: '±0', direction: KpiDirection.flat),
          NahbarPalette.light.muted,
          NahbarPalette.light.border,
          Icons.remove,
        ),
      ];
      for (final (name, delta, color, background, arrow) in deltas) {
        await _pump(
          tester,
          KpiCard(label: name, value: '1', icon: _icon, delta: delta),
          800,
        );
        expect(_textColor(tester, delta.text), color, reason: name);
        expect(tester.widget<Icon>(find.byIcon(arrow)).color, color);
        final chip = tester.widget<Container>(
          find
              .ancestor(
                of: find.text(delta.text),
                matching: find.byType(Container),
              )
              .first,
        );
        expect((chip.decoration! as BoxDecoration).color, background);
      }
    });

    testWidgets('names the comparison of a delta in a tooltip', (tester) async {
      await _pump(
        tester,
        const KpiCard(
          label: 'Stunden',
          value: '151 h',
          icon: _icon,
          delta: KpiDelta(
            text: '+4 h',
            direction: KpiDirection.up,
            comparison: 'ggü. Vormonat',
          ),
        ),
        800,
      );
      expect(find.byTooltip('ggü. Vormonat'), findsOneWidget);
    });

    for (final width in [320.0, 800.0, 1280.0]) {
      testWidgets('fits a delta, info and footnote at $width px', (
        tester,
      ) async {
        for (final layout in KpiLayout.values) {
          await _pump(
            tester,
            KpiCard(
              label: 'Offene Rechnungen im laufenden Monat',
              value: '12.345,67 €',
              icon: _icon,
              layout: layout,
              info: 'Ausgestellt, noch nicht bezahlt',
              footnote: 'Eine längere Fußnote, die umbrechen darf',
              delta: const KpiDelta(
                text: '+1.234,00 €',
                direction: KpiDirection.up,
                goodWhenUp: false,
                comparison: 'ggü. Vormonat',
              ),
            ),
            width,
          );
          expect(tester.takeException(), isNull, reason: '$layout');
        }
      });
    }
  });
}
