import 'package:flutter/material.dart';
import 'package:nahbar/utilization_chart.dart';
import 'package:nahbar/utilization_model.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

UtilizationRow _row(
  String name,
  double planned,
  double actual, [
  String status = 'ok',
]) => UtilizationRow(
  employeeId: name,
  name: name,
  team: 'Team A',
  employmentType: 'Teilzeit',
  targetHours: 80,
  plannedHours: planned,
  actualHours: actual,
  utilization: actual / 80 * 100,
  status: status,
);

final _rows = [
  _row('Anna Berger', 82, 80),
  _row('Thomas Klein', 78, 52, 'unterausgelastet'),
  _row('Mia Sommer', 96, 104, 'ueberausgelastet'),
  _row('Jan Roth', 80, 77),
  _row('Lea Fuchs', 70, 74),
  _row('Paul Wendt', 90, 88),
  _row('Nora Lang', 60, 44, 'unterausgelastet'),
  _row('Ben Albers', 84, 85),
  _row('Eva Krüger', 80, 79),
  _row('Tim Vogel', 88, 91),
];

Widget _chart(Widget chart) => SizedBox(height: 250, child: chart);

WidgetbookComponent utilizationChart() => component('UtilizationChart', [
  useCase(
    'Standard',
    (_) => _chart(UtilizationChart(rows: _rows.sublist(0, 6))),
  ),
  useCase(
    'mit Plan im Tooltip',
    (_) => _chart(UtilizationChart(rows: _rows.sublist(0, 6), showPlan: true)),
  ),
  useCase(
    'begrenzt auf acht',
    (_) => _chart(UtilizationChart(rows: _rows, showPlan: true, limit: 8)),
  ),
  useCase('leer', (_) => _chart(const UtilizationChart(rows: []))),
]);
