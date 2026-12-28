import 'package:material_ui/material_ui.dart';
import 'package:go_router/go_router.dart';

import '../api_mapping.dart' show apiDate;
import '../app_state.dart';
import '../csv_export.dart';
import '../download.dart';
import '../filter_bar.dart';
import '../models.dart';
import '../nahbar_table.dart';
import '../open_demand_model.dart';
import '../theme.dart';
import '../widgets.dart';
import 'care_demand_plan.dart';

/// The clients whose series do not cover their care demand in one week,
/// reached from the schedule at [path].
class OpenDemandPage extends StatefulWidget {
  const OpenDemandPage({super.key, this.initialWeek, this.state});

  static const path = '/schedule/open-demand';

  /// A day of the week to show; defaults to the current week.
  final DateTime? initialWeek;

  /// Defaults to the app-wide state; tests pass their own.
  final AppState? state;

  /// The route of the page for the week of [monday].
  static String location(DateTime monday) =>
      Uri(path: path, queryParameters: {'week': apiDate(monday)}).toString();

  @override
  State<OpenDemandPage> createState() => _OpenDemandPageState();
}

class _OpenDemandPageState extends State<OpenDemandPage> {
  late DateTime _week = WeekStepper.mondayOf(
    widget.initialWeek ?? DateTime.now(),
  );
  List<OpenDemand> _rows = const [];
  Object? _error;
  bool _loading = true;
  int _generation = 0;

  AppState get _state => widget.state ?? appState;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    final generation = ++_generation;
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final rows = await _state.openDemand(_week);
      if (!mounted || generation != _generation) return;
      setState(() {
        _rows = rows;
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

  /// Opens the plan page of [row]; it answers true when it planned series, and
  /// the list then loads again, so the client is gone from it.
  Future<void> _plan(
    BuildContext context,
    OpenDemand row,
    DateTime monday,
  ) async {
    final planned = await context.push<bool>(
      CareDemandPlanPage.location(row.clientId, monday, slotId: row.slotId),
    );
    if (planned == true && mounted) _load();
  }

  void _setWeek(DateTime week) {
    setState(() => _week = week);
    GoRouter.maybeOf(context)?.replace(OpenDemandPage.location(week));
    _load();
  }

  @override
  Widget build(BuildContext context) {
    final monday = _week;
    final sunday = DateTime(monday.year, monday.month, monday.day + 6);
    return NahbarTable<OpenDemand>(
      columns: _columns,
      rows: _rows,
      title: 'Offener Bedarf',
      subtitle: 'Kunden, deren Serien den Bedarf in dieser Woche nicht decken',
      loading: _loading,
      error: _error == null
          ? null
          : LoadError(
              title: 'Der offene Bedarf konnte nicht geladen werden.',
              error: _error,
              onRetry: _load,
            ),
      empty: EmptyState(
        icon: Icons.task_alt_outlined,
        title: 'Alle Kunden mit Bedarf sind eingeplant.',
        message: 'Wähle eine andere Woche oder setze einen Filter zurück.',
      ),
      initialSort: 'name',
      pageFilters: [
        WeekStepper(
          week: monday,
          onChanged: _setWeek,
          label: 'KW ${isoWeekNumber(monday)} · ${dateRangeDe(monday, sunday)}',
        ),
      ],
      summary: _summary,
      export: (rows) => _csv(rows, monday),
      exportSave: _state.saveFile,
      onRowTap: _state.can('dienstplan.bearbeiten')
          ? (context, row) => _plan(context, row, monday)
          : null,
      headerBuilder: (context, rows, export) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Offener Bedarf',
            subtitle:
                '${rows.length} von ${_rows.length} Kunden · '
                'Betreuungsbedarf je Woche gegen die Serien',
            actions: [?export],
          ),
          const SizedBox(height: AppSpacing.lg),
        ],
      ),
    );
  }
}

double _missingMinutes(List<OpenDemand> rows) => rows
    .map((row) => row.missingMinutes)
    .whereType<double>()
    .fold<double>(0, (sum, value) => sum + value);

