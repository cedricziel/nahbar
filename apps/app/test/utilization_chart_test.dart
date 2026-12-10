import 'package:fl_chart/fl_chart.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/utilization_chart.dart';
import 'package:nahbar/utilization_model.dart';

UtilizationRow _row(
  int i, {
  String status = 'ok',
  double actual = 80,
  double target = 80,
  String? name,
}) => UtilizationRow(
  employeeId: 'e$i',
  name: name ?? 'Person$i Muster',
  team: 'A',
  employmentType: 'Teilzeit',
  targetHours: target,
  plannedHours: 90,
  actualHours: actual,
  utilization: target > 0 ? actual / target * 100 : 0,
  status: status,
);

Future<void> _pump(
  WidgetTester tester,
  double width,
  UtilizationChart chart,
) async {
  tester.view.physicalSize = Size(width, 800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(body: SingleChildScrollView(child: chart)),
    ),
  );
}

BarChartData _data(WidgetTester tester) =>
    tester.widget<BarChart>(find.byType(BarChart)).data;

double _ist(BarChartGroupData g) => g.barRods.last.toY;

String _tooltip(WidgetTester tester, int group) {
  final data = _data(tester);
  final item = data.barTouchData.touchTooltipData.getTooltipItem(
    data.barGroups[group],
    group,
    data.barGroups[group].barRods.last,
    0,
  )!;
  return '${item.text}${item.children!.map((c) => c.toPlainText()).join()}';
}

final _colors = NahbarPalette.light;

