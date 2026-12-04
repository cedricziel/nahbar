import 'package:fl_chart/fl_chart.dart';
import 'package:flutter/material.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../filter_bar.dart';
import '../models.dart';
import '../theme.dart';
import '../utilization_model.dart';
import '../widgets.dart';

Color _statusColor(UtilizationRow row) => row.under
    ? NahbarColors.amber
    : row.over
    ? NahbarColors.rose
    : NahbarColors.teal;

const _employmentTypes = {
  'full_time': 'Vollzeit',
  'part_time': 'Teilzeit',
  'minijob': 'Minijob',
  'honorary': 'Ehrenamt',
};

class UtilizationPage extends StatefulWidget {
  const UtilizationPage({
    super.key,
    this.state,
    this.initialMonth,
    this.initialTeam = '',
    this.initialLocation = '',
  });

  /// Defaults to the app-wide state; tests pass their own.
  final AppState? state;
  final DateTime? initialMonth;
  final String initialTeam;
  final String initialLocation;

  @override
  State<UtilizationPage> createState() => _UtilizationPageState();
}

class _UtilizationPageState extends State<UtilizationPage> {
  late UtilizationQuery _query;
  UtilizationReport? _report;
  String? _error;
  bool _loading = true;
  int _generation = 0;

  AppState get _state => widget.state ?? appState;

  @override
  void initState() {
    super.initState();
    final month = widget.initialMonth ?? DateTime.now();
    _query = UtilizationQuery(
      month: DateTime(month.year, month.month),
      team: widget.initialTeam,
      location: widget.initialLocation,
    );
    _load();
  }

  Future<void> _load() async {
    final generation = ++_generation;
    setState(() => _loading = true);
    try {
      final report = await _state.utilizationReport(_query);
      if (!mounted || generation != _generation) return;
      setState(() {
        _report = report;
        _error = null;
        _loading = false;
      });
    } catch (failure) {
      if (!mounted || generation != _generation) return;
      setState(() {
        _error = failure is ApiError
            ? failure.message
            : 'Die Auslastung konnte nicht geladen werden.';
        _loading = false;
      });
    }
  }

  void _filter(UtilizationQuery query) {
    _query = query;
    _load();
  }

  @override
  Widget build(BuildContext context) {
    final report = _report;
    final rows = report?.rows ?? const <UtilizationRow>[];
    final stamp = report?.calculatedAt;
    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Auslastung',
            subtitle:
                '${monthDe(_query.month)} · Soll, Plan und Ist je Mitarbeiter'
                '${stamp == null ? '' : ' · berechnet um ${timeDe(stamp.toLocal())} Uhr'}',
          ),
          const SizedBox(height: 14),
          Wrap(
            spacing: 12,
            runSpacing: 12,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              MonthStepper(
                month: _query.month,
                onChanged: (m) => _filter(_query.copyWith(month: m)),
              ),
              FilterDropdown(
                key: const Key('team-filter'),
                label: 'Team',
                value: _query.team,
                options: {for (final t in report?.teams ?? const []) t: t},
                onChanged: (v) => _filter(_query.copyWith(team: v)),
              ),
              FilterDropdown(
                key: const Key('type-filter'),
                label: 'Beschäftigung',
                value: _query.employmentType,
                options: _employmentTypes,
                onChanged: (v) => _filter(_query.copyWith(employmentType: v)),
              ),
              if (report != null && report.locations.isNotEmpty)
                FilterDropdown(
                  key: const Key('location-filter'),
                  label: 'Standort',
                  value: _query.location,
                  options: {for (final l in report.locations) l: l},
                  onChanged: (v) => _filter(_query.copyWith(location: v)),
                ),
            ],
          ),
          if (_loading) ...[
            const SizedBox(height: 10),
            const LinearProgressIndicator(minHeight: 2),
          ],
          if (_error != null) ...[
            const SizedBox(height: 12),
            SectionCard(
              title: 'Auslastung nicht verfügbar',
              subtitle: _error!,
              action: TextButton(
                onPressed: _load,
                child: const Text('Erneut laden'),
              ),
              child: const SizedBox.shrink(),
            ),
          ],
          const SizedBox(height: 18),
          Wrap(
            spacing: 14,
            runSpacing: 14,
            children: [
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Soll-Stunden',
                  value: hours(report?.totalTarget ?? 0),
                  icon: Icons.flag_outlined,
                  color: NahbarColors.muted,
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Plan-Stunden',
                  value: hours(report?.totalPlanned ?? 0),
                  icon: Icons.event_available_outlined,
                  color: NahbarColors.blue,
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Ist-Stunden',
                  value: hours(report?.totalActual ?? 0),
                  icon: Icons.timer_outlined,
                  color: NahbarColors.teal,
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Ø Auslastung',
                  value: percent(report?.average ?? 0),
                  icon: Icons.donut_large_outlined,
                  color: NahbarColors.violet,
                ),
              ),
            ],
          ),
          const SizedBox(height: 16),
          SectionCard(
            title: 'Plan und Ist im Vergleich',
            subtitle: 'Dunkel = Ist, hell = Plan',
            action: const Wrap(
              spacing: 6,
              children: [
                StatusChip('Unter 70 %', NahbarColors.amber),
                StatusChip('Über 100 %', NahbarColors.rose),
              ],
            ),
            child: SizedBox(
              height: 250,
              child: _UtilizationChart(employees: rows),
            ),
          ),
          const SizedBox(height: 16),
          SectionCard(
            title: 'Mitarbeiter im Detail',
            table: true,
            tableMinWidth: 900,
            mobileChild: _MobileUtilizationList(employees: rows),
            subtitle: 'Über- und Unterstunden im Monat',
            child: Column(
              children: [
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 12,
                    vertical: 9,
                  ),
                  decoration: BoxDecoration(
                    color: const Color(0xFFFBFAF7),
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: const Row(
                    children: [
                      Cell(Text('MITARBEITER', style: AppText.label), flex: 3),
                      Cell(Text('SOLL', style: AppText.label)),
                      Cell(Text('PLAN', style: AppText.label)),
                      Cell(Text('IST', style: AppText.label)),
                      Cell(Text('AUSLASTUNG', style: AppText.label), flex: 2),
                      Cell(Text('DIFFERENZ', style: AppText.label)),
                      Cell(Text('STATUS', style: AppText.label)),
                    ],
                  ),
                ),
                for (final e in rows) _UtilizationRow(employee: e),
                if (rows.isEmpty && !_loading)
                  const Padding(
                    padding: EdgeInsets.all(20),
                    child: Text(
                      'Keine Mitarbeitenden für diese Filter.',
                      style: AppText.small,
                    ),
                  ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          LayoutBuilder(
            builder: (context, constraints) {
              final under = rows.where((e) => e.under).toList();
              final over = rows.where((e) => e.over).toList();
              final cards = [
                _SignalCard(
                  title: 'Unterauslastung',
                  employees: under,
                  color: NahbarColors.amber,
                  message:
                      'Kapazität für zusätzliche Einsätze oder Vertretungen.',
                ),
                _SignalCard(
                  title: 'Überauslastung',
                  employees: over,
                  color: NahbarColors.rose,
                  message: 'Überstunden prüfen und Einsätze umverteilen.',
                ),
              ];
              if (constraints.maxWidth < 720) {
                return Column(
                  children: [cards[0], const SizedBox(height: 16), cards[1]],
                );
              }
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(child: cards[0]),
                  const SizedBox(width: 16),
                  Expanded(child: cards[1]),
                ],
              );
            },
          ),
        ],
      ),
    );
  }
}

