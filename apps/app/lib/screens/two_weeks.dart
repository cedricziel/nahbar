import 'package:material_ui/material_ui.dart';
import 'package:go_router/go_router.dart';

import '../api_mapping.dart' show apiDate;
import '../app_state.dart';
import '../csv_export.dart';
import '../download.dart';
import '../filter_bar.dart';
import '../models.dart';
import '../nahbar_table.dart';
import '../theme.dart';
import '../two_weeks_model.dart';
import '../widgets.dart';
import 'planning_board_page.dart';
import 'utilization.dart' show employmentTypeLabels;

/// Target, planned and worked hours per carer for an odd and the following
/// even calendar week side by side, with the carers whose planned hours differ
/// by more than [unevenAboveHours] marked.
class TwoWeeksPage extends StatefulWidget {
  const TwoWeeksPage({
    super.key,
    this.state,
    this.initialWeek,
    this.initialTeam = '',
    this.initialLocation = '',
  });

  static const path = '/utilization/two-weeks';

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
  State<TwoWeeksPage> createState() => _TwoWeeksPageState();
}

class _TwoWeeksPageState extends State<TwoWeeksPage> {
  late TwoWeeksQuery _query;
  TwoWeeksReport? _report;
  Object? _error;
  bool _loading = true;
  int _generation = 0;

  AppState get _state => widget.state ?? appState;

  DateTime get _weekA => weekPairStart(_query.week);

