import 'package:fl_chart/fl_chart.dart';
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../filter_bar.dart';
import '../models.dart';
import '../theme.dart';
import '../two_weeks_model.dart';
import '../utilization_model.dart';
import '../widgets.dart';
import 'planning_board_page.dart';
import 'two_weeks.dart';

Color _statusColor(UtilizationRow row) => row.under
    ? NahbarColors.amber
    : row.over
    ? NahbarColors.rose
    : NahbarColors.teal;

/// The employment types the utilization can be filtered by.
const employmentTypeLabels = {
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
      team: widget.initialTeam.isNotEmpty
          ? widget.initialTeam
          : _state.teamFilter,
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
    _state.rememberTeamFilter(query.team);
    _query = query;
    _load();
  }

  /// The two-week view of the pair that holds the first day of the month.
  void _openTwoWeeks(UtilizationView view) {
    final week = weekPairStart(_query.month);
    final location = switch (view) {
      UtilizationView.twoWeeks => TwoWeeksPage.location,
      UtilizationView.board => PlanningBoardPage.location,
      UtilizationView.month => null,
    };
    if (location != null) {
      GoRouter.maybeOf(context)
          ?.go(location(week, team: _query.team, location: _query.location));
    }
  }

  /// The drilldown shows one month, so a range has none.
  void _openDetail(UtilizationRow row) => _query.to != null
      ? null
      : showDialog<void>(
          context: context,
          builder: (_) =>
              _DrilldownDialog(row: row, month: _query.month, state: _state),
        );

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
                '${_period(_query)} · Soll, Plan und Ist je Mitarbeiter:in'
                '${stamp == null ? '' : ' · berechnet um ${timeDe(stamp.toLocal())} Uhr'}',
            actions: [
              UtilizationViewSwitch(
                view: UtilizationView.month,
                onChanged: _openTwoWeeks,
              ),
            ],
          ),
          const SizedBox(height: 14),
          Wrap(
            spacing: 12,
            runSpacing: 12,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              MonthStepper(
                month: _query.month,
                onChanged: (m) => _filter(
                  _query.copyWith(
                    month: m,
                    to: _query.to != null && _query.to!.isBefore(m) ? m : null,
                  ),
                ),
              ),
              StatusChip.filter(
                'Mehrere Monate',
                NahbarColors.teal,
                key: const Key('range-toggle'),
                selected: _query.to != null,
                onSelected: (on) => _filter(
                  on
                      ? _query.copyWith(to: _query.month)
                      : _query.copyWith(singleMonth: true),
                ),
              ),
              if (_query.to != null) ...[
                const Text('bis', style: AppText.small),
                MonthStepper(
                  keyPrefix: 'range-end',
                  month: _query.to!,
                  onChanged: (m) => _filter(
                    _query.copyWith(
                      to: m.isBefore(_query.month) ? _query.month : m,
                    ),
                  ),
                ),
              ],
              FilterSearchSelect(
                key: const Key('team-filter'),
                label: 'Team',
                clearLabel: 'Alle Teams',
                value: _query.team,
                options: {for (final t in report?.teams ?? const []) t: t},
                onChanged: (v) => _filter(_query.copyWith(team: v)),
              ),
              FilterDropdown(
                key: const Key('type-filter'),
                label: 'Beschäftigung',
                value: _query.employmentType,
                options: employmentTypeLabels,
                onChanged: (v) => _filter(_query.copyWith(employmentType: v)),
              ),
              if (report != null && report.locations.isNotEmpty)
                FilterSearchSelect(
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
            const SoftProgress.loading(height: 2),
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
            title: 'Mitarbeitende im Detail',
            table: true,
            tableMinWidth: 900,
            mobileChild: _MobileUtilizationList(
              employees: rows,
              onOpen: _openDetail,
            ),
            subtitle: 'Über- und Unterstunden im Monat – Zeile antippen für Einsätze und Abwesenheiten',
            child: Column(
              children: [
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 12,
                    vertical: 9,
                  ),
                  decoration: BoxDecoration(
                    color: NahbarColors.paper,
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: const Row(
                    children: [
                      Cell(Text('MITARBEITER', style: AppText.label), flex: 3),
                      Cell(Text('SOLL', style: AppText.label)),
                      Cell(Text('PLAN', style: AppText.label)),
                      Cell(Text('IST', style: AppText.label)),
                      Cell(Text('AUSLASTUNG', style: AppText.label), flex: 2),
                      Cell(Text('PLAN-DIFF.', style: AppText.label)),
                      Cell(Text('DIFFERENZ', style: AppText.label)),
                      Cell(Text('STATUS', style: AppText.label)),
                    ],
                  ),
                ),
                for (final e in rows)
                  _UtilizationRow(employee: e, onTap: () => _openDetail(e)),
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
                  onOpen: _openDetail,
                ),
                _SignalCard(
                  title: 'Überauslastung',
                  employees: over,
                  color: NahbarColors.rose,
                  message: 'Überstunden prüfen und Einsätze umverteilen.',
                  onOpen: _openDetail,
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

class _DrilldownDialog extends StatelessWidget {
  const _DrilldownDialog({
    required this.row,
    required this.month,
    required this.state,
  });
  final UtilizationRow row;
  final DateTime month;
  final AppState state;

  @override
  Widget build(BuildContext context) {
    return Dialog(
      insetPadding: const EdgeInsets.all(16),
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 560, maxHeight: 640),
        child: Padding(
          padding: const EdgeInsets.all(20),
          child: FutureBuilder<UtilizationDetail>(
            future: state.utilizationDetail(row.employeeId, month),
            builder: (context, snapshot) {
              final detail = snapshot.data;
              return Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Row(
                    children: [
                      Expanded(child: Text(row.name, style: AppText.h3)),
                      StatusChip(row.statusLabel, _statusColor(row)),
                    ],
                  ),
                  const SizedBox(height: 4),
                  Text(
                    '${monthDe(month)} · Soll ${hours(row.targetHours)} · Plan ${hours(row.plannedHours)} · Ist ${hours(row.actualHours)} (${percent(row.utilization)})',
                    style: AppText.small,
                  ),
                  const SizedBox(height: 12),
                  if (snapshot.hasError)
                    const Text(
                      'Die Einsätze konnten nicht geladen werden.',
                      style: AppText.small,
                    )
                  else if (detail == null)
                    const Center(child: CircularProgressIndicator())
                  else
                    Flexible(child: _DetailLists(detail: detail)),
                  Align(
                    alignment: Alignment.centerRight,
                    child: TextButton(
                      onPressed: () => Navigator.of(context).pop(),
                      child: const Text('Schließen'),
                    ),
                  ),
                ],
              );
            },
          ),
        ),
      ),
    );
  }
}

