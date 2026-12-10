import 'package:fl_chart/fl_chart.dart';
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../api_client.dart';
import '../api_mapping.dart';
import '../app_state.dart';
import '../contract_decision_model.dart';
import '../csv_export.dart';
import '../dashboard_model.dart';
import '../download.dart';
import '../filter_bar.dart';
import '../models.dart';
import '../theme.dart';
import '../utilization_model.dart';
import '../widgets.dart';
import 'contract_decisions.dart';

class DashboardPage extends StatefulWidget {
  const DashboardPage({super.key, this.state, this.initialMonth});

  /// Defaults to the app-wide state; tests pass their own.
  final AppState? state;
  final DateTime? initialMonth;

  @override
  State<DashboardPage> createState() => _DashboardPageState();
}

class _DashboardPageState extends State<DashboardPage> {
  late DashboardQuery _query;
  DashboardSummary _summary = const DashboardSummary();
  List<UtilizationRow> _rows = const [];
  List<Invoice> _openInvoices = const [];
  List<ContractQuestion> _contractQuestions = const [];
  String? _error;
  bool _loading = true;
  int _generation = 0;

  AppState get _state => widget.state ?? appState;

  @override
  void initState() {
    super.initState();
    final month = widget.initialMonth ?? DateTime.now();
    _query = DashboardQuery(
      month: DateTime(month.year, month.month),
      team: _state.teamFilter,
    );
    _load();
  }

  Future<void> _load() async {
    final generation = ++_generation;
    setState(() => _loading = true);
    try {
      final (summary, report, invoices, questions) = await (
        _state.dashboardSummary(_query),
        _state.utilizationReport(_query.utilization),
        _state.openInvoiceList(_query),
        _state.openContractQuestions(),
      ).wait;
      if (!mounted || generation != _generation) return;
      setState(() {
        _summary = summary;
        _rows = report.rows;
        _openInvoices = invoices;
        _contractQuestions = questions;
        _error = null;
        _loading = false;
      });
    } catch (failure) {
      if (!mounted || generation != _generation) return;
      setState(() {
        _error = failure is ApiError
            ? failure.message
            : 'Das Dashboard konnte nicht geladen werden.';
        _loading = false;
      });
    }
  }

  void _filter(DashboardQuery query) {
    _state.rememberTeamFilter(query.team);
    _query = query;
    _load();
  }

  /// A route that carries the dashboard's team and location along.
  String _route(String path, [Map<String, String> params = const {}]) {
    final query = {
      ...params,
      if (_query.team.isNotEmpty) 'team': _query.team,
      if (_query.location.isNotEmpty) 'location': _query.location,
    };
    return Uri(
      path: path,
      queryParameters: query.isEmpty ? null : query,
    ).toString();
  }

  String get _utilizationRoute =>
      _route('/utilization', {'month': apiMonth(_query.month)});
  String get _invoiceRoute => _route('/invoices', {'status': 'issued'});

  Widget _tile(String key, String path, KpiCard card) => SizedBox(
    width: 255,
    child: InkWell(
      key: Key('tile-$key'),
      borderRadius: AppRadius.xl,
      onTap: () => context.go(path),
      child: card,
    ),
  );

  /// Today's visits of the team and location the dashboard is scoped to, plus
  /// visits still under way that began before midnight.
  List<Visit> get _todayVisits {
    final scoped = {
      for (final e in _state.employees)
        if ((_query.team.isEmpty || e.team == _query.team) &&
            (_query.location.isEmpty || e.location == _query.location))
          e.name,
    };
    final filtered = _query.team.isNotEmpty || _query.location.isNotEmpty;
    final today = DateTime.now();
    return _state.visits
        .where(
          (v) =>
              (DateUtils.isSameDay(v.start, today) ||
                  v.status == 'in_progress') &&
              (!filtered || scoped.contains(v.employeeName)),
        )
        .toList();
  }

