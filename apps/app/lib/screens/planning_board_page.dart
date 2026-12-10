import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../api_mapping.dart' show apiDate;
import '../app_state.dart';
import '../csv_export.dart';
import '../download.dart';
import '../filter_bar.dart';
import '../planning_board.dart';
import '../planning_board_model.dart';
import '../theme.dart';
import '../two_weeks_model.dart';
import '../widgets.dart';
import 'care_demand_plan.dart';
import 'two_weeks.dart';
import 'utilization.dart' show employmentTypeLabels;

/// Width from which the open demand and the board stand side by side.
const boardSideBySideWidth = 1280.0;

/// The planning board of a pair of weeks: the open demand as cards on the
/// left, one row per carer with Soll, Ist, plus and minus hours and the tour of
/// every day on the right.
class PlanningBoardPage extends StatefulWidget {
  const PlanningBoardPage({
    super.key,
    this.state,
    this.initialWeek,
    this.initialTeam = '',
    this.initialLocation = '',
  });

  static const path = '/utilization/board';

  /// Defaults to the app-wide state; tests pass their own.
  final AppState? state;

  /// A day of the pair to show; defaults to the current week.
  final DateTime? initialWeek;
  final String initialTeam;
  final String initialLocation;

  /// The route of the page for the pair that starts on [weekA].
  static String location(
    DateTime weekA, {
    String team = '',
    String location = '',
  }) => Uri(
    path: path,
    queryParameters: {
      'week': apiDate(weekA),
      if (team.isNotEmpty) 'team': team,
      if (location.isNotEmpty) 'location': location,
    },
  ).toString();

  @override
  State<PlanningBoardPage> createState() => _PlanningBoardPageState();
}

class _PlanningBoardPageState extends State<PlanningBoardPage> {
  late BoardQuery _query;
  BoardReport? _report;
  Object? _error;
  bool _loading = true;
  bool _showWeekend = false;
  bool _listShowsCarers = true;
  bool _listWeekA = true;
  int _generation = 0;

  AppState get _state => widget.state ?? appState;

  DateTime get _weekA => weekPairStart(_query.week);

  @override
  void initState() {
    super.initState();
    _query = BoardQuery(
      week: weekPairStart(widget.initialWeek ?? DateTime.now()),
      team: widget.initialTeam.isNotEmpty
          ? widget.initialTeam
          : _state.teamFilter,
      location: widget.initialLocation,
    );
    _load();
  }

