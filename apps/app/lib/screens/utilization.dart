import 'package:fl_chart/fl_chart.dart';
import 'package:flutter/material.dart';

import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

class UtilizationPage extends StatelessWidget {
  const UtilizationPage({super.key});

  @override
  Widget build(BuildContext context) {
    final employees = appState.employees;
    final totalTarget = employees.fold<double>(0, (s, e) => s + e.targetHours);
    final totalPlanned = employees.fold<double>(
      0,
      (s, e) => s + e.plannedHours,
    );
    final totalActual = employees.fold<double>(0, (s, e) => s + e.actualHours);

    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Auslastung',
            subtitle:
                '${monthDe(DateTime.now())} · Soll, Plan und Ist je Mitarbeiter',
            actions: [
              OutlinedButton.icon(
                onPressed: () {},
                icon: const Icon(Icons.file_download_outlined, size: 16),
                label: const Text('Export'),
              ),
              OutlinedButton.icon(
                onPressed: () {},
                icon: const Icon(Icons.calendar_today_outlined, size: 16),
                label: Text(monthDe(DateTime.now())),
              ),
            ],
          ),
          const SizedBox(height: 18),
          Wrap(
            spacing: 14,
            runSpacing: 14,
            children: [
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Soll-Stunden',
                  value: hours(totalTarget),
                  icon: Icons.flag_outlined,
                  color: NahbarColors.muted,
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Plan-Stunden',
                  value: hours(totalPlanned),
                  icon: Icons.event_available_outlined,
                  color: NahbarColors.blue,
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Ist-Stunden',
                  value: hours(totalActual),
                  icon: Icons.timer_outlined,
                  color: NahbarColors.teal,
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Ø Auslastung',
                  value: percent(appState.averageUtilization),
                  icon: Icons.donut_large_outlined,
                  color: NahbarColors.violet,
                  delta: '−2 %',
                ),
              ),
            ],
          ),
          const SizedBox(height: 16),
          SectionCard(
            title: 'Plan und Ist im Vergleich',
            subtitle: 'Dunkel = Ist, hell = Plan',
            action: Row(
              children: [
                const StatusChip('Unter 70 %', NahbarColors.amber),
                const SizedBox(width: 6),
                const StatusChip('Über 100 %', NahbarColors.rose),
              ],
            ),
            child: SizedBox(
              height: 250,
              child: _UtilizationChart(employees: employees),
            ),
          ),
          const SizedBox(height: 16),
          SectionCard(
            title: 'Mitarbeiter im Detail',
            table: true,
            tableMinWidth: 900,
            mobileChild: _MobileUtilizationList(employees: employees),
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
                for (final e in employees) _UtilizationRow(employee: e),
              ],
            ),
          ),
          const SizedBox(height: 16),
          LayoutBuilder(
            builder: (context, constraints) {
              final under = employees.where((e) => e.utilization < 70).toList();
              final over = employees.where((e) => e.utilization > 100).toList();
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: _SignalCard(
                      title: 'Unterauslastung',
                      employees: under,
                      color: NahbarColors.amber,
                      message: 'Kapazität für zusätzliche Einsätze oder Vertretungen.',
                    ),
                  ),
                  const SizedBox(width: 16),
                  Expanded(
                    child: _SignalCard(
                      title: 'Überauslastung',
                      employees: over,
                      color: NahbarColors.rose,
                      message: 'Überstunden prüfen und Einsätze umverteilen.',
                    ),
                  ),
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
  final List<Employee> employees;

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
  final Employee employee;

  @override
  Widget build(BuildContext context) {
    final color = employee.utilization < 70
        ? NahbarColors.amber
        : employee.utilization > 100
        ? NahbarColors.rose
        : NahbarColors.teal;
    final status = employee.utilization < 70
        ? 'Unterausgelastet'
        : employee.utilization > 100
        ? 'Überausgelastet'
        : 'Im Ziel';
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
              '${employee.actualHours - employee.targetHours >= 0 ? '+' : ''}${hours(employee.actualHours - employee.targetHours)}',
              style: TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: employee.actualHours >= employee.targetHours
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
  final List<Employee> employees;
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
  final List<Employee> employees;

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
                    Avatar(initials: initials(e.firstName, e.lastName), size: 30),
                    const SizedBox(width: 8),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(e.name, style: const TextStyle(fontSize: 12.5, fontWeight: FontWeight.w700)),
                          Text(e.team, style: AppText.small),
                        ],
                      ),
                    ),
                    Text(percent(e.utilization), style: TextStyle(fontSize: 13, fontWeight: FontWeight.w800, color: e.utilization < 70 ? NahbarColors.amber : e.utilization > 100 ? NahbarColors.rose : NahbarColors.teal)),
                  ],
                ),
                const SizedBox(height: 8),
                Row(
                  children: [
                    Text('Soll ${hours(e.targetHours)}', style: AppText.small),
                    const Spacer(),
                    Text('Plan ${hours(e.plannedHours)}', style: AppText.small),
                    const Spacer(),
                    Text('Ist ${hours(e.actualHours)}', style: AppText.small),
                  ],
                ),
                const SizedBox(height: 6),
                SoftProgress(value: e.utilization, color: e.utilization < 70 ? NahbarColors.amber : e.utilization > 100 ? NahbarColors.rose : NahbarColors.teal, height: 6),
              ],
            ),
          ),
      ],
    );
  }
}