  @override
  void initState() {
    super.initState();
    _query = TwoWeeksQuery(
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
      final report = await _state.twoWeeksReport(_query);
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

  void _filter(TwoWeeksQuery query, {bool team = false}) {
    if (team) _state.rememberTeamFilter(query.team);
    _query = query;
    GoRouter.maybeOf(context)?.replace(
      TwoWeeksPage.location(
        weekPairStart(query.week),
        team: query.team,
        location: query.location,
      ),
    );
    _load();
  }

  void _openUtilization(UtilizationView view) {
    final router = GoRouter.maybeOf(context);
    switch (view) {
      case UtilizationView.twoWeeks:
        break;
      case UtilizationView.board:
        router?.go(
          PlanningBoardPage.location(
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

  /// The schedule of the week that starts on [monday], narrowed to one carer.
  void _openSchedule(BuildContext context, TwoWeeksRow row, DateTime monday) =>
      GoRouter.maybeOf(context)?.go(
        Uri(
          path: '/schedule',
          queryParameters: {
            'date': apiDate(monday),
            'employee': row.employeeId,
            if (row.team.isNotEmpty) 'team': row.team,
          },
        ).toString(),
      );

  @override
  Widget build(BuildContext context) {
    final report = _report;
    final weekA = report?.weekA ?? _weekA;
    final weekB =
        report?.weekB ?? DateTime(weekA.year, weekA.month, weekA.day + 7);
    return NahbarTable<TwoWeeksRow>(
      columns: _columns(
        weekA,
        weekB,
        (context, row, monday) => _openSchedule(context, row, monday),
      ),
      rows: report?.rows ?? const [],
      title: 'Soll, Plan und Ist je Woche',
      subtitle:
          'Ein Tipp auf eine Wochenzelle öffnet den Dienstplan dieser Woche für '
          'die Kraft',
      loading: _loading,
      error: _error == null
          ? null
          : LoadError(
              title: 'Die Auslastung konnte nicht geladen werden.',
              error: _error,
              onRetry: _load,
            ),
      empty: EmptyState(
        icon: Icons.insights_outlined,
        title: 'Keine Mitarbeitenden',
        message: 'Wähle ein anderes Wochenpaar oder setze einen Filter zurück.',
      ),
      initialSort: 'name',
      pageFilters: [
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
          options: {for (final t in report?.teams ?? const <String>[]) t: t},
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
      ],
      summary: (rows) => _summary(rows, weekA, weekB),
      export: (rows) => _csv(rows, weekA, weekB),
      exportSave: _state.saveFile,
      headerBuilder: (context, rows, export) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Auslastung',
            subtitle:
                '${_weekTitle(weekA)} und ${_weekTitle(weekB)} nebeneinander · '
                '${rows.length} von ${report?.rows.length ?? 0} Mitarbeitenden',
            actions: [
              UtilizationViewSwitch(
                view: UtilizationView.twoWeeks,
                onChanged: _openUtilization,
              ),
              ?export,
            ],
          ),
          const SizedBox(height: AppSpacing.lg),
        ],
      ),
    );
  }
}

/// "KW 1 (ungerade)" for the week that starts on [monday].
String _weekTitle(DateTime monday) =>
    '${calendarWeekLabel(monday)} (${isoWeekNumber(monday).isEven ? 'gerade' : 'ungerade'})';

typedef _OpenWeek = void Function(BuildContext, TwoWeeksRow, DateTime);

List<NahbarTableColumn<TwoWeeksRow>> _columns(
  DateTime weekA,
  DateTime weekB,
  _OpenWeek open,
) {
  List<NahbarTableColumn<TwoWeeksRow>> week(
    String id,
    String group,
    DateTime monday,
    WeekHours Function(TwoWeeksRow) of,
  ) {
    NahbarTableColumn<TwoWeeksRow> hoursColumn(
      String suffix,
      String label,
      double Function(WeekHours) pick,
    ) => NahbarTableColumn(
      id: '$id-$suffix',
      label: label,
      group: group,
      numeric: true,
      summary: (rows) => hours(pick(_weekSum(rows, of))),
      cell: (context, row) => _WeekCell(
        key: Key('$id-$suffix-${row.employeeId}'),
        text: hours(pick(of(row))),
        onTap: () => open(context, row, monday),
      ),
      compare: (a, b) => pick(of(a)).compareTo(pick(of(b))),
    );
    return [
      hoursColumn('target', 'Soll', (w) => w.target),
      hoursColumn('planned', 'Plan', (w) => w.planned),
      hoursColumn('actual', 'Ist', (w) => w.actual),
    ];
  }

  return [
    NahbarTableColumn(
      id: 'name',
      label: 'Mitarbeiter:in',
      flex: 3,
      emphasis: true,
      summary: _forceCount,
      cell: (_, row) => EllipsisText(row.name),
      compare: (a, b) => a.name.toLowerCase().compareTo(b.name.toLowerCase()),
    ),
    NahbarTableColumn(
      id: 'team',
      label: 'Team',
      flex: 2,
      cell: (_, row) => EllipsisText(row.team),
      compare: (a, b) => a.team.toLowerCase().compareTo(b.team.toLowerCase()),
      filterValue: (row) => row.team,
    ),
    ...week('a', 'Woche A · ${_weekTitle(weekA)}', weekA, (r) => r.a),
    ...week('b', 'Woche B · ${_weekTitle(weekB)}', weekB, (r) => r.b),
    NahbarTableColumn(
      id: 'difference',
      label: 'Unterschied',
      numeric: true,
      cell: (_, row) => EllipsisText(
        differenceHours(row.plannedDifference),
        key: Key('difference-${row.employeeId}'),
      ),
      compare: (a, b) => a.plannedDifference.compareTo(b.plannedDifference),
    ),
    NahbarTableColumn(
      id: 'distribution',
      label: 'Verteilung',
      flex: 2,
      summary: (rows) =>
          '${rows.where((r) => r.uneven).length} ungleich verteilt',
      cell: (context, row) => row.uneven
          ? StatusChip(
              'Ungleich verteilt',
              context.colors.amber,
              key: Key('uneven-${row.employeeId}'),
            )
          : const SizedBox.shrink(),
      compare: (a, b) => (a.uneven ? 1 : 0).compareTo(b.uneven ? 1 : 0),
      filterValue: (row) => row.uneven ? 'uneven' : 'even',
      filterOptions: const {
        'uneven': 'Ungleich verteilt',
        'even': 'Gleichmäßig verteilt',
      },
    ),
  ];
}

class _WeekCell extends StatelessWidget {
  const _WeekCell({super.key, required this.text, required this.onTap});
  final String text;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => InkWell(
    onTap: onTap,
    child: Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.xs),
      child: EllipsisText(text),
    ),
  );
}

String _weekSummary(String label, WeekHours sum) =>
    '$label: Soll ${hours(sum.target)} · Plan ${hours(sum.planned)} · '
    'Ist ${hours(sum.actual)}';

/// The hours of one week summed over [rows] and rounded like the cells.
WeekHours _weekSum(
  List<TwoWeeksRow> rows,
  WeekHours Function(TwoWeeksRow) of,
) => rows.fold(WeekHours.zero, (sum, r) => sum + of(r)).rounded;

String _forceCount(List<TwoWeeksRow> rows) =>
    '${rows.length} ${rows.length == 1 ? 'Kraft' : 'Kräfte'}';

List<String> _summary(List<TwoWeeksRow> rows, DateTime weekA, DateTime weekB) {
  final uneven = rows.where((r) => r.uneven).length;
  return [
    _forceCount(rows),
    _weekSummary('Woche A', _weekSum(rows, (r) => r.a)),
    _weekSummary('Woche B', _weekSum(rows, (r) => r.b)),
    '$uneven ungleich verteilt',
  ];
}

Download _csv(List<TwoWeeksRow> rows, DateTime weekA, DateTime weekB) {
  List<String> headers(String week, DateTime monday) => [
    '$week ${calendarWeekLabel(monday)} Soll',
    '$week ${calendarWeekLabel(monday)} Plan',
    '$week ${calendarWeekLabel(monday)} Ist',
  ];
  List<Object?> cells(WeekHours w) => [
    CsvNumber(w.target, 1),
    CsvNumber(w.planned, 1),
    CsvNumber(w.actual, 1),
  ];
  return csvDownload('auslastung-zwei-wochen-${apiDate(weekA)}', [
    CsvTable(
      [
        'Mitarbeiter:in',
        'Team',
        ...headers('Woche A', weekA),
        ...headers('Woche B', weekB),
        'Unterschied (Std.)',
        'Verteilung',
      ],
      [
        for (final row in rows)
          [
            row.name,
            row.team,
            ...cells(row.a),
            ...cells(row.b),
            CsvNumber(row.plannedDifference, 1),
            row.uneven ? 'ungleich verteilt' : 'gleichmäßig',
          ],
      ],
    ),
  ]);
}
