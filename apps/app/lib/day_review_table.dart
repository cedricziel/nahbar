import 'package:material_ui/material_ui.dart';

import 'csv_export.dart';
import 'download.dart';
import 'models.dart';
import 'nahbar_table.dart';
import 'theme.dart';
import 'visit_review_model.dart';
import 'widgets.dart';

/// Deviations beyond this many minutes stand out in the table.
const _notableDeviation = 30;

/// One visit of the day review as a line of plan against actual.
class SollIstRow {
  SollIstRow(this.visit);

  final ReviewVisit visit;

  String get carer => visit.employeeName;
  Duration get planned => visit.plannedEnd.difference(visit.plannedStart);

  bool get called => visit.status == 'cancelled' || visit.status == 'missed';
  bool get open => visit.actualStart != null && visit.actualEnd == null;

  /// What the visit took; null while it is open, called off or not started.
  Duration? get actual {
    final start = visit.actualStart;
    final end = visit.actualEnd;
    return called || start == null || end == null
        ? null
        : end.difference(start);
  }

  /// Actual minus planned duration in minutes; null without an actual.
  int? get deviation =>
      actual == null ? null : actual!.inMinutes - planned.inMinutes;

  bool get notable => (deviation?.abs() ?? 0) > _notableDeviation;
}

String _duration(Duration d) {
  final minutes = d.inMinutes;
  return '${minutes ~/ 60}:${(minutes % 60).toString().padLeft(2, '0')}';
}

String _signed(int minutes) => switch (minutes) {
  > 0 => '+$minutes',
  < 0 => '−${-minutes}',
  _ => '0',
};

String _km(double km) => CsvNumber(km, 1).toString();

const _none = '–';

String _actualStart(SollIstRow r) => r.called || r.visit.actualStart == null
    ? _none
    : timeDe(r.visit.actualStart!);

String _actualEnd(SollIstRow r) => r.called
    ? _none
    : r.open
    ? 'offen'
    : r.visit.actualEnd == null
    ? _none
    : timeDe(r.visit.actualEnd!);

String _actualDuration(SollIstRow r) =>
    r.actual == null ? '' : _duration(r.actual!);

String _kmText(SollIstRow r) => r.visit.km == null ? '' : _km(r.visit.km!);

String _deviationText(SollIstRow r) =>
    r.deviation == null ? '' : _signed(r.deviation!);

int _byTime(DateTime? a, DateTime? b) => a == null || b == null
    ? (a == null ? (b == null ? 0 : 1) : -1)
    : a.compareTo(b);

Widget _text(String text) => EllipsisText(text);

List<NahbarTableColumn<SollIstRow>> _columns() => [
  NahbarTableColumn(
    id: 'carer',
    label: 'Betreuungskraft',
    flex: 2,
    emphasis: true,
    summary: _visitCount,
    cell: (_, r) => _text(r.carer),
    compare: (a, b) {
      final byCarer = carerSortName(a.carer).compareTo(carerSortName(b.carer));
      return byCarer != 0
          ? byCarer
          : a.visit.plannedStart.compareTo(b.visit.plannedStart);
    },
    filterValue: (r) => r.carer,
  ),
  NahbarTableColumn(
    id: 'client',
    label: 'Kunde',
    flex: 2,
    cell: (_, r) => _text(r.visit.clientName),
    compare: (a, b) => a.visit.clientName.compareTo(b.visit.clientName),
  ),
  NahbarTableColumn(
    id: 'plan-start',
    label: 'Soll Beginn',
    numeric: true,
    cell: (_, r) => _text(timeDe(r.visit.plannedStart)),
    compare: (a, b) => a.visit.plannedStart.compareTo(b.visit.plannedStart),
  ),
  NahbarTableColumn(
    id: 'plan-end',
    label: 'Soll Ende',
    numeric: true,
    cell: (_, r) => _text(timeDe(r.visit.plannedEnd)),
    compare: (a, b) => a.visit.plannedEnd.compareTo(b.visit.plannedEnd),
  ),
  NahbarTableColumn(
    id: 'plan-duration',
    label: 'Soll Dauer',
    numeric: true,
    summary: (rows) => _duration(_planned(rows)),
    cell: (_, r) => _text(_duration(r.planned)),
    compare: (a, b) => a.planned.compareTo(b.planned),
  ),
  NahbarTableColumn(
    id: 'actual-start',
    label: 'Ist Beginn',
    numeric: true,
    cell: (_, r) => _text(_actualStart(r)),
    compare: (a, b) => _byTime(a.visit.actualStart, b.visit.actualStart),
  ),
  NahbarTableColumn(
    id: 'actual-end',
    label: 'Ist Ende',
    numeric: true,
    cell: (_, r) => _text(_actualEnd(r)),
    compare: (a, b) => _byTime(a.visit.actualEnd, b.visit.actualEnd),
  ),
  NahbarTableColumn(
    id: 'actual-duration',
    label: 'Ist Dauer',
    numeric: true,
    summary: (rows) => _duration(_actualTotal(rows)),
    cell: (_, r) => _text(_actualDuration(r)),
    compare: (a, b) =>
        (a.actual ?? Duration.zero).compareTo(b.actual ?? Duration.zero),
  ),
  NahbarTableColumn(
    id: 'km',
    label: 'km',
    numeric: true,
    summary: (rows) => rows.any((r) => r.visit.km != null)
        ? _km(rows.fold(0.0, (sum, r) => sum + (r.visit.km ?? 0)))
        : null,
    cell: (_, r) => _text(_kmText(r)),
    compare: (a, b) => (a.visit.km ?? 0).compareTo(b.visit.km ?? 0),
  ),
  NahbarTableColumn(
    id: 'deviation',
    label: 'Abweichung',
    numeric: true,
    summary: (rows) =>
        _signed(_measured(rows).fold(0, (sum, r) => sum + r.deviation!)),
    cell: (_, r) =>
        r.deviation == null ? const SizedBox.shrink() : _Deviation(r),
    compare: (a, b) => (a.deviation ?? 0).compareTo(b.deviation ?? 0),
  ),
  NahbarTableColumn(
    id: 'besonderheit',
    label: 'Besonderheit',
    flex: 3,
    summary: (rows) => '${_marked(rows)} mit Besonderheit',
    cell: (_, r) => _text(r.visit.besonderheitText),
    compare: (a, b) =>
        a.visit.besonderheitText.compareTo(b.visit.besonderheitText),
  ),
];

