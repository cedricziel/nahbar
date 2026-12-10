import 'dart:math' as math;

import 'package:fl_chart/fl_chart.dart';
import 'package:flutter/material.dart';

import 'legend.dart';
import 'models.dart';
import 'theme.dart';
import 'utilization_model.dart';

/// What the bars of a [UtilizationChart] show.
enum UtilizationMode {
  /// Soll and Ist hours of each carer as paired bars.
  hours,

  /// One bar per carer with Ist as a share of Soll, a 100 % line and the
  /// shaded target corridor of 70–100 %.
  percent,
}

/// Utilization of the carers as bars, the most noteworthy carer first: by
/// distance from Soll in [UtilizationMode.hours], by distance from the target
/// corridor in [UtilizationMode.percent]. The Ist bar is amber below and rose
/// above Soll; a legend and the axis unit explain the marks.
///
/// The axis ends at the next round step above the highest bar, so no bar
/// leaves the plot. [limit] keeps only the first carers and adds a note
/// „8 von N“; with [onShowAll] it links to the rest. The widget sizes itself:
/// the plot is [height] tall, legend and note come below. With no [rows] it
/// shows a short note.
class UtilizationChart extends StatelessWidget {
  const UtilizationChart({
    super.key,
    required this.rows,
    this.mode = UtilizationMode.hours,
    this.limit,
    this.onShowAll,
    this.height = 230,
  });

  final List<UtilizationRow> rows;
  final UtilizationMode mode;
  final int? limit;

  /// Opens the full list; shown next to the cut-off note.
  final VoidCallback? onShowAll;

  /// Height of the plot without legend and note.
  final double height;

  static const _percentAxisMin = 120.0;
  static const _hoursBarWidth = 11.0;
  static const _percentBarWidth = 18.0;
  static const _barRadius = BorderRadius.vertical(top: Radius.circular(5));
  static const _axisReserved = 48.0;

  bool get _percent => mode == UtilizationMode.percent;

  @override
  Widget build(BuildContext context) {
    final colors = context.colors;
    final sorted = [...rows]..sort(_byAttention);
    final shown = limit == null ? sorted : sorted.take(limit!).toList();
    if (shown.isEmpty) {
      return SizedBox(
        height: height,
        child: const Center(
          child: Text(
            'Keine Stunden in diesem Zeitraum.',
            style: AppText.small,
          ),
        ),
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        SizedBox(height: height, child: _plot(colors, shown)),
        const SizedBox(height: AppSpacing.md),
        Legend(entries: _legend(colors)),
        if (shown.length < rows.length) _cutOff(shown.length),
      ],
    );
  }

  int _byAttention(UtilizationRow a, UtilizationRow b) {
    final byDistance = _attention(b).compareTo(_attention(a));
    return byDistance != 0 ? byDistance : a.name.compareTo(b.name);
  }

  double _attention(UtilizationRow r) {
    if (!_percent) return (r.actualHours - r.targetHours).abs();
    final p = _share(r);
    if (p < underUtilizedBelow) return underUtilizedBelow - p;
    if (p > overUtilizedAbove) return p - overUtilizedAbove;
    return 0;
  }

  /// Ist as a percentage of Soll; 0 for a carer without Soll.
  static double _share(UtilizationRow r) =>
      r.targetHours > 0 ? r.actualHours / r.targetHours * 100 : 0;

  static Color _statusColor(NahbarPalette colors, UtilizationRow r) => r.over
      ? colors.rose
      : r.under
      ? colors.amber
      : colors.teal;

  List<LegendEntry> _legend(NahbarPalette colors) => _percent
      ? [
          LegendEntry.swatch(colors.teal, 'im Zielkorridor'),
          LegendEntry.swatch(
            colors.amber,
            'unter ${percent(underUtilizedBelow)}',
          ),
          LegendEntry.swatch(colors.rose, 'über ${percent(overUtilizedAbove)}'),
          LegendEntry.swatch(colors.tealSoft, 'Zielkorridor'),
        ]
      : [
          LegendEntry.swatch(colors.tealMuted, 'Soll'),
          LegendEntry.swatch(colors.teal, 'Ist'),
          LegendEntry.swatch(colors.amber, 'unter Soll'),
          LegendEntry.swatch(colors.rose, 'über Soll'),
        ];

  Widget _cutOff(int shown) {
    final note = Text('$shown von ${rows.length}', style: AppText.small);
    final showAll = onShowAll;
    return Padding(
      padding: const EdgeInsets.only(top: AppSpacing.sm),
      child: showAll == null
          ? note
          : Wrap(
              crossAxisAlignment: WrapCrossAlignment.center,
              spacing: AppSpacing.xs,
              children: [
                note,
                const Text('·', style: AppText.small),
                TextButton(
                  onPressed: showAll,
                  style: TextButton.styleFrom(
                    visualDensity: VisualDensity.compact,
                  ),
                  child: const Text('Alle anzeigen'),
                ),
              ],
            ),
    );
  }

