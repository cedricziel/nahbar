import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:go_router/go_router.dart';

import '../api_client.dart' show ApiError;
import '../api_mapping.dart' show apiDate;
import '../app_state.dart';
import '../models.dart' show Assignment, timeDe;
import '../csv_export.dart';
import '../download.dart';
import '../filter_bar.dart';
import '../open_demand_model.dart';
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
    this.now = DateTime.now,
  });

  static const path = '/utilization/board';

  /// The clock; tests set their own.
  final DateTime Function() now;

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

  /// The card picked up, by drag, tap or key, and the drop it is asked to
  /// confirm; [_check] is the answer of the server to that drop.
  BoardCard? _picked;
  BoardDrop? _drop;
  BoardSuggestion? _check;
  bool _checking = false;
  bool _saving = false;
  List<String> _problems = const [];
  int _checkGeneration = 0;

  /// An entry of a series picked up to move it, and where it was let go.
  BoardMove? _moving;
  BoardMoveDrop? _moveDrop;

  /// How the cells judge the picked card, for the board and the list mode.
  List<BoardSuggestion> _suggestions = const [];
  bool _loadingSuggestions = false;
  bool _suggestionsFailed = false;
  int _suggestionGeneration = 0;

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

  DateTime get _today {
    final now = widget.now();
    return DateTime(now.year, now.month, now.day);
  }

  void _pick(BoardCard card) {
    final unpick = identical(_picked, card);
    setState(() {
      _picked = unpick ? null : card;
      _drop = null;
      _moving = null;
      _moveDrop = null;
      _suggestions = const [];
      _suggestionsFailed = false;
    });
    if (!unpick) _loadSuggestions(card);
  }

  Future<void> _loadSuggestions(BoardCard card) async {
    final generation = ++_suggestionGeneration;
    setState(() => _loadingSuggestions = true);
    try {
      final cells = await _state.boardSuggestions(
        slotId: card.demand.slotId ?? '',
        week: _weekA,
      );
      if (!mounted || generation != _suggestionGeneration) return;
      setState(() {
        _suggestions = cells;
        _loadingSuggestions = false;
      });
    } on ApiError {
      if (!mounted || generation != _suggestionGeneration) return;
      setState(() {
        _suggestionsFailed = true;
        _loadingSuggestions = false;
      });
    }
  }

  void _choose(BoardSuggestion cell) {
    final row = _report?.rows
        .where((row) => row.employeeId == cell.employeeId)
        .firstOrNull;
    if (row != null) _dropOn(row, cell.weekA, cell.weekday);
  }

  void _pickVisit(BoardMove move) => setState(() {
    final same =
        _moving?.visit.assignmentId == move.visit.assignmentId &&
        _moving?.row.employeeId == move.row.employeeId &&
        _moving?.weekA == move.weekA &&
        _moving?.weekday == move.weekday;
    _moving = same ? null : move;
    _moveDrop = null;
    _problems = const [];
    _picked = null;
    _drop = null;
  });

  void _openVisit(BoardVisit visit, DateTime day) => GoRouter.maybeOf(context)
      ?.go(
        Uri(
          path: '/schedule',
          queryParameters: {'date': apiDate(day)},
        ).toString(),
      );

  void _cancel() => setState(() {
    _suggestionGeneration++;
    _suggestions = const [];
    _loadingSuggestions = false;
    _suggestionsFailed = false;
    _picked = null;
    _drop = null;
    _moving = null;
    _moveDrop = null;
    _check = null;
    _problems = const [];
  });

  void _dropOn(BoardRow row, bool weekA, int weekday) {
    final moving = _moving;
    final report = _report;
    if (moving != null && report != null) {
      setState(() {
        _moveDrop = BoardMoveDrop(
          move: moving,
          row: row,
          weekA: weekA,
          weekday: weekday,
          from: moving.firstDay(report.weekA, _today),
        );
        _moving = null;
        _problems = const [];
      });
      return;
    }
    final card = _picked;
    if (card == null) return;
    setState(() {
      _drop = BoardDrop(
        card: card,
        row: row,
        weekA: weekA,
        weekday: weekday,
        intervalWeeks: card.demand.demand.intervalWeeks == 2 ? 2 : 1,
      );
      _picked = null;
      _suggestionGeneration++;
      _suggestions = const [];
      _loadingSuggestions = false;
    });
    _recheck();
  }

  /// Asks how the cell of the drop judges the card, with the rhythm and start
  /// the drop has now.
  Future<void> _recheck() async {
    final drop = _drop;
    if (drop == null) return;
    final generation = ++_checkGeneration;
    setState(() {
      _checking = true;
      _check = null;
      _problems = const [];
    });
    try {
      final cells = await _state.boardSuggestions(
        slotId: drop.card.demand.slotId ?? '',
        week: _weekA,
        cell: (
          employeeId: drop.row.employeeId,
          weekA: drop.weekA,
          weekday: drop.weekday,
        ),
        intervalWeeks: drop.intervalWeeks,
        start: drop.start,
      );
      if (!mounted || generation != _checkGeneration) return;
      setState(() {
        _check = cells.isEmpty ? null : cells.first;
        _checking = false;
      });
    } catch (failure) {
      if (!mounted || generation != _checkGeneration) return;
      setState(() {
        _problems = [failure is ApiError ? failure.message : '$failure'];
        _checking = false;
      });
    }
  }

  void _pickStart(TimeOfDay chosen) {
    final drop = _drop;
    if (drop == null) return;
    final text = timeDe(DateTime(0, 1, 1, chosen.hour, chosen.minute));
    setState(() => _drop = drop.copyWith(start: text));
    _recheck();
  }

  Future<void> _confirm() async {
    final drop = _drop;
    final check = _check;
    final report = _report;
    if (drop == null || check == null || report == null) return;
    final messenger = ScaffoldMessenger.maybeOf(context);
    final weekA = report.weekA;
    setState(() {
      _saving = true;
      _problems = const [];
    });
    try {
      final answer = await _state.dropBoardCard(
        drop.card,
        CareSeriesChoice(
          slotId: drop.card.demand.slotId,
          employeeId: drop.row.employeeId,
          weekdays: [drop.weekday],
          start: check.start,
          end: check.end,
          validFrom: drop.validFrom(weekA, _today),
          anchorWeek: drop.intervalWeeks == 2 ? drop.anchorWeek(weekA) : null,
          intervalWeeks: drop.intervalWeeks,
        ),
        weekA,
      );
      if (!mounted) return;
      final changes = answer?.board;
      setState(() {
        _saving = false;
        _drop = null;
        _check = null;
        if (changes != null) _report = report.withChanges(changes);
      });
      if (answer != null) {
        showNotice(
          context,
          'Serie angelegt: ${drop.card.demand.clientName} · '
          '${drop.card.demand.slotName} bei ${drop.row.name}.',
          kind: NoticeKind.success,
          warnings: answer.warnings,
          messenger: messenger,
          onAction: () => _undo(answer.series),
        );
      }
    } on ApiError catch (error) {
      if (!mounted) return;
      final listed = error.details['conflicts'];
      setState(() {
        _saving = false;
        _problems = listed is List && listed.isNotEmpty
            ? [for (final conflict in listed) '$conflict']
            : [error.message];
      });
    }
  }

  Future<void> _confirmMove() async {
    final drop = _moveDrop;
    final report = _report;
    if (drop == null || report == null) return;
    final messenger = ScaffoldMessenger.maybeOf(context);
    final visit = drop.move.visit;
    setState(() {
      _saving = true;
      _problems = const [];
    });
    try {
      final answer = await _state.moveBoardSeries(
        visit.assignmentId!,
        from: drop.from,
        employeeId: drop.row.employeeId,
        weekday: drop.weekday,
        board: report.weekA,
        intervalWeeks: drop.move.fortnightly ? 2 : null,
        anchorWeek: drop.move.fortnightly
            ? drop.anchorWeek(report.weekA)
            : null,
      );
      if (!mounted) return;
      final changes = answer?.board;
      setState(() {
        _saving = false;
        _moveDrop = null;
        if (changes != null) _report = report.withChanges(changes);
      });
      if (answer != null) {
        showNotice(
          context,
          'Serie verschoben: ${visit.clientName} zu ${drop.row.name}.',
          kind: NoticeKind.success,
          warnings: answer.warnings,
          messenger: messenger,
        );
      }
    } on ApiError catch (error) {
      if (!mounted) return;
      final listed = error.details['conflicts'];
      setState(() {
        _saving = false;
        _problems = listed is List && listed.isNotEmpty
            ? [for (final conflict in listed) '$conflict']
            : [error.message];
      });
    }
  }

  Future<void> _undo(List<Assignment> series) async {
    await _state.undoBoardDrop(series);
    if (mounted) await _load();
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
    return CallbackShortcuts(
      bindings: {const SingleActivator(LogicalKeyboardKey.escape): _cancel},
      child: Focus(
        autofocus: true,
        skipTraversal: true,
        child: SingleChildScrollView(
          padding: context.pagePadding,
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
                    onChanged: (v) =>
                        _filter(_query.copyWith(team: v), team: true),
                  ),
                  FilterDropdown(
                    key: const Key('type-filter'),
                    label: 'Beschäftigung',
                    value: _query.employmentType,
                    options: employmentTypeLabels,
                    onChanged: (v) =>
                        _filter(_query.copyWith(employmentType: v)),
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
                    style: context.smallText.copyWith(
                      color: context.colors.muted,
                    ),
                  ),
                ),
              const SizedBox(height: AppSpacing.lg),
              if (_drop case final drop? when report != null) ...[
                DropBar(
                  drop: drop,
                  firstDay: drop.firstDay(report.weekA, _today),
                  check: _check,
                  checking: _checking,
                  saving: _saving,
                  problems: _problems,
                  onRhythm: (weeks) {
                    setState(() => _drop = drop.copyWith(intervalWeeks: weeks));
                    _recheck();
                  },
                  onStart: _pickStart,
                  onConfirm: _confirm,
                  onCancel: _cancel,
                ),
                const SizedBox(height: AppSpacing.lg),
              ] else if (_moveDrop case final drop?) ...[
                MoveBar(
                  drop: drop,
                  today: _today,
                  saving: _saving,
                  problems: _problems,
                  onFrom: (date) =>
                      setState(() => _moveDrop = drop.withFrom(date)),
                  onConfirm: _confirmMove,
                  onCancel: _cancel,
                ),
                const SizedBox(height: AppSpacing.lg),
              ] else if (_moving case final move?)
                Padding(
                  padding: const EdgeInsets.only(bottom: AppSpacing.lg),
                  child: Text(
                    'Serie „${move.visit.clientName}“ aufgenommen: auf eine '
                    'Zelle ziehen oder eine Zelle antippen. Esc bricht ab.',
                    key: const Key('move-hint'),
                    style: context.smallText,
                  ),
                )
              else if (_picked case final card?)
                Padding(
                  padding: const EdgeInsets.only(bottom: AppSpacing.lg),
                  child: Text(
                    'Karte „${card.demand.clientName} · ${card.demand.slotName}“ '
                    'aufgenommen: auf eine Zelle ziehen oder eine Zelle antippen. '
                    'Esc bricht ab.',
                    key: const Key('pick-hint'),
                    style: context.smallText,
                  ),
                ),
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
        ),
      ),
    );
  }

  Widget _content(BoardReport report, DateTime weekA, DateTime weekB) {
    final wide = MediaQuery.sizeOf(context).width >= boardSideBySideWidth;
    final demand = _demandColumn(report, wide: wide);
    final board = report.rows.isEmpty
        ? EmptyState(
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
            picked: _picked,
            moving: _moving,
            possible: {
              for (final cell in possibleCells(_suggestions))
                cell.cellKey: cell,
            },
            blocked: {
              for (final cell in _suggestions)
                if (!cell.fits) cell.cellKey: cell.conflicts.join(' · '),
            },
            onDrop: _dropOn,
            onPickVisit: _moveDrop == null && _drop == null ? _pickVisit : null,
            onOpenVisit: _openVisit,
            onDragEnd: _cancel,
          );
    return wide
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
            segments: [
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
              segments: [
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
        EmptyState(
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

  Widget _demandColumn(BoardReport report, {required bool wide}) => Column(
    key: const Key('demand-list'),
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      Text('Offener Bedarf', style: AppText.h3),
      const SizedBox(height: AppSpacing.sm),
      if (report.demand.isEmpty)
        Text(
          'Kein offener Bedarf in dieser Woche.',
          style: context.smallText.copyWith(color: context.colors.muted),
        ),
      for (final card in report.demand)
        Padding(
          padding: const EdgeInsets.only(bottom: AppSpacing.sm),
          child: DemandCard(
            card: card,
            onPlan: () => _plan(card),
            onPick: wide && _drop == null && _moveDrop == null
                ? () => _pick(card)
                : null,
            onSuggest: _drop == null && _moveDrop == null
                ? () => _pick(card)
                : null,
            picked: identical(_picked, card),
            onDragEnd: _cancel,
          ),
        ),
      // On the wide board the cells name their facts themselves.
      if (_picked != null &&
          _drop == null &&
          report.rows.isNotEmpty &&
          (!wide || possibleCells(_suggestions).isEmpty))
        SuggestionPanel(
          suggestions: _suggestions,
          rows: report.rows,
          loading: _loadingSuggestions,
          failed: _suggestionsFailed,
          onChoose: _choose,
          onClose: _cancel,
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