class _DetailLists extends StatelessWidget {
  const _DetailLists({required this.detail});
  final UtilizationDetail detail;

  @override
  Widget build(BuildContext context) {
    return ListView(
      shrinkWrap: true,
      children: [
        Text('Einsätze (${detail.visits.length})', style: AppText.label),
        if (detail.visits.isEmpty)
          const Padding(
            padding: EdgeInsets.symmetric(vertical: 8),
            child: Text(
              'Keine Einsätze in diesem Monat.',
              style: AppText.small,
            ),
          ),
        for (final v in detail.visits)
          ListTile(
            dense: true,
            contentPadding: EdgeInsets.zero,
            title: Text(v.clientName),
            subtitle: Text(
              '${dateShort(v.start.toLocal())} ${timeDe(v.start.toLocal())} · ${v.serviceName}',
            ),
            trailing: Text(
              v.status == 'completed'
                  ? hours(v.actualHours)
                  : '${hours(v.plannedHours)} geplant',
              style: AppText.small,
            ),
          ),
        const SizedBox(height: 12),
        Text('Abwesenheiten (${detail.absences.length})', style: AppText.label),
        if (detail.absences.isEmpty)
          const Padding(
            padding: EdgeInsets.symmetric(vertical: 8),
            child: Text(
              'Keine Abwesenheiten in diesem Monat.',
              style: AppText.small,
            ),
          ),
        for (final a in detail.absences)
          ListTile(
            dense: true,
            contentPadding: EdgeInsets.zero,
            title: Text(a.typeLabel),
            subtitle: Text('${dateDe(a.start)} – ${dateDe(a.end)}'),
            trailing: Text(
              a.status == 'approved' ? 'genehmigt' : 'beantragt',
              style: AppText.small,
            ),
          ),
      ],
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

/// The month, or the first to the last month of a range.
String _period(UtilizationQuery query) => query.to == null
    ? monthDe(query.month)
    : '${monthDe(query.month)} bis ${monthDe(query.to!)}';

class _UtilizationRow extends StatelessWidget {
  const _UtilizationRow({required this.employee, required this.onTap});
  final UtilizationRow employee;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final color = _statusColor(employee);
    final status = employee.statusLabel;
    return InkWell(
      onTap: onTap,
      child: Container(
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
                style: const TextStyle(
                  fontSize: 12,
                  fontWeight: FontWeight.w600,
                ),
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
                signedHours(employee.planVariance),
                key: Key('plan-variance-${employee.employeeId}'),
                style: AppText.small.copyWith(color: NahbarColors.ink),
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
    required this.onOpen,
  });
  final String title;
  final List<UtilizationRow> employees;
  final Color color;
  final String message;
  final ValueChanged<UtilizationRow> onOpen;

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
            InkWell(
              onTap: () => onOpen(e),
              child: Padding(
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
            ),
          if (employees.isEmpty)
            Text('Keine Auffälligkeiten.', style: AppText.small),
        ],
      ),
    );
  }
}

class _MobileUtilizationList extends StatelessWidget {
  const _MobileUtilizationList({required this.employees, required this.onOpen});
  final ValueChanged<UtilizationRow> onOpen;
  final List<UtilizationRow> employees;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        for (final e in employees)
          MobileCard(
            onTap: () => onOpen(e),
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
                    Text(
                      'Plan ${hours(e.plannedHours)} (${signedHours(e.planVariance)})',
                      style: AppText.small,
                    ),
                    Text(
                      'Ist ${hours(e.actualHours)} (${signedHours(e.variance)})',
                      style: AppText.small,
                    ),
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