  /// The figures and lists the page shows, for the month and scope selected.
  Download _report() {
    final summary = _summary;
    final billing = _state.readsAllInvoices;
    return csvDownload('bericht', [
      CsvTable(
        const ['Kennzahl', 'Wert'],
        [
          ['Monat', monthDe(_query.month)],
          ['Team', _query.team.isEmpty ? 'Alle' : _query.team],
          if (summary.locations.isNotEmpty)
            ['Standort', _query.location.isEmpty ? 'Alle' : _query.location],
          ['Aktive Kunden', summary.activeClients],
          ['Mitarbeitende', summary.activeEmployees],
          ['Stunden im Monat (Ist)', CsvNumber(summary.actualHours, 1)],
          ['Stunden im Monat (Plan)', CsvNumber(summary.plannedHours, 1)],
          ['Auslastung im Monat (%)', CsvNumber(summary.averageUtilization, 0)],
          if (billing) ...[
            ['Offene Rechnungen', summary.openInvoices],
            [
              'Offene Rechnungen (€)',
              CsvNumber.cents(summary.openInvoiceCents),
            ],
          ],
          ['Offene Urlaubsanträge', summary.pendingAbsences],
          ['Budgetwarnungen', summary.budgetWarnings.length],
        ],
        title: 'Bericht',
      ),
      CsvTable(
        const ['Kunde', 'Budget (€)', 'Verbraucht (€)', 'Auslastung (%)'],
        [
          for (final w in summary.budgetWarnings)
            [
              w.clientName,
              CsvNumber.cents(w.budgetCents),
              CsvNumber.cents(w.usedCents),
              CsvNumber(w.percent, 0),
            ],
        ],
        title: 'Budget-Warnungen',
      ),
      CsvTable(
        const [
          'Mitarbeiter:in',
          'Team',
          'Soll (h)',
          'Plan (h)',
          'Ist (h)',
          'Auslastung (%)',
          'Status',
        ],
        [
          for (final r in _rows)
            [
              r.name,
              r.team,
              CsvNumber(r.targetHours, 1),
              CsvNumber(r.plannedHours, 1),
              CsvNumber(r.actualHours, 1),
              CsvNumber(r.utilization, 0),
              r.statusLabel,
            ],
        ],
        title: 'Auslastung im Team',
      ),
      if (billing)
        CsvTable(
          const ['Rechnung', 'Kunde', 'Kostenträger', 'Fällig', 'Betrag (€)'],
          [
            for (final i in _openInvoices)
              [
                i.number,
                i.clientName,
                i.payerName,
                i.dueDate,
                CsvNumber.cents(i.totalCents),
              ],
          ],
          title: 'Offene Rechnungen',
        ),
      CsvTable(
        const ['Beginn', 'Ende', 'Kunde', 'Leistung', 'Mitarbeiter:in'],
        [
          for (final v in _todayVisits)
            [
              timeDe(v.start),
              timeDe(v.end),
              v.clientName,
              v.serviceName,
              v.employeeName,
            ],
        ],
        title: 'Heute im Einsatz',
      ),
    ]);
  }

