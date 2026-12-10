import 'package:fl_chart/fl_chart.dart';
import 'package:flutter/material.dart';

import 'models.dart';
import 'theme.dart';
import 'utilization_model.dart';
import 'widgets.dart';

/// Plan (light) and Ist (dark) hours of each carer as paired bars on a 0–120
/// axis. The Ist bar turns amber when the carer is under- and rose when
/// over-utilized. A tap shows the carer's name and hours; [showPlan] adds the
/// planned hours to the tooltip. [limit] keeps only the first carers. With no
/// [rows] it shows an [EmptyState].
class UtilizationChart extends StatelessWidget {
  const UtilizationChart({
    super.key,
    required this.rows,
    this.showPlan = false,
    this.limit,
  });

  final List<UtilizationRow> rows;
  final bool showPlan;
  final int? limit;

  static const _axisMax = 120.0;
  static const _axisStep = 30.0;
  static const _barWidth = 11.0;
  static const _barRadius = BorderRadius.vertical(top: Radius.circular(5));

  @override
  Widget build(BuildContext context) {
    final employees = limit == null ? rows : rows.take(limit!).toList();
    if (employees.isEmpty) {
      return const EmptyState(
        icon: Icons.bar_chart_outlined,
        title: 'Keine Auslastung',
        message: 'Keine Stunden in diesem Zeitraum.',
      );
    }
    return BarChart(
      BarChartData(
        maxY: _axisMax,
        minY: 0,
        alignment: BarChartAlignment.spaceAround,
        gridData: FlGridData(
          drawVerticalLine: false,
          horizontalInterval: _axisStep,
          getDrawingHorizontalLine: (_) =>
              const FlLine(color: NahbarColors.border, strokeWidth: 1),
        ),
        borderData: FlBorderData(show: false),
        titlesData: FlTitlesData(
          topTitles: const AxisTitles(),
          rightTitles: const AxisTitles(),
          leftTitles: AxisTitles(
            sideTitles: SideTitles(
              showTitles: true,
              reservedSize: 34,
              interval: _axisStep,
              getTitlesWidget: (value, _) =>
                  Text('${value.toInt()}', style: AppText.chartAxis),
            ),
          ),
          bottomTitles: AxisTitles(
            sideTitles: SideTitles(
              showTitles: true,
              reservedSize: 28,
              getTitlesWidget: (value, _) {
                final i = value.toInt();
                if (i < 0 || i >= employees.length) {
                  return const SizedBox.shrink();
                }
                return Padding(
                  padding: const EdgeInsets.only(top: 6),
                  child: Text(
                    employees[i].firstName,
                    style: AppText.chartAxisLabel,
                  ),
                );
              },
            ),
          ),
        ),
        barTouchData: BarTouchData(
          touchTooltipData: BarTouchTooltipData(
            getTooltipColor: (_) => NahbarColors.tealDark,
            getTooltipItem: (group, groupIndex, rod, rodIndex) {
              final e = employees[groupIndex];
              final detail = showPlan
                  ? '${hours(rod.toY)} Ist · ${hours(e.plannedHours)} Plan'
                  : hours(rod.toY);
              return BarTooltipItem(
                '${e.name}\n',
                AppText.tooltipTitle,
                children: [
                  TextSpan(text: detail, style: AppText.tooltipDetail),
                ],
              );
            },
          ),
        ),
        barGroups: [
          for (var i = 0; i < employees.length; i++)
            BarChartGroupData(
              x: i,
              barsSpace: AppSpacing.xs,
              barRods: [
                BarChartRodData(
                  toY: employees[i].plannedHours,
                  width: _barWidth,
                  color: NahbarColors.teal.withValues(alpha: 0.22),
                  borderRadius: _barRadius,
                ),
                BarChartRodData(
                  toY: employees[i].actualHours,
                  width: _barWidth,
                  color: employees[i].over
                      ? NahbarColors.rose
                      : employees[i].under
                      ? NahbarColors.amber
                      : NahbarColors.teal,
                  borderRadius: _barRadius,
                ),
              ],
            ),
        ],
      ),
    );
  }
}