int _unknownDurations(List<OpenDemand> rows) =>
    rows.where((row) => !row.durationKnown).length;

/// The clients behind [rows], with the number of Einsätze when a client has
/// more than one.
String _clientCount(List<OpenDemand> rows) {
  final clients = rows.map((row) => row.clientId).toSet().length;
  return clients == rows.length
      ? '$clients Kunden'
      : '$clients Kunden · ${rows.length} Einsätze';
}

List<String> _summary(List<OpenDemand> rows) {
  final unknown = _unknownDurations(rows);
  return [
    'Gesamt: ${_clientCount(rows)}',
    'Fehlend: ${amountDe(_missingMinutes(rows))} Minuten je Woche',
    if (unknown > 0)
      'Dauer fehlt bei $unknown ${unknown == 1 ? 'Kunde' : 'Kunden'}',
  ];
}

Download _csv(List<OpenDemand> rows, DateTime monday) =>
    csvDownload('offener-bedarf-${apiDate(monday)}', [
      CsvTable(
        [
          'Kunde',
          'Ort',
          'Einsatz',
          'Zeit',
          'Stammkraft',
          'Serien ohne Einsatz',
          'Rhythmus',
          'Leistungsart',
          'Dauer je Besuch (Min.)',
          'Kräfte',
          'Besuche geplant je Woche',
          'Besuche benötigt je Woche',
          'Minuten geplant je Woche',
          'Minuten benötigt je Woche',
          'Fehlende Besuche',
          'Fehlende Minuten',
        ],
        [
          for (final row in rows)
            [
              row.clientName,
              row.city,
              row.slotLabel,
              row.timeText,
              row.regularCarer,
              row.unassignedSeries,
              row.rhythm,
              row.serviceType,
              row.demand.minutes,
              row.demand.staff,
              CsvNumber(row.plannedVisits, 1),
              CsvNumber(row.neededVisits, 1),
              CsvNumber(row.plannedMinutes, 1),
              if (row.neededMinutes case final needed?)
                CsvNumber(needed, 1)
              else
                null,
              CsvNumber(row.missingVisits, 1),
              if (row.missingMinutes case final missing?)
                CsvNumber(missing, 1)
              else
                null,
            ],
        ],
      ),
    ]);