  Future<void> _load() async {
    final generation = ++_generation;
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final report = await _state.boardReport(_query);
      if (!mounted || generation != _generation) return;
      setState(() {
        _report = report;
        _loading = false;
      });
    } catch (failure) {
      if (!mounted || generation != _generation) return;
      setState(() {
        _error = failure;
        _loading = false;
      });
    }
  }

  void _filter(BoardQuery query, {bool team = false}) {
    if (team) _state.rememberTeamFilter(query.team);
    _query = query;
    GoRouter.maybeOf(context)?.replace(
      PlanningBoardPage.location(
        weekPairStart(query.week),
        team: query.team,
        location: query.location,
      ),
    );
    _load();
  }

  void _openView(UtilizationView view) {
    final router = GoRouter.maybeOf(context);
    switch (view) {
      case UtilizationView.board:
        break;
      case UtilizationView.twoWeeks:
        router?.go(
          TwoWeeksPage.location(
            _weekA,
            team: _query.team,
            location: _query.location,
          ),
        );
      case UtilizationView.month:
        router?.go(
          Uri(
            path: '/utilization',
            queryParameters: {
              'month': apiDate(DateTime(_weekA.year, _weekA.month))
                  .substring(0, 7),
              if (_query.team.isNotEmpty) 'team': _query.team,
              if (_query.location.isNotEmpty) 'location': _query.location,
            },
          ).toString(),
        );
    }
  }

  void _plan(BoardCard card) => GoRouter.maybeOf(context)?.go(
    CareDemandPlanPage.location(
      card.demand.clientId,
      _weekA,
      slotId: card.demand.slotId,
    ),
  );

  @override
  Widget build(BuildContext context) {
    final report = _report;
    final weekA = report?.weekA ?? _weekA;
    final weekB =
        report?.weekB ?? DateTime(weekA.year, weekA.month, weekA.day + 7);
    return SingleChildScrollView(
      padding: const EdgeInsets.all(AppSpacing.xl),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Auslastung',
            subtitle:
                '${calendarWeekLabel(weekA)} und ${calendarWeekLabel(weekB)} · '
                '${report?.rows.length ?? 0} Kräfte, '
                '${report?.demand.length ?? 0} offene Einsätze',
            actions: [
              UtilizationViewSwitch(
                view: UtilizationView.board,
                onChanged: _openView,
              ),
              ExportButton(
                file: report == null || report.rows.isEmpty
                    ? null
                    : () => boardCsv(report, showWeekend: _showWeekend),
                save: _state.saveFile,
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.lg),
          Wrap(
            spacing: AppSpacing.md,
            runSpacing: AppSpacing.md,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              WeekPairStepper(
                weekA: weekA,
                enabled: !_loading,
                onChanged: (week) => _filter(_query.copyWith(week: week)),
              ),
              FilterSearchSelect(
                key: const Key('team-filter'),
                label: 'Team',
                clearLabel: 'Alle Teams',
                value: _query.team,
                options: {
                  for (final t in report?.teams ?? const <String>[]) t: t,
                },
                onChanged: (v) => _filter(_query.copyWith(team: v), team: true),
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
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Switch(
                    key: const Key('weekend-switch'),
                    value: _showWeekend,
                    onChanged: (on) => setState(() => _showWeekend = on),
                  ),
                  const Flexible(child: Text('Wochenende anzeigen')),
                ],
              ),
            ],
          ),
          if (!_showWeekend && (report?.hiddenWeekendVisits ?? 0) > 0)
            Padding(
              padding: const EdgeInsets.only(top: AppSpacing.sm),
              child: Text(
                report!.hiddenWeekendVisits == 1
                    ? '1 Besuch am Wochenende ausgeblendet'
                    : '${report.hiddenWeekendVisits} Besuche am Wochenende '
                          'ausgeblendet',
                key: const Key('hidden-weekend'),
                style: AppText.small.copyWith(color: NahbarColors.muted),
              ),
            ),
          const SizedBox(height: AppSpacing.lg),
          if (_loading && report == null)
            const SoftProgress.loading()
          else if (_error != null)
            LoadError(
              title: 'Die Planungstafel konnte nicht geladen werden.',
              error: _error,
              onRetry: _load,
            )
          else if (report != null)
            _content(report, weekA, weekB),
        ],
      ),
    );
  }

  Widget _content(BoardReport report, DateTime weekA, DateTime weekB) {
    final demand = _demandColumn(report);
    final board = report.rows.isEmpty
        ? const EmptyState(
            icon: Icons.insights_outlined,
            title: 'Keine Mitarbeitenden',
            message:
                'Wähle ein anderes Wochenpaar oder setze einen Filter zurück.',
          )
        : PlanningBoard(
            rows: report.rows,
            weekA: weekA,
            weekB: weekB,
            showWeekend: _showWeekend,
          );
    return MediaQuery.sizeOf(context).width >= boardSideBySideWidth
        ? Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              SizedBox(width: 320, child: demand),
              const SizedBox(width: AppSpacing.lg),
              Expanded(child: board),
            ],
          )
        : _listMode(report, demand);
  }

  /// Below [boardSideBySideWidth]: the tabs "Kräfte" and "Offener Bedarf", the
  /// carers of one week at a time, nothing to drag.
  Widget _listMode(BoardReport report, Widget demand) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      Wrap(
        spacing: AppSpacing.md,
        runSpacing: AppSpacing.sm,
        children: [
          SegmentedButton<bool>(
            key: const Key('list-tabs'),
            showSelectedIcon: false,
            segments: const [
              ButtonSegment(value: true, label: Text('Kräfte')),
              ButtonSegment(value: false, label: Text('Offener Bedarf')),
            ],
            selected: {_listShowsCarers},
            onSelectionChanged: (v) =>
                setState(() => _listShowsCarers = v.single),
          ),
          if (_listShowsCarers)
            SegmentedButton<bool>(
              key: const Key('list-week'),
              showSelectedIcon: false,
              segments: const [
                ButtonSegment(value: true, label: Text('Woche A')),
                ButtonSegment(value: false, label: Text('Woche B')),
              ],
              selected: {_listWeekA},
              onSelectionChanged: (v) => setState(() => _listWeekA = v.single),
            ),
        ],
      ),
      const SizedBox(height: AppSpacing.lg),
      if (!_listShowsCarers)
        demand
      else if (report.rows.isEmpty)
        const EmptyState(
          icon: Icons.insights_outlined,
          title: 'Keine Mitarbeitenden',
          message:
              'Wähle ein anderes Wochenpaar oder setze einen Filter zurück.',
        )
      else
        PlanningBoardList(
          rows: report.rows,
          weekA: _listWeekA,
          showWeekend: _showWeekend,
        ),
    ],
  );

  Widget _demandColumn(BoardReport report) => Column(
    key: const Key('demand-list'),
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      Text('Offener Bedarf', style: AppText.h3),
      const SizedBox(height: AppSpacing.sm),
      if (report.demand.isEmpty)
        Text(
          'Kein offener Bedarf in dieser Woche.',
          style: AppText.small.copyWith(color: NahbarColors.muted),
        ),
      for (final card in report.demand)
        Padding(
          padding: const EdgeInsets.only(bottom: AppSpacing.sm),
          child: DemandCard(card: card, onPlan: () => _plan(card)),
        ),
    ],
  );
}

/// The board as a file: one line per carer with Soll, Ist, plus and minus
/// hours and the tour of every day of both weeks. It follows the filters of
/// the page and the weekend switch.
Download boardCsv(BoardReport report, {required bool showWeekend}) {
  final days = showWeekend ? 7 : 5;
  const names = ['Mo', 'Di', 'Mi', 'Do', 'Fr', 'Sa', 'So'];
  List<String> headers(String week) => [
    for (var i = 0; i < days; i++) '$week ${names[i]}',
  ];
  String tour(BoardDay day) => day.blocked != null
      ? day.blocked!.label
      : day.visits.map((v) => v.label).join('; ');
  return csvDownload('planungstafel-${apiDate(report.weekA)}', [
    CsvTable(
      [
        'Mitarbeiter:in',
        'Team',
        'Soll (Std.)',
        'Ist Woche A (Std.)',
        'Ist Woche B (Std.)',
        'Plus/Minus (Std.)',
        ...headers('Woche A'),
        ...headers('Woche B'),
      ],
      [
        for (final row in report.rows)
          [
            row.name,
            row.team,
            CsvNumber(row.weeklyHours, 1),
            CsvNumber(row.a.istHours, 1),
            CsvNumber(row.b.istHours, 1),
            CsvNumber(row.plusMinus, 1),
            for (final day in row.daysA.take(days)) tour(day),
            for (final day in row.daysB.take(days)) tour(day),
          ],
      ],
    ),
  ]);
}
