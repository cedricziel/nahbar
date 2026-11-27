import 'package:fl_chart/fl_chart.dart';
import 'package:flutter/material.dart';

import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

class DashboardPage extends StatelessWidget {
  const DashboardPage({super.key});

  @override
  Widget build(BuildContext context) {
    final live = appState.connected;
    final today = DateTime.now();
    final visits = live
        ? appState.visits
              .where((v) => DateUtils.isSameDay(v.start, today))
              .toList()
        : appState.visits;
    final running = live
        ? visits.where((v) => v.status == 'in_progress').length
        : 1;
    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Guten Morgen, ${appState.userName.split(' ').first}',
            subtitle:
                '${weekdayDe(DateTime.now())}, ${dateDe(DateTime.now())} · ${appState.tenant}',
            actions: [
              OutlinedButton.icon(
                onPressed: () {},
                icon: const Icon(Icons.file_download_outlined, size: 16),
                label: const Text('Bericht'),
              ),
              FilledButton.icon(
                onPressed: () {},
                icon: const Icon(Icons.add, size: 18),
                label: const Text('Neuer Einsatz'),
              ),
            ],
          ),
          const SizedBox(height: 20),
          Wrap(
            spacing: 14,
            runSpacing: 14,
            children: [
              SizedBox(
                width: 255,
                child: KpiCard(
                  label: 'Aktive Kunden',
                  value: live
                      ? '${appState.clients.where((c) => c.status == 'active').length}'
                      : '118',
                  icon: Icons.people_outline,
                  color: NahbarColors.teal,
                  delta: live ? null : '+3',
                  footnote: live
                      ? '${appState.clients.where((c) => c.status == 'paused').length} pausiert · ${appState.clients.where((c) => c.status == 'ended').length} beendet'
                      : '2 pausiert · 1 beendet',
                ),
              ),
              SizedBox(
                width: 255,
                child: KpiCard(
                  label: 'Mitarbeitende',
                  value: live
                      ? '${appState.employees.where((e) => e.active).length}'
                      : '34',
                  icon: Icons.badge_outlined,
                  color: NahbarColors.blue,
                  delta: live ? null : '+2',
                  footnote: live
                      ? '${appState.employees.where((e) => e.active && (e.employmentType == 'full_time' || e.employmentType == 'part_time')).length} in Voll- oder Teilzeit'
                      : '28 in Voll- oder Teilzeit',
                ),
              ),
              SizedBox(
                width: 255,
                child: KpiCard(
                  label: 'Auslastung im Monat',
                  value: percent(appState.averageUtilization),
                  icon: Icons.insights_outlined,
                  color: NahbarColors.violet,
                  delta: live ? null : '−4 %',
                  footnote: 'Zielkorridor 80–95 %',
                ),
              ),
              SizedBox(
                width: 255,
                child: KpiCard(
                  label: 'Offene Rechnungen',
                  value: euro(appState.openInvoiceCents),
                  icon: Icons.receipt_long_outlined,
                  color: NahbarColors.amber,
                  footnote: '${appState.openInvoices} Rechnungen offen',
                ),
              ),
            ],
          ),
          const SizedBox(height: 16),
          LayoutBuilder(
            builder: (context, constraints) {
              final wide = constraints.maxWidth > 1000;
              final chart = SectionCard(
                title: 'Auslastung im Team',
                subtitle: 'Ist-Stunden im Verhältnis zum Monats-Soll',
                action: StatusChip(
                  live ? monthDe(today) : 'November',
                  NahbarColors.teal,
                ),
                child: SizedBox(height: 230, child: _UtilizationChart()),
              );
              final warnings = SectionCard(
                title: 'Budget-Warnungen',
                subtitle: 'Kunden ab 80 % Verbrauch',
                action: TextButton(onPressed: () {}, child: const Text('Alle')),
                child: Column(
                  children: [
                    for (final w in appState.budgetWarnings.take(4))
                      _BudgetWarningRow(w),
                    if (appState.budgetWarnings.isEmpty)
                      const Padding(
                        padding: EdgeInsets.all(20),
                        child: Text(
                          'Keine Warnungen – alle Budgets im grünen Bereich.',
                          style: AppText.small,
                        ),
                      ),
                  ],
                ),
              );
              if (!wide) {
                return Column(
                  children: [chart, const SizedBox(height: 16), warnings],
                );
              }
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(flex: 3, child: chart),
                  const SizedBox(width: 16),
                  Expanded(flex: 2, child: warnings),
                ],
              );
            },
          ),
          const SizedBox(height: 16),
          LayoutBuilder(
            builder: (context, constraints) {
              final wide = constraints.maxWidth > 1000;
              final today = SectionCard(
                title: 'Heute im Einsatz',
                subtitle: live
                    ? '${visits.length} Einsätze · $running in Arbeit'
                    : '${visits.length} Einsätze · 1 läuft gerade',
                action: TextButton(
                  onPressed: () {},
                  child: const Text('Dienstplan'),
                ),
                child: Column(
                  children: [
                    if (visits.isEmpty)
                      const Text(
                        'Für heute sind keine Einsätze geplant.',
                        style: AppText.small,
                      ),
                    for (final v in visits.take(5)) _VisitRow(v),
                  ],
                ),
              );
              final invoices = SectionCard(
                title: 'Offene Rechnungen',
                subtitle:
                    '${appState.openInvoices} Belege · ${euro(appState.openInvoiceCents)}',
                action: TextButton(onPressed: () {}, child: const Text('Alle')),
                child: Column(
                  children: [
                    for (final inv
                        in appState.invoices
                            .where((i) => i.status == 'issued')
                            .take(4))
                      _InvoiceRow(inv),
                  ],
                ),
              );
              if (!wide) {
                return Column(
                  children: [today, const SizedBox(height: 16), invoices],
                );
              }
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(flex: 3, child: today),
                  const SizedBox(width: 16),
                  Expanded(flex: 2, child: invoices),
                ],
              );
            },
          ),
          const SizedBox(height: 24),
          Text(
            'Nahbar · Betreuung, Planung und Abrechnung für anerkannte Betreuungsdienste',
            style: AppText.small,
            textAlign: TextAlign.center,
          ),
        ],
      ),
    );
  }
}