void main() {
  for (final width in [320.0, 1280.0]) {
    group('at $width px', () {
      testWidgets('draws a Soll and an Ist bar per carer', (tester) async {
        await _pump(
          tester,
          width,
          UtilizationChart(rows: [_row(1), _row(2, actual: 60)]),
        );
        expect(tester.takeException(), isNull);
        final groups = _data(tester).barGroups;
        expect(groups, hasLength(2));
        expect(groups.first.barRods, hasLength(2));
        expect(groups.first.barRods.first.toY, 80);
        expect(groups.first.barRods.first.color, _colors.tealMuted);
      });

      testWidgets('colours the Ist bar by status', (tester) async {
        await _pump(
          tester,
          width,
          UtilizationChart(
            rows: [
              _row(1, actual: 100, status: 'ueberausgelastet', target: 80),
              _row(2, actual: 40, status: 'unterausgelastet'),
              _row(3, actual: 79),
            ],
          ),
        );
        final colors = {
          for (final g in _data(tester).barGroups)
            _ist(g): g.barRods.last.color,
        };
        expect(colors, {
          100: _colors.rose,
          40: _colors.amber,
          79: _colors.teal,
        });
      });

      testWidgets('keeps every bar inside the plot and the card', (
        tester,
      ) async {
        await _pump(
          tester,
          width,
          UtilizationChart(
            rows: [_row(1, actual: 150, target: 140), _row(2, actual: 40)],
          ),
        );
        expect(tester.takeException(), isNull);
        final data = _data(tester);
        expect(
          find.descendant(
            of: find.byType(UtilizationChart),
            matching: find.byType(ClipRect),
          ),
          findsOneWidget,
        );
        for (final g in data.barGroups) {
          for (final rod in g.barRods) {
            expect(rod.toY, lessThanOrEqualTo(data.maxY));
          }
        }
        final chart = tester.getRect(find.byType(BarChart));
        final whole = tester.getRect(find.byType(UtilizationChart));
        expect(chart.top, greaterThanOrEqualTo(whole.top));
        expect(chart.bottom, lessThanOrEqualTo(whole.bottom));
        expect(chart.left, greaterThanOrEqualTo(whole.left));
        expect(chart.right, lessThanOrEqualTo(whole.right));
      });

      testWidgets('shows an empty state without rows', (tester) async {
        await _pump(tester, width, const UtilizationChart(rows: []));
        expect(find.text('Keine Stunden in diesem Zeitraum.'), findsOneWidget);
        expect(find.byType(BarChart), findsNothing);
        expect(tester.takeException(), isNull);
      });
    });
  }

  group('axis', () {
    Future<(double, double)> axisFor(
      WidgetTester tester,
      List<UtilizationRow> rows, [
      UtilizationMode mode = UtilizationMode.hours,
    ]) async {
      await _pump(tester, 800, UtilizationChart(rows: rows, mode: mode));
      final data = _data(tester);
      return (data.maxY, data.gridData.horizontalInterval!);
    }

    testWidgets('ends above 150 h with four to five grid lines', (
      tester,
    ) async {
      final (maxY, step) = await axisFor(tester, [
        _row(1, actual: 150, target: 140),
        _row(2, actual: 120),
      ]);
      expect(maxY, greaterThanOrEqualTo(150));
      expect(maxY / step, inInclusiveRange(4, 5));
    });

    testWidgets('follows the highest Soll as well', (tester) async {
      final (maxY, _) = await axisFor(tester, [
        _row(1, actual: 40, target: 95),
      ]);
      expect(maxY, greaterThanOrEqualTo(95));
    });

    testWidgets('shrinks to the data with a round step', (tester) async {
      final (maxY, step) = await axisFor(tester, [
        _row(1, actual: 40, target: 36),
      ]);
      expect(maxY, 40);
      expect(maxY / step, inInclusiveRange(4, 5));
    });

    testWidgets('labels the ticks with the unit', (tester) async {
      await _pump(
        tester,
        800,
        UtilizationChart(rows: [_row(1, actual: 150, target: 140)]),
      );
      final title = _data(tester).titlesData.leftTitles.sideTitles
          .getTitlesWidget(
            150,
            TitleMeta(
              min: 0,
              max: 150,
              parentAxisSize: 200,
              axisPosition: 0,
              appliedInterval: 30,
              sideTitles: const SideTitles(),
              formattedValue: '150',
              axisSide: AxisSide.left,
              rotationQuarterTurns: 0,
            ),
          );
      expect((title as Text).data, '150 h');
    });
  });

  group('cut-off', () {
    testWidgets('names the cut and opens the full list', (tester) async {
      var opened = 0;
      await _pump(
        tester,
        800,
        UtilizationChart(
          rows: [for (var i = 0; i < 10; i++) _row(i)],
          limit: 8,
          onShowAll: () => opened++,
        ),
      );
      expect(_data(tester).barGroups, hasLength(8));
      expect(find.text('8 von 10'), findsOneWidget);
      await tester.tap(find.text('Alle anzeigen'));
      expect(opened, 1);
    });

    testWidgets('stays silent when everything fits', (tester) async {
      await _pump(
        tester,
        800,
        UtilizationChart(
          rows: [for (var i = 0; i < 8; i++) _row(i)],
          limit: 8,
          onShowAll: () {},
        ),
      );
      expect(find.textContaining(' von '), findsNothing);
      expect(find.text('Alle anzeigen'), findsNothing);
    });

    testWidgets('keeps the carers furthest from Soll', (tester) async {
      await _pump(
        tester,
        800,
        UtilizationChart(
          rows: [
            _row(1, actual: 80),
            _row(2, actual: 20, name: 'Weit Unten'),
            _row(3, actual: 81),
            _row(4, actual: 150, name: 'Weit Oben'),
          ],
          limit: 2,
        ),
      );
      expect([for (final g in _data(tester).barGroups) _ist(g)], [150, 20]);
    });
  });

  group('percent', () {
    final rows = [
      _row(1, actual: 80),
      _row(2, actual: 60, target: 100, status: 'unterausgelastet'),
      _row(3, actual: 150, target: 100, status: 'ueberausgelastet'),
      _row(4, actual: 90, target: 100),
    ];

    Future<void> pump(WidgetTester tester) => _pump(
      tester,
      800,
      UtilizationChart(rows: rows, mode: UtilizationMode.percent),
    );

    testWidgets(
      'draws Ist as a share of Soll, furthest from the corridor first',
      (tester) async {
        await pump(tester);
        final groups = _data(tester).barGroups;
        expect(
          [for (final g in groups) g.barRods.single.toY],
          [150, 60, 100, 90],
        );
        expect(
          [for (final g in groups) g.barRods.single.color],
          [_colors.rose, _colors.amber, _colors.teal, _colors.teal],
        );
      },
    );

    testWidgets('marks the 100 % line and the 70–100 % corridor', (
      tester,
    ) async {
      await pump(tester);
      final data = _data(tester);
      expect(data.extraLinesData.horizontalLines.single.y, 100);
      final band = data.rangeAnnotations.horizontalRangeAnnotations.single;
      expect((band.y1, band.y2), (70, 100));
    });

    testWidgets('keeps at least 0–120 % and grows for outliers', (
      tester,
    ) async {
      await pump(tester);
      expect(_data(tester).maxY, 150);
      await _pump(
        tester,
        800,
        UtilizationChart(
          rows: [_row(1, actual: 40)],
          mode: UtilizationMode.percent,
        ),
      );
      expect(_data(tester).maxY, 120);
    });

    testWidgets('puts percent and hours into the tooltip', (tester) async {
      await pump(tester);
      expect(
        _tooltip(tester, 0),
        'Person3 Muster\n150 %\n150,0 h Ist · 100,0 h Soll',
      );
    });

    testWidgets('draws no bar for a carer without Soll', (tester) async {
      await _pump(
        tester,
        800,
        UtilizationChart(
          rows: [_row(1, actual: 12, target: 0, status: 'informativ')],
          mode: UtilizationMode.percent,
        ),
      );
      expect(_data(tester).barGroups.single.barRods.single.toY, 0);
    });
  });

  group('legend', () {
    testWidgets('names Soll, Ist and the status colours in hours', (
      tester,
    ) async {
      await _pump(tester, 800, UtilizationChart(rows: [_row(1)]));
      for (final label in ['Soll', 'Ist', 'unter Soll', 'über Soll']) {
        expect(find.text(label), findsOneWidget);
      }
    });

    testWidgets('names the corridor and the limits in percent', (tester) async {
      await _pump(
        tester,
        800,
        UtilizationChart(rows: [_row(1)], mode: UtilizationMode.percent),
      );
      for (final label in [
        'im Zielkorridor',
        'unter 70 %',
        'über 100 %',
        'Zielkorridor',
      ]) {
        expect(find.text(label), findsOneWidget);
      }
      expect(find.text('Soll'), findsNothing);
    });
  });

  testWidgets('the hours tooltip names Ist and Soll', (tester) async {
    await _pump(tester, 800, UtilizationChart(rows: [_row(1, actual: 70)]));
    expect(_tooltip(tester, 0), 'Person1 Muster\n70,0 h Ist · 80,0 h Soll');
  });
}