final _columns = [
  NahbarTableColumn<OpenDemand>(
    id: 'name',
    label: 'Kunde',
    flex: 3,
    emphasis: true,
    summary: _clientCount,
    cell: (_, row) => EllipsisText(row.clientName),
    compare: (a, b) =>
        a.clientName.toLowerCase().compareTo(b.clientName.toLowerCase()),
  ),
  NahbarTableColumn<OpenDemand>(
    id: 'city',
    label: 'Ort',
    flex: 2,
    cell: (_, row) => EllipsisText(row.city),
    compare: (a, b) => a.city.toLowerCase().compareTo(b.city.toLowerCase()),
    filterValue: (row) => row.city,
  ),
  NahbarTableColumn<OpenDemand>(
    id: 'slot',
    label: 'Einsatz',
    flex: 2,
    cell: (context, row) => Wrap(
      spacing: AppSpacing.xs,
      runSpacing: AppSpacing.xs,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        EllipsisText(row.slotName),
        if (row.unassignedSeries > 0)
          StatusChip(
            '${row.unassignedSeries} '
            '${row.unassignedSeries == 1 ? 'Serie' : 'Serien'} ohne Einsatz',
            context.colors.amber,
          ),
      ],
    ),
    compare: (a, b) =>
        a.slotLabel.toLowerCase().compareTo(b.slotLabel.toLowerCase()),
  ),
  NahbarTableColumn<OpenDemand>(
    id: 'time',
    label: 'Zeit',
    cell: (_, row) => EllipsisText(row.timeText.isEmpty ? '–' : row.timeText),
    compare: (a, b) => (a.timeFrom ?? '99:99').compareTo(b.timeFrom ?? '99:99'),
  ),
  NahbarTableColumn<OpenDemand>(
    id: 'carer',
    label: 'Stammkraft',
    flex: 2,
    cell: (_, row) =>
        EllipsisText(row.regularCarer.isEmpty ? '–' : row.regularCarer),
    compare: (a, b) =>
        a.regularCarer.toLowerCase().compareTo(b.regularCarer.toLowerCase()),
    filterValue: (row) => row.regularCarer.isEmpty ? 'Keine' : row.regularCarer,
  ),
  NahbarTableColumn<OpenDemand>(
    id: 'rhythm',
    label: 'Rhythmus',
    flex: 2,
    cell: (_, row) => EllipsisText(row.rhythm),
    compare: (a, b) => a.neededVisits.compareTo(b.neededVisits),
    filterValue: (row) => row.rhythm,
  ),
  NahbarTableColumn<OpenDemand>(
    id: 'serviceType',
    label: 'Leistungsart',
    flex: 2,
    cell: (_, row) => EllipsisText(row.serviceType),
    compare: (a, b) =>
        a.serviceType.toLowerCase().compareTo(b.serviceType.toLowerCase()),
    filterValue: (row) => row.serviceType,
  ),
  NahbarTableColumn<OpenDemand>(
    id: 'duration',
    label: 'Dauer',
    numeric: true,
    summary: (rows) {
      final unknown = _unknownDurations(rows);
      return unknown == 0 ? null : '$unknown ohne Dauer';
    },
    cell: (context, row) => row.demand.minutes == null
        ? StatusChip('Dauer fehlt', context.colors.amber)
        : EllipsisText('${row.demand.minutes} Min.'),
    compare: (a, b) => (a.demand.minutes ?? 0).compareTo(b.demand.minutes ?? 0),
  ),
  NahbarTableColumn<OpenDemand>(
    id: 'staff',
    label: 'Kräfte',
    flex: 2,
    cell: (_, row) => Wrap(
      spacing: AppSpacing.xs,
      runSpacing: AppSpacing.xs,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        EllipsisText('${row.demand.staff}'),
        if (row.incompletePairs > 0) const StatusChip.partnerMissing(),
      ],
    ),
    compare: (a, b) => a.demand.staff.compareTo(b.demand.staff),
    filterValue: (row) => '${row.demand.staff}',
  ),
  NahbarTableColumn<OpenDemand>(
    id: 'visits',
    label: 'Besuche (geplant/benötigt)',
    shortLabel: 'Besuche',
    flex: 2,
    numeric: true,
    cell: (_, row) => EllipsisText(
      '${amountDe(row.plannedVisits)} / ${amountDe(row.neededVisits)}',
    ),
    compare: (a, b) => a.missingVisits.compareTo(b.missingVisits),
  ),
  NahbarTableColumn<OpenDemand>(
    id: 'minutes',
    label: 'Minuten (geplant/benötigt)',
    shortLabel: 'Minuten',
    flex: 2,
    numeric: true,
    cell: (_, row) => EllipsisText(
      row.neededMinutes == null
          ? '${amountDe(row.plannedMinutes)} / –'
          : '${amountDe(row.plannedMinutes)} / ${amountDe(row.neededMinutes!)}',
    ),
    compare: (a, b) => a.plannedMinutes.compareTo(b.plannedMinutes),
  ),
  NahbarTableColumn<OpenDemand>(
    id: 'missing',
    label: 'Fehlend',
    flex: 2,
    numeric: true,
    summary: (rows) => '${amountDe(_missingMinutes(rows))} Min.',
    cell: (_, row) => EllipsisText(_missing(row)),
    compare: (a, b) => (a.missingMinutes ?? 0).compareTo(b.missingMinutes ?? 0),
  ),
];

String _missing(OpenDemand row) {
  final visits = row.missingVisits;
  final parts = [
    if (visits > 0) '${amountDe(visits)} ${visits == 1 ? 'Besuch' : 'Besuche'}',
    if (row.missingMinutes case final minutes? when minutes > 0)
      '${amountDe(minutes)} Min.',
  ];
  return parts.isEmpty ? '–' : parts.join(' · ');
}