  Widget _plot(NahbarPalette colors, List<UtilizationRow> employees) {
    final axis = _Axis.of(
      employees.fold<double>(
        _percent ? _percentAxisMin : 0,
        (top, e) => math.max(
          top,
          _percent ? _share(e) : math.max(e.targetHours, e.actualHours),
        ),
      ),
      maxIntervals: _percent ? 6 : 5,
    );
    return ClipRect(
      child: Padding(
        padding: const EdgeInsets.only(top: AppSpacing.sm),
        child: BarChart(
          BarChartData(
            maxY: axis.max,
            minY: 0,
            alignment: BarChartAlignment.spaceAround,
            gridData: FlGridData(
              drawVerticalLine: false,
              horizontalInterval: axis.step,
              getDrawingHorizontalLine: (_) =>
                  FlLine(color: colors.border, strokeWidth: 1),
            ),
            borderData: FlBorderData(show: false),
            rangeAnnotations: RangeAnnotations(
              horizontalRangeAnnotations: [
                if (_percent)
                  HorizontalRangeAnnotation(
                    y1: underUtilizedBelow,
                    y2: overUtilizedAbove,
                    color: colors.tealSoft,
                  ),
              ],
            ),
            extraLinesData: ExtraLinesData(
              horizontalLines: [
                if (_percent)
                  HorizontalLine(
                    y: overUtilizedAbove,
                    color: colors.teal,
                    strokeWidth: 1,
                    dashArray: const [4, 4],
                  ),
              ],
            ),
            titlesData: FlTitlesData(
              topTitles: const AxisTitles(),
              rightTitles: const AxisTitles(),
              leftTitles: AxisTitles(
                sideTitles: SideTitles(
                  showTitles: true,
                  reservedSize: _axisReserved,
                  interval: axis.step,
                  getTitlesWidget: (value, _) => Text(
                    _percent ? percent(value) : '${value.toInt()} h',
                    style: AppText.chartAxis.copyWith(color: colors.muted),
                  ),
                ),
              ),
              bottomTitles: AxisTitles(
                sideTitles: SideTitles(
                  showTitles: true,
                  reservedSize: 28,
                  getTitlesWidget: (value, meta) {
                    final i = value.toInt();
                    if (i < 0 || i >= employees.length) {
                      return const SizedBox.shrink();
                    }
                    return Padding(
                      padding: const EdgeInsets.only(top: 6),
                      child: SizedBox(
                        width: meta.parentAxisSize / employees.length,
                        child: Text(
                          employees[i].firstName,
                          style: AppText.chartAxisLabel.copyWith(
                            color: colors.muted,
                          ),
                          textAlign: TextAlign.center,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                    );
                  },
                ),
              ),
            ),
            barTouchData: BarTouchData(
              touchTooltipData: BarTouchTooltipData(
                getTooltipColor: (_) => colors.tooltip,
                fitInsideHorizontally: true,
                fitInsideVertically: true,
                getTooltipItem: (group, groupIndex, rod, rodIndex) =>
                    _tooltip(colors, employees[groupIndex]),
              ),
            ),
            barGroups: [
              for (var i = 0; i < employees.length; i++)
                BarChartGroupData(
                  x: i,
                  barsSpace: AppSpacing.xs,
                  barRods: _percent
                      ? [
                          BarChartRodData(
                            toY: _share(employees[i]),
                            width: _percentBarWidth,
                            color: _statusColor(colors, employees[i]),
                            borderRadius: _barRadius,
                          ),
                        ]
                      : [
                          BarChartRodData(
                            toY: employees[i].targetHours,
                            width: _hoursBarWidth,
                            color: colors.tealMuted,
                            borderRadius: _barRadius,
                          ),
                          BarChartRodData(
                            toY: employees[i].actualHours,
                            width: _hoursBarWidth,
                            color: _statusColor(colors, employees[i]),
                            borderRadius: _barRadius,
                          ),
                        ],
                ),
            ],
          ),
        ),
      ),
    );
  }

  BarTooltipItem _tooltip(NahbarPalette colors, UtilizationRow e) {
    final hoursLine =
        '${hours(e.actualHours)} Ist · ${hours(e.targetHours)} Soll';
    return BarTooltipItem(
      '${e.name}\n',
      AppText.tooltipTitle.copyWith(color: colors.onTooltip),
      children: [
        if (_percent)
          TextSpan(
            text: '${percent(_share(e))}\n',
            style: AppText.tooltipTitle.copyWith(color: colors.onTooltip),
          ),
        TextSpan(
          text: hoursLine,
          style: AppText.tooltipDetail.copyWith(color: colors.onTooltipMuted),
        ),
      ],
    );
  }
}

/// A value axis from 0 to [max] with grid lines every [step].
class _Axis {
  const _Axis(this.max, this.step);

  final double max;
  final double step;

  static const _steps = [1.0, 2.0, 2.5, 3.0, 4.0, 5.0, 6.0, 7.5];

  /// The finest round step that reaches [top] in at most [maxIntervals]
  /// intervals; [max] is [top] rounded up to a whole step.
  factory _Axis.of(double top, {required int maxIntervals}) {
    for (var scale = 10.0; ; scale *= 10) {
      for (final factor in _steps) {
        final step = factor * scale;
        final intervals = math.max(1, (top / step).ceil());
        if (intervals <= maxIntervals) return _Axis(intervals * step, step);
      }
    }
  }
}
