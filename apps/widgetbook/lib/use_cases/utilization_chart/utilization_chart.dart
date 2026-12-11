import 'package:nahbar/utilization_chart.dart';
import 'package:nahbar/utilization_model.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

UtilizationRow _row(
  String name,
  double actual, [
  String status = 'ok',
  double target = 80,
]) => UtilizationRow(
  employeeId: name,
  name: name,
  team: 'Team A',
  employmentType: 'Teilzeit',
  targetHours: target,
  plannedHours: actual,
  actualHours: actual,
  utilization: actual / target * 100,
  status: status,
);

final _rows = [
  _row('Anna Berger', 80),
  _row('Thomas Klein', 52, 'unterausgelastet'),
  _row('Mia Sommer', 104, 'ueberausgelastet'),
  _row('Jan Roth', 77),
  _row('Lea Fuchs', 74),
  _row('Paul Wendt', 88),
  _row('Nora Lang', 44, 'unterausgelastet'),
  _row('Ben Albers', 85),
  _row('Eva Krüger', 79),
  _row('Tim Vogel', 91),
];

final _over120 = [
  _row('Anna Berger', 148, 'ueberausgelastet', 140),
  _row('Thomas Klein', 96, 'unterausgelastet', 150),
  _row('Mia Sommer', 142, 'ok', 140),
  _row('Jan Roth', 126, 'ok', 130),
  _row('Lea Fuchs', 40, 'unterausgelastet', 120),
];

WidgetbookComponent utilizationChart() => component('UtilizationChart', [
  useCase('Standard', (_) => UtilizationChart(rows: _rows.sublist(0, 6))),
  useCase('Stunden über 120', (_) => UtilizationChart(rows: _over120)),
  useCase(
    'Prozent',
    (_) => UtilizationChart(
      rows: _rows.sublist(0, 8),
      mode: UtilizationMode.percent,
    ),
  ),
  useCase(
    'abgeschnitten',
    (context) => UtilizationChart(
      rows: _rows,
      mode: UtilizationMode.percent,
      limit: 8,
      onShowAll: tapped(context, 'Alle anzeigen'),
    ),
  ),
  useCase('leer', (_) => const UtilizationChart(rows: [])),
]);