class _UtilizationChart extends StatelessWidget {
  const _UtilizationChart({required this.employees});
  final List<UtilizationRow> employees;

  @override
  Widget build(BuildContext context) {
    return BarChart(
      BarChartData(
        maxY: 120,
        minY: 0,
        alignment: BarChartAlignment.spaceAround,
        gridData: FlGridData(
          show: true,
          drawVerticalLine: false,
          horizontalInterval: 30,
          getDrawingHorizontalLine: (v) =>
              const FlLine(color: NahbarColors.border, strokeWidth: 1),
        ),
        borderData: FlBorderData(show: false),
        titlesData: FlTitlesData(
          topTitles: const AxisTitles(
            sideTitles: SideTitles(showTitles: false),
          ),
          rightTitles: const AxisTitles(
            sideTitles: SideTitles(showTitles: false),
          ),
          leftTitles: AxisTitles(
            sideTitles: SideTitles(
              showTitles: true,
              reservedSize: 32,
              interval: 30,
              getTitlesWidget: (v, m) => Text(
                '${v.toInt()}',
                style: const TextStyle(fontSize: 10, color: NahbarColors.muted),
              ),
            ),
          ),
          bottomTitles: AxisTitles(
            sideTitles: SideTitles(
              showTitles: true,
              reservedSize: 26,
              getTitlesWidget: (v, m) {
                final i = v.toInt();
                if (i < 0 || i >= employees.length)
                  return const SizedBox.shrink();
                return Padding(
                  padding: const EdgeInsets.only(top: 5),
                  child: Text(
                    employees[i].firstName,
                    style: const TextStyle(
                      fontSize: 10,
                      color: NahbarColors.muted,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                );
              },
            ),
          ),
        ),
        barTouchData: BarTouchData(
          touchTooltipData: BarTouchTooltipData(
            getTooltipColor: (_) => NahbarColors.tealDark,
            getTooltipItem: (group, groupIndex, rod, rodIndex) =>
                BarTooltipItem(
                  '${employees[groupIndex].name}\n${hours(rod.toY)}',
                  const TextStyle(
                    color: Colors.white,
                    fontSize: 11,
                    fontWeight: FontWeight.w600,
                  ),
                ),
          ),
        ),
        barGroups: [
          for (var i = 0; i < employees.length; i++)
            BarChartGroupData(
              x: i,
              barsSpace: 4,
              barRods: [
                BarChartRodData(
                  toY: employees[i].plannedHours,
                  width: 10,
                  color: NahbarColors.teal.withValues(alpha: 0.2),
                  borderRadius: const BorderRadius.vertical(
                    top: Radius.circular(4),
                  ),
                ),
                BarChartRodData(
                  toY: employees[i].actualHours,
                  width: 10,
                  color: NahbarColors.teal,
                  borderRadius: const BorderRadius.vertical(
                    top: Radius.circular(4),
                  ),
                ),
              ],
            ),
        ],
      ),
    );
  }
}

class _UtilizationRow extends StatelessWidget {
  const _UtilizationRow({required this.employee});
  final UtilizationRow employee;

  @override
  Widget build(BuildContext context) {
    final color = _statusColor(employee);
    final status = employee.statusLabel;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 11),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
      ),
      child: Row(
        children: [
          Expanded(
            flex: 3,
            child: Row(
              children: [
                Avatar(
                  initials: initials(employee.firstName, employee.lastName),
                  size: 30,
                ),
                const SizedBox(width: 8),
                Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      employee.name,
                      style: const TextStyle(
                        fontSize: 12.5,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    Text(
                      employee.team,
                      style: const TextStyle(
                        fontSize: 10.5,
                        color: NahbarColors.muted,
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
          Cell(
            Text(
              hours(employee.targetHours),
              style: const TextStyle(fontSize: 12),
            ),
          ),
          Cell(
            Text(
              hours(employee.plannedHours),
              style: const TextStyle(fontSize: 12),
            ),
          ),
          Cell(
            Text(
              hours(employee.actualHours),
              style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w600),
            ),
          ),
          Expanded(
            flex: 2,
            child: Row(
              children: [
                SizedBox(
                  width: 90,
                  child: SoftProgress(
                    value: employee.utilization,
                    color: color,
                    height: 6,
                  ),
                ),
                const SizedBox(width: 7),
                Text(
                  percent(employee.utilization),
                  style: TextStyle(
                    fontSize: 11.5,
                    fontWeight: FontWeight.w700,
                    color: color,
                  ),
                ),
              ],
            ),
          ),
          Cell(
            Text(
              '${employee.variance >= 0 ? '+' : ''}${hours(employee.variance)}',
              style: TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: employee.variance >= 0
                    ? NahbarColors.rose
                    : NahbarColors.amber,
              ),
            ),
          ),
          Cell(StatusChip(status, color)),
        ],
      ),
    );
  }
}

class _SignalCard extends StatelessWidget {
  const _SignalCard({
    required this.title,
    required this.employees,
    required this.color,
    required this.message,
  });
  final String title;
  final List<UtilizationRow> employees;
  final Color color;
  final String message;

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: title,
      subtitle: '${employees.length} Mitarbeitende',
      action: Icon(Icons.circle, size: 9, color: color),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(message, style: AppText.small),
          const SizedBox(height: 10),
          for (final e in employees)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 5),
              child: Row(
                children: [
                  Expanded(
                    child: Text(
                      e.name,
                      style: const TextStyle(
                        fontSize: 12.5,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ),
                  Text(
                    percent(e.utilization),
                    style: TextStyle(
                      fontSize: 12,
                      fontWeight: FontWeight.w700,
                      color: color,
                    ),
                  ),
                  const SizedBox(width: 8),
                  Icon(Icons.arrow_forward, size: 14, color: color),
                ],
              ),
            ),
          if (employees.isEmpty)
            Text('Keine Auffälligkeiten.', style: AppText.small),
        ],
      ),
    );
  }
}