  @override
  Widget build(BuildContext context) {
    final today = DateTime.now();
    final visits = _todayVisits;
    final running = visits.where((v) => v.status == 'in_progress').length;
    final summary = _summary;
    final stamp = summary.calculatedAt;
    return SingleChildScrollView(
      padding: const EdgeInsets.all(AppSpacing.xl),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Guten Morgen, ${_state.userName.split(' ').first}',
            subtitle:
                '${weekdayDe(today)}, ${dateDe(today)} · ${_state.tenant}'
                '${stamp == null ? '' : ' · Stand ${timeDe(stamp.toLocal())} Uhr'}',
            actions: [
              ExportButton(
                label: 'Bericht',
                state: _state,
                file: _loading || _error != null ? null : _report,
              ),
              FilledButton.icon(
                onPressed: _state.can('dienstplan.bearbeiten')
                    ? () => context.go('/schedule')
                    : null,
                icon: const Icon(Icons.add, size: AppIconSize.md),
                label: const Text('Neuer Einsatz'),
              ),
            ],
          ),
          const SizedBox(height: 14),
          Wrap(
            spacing: AppSpacing.md,
            runSpacing: AppSpacing.md,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              MonthStepper(
                month: _query.month,
                onChanged: (m) => _filter(_query.copyWith(month: m)),
              ),
              FilterSearchSelect(
                key: const Key('team-filter'),
                label: 'Team',
                clearLabel: 'Alle Teams',
                value: _query.team,
                options: {for (final t in summary.teams) t: t},
                onChanged: (v) => _filter(_query.copyWith(team: v)),
              ),
              if (summary.locations.isNotEmpty)
                FilterSearchSelect(
                  key: const Key('location-filter'),
                  label: 'Standort',
                  value: _query.location,
                  options: {for (final l in summary.locations) l: l},
                  onChanged: (v) => _filter(_query.copyWith(location: v)),
                ),
            ],
          ),
          if (_loading) ...[
            const SizedBox(height: 10),
            const SoftProgress.loading(height: 2),
          ],
          if (_error != null) ...[
            const SizedBox(height: AppSpacing.md),
            SectionCard(
              title: 'Dashboard nicht verfügbar',
              subtitle: _error!,
              action: TextButton(
                onPressed: _load,
                child: const Text('Erneut laden'),
              ),
              child: const SizedBox.shrink(),
            ),
          ],
          if (!_loading &&
              _error == null &&
              summary.activeClients == 0 &&
              summary.activeEmployees == 0 &&
              visits.isEmpty) ...[
            const SizedBox(height: AppSpacing.md),
            SectionCard(
              key: const Key('first-steps'),
              title: 'Noch keine Daten',
              subtitle: 'Legen Sie zuerst Kunden und Mitarbeitende an, dann füllt sich das Dashboard.',
              child: Wrap(
                spacing: AppSpacing.md,
                runSpacing: AppSpacing.sm,
                children: [
                  if (_state.can('klienten.bearbeiten'))
                    FilledButton(
                      onPressed: () => context.go('/clients'),
                      child: const Text('Ersten Kunden anlegen'),
                    ),
                  if (_state.can('mitarbeitende.bearbeiten'))
                    OutlinedButton(
                      onPressed: () => context.go('/employees'),
                      child: const Text('Ersten Mitarbeitenden anlegen'),
                    ),
                ],
              ),
            ),
          ],
          const SizedBox(height: 18),
          Wrap(
            spacing: 14,
            runSpacing: 14,
            children: [
              _tile(
                'clients',
                '/clients',
                KpiCard(
                  label: 'Aktive Kunden',
                  value: '${summary.activeClients}',
                  icon: Icons.people_outline,
                  color: NahbarColors.teal,
                ),
              ),
              _tile(
                'employees',
                '/employees',
                KpiCard(
                  label: 'Mitarbeitende',
                  value: '${summary.activeEmployees}',
                  icon: Icons.badge_outlined,
                  color: NahbarColors.blue,
                ),
              ),
              _tile(
                'hours',
                _utilizationRoute,
                KpiCard(
                  label: 'Stunden im Monat',
                  value: hours(summary.actualHours),
                  icon: Icons.timer_outlined,
                  color: NahbarColors.teal,
                  footnote: '${hours(summary.plannedHours)} geplant',
                ),
              ),
              _tile(
                'utilization',
                _utilizationRoute,
                KpiCard(
                  label: 'Auslastung im Monat',
                  value: percent(summary.averageUtilization),
                  icon: Icons.insights_outlined,
                  color: NahbarColors.violet,
                  footnote: 'Zielkorridor 70–100 %',
                ),
              ),
              if (_state.readsAllInvoices)
                _tile(
                  'invoices',
                  _invoiceRoute,
                  KpiCard(
                    label: 'Offene Rechnungen',
                    value: euro(summary.openInvoiceCents),
                    icon: Icons.receipt_long_outlined,
                    color: NahbarColors.amber,
                    footnote: '${summary.openInvoices} Rechnungen offen',
                  ),
                ),
              _tile(
                'absences',
                '/vacation',
                KpiCard(
                  label: 'Offene Urlaubsanträge',
                  value: '${summary.pendingAbsences}',
                  icon: Icons.beach_access_outlined,
                  color: NahbarColors.blue,
                ),
              ),
              _tile(
                'budgets',
                '/budgets',
                KpiCard(
                  label: 'Budgetwarnungen',
                  value: '${summary.budgetWarnings.length}',
                  icon: Icons.account_balance_wallet_outlined,
                  color: NahbarColors.rose,
                  footnote: 'Kunden ab 80 % Verbrauch',
                ),
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.lg),
          if (_contractQuestions.isNotEmpty) ...[
            ContractQuestionsCard(
              questions: _contractQuestions,
              onDecided: _load,
            ),
            const SizedBox(height: AppSpacing.lg),
          ],
          LayoutBuilder(
            builder: (context, constraints) {
              final wide = constraints.maxWidth > 1000;
              final chart = SectionCard(
                title: 'Auslastung im Team',
                subtitle: 'Ist-Stunden im Verhältnis zum Monats-Soll',
                action: StatusChip(monthDe(_query.month), NahbarColors.teal),
                child: SizedBox(height: 230, child: _UtilizationChart(_rows)),
              );
              final warnings = SectionCard(
                title: 'Budget-Warnungen',
                subtitle: 'Kunden ab 80 % Verbrauch',
                action: TextButton(
                  onPressed: () => context.go('/budgets'),
                  child: const Text('Alle'),
                ),
                child: Column(
                  children: [
                    for (final w in summary.budgetWarnings.take(4))
                      _BudgetWarningRow(w),
                    if (summary.budgetWarnings.isEmpty)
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
                  children: [
                    chart,
                    const SizedBox(height: AppSpacing.lg),
                    warnings,
                  ],
                );
              }
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(flex: 3, child: chart),
                  const SizedBox(width: AppSpacing.lg),
                  Expanded(flex: 2, child: warnings),
                ],
              );
            },
          ),
          const SizedBox(height: AppSpacing.lg),
          LayoutBuilder(
            builder: (context, constraints) {
              final wide = constraints.maxWidth > 1000;
              final todayCard = SectionCard(
                title: 'Heute im Einsatz',
                subtitle: '${visits.length} Einsätze · $running in Arbeit',
                action: TextButton(
                  onPressed: () => context.go('/schedule'),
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
              final absent = summary.absentEmployees.isEmpty
                  ? null
                  : SectionCard(
                      key: const Key('absent-today'),
                      title: 'Heute abwesend',
                      subtitle:
                          '${summary.absentEmployees.length} Mitarbeitende',
                      action: TextButton(
                        onPressed: () => context.go('/vacation'),
                        child: const Text('Urlaubsplanung'),
                      ),
                      child: Column(
                        children: [
                          for (final a in summary.absentEmployees)
                            _AbsentRow(a),
                        ],
                      ),
                    );
              final left = absent == null
                  ? todayCard
                  : Column(
                      children: [
                        todayCard,
                        const SizedBox(height: AppSpacing.lg),
                        absent,
                      ],
                    );
              final invoices = !_state.readsAllInvoices
                  ? null
                  : SectionCard(
                      title: 'Offene Rechnungen',
                      subtitle:
                          '${summary.openInvoices} Belege · ${euro(summary.openInvoiceCents)}',
                      action: TextButton(
                        onPressed: () => context.go(_invoiceRoute),
                        child: const Text('Alle'),
                      ),
                      child: Column(
                        children: [
                          for (final inv in _openInvoices.take(4))
                            _InvoiceRow(inv),
                        ],
                      ),
                    );
              if (invoices == null) return left;
              if (!wide) {
                return Column(
                  children: [
                    left,
                    const SizedBox(height: AppSpacing.lg),
                    invoices,
                  ],
                );
              }
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(flex: 3, child: left),
                  const SizedBox(width: AppSpacing.lg),
                  Expanded(flex: 2, child: invoices),
                ],
              );
            },
          ),
          const SizedBox(height: AppSpacing.xl),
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
  const _UtilizationChart(this.rows);
  final List<UtilizationRow> rows;

  @override
  Widget build(BuildContext context) {
    final employees = rows.take(8).toList();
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
                '${e.name}\n',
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
                  color: employees[i].over
                      ? NahbarColors.rose
                      : employees[i].under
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
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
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
          const SizedBox(height: AppSpacing.xs),
          Text(
            '${euro(warning.usedCents)} offen · ${euro(warning.budgetCents)} verfügbar',
            style: const TextStyle(fontSize: 11, color: NahbarColors.muted),
          ),
        ],
      ),
    );
  }
}

class _AbsentRow extends StatelessWidget {
  const _AbsentRow(this.absent);
  final AbsentEmployee absent;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(vertical: 9),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
      ),
      child: Row(
        children: [
          Expanded(
            child: Text(
              absent.name,
              style: AppText.body.copyWith(fontWeight: FontWeight.w600),
              overflow: TextOverflow.ellipsis,
            ),
          ),
          StatusChip(
            absent.typeLabel,
            absent.type == 'sick' ? NahbarColors.rose : NahbarColors.blue,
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
                  '${timeDe(visit.start)}',
                  style: const TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w700,
                  ),
                ),
                Text(
                  '${timeDe(visit.end)}',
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
              InvoiceStatusChip.of(invoice),
            ],
          ),
        ],
      ),
    );
  }
}