class _UtilizationChart extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    final employees = appState.employees.take(8).toList();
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
              reservedSize: 34,
              interval: 30,
              getTitlesWidget: (value, meta) => Text(
                '${value.toInt()}',
                style: const TextStyle(fontSize: 10, color: NahbarColors.muted),
              ),
            ),
          ),
          bottomTitles: AxisTitles(
            sideTitles: SideTitles(
              showTitles: true,
              reservedSize: 28,
              getTitlesWidget: (value, meta) {
                final i = value.toInt();
                if (i < 0 || i >= employees.length)
                  return const SizedBox.shrink();
                return Padding(
                  padding: const EdgeInsets.only(top: 6),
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
            getTooltipItem: (group, groupIndex, rod, rodIndex) {
              final e = employees[groupIndex];
              return BarTooltipItem(
                '${e.firstName} ${e.lastName}\n',
                const TextStyle(
                  color: Colors.white,
                  fontWeight: FontWeight.w700,
                  fontSize: 12,
                ),
                children: [
                  TextSpan(
                    text:
                        '${hours(rod.toY)} Ist · ${hours(e.plannedHours)} Plan',
                    style: const TextStyle(
                      color: Colors.white70,
                      fontSize: 11,
                      fontWeight: FontWeight.w400,
                    ),
                  ),
                ],
              );
            },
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
                  width: 11,
                  color: NahbarColors.teal.withValues(alpha: 0.22),
                  borderRadius: const BorderRadius.vertical(
                    top: Radius.circular(5),
                  ),
                ),
                BarChartRodData(
                  toY: employees[i].actualHours,
                  width: 11,
                  color: employees[i].utilization > 100
                      ? NahbarColors.rose
                      : employees[i].utilization < 70
                      ? NahbarColors.amber
                      : NahbarColors.teal,
                  borderRadius: const BorderRadius.vertical(
                    top: Radius.circular(5),
                  ),
                ),
              ],
            ),
        ],
      ),
    );
  }
}

class _BudgetWarningRow extends StatelessWidget {
  const _BudgetWarningRow(this.warning);
  final BudgetWarning warning;

  @override
  Widget build(BuildContext context) {
    final color = warning.percent >= 100
        ? NahbarColors.rose
        : NahbarColors.amber;
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  warning.clientName,
                  style: const TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
              Text(
                '${warning.percent.toStringAsFixed(0)} %',
                style: TextStyle(
                  fontSize: 12,
                  fontWeight: FontWeight.w700,
                  color: color,
                ),
              ),
            ],
          ),
          const SizedBox(height: 6),
          SoftProgress(value: warning.percent, color: color, height: 6),
          const SizedBox(height: 4),
          Text(
            '${euro(warning.usedCents)} von ${euro(warning.budgetCents)}',
            style: const TextStyle(fontSize: 11, color: NahbarColors.muted),
          ),
        ],
      ),
    );
  }
}

class _VisitRow extends StatelessWidget {
  const _VisitRow(this.visit);
  final Visit visit;

  @override
  Widget build(BuildContext context) {
    final color = switch (visit.status) {
      'completed' => NahbarColors.green,
      'in_progress' => NahbarColors.amber,
      _ => NahbarColors.blue,
    };
    final label = switch (visit.status) {
      'completed' => 'Abgeschlossen',
      'in_progress' => 'Läuft',
      _ => 'Geplant',
    };
    return Container(
      padding: const EdgeInsets.symmetric(vertical: 9),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
      ),
      child: Row(
        children: [
          SizedBox(
            width: 52,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  '${visit.start.hour.toString().padLeft(2, '0')}:${visit.start.minute.toString().padLeft(2, '0')}',
                  style: const TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w700,
                  ),
                ),
                Text(
                  '${visit.end.hour.toString().padLeft(2, '0')}:${visit.end.minute.toString().padLeft(2, '0')}',
                  style: const TextStyle(
                    fontSize: 10.5,
                    color: NahbarColors.muted,
                  ),
                ),
              ],
            ),
          ),
          Avatar(
            initials: initials(
              visit.clientName.split(' ').first,
              visit.clientName.split(' ').last,
            ),
            size: 32,
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  visit.clientName,
                  style: const TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                Text(
                  '${visit.serviceName} · ${visit.employeeName}',
                  style: AppText.small,
                ),
              ],
            ),
          ),
          StatusChip(label, color),
        ],
      ),
    );
  }
}

class _InvoiceRow extends StatelessWidget {
  const _InvoiceRow(this.invoice);
  final Invoice invoice;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(vertical: 11),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
      ),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  invoice.number,
                  style: const TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w700,
                  ),
                ),
                Text(invoice.clientName, style: AppText.small),
              ],
            ),
          ),
          Column(
            crossAxisAlignment: CrossAxisAlignment.end,
            children: [
              Text(
                euro(invoice.totalCents),
                style: const TextStyle(
                  fontSize: 13,
                  fontWeight: FontWeight.w700,
                ),
              ),
              const SizedBox(height: 3),
              InvoiceStatusChip(invoice.status),
            ],
          ),
        ],
      ),
    );
  }
}