class _MobileUtilizationList extends StatelessWidget {
  const _MobileUtilizationList({required this.employees});
  final List<UtilizationRow> employees;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        for (final e in employees)
          MobileCard(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    Avatar(
                      initials: initials(e.firstName, e.lastName),
                      size: 30,
                    ),
                    const SizedBox(width: 8),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            e.name,
                            style: const TextStyle(
                              fontSize: 12.5,
                              fontWeight: FontWeight.w700,
                            ),
                          ),
                          Text(e.team, style: AppText.small),
                        ],
                      ),
                    ),
                    Text(
                      percent(e.utilization),
                      style: TextStyle(
                        fontSize: 13,
                        fontWeight: FontWeight.w800,
                        color: _statusColor(e),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 8),
                Wrap(
                  spacing: 12,
                  runSpacing: 4,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    StatusChip(e.statusLabel, _statusColor(e)),
                    Text('Soll ${hours(e.targetHours)}', style: AppText.small),
                    Text('Plan ${hours(e.plannedHours)}', style: AppText.small),
                    Text('Ist ${hours(e.actualHours)}', style: AppText.small),
                  ],
                ),
                const SizedBox(height: 6),
                SoftProgress(
                  value: e.utilization,
                  color: _statusColor(e),
                  height: 6,
                ),
              ],
            ),
          ),
      ],
    );
  }
}
