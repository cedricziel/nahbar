import 'package:fl_chart/fl_chart.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/utilization_chart.dart';
import 'package:nahbar/utilization_model.dart';
import 'package:nahbar/widgets.dart';

UtilizationRow _row(int i, {String status = 'ok', double actual = 80}) =>
    UtilizationRow(
      employeeId: 'e$i',
      name: 'Person$i Muster',
      team: 'A',
      employmentType: 'Teilzeit',
      targetHours: 80,
      plannedHours: 90,
      actualHours: actual,
      utilization: actual,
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
      home: Scaffold(body: SizedBox(height: 240, child: chart)),
    ),
  );
}

BarChartData _data(WidgetTester tester) =>
    tester.widget<BarChart>(find.byType(BarChart)).data;

void main() {
  for (final width in [320.0, 1280.0]) {
    group('at $width px', () {
      testWidgets('draws a plan and an Ist bar per carer', (tester) async {
        await _pump(tester, width, UtilizationChart(rows: [_row(1), _row(2)]));
        expect(tester.takeException(), isNull);
        final groups = _data(tester).barGroups;
        expect(groups, hasLength(2));
        expect(groups.first.barRods, hasLength(2));
      });

      testWidgets('colours the Ist bar by status', (tester) async {
        await _pump(
          tester,
          width,
          UtilizationChart(
            rows: [
              _row(1),
              _row(2, status: 'ueberausgelastet'),
              _row(3, status: 'unterausgelastet'),
            ],
          ),
        );
        final colors = [
          for (final g in _data(tester).barGroups) g.barRods.last.color,
        ];
        expect(colors, [
          NahbarColors.teal,
          NahbarColors.rose,
          NahbarColors.amber,
        ]);
      });

      testWidgets('limit keeps the first carers', (tester) async {
        await _pump(
          tester,
          width,
          UtilizationChart(
            rows: [for (var i = 0; i < 10; i++) _row(i)],
            limit: 8,
          ),
        );
        expect(_data(tester).barGroups, hasLength(8));
      });

      testWidgets('shows an empty state without rows', (tester) async {
        await _pump(tester, width, const UtilizationChart(rows: []));
        expect(find.byType(EmptyState), findsOneWidget);
        expect(find.byType(BarChart), findsNothing);
        expect(tester.takeException(), isNull);
      });
    });
  }

  testWidgets('the tooltip names the plan only with showPlan', (tester) async {
    BarTooltipItem? tooltip(BarChartData data) =>
        data.barTouchData.touchTooltipData.getTooltipItem(
          data.barGroups.first,
          0,
          data.barGroups.first.barRods.last,
          1,
        );

    await _pump(tester, 800, UtilizationChart(rows: [_row(1)]));
    var item = tooltip(_data(tester))!;
    expect(item.text, 'Person1 Muster\n');
    expect(item.children!.single.toPlainText(), '80,0 h');

    await _pump(tester, 800, UtilizationChart(rows: [_row(1)], showPlan: true));
    await tester.pump();
    item = tooltip(_data(tester))!;
    expect(item.children!.single.toPlainText(), '80,0 h Ist · 90,0 h Plan');
  });
}