class _Deviation extends StatelessWidget {
  const _Deviation(this.row);
  final SollIstRow row;

  @override
  Widget build(BuildContext context) => EllipsisText(
    _deviationText(row),
    key: row.notable ? Key('deviation-cell-${row.visit.id}') : null,
    style: row.notable
        ? TextStyle(color: context.colors.amber, fontWeight: FontWeight.w700)
        : null,
  );
}

Duration _planned(List<SollIstRow> rows) =>
    rows.fold(Duration.zero, (sum, r) => sum + r.planned);

Duration _actualTotal(List<SollIstRow> rows) =>
    _measured(rows).fold(Duration.zero, (sum, r) => sum + r.actual!);

/// The rows that have an actual duration.
Iterable<SollIstRow> _measured(List<SollIstRow> rows) =>
    rows.where((r) => r.actual != null);

int _marked(List<SollIstRow> rows) =>
    rows.where((r) => r.visit.hasBesonderheit).length;

String _visitCount(List<SollIstRow> rows) => einsaetze(rows.length);

List<String> _summary(List<SollIstRow> rows) {
  final measured = _measured(rows);
  final deviation = measured.fold(0, (sum, r) => sum + r.deviation!);
  final km = rows.fold(0.0, (sum, r) => sum + (r.visit.km ?? 0));
  final hasKm = rows.any((r) => r.visit.km != null);
  final marked = _marked(rows);
  return [
    _visitCount(rows),
    'Soll ${_duration(_planned(rows))}',
    'Ist ${_duration(_actualTotal(rows))}',
    if (hasKm) '${_km(km)} km',
    'Abweichung ${_signed(deviation)}',
    '${einsaetze(marked)} mit Besonderheit',
  ];
}

Download _export(List<SollIstRow> rows, DateTime day) =>
    csvDownload('soll-ist', [
      CsvTable(
        [
          'Betreuungskraft',
          'Kunde',
          'Soll Beginn',
          'Soll Ende',
          'Soll Dauer',
          'Ist Beginn',
          'Ist Ende',
          'Ist Dauer',
          'km',
          'Abweichung (Min.)',
          'Besonderheit',
        ],
        [
          for (final r in rows)
            [
              r.carer,
              r.visit.clientName,
              timeDe(r.visit.plannedStart),
              timeDe(r.visit.plannedEnd),
              _duration(r.planned),
              _actualStart(r),
              _actualEnd(r),
              _actualDuration(r),
              _kmText(r),
              r.deviation,
              r.visit.besonderheitText,
            ],
        ],
      ),
    ], now: day);

/// The visits of a day as plan against actual, sorted by carer last name and
/// start.
/// Opens a visit on tap; the export holds the filtered and sorted rows.
class SollIstTable extends StatelessWidget {
  const SollIstTable({
    super.key,
    required this.visits,
    required this.day,
    required this.onOpen,
    this.save,
  });

  final List<ReviewVisit> visits;
  final DateTime day;
  final void Function(ReviewVisit) onOpen;
  final Future<void> Function(Download)? save;

  @override
  Widget build(BuildContext context) {
    final rows = [for (final v in visits) SollIstRow(v)];
    return NahbarTable<SollIstRow>(
      columns: _columns(),
      rows: rows,
      title: 'Soll und Ist',
      subtitle: 'Alle Einsätze des Tages mit Zeiten, Kilometern und Abweichung',
      initialSort: 'carer',
      summary: _summary,
      export: (rows) => _export(rows, day),
      exportSave: save,
      onRowTap: (_, row) => onOpen(row.visit),
      empty: const EmptyState(
        icon: Icons.event_available_outlined,
        title: 'Keine Einsätze',
        message: 'Setze einen Filter zurück.',
      ),
    );
  }
}

/// "Nachname Vorname" so a list of carers sorts by last name.
String carerSortName(String name) {
  final parts = name.split(' ');
  return '${parts.last} ${parts.take(parts.length - 1).join(' ')}'
      .toLowerCase();
}
