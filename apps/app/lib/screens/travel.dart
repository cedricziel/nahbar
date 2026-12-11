import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../api_mapping.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../filter_bar.dart';
import '../models.dart';
import '../theme.dart';
import 'trip_correction.dart';
import '../csv_export.dart';
import '../nahbar_table.dart';
import '../widgets.dart';

class TravelPage extends StatefulWidget {
  const TravelPage({super.key, this.state, this.initialMonth});

  /// Defaults to the global app state.
  final AppState? state;
  final DateTime? initialMonth;

  @override
  State<TravelPage> createState() => _TravelPageState();
}

class _TravelPageState extends State<TravelPage> {
  AppState get _state => widget.state ?? appState;

  String get _rate => euro(_state.mileageRateCents, precise: true);

  late DateTime _month =
      widget.initialMonth ??
      DateTime(DateTime.now().year, DateTime.now().month);

  /// Bumped to rebuild the statement table with the signature filter on.
  int _filterRequest = 0;

  @override
  Widget build(BuildContext context) =>
      ListenableBuilder(listenable: _state, builder: _content);

  Widget _content(BuildContext context, Widget? _) {
    final trips = _state.trips
        .where(
          (t) => t.date.year == _month.year && t.date.month == _month.month,
        )
        .toList();
    final totalKm = trips.fold<double>(0, (s, t) => s + t.km);
    final totalCents = trips.fold<int>(0, (s, t) => s + t.amountCents);
    final openStatements = _state.statements
        .where((s) => s.status == 'submitted')
        .length;
    final unsigned = _state.can('fahrtkostenabrechnungen.exportieren')
        ? _state.statements
              .where(
                (s) =>
                    s.status == 'approved' &&
                    s.signatureOpen &&
                    s.month?.year == _month.year &&
                    s.month?.month == _month.month,
              )
              .toList()
        : const <TravelStatement>[];

    return SingleChildScrollView(
      padding: context.pagePadding,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Fahrtkosten',
            subtitle:
                '${monthDe(_month)} · Kilometerpauschale $_rate · nur interne Erstattung',
            actions: [
              MonthStepper(
                month: _month,
                onChanged: (month) => setState(() => _month = month),
                showLabel: false,
              ),
              if (_state.can('fahrtkostenabrechnungen.exportieren'))
                OutlinedButton.icon(
                  onPressed: () => runApiAction(
                    context,
                    () => _state.download(
                      '/travel-statements/export.csv',
                      query: {'month': apiMonth(_month)},
                    ),
                  ),
                  icon: const Icon(Icons.file_download_outlined, size: 16),
                  label: const Text('Lohnexport'),
                ),
              if (_state.can('fahrtkostenabrechnungen.erstellen'))
                FilledButton.icon(
                  onPressed: () => _generate(context),
                  icon: const Icon(Icons.add, size: 18),
                  label: const Text('Abrechnung erzeugen'),
                ),
            ],
          ),
          const SizedBox(height: 18),
          for (final (i, s) in unsigned.indexed) ...[
            WarningNotice(
              'Nicht im Lohnexport, weil die Unterschrift fehlt: '
              '${s.employeeName} (${s.period})',
              icon: Icons.draw_outlined,
              action: i == 0
                  ? TextButton(
                      onPressed: () => setState(() => _filterRequest++),
                      child: const Text('Unterschrift offen anzeigen'),
                    )
                  : null,
            ),
            const SizedBox(height: AppSpacing.sm),
          ],
          if (unsigned.isNotEmpty) const SizedBox(height: AppSpacing.sm),
          KpiGrid(
            cards: [
              KpiCard(
                label: 'Gefahrene Kilometer',
                value: '${totalKm.toStringAsFixed(1).replaceAll('.', ',')} km',
                icon: Icons.route_outlined,
                color: context.colors.teal,
                footnote: '${trips.length} Fahrten im Monat',
              ),
              KpiCard(
                label: 'Erstattungsbetrag',
                value: euro(totalCents),
                icon: Icons.euro_outlined,
                color: context.colors.green,
                footnote: '$_rate je Kilometer',
              ),
              KpiCard(
                label: 'Offene Freigaben',
                value: '$openStatements',
                icon: Icons.pending_actions_outlined,
                color: context.colors.amber,
                footnote: 'Monatsabrechnungen',
              ),
              KpiCard(
                label: 'Ø je Fahrt',
                value: trips.isEmpty
                    ? '—'
                    : '${(totalKm / trips.length).toStringAsFixed(1).replaceAll('.', ',')} km',
                icon: Icons.straighten_outlined,
                color: context.colors.violet,
              ),
            ],
          ),
          const SizedBox(height: 14),
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
            decoration: BoxDecoration(
              color: context.colors.tealSoft,
              borderRadius: BorderRadius.circular(12),
              border: Border.all(
                color: context.colors.teal.withValues(alpha: 0.2),
              ),
            ),
            child: Row(
              children: [
                Icon(Icons.lock_outline, size: 18, color: context.colors.teal),
                SizedBox(width: 10),
                Expanded(
                  child: Text(
                    'Geotagging nur bei Check-in und Check-out. Rohkoordinaten werden 90 Tage nach Freigabe gelöscht; Fahrtkosten erscheinen nicht auf Kundenrechnungen.',
                    style: TextStyle(
                      fontSize: 12,
                      color: context.colors.tealInk,
                      height: 1.4,
                    ),
                  ),
                ),
                StatusChip('DSGVO', context.colors.teal),
              ],
            ),
          ),
          const SizedBox(height: 16),
          SectionCard(
            title: 'Fahrten im Monat',
            table: true,
            tableMinWidth: 1140,
            mobileChild: _MobileTripList(trips: trips, state: _state),
            subtitle:
                'Automatisch aus Check-in/Check-out und Routing ermittelt',
            action: Row(
              children: [
                StatusChip('Routing', context.colors.teal),
                const SizedBox(width: 6),
                StatusChip('Schätzung', context.colors.amber),
                const SizedBox(width: 6),
                StatusChip('Unvollständig', context.colors.rose),
              ],
            ),
            child: Column(
              children: [
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 12,
                    vertical: 9,
                  ),
                  decoration: BoxDecoration(
                    color: context.colors.paper,
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: Row(
                    children: [
                      Cell(
                        Text('MITARBEITER', style: context.labelText),
                        flex: 2,
                      ),
                      Cell(Text('DATUM', style: context.labelText)),
                      Cell(Text('VON', style: context.labelText), flex: 2),
                      Cell(Text('NACH', style: context.labelText), flex: 2),
                      Cell(Text('KM', style: context.labelText)),
                      Cell(Text('BETRAG', style: context.labelText)),
                      Cell(Text('QUELLE', style: context.labelText)),
                      Cell(Text('STATUS', style: context.labelText)),
                      if (_state.can('fahrten.korrigieren'))
                        const SizedBox(width: _correctWidth),
                    ],
                  ),
                ),
                for (final t in trips) _TripRow(trip: t, state: _state),
                if (trips.isEmpty)
                  Padding(
                    padding: EdgeInsets.all(20),
                    child: Text(
                      'Keine Fahrten in diesem Monat.',
                      style: context.smallText,
                    ),
                  ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          SizedBox(
            height: math.max(520, MediaQuery.sizeOf(context).height * 0.85),
            child: _StatementTable(
              key: ValueKey(_filterRequest),
              statements: _state.statements,
              state: _state,
              initialFilters: _filterRequest == 0
                  ? const {}
                  : const {'signature': 'open'},
            ),
          ),
        ],
      ),
    );
  }

  void _generate(BuildContext context) {
    final staff = _state.employees.where((e) => e.active).toList();
    if (staff.isEmpty) return;
    final now = DateTime.now();
    final months = [
      for (var i = 1; i <= 6; i++) DateTime(now.year, now.month - i),
    ];
    var employee = staff.first;
    var month = months.first;
    showDialog<void>(
      context: context,
      builder: (dialogContext) => StatefulBuilder(
        builder: (context, setDialogState) => AlertDialog(
          title: const Text('Abrechnung erzeugen'),
          scrollable: true,
          content: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 420),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                SearchSelect<Employee>(
                  label: 'Mitarbeiter:in',
                  value: employee,
                  options: {for (final e in staff) e: e.name},
                  onChanged: (v) =>
                      setDialogState(() => employee = v ?? employee),
                ),
                const SizedBox(height: 10),
                SearchSelect<DateTime>(
                  label: 'Monat',
                  value: month,
                  options: {for (final m in months) m: monthDe(m)},
                  onChanged: (v) => setDialogState(() => month = v ?? month),
                ),
              ],
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(dialogContext),
              child: const Text('Abbrechen'),
            ),
            FilledButton(
              onPressed: () async {
                final ok = await runApiAction(
                  context,
                  () => _state.generateStatement(employee, month),
                );
                if (ok && dialogContext.mounted) Navigator.pop(dialogContext);
              },
              child: const Text('Erzeugen'),
            ),
          ],
        ),
      ),
    );
  }
}

const _correctWidth = 104.0;

String _sourceLabel(Trip trip) => switch (trip.source) {
  'routing' => 'Routing',
  'manual' => 'Manuell',
  _ => 'Schätzung',
};

void _correct(BuildContext context, Trip trip, AppState state) =>
    showDialog<void>(
      context: context,
      builder: (_) => TripCorrectionDialog(trip: trip, state: state),
    );

class _TripRow extends StatelessWidget {
  const _TripRow({required this.trip, required this.state});
  final Trip trip;
  final AppState state;

  @override
  Widget build(BuildContext context) {
    final sourceColor = trip.source == 'routing'
        ? context.colors.teal
        : trip.status == 'incomplete'
        ? context.colors.rose
        : context.colors.amber;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: context.colors.border)),
      ),
      child: Row(
        children: [
          Expanded(
            flex: 2,
            child: Text(
              trip.employeeName,
              style: const TextStyle(
                fontSize: 12.5,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
          Cell(
            Text(dateShort(trip.date), style: const TextStyle(fontSize: 12)),
          ),
          Expanded(
            flex: 2,
            child: Text(
              trip.from,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: const TextStyle(fontSize: 12),
            ),
          ),
          Expanded(
            flex: 2,
            child: Text(
              trip.to,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: const TextStyle(fontSize: 12),
            ),
          ),
          Cell(
            Text(
              '${trip.km.toStringAsFixed(1).replaceAll('.', ',')} km',
              style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w600),
            ),
          ),
          Cell(
            Text(
              euro(trip.amountCents),
              style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w700),
            ),
          ),
          Cell(StatusChip(_sourceLabel(trip), sourceColor)),
          Cell(
            StatusChip(
              trip.status == 'complete' ? 'Vollständig' : 'Prüfen',
              trip.status == 'complete'
                  ? context.colors.green
                  : context.colors.rose,
            ),
          ),
          if (state.can('fahrten.korrigieren'))
            SizedBox(
              width: _correctWidth,
              child: TextButton(
                onPressed: () => _correct(context, trip, state),
                child: const Text('Korrigieren'),
              ),
            ),
        ],
      ),
    );
  }
}

Color _statusColor(BuildContext context, String status) => switch (status) {
  'approved' => context.colors.green,
  'submitted' => context.colors.amber,
  'rejected' => context.colors.rose,
  _ => context.colors.blue,
};

Color _signatureColor(BuildContext context, String state) => switch (state) {
  'open' => context.colors.amber,
  'signed' => context.colors.green,
  _ => context.colors.muted,
};

String _kmText(double km) => '${km.toStringAsFixed(1).replaceAll('.', ',')} km';

String _countText(List<TravelStatement> rows) => '${rows.length} Abrechnungen';

String _kmTotal(List<TravelStatement> rows) =>
    _kmText(rows.fold<double>(0, (sum, s) => sum + s.km));

String _amountTotal(List<TravelStatement> rows) =>
    euro(rows.fold<int>(0, (sum, s) => sum + s.amountCents));

/// The monthly statements in the shared table: sortable, filterable by
/// employee, status and signature, with a summary row and an export of what
/// the filters leave.
class _StatementTable extends StatelessWidget {
  const _StatementTable({
    super.key,
    required this.statements,
    required this.state,
    this.initialFilters = const {},
  });
  final List<TravelStatement> statements;
  final AppState state;
  final Map<String, String> initialFilters;

  @override
  Widget build(BuildContext context) => NahbarTable<TravelStatement>(
    title: 'Monatsabrechnungen',
    subtitle: 'Freigabe durch Teamleitung oder PDL',
    minTableWidth: 1000,
    rows: statements,
    initialSort: 'period',
    initialAscending: false,
    initialFilters: initialFilters,
    columns: [
      NahbarTableColumn(
        id: 'employee',
        label: 'Name',
        flex: 6,
        emphasis: true,
        summary: _countText,
        compare: (a, b) => a.employeeName.compareTo(b.employeeName),
        filterValue: (s) => s.employeeName,
        cell: (context, s) {
          final names = s.employeeName.split(' ');
          return Row(
            children: [
              Avatar(
                initials: initials(names.first, names.last),
                color: _statusColor(context, s.status),
              ),
              const SizedBox(width: AppSpacing.sm),
              Flexible(child: EllipsisText(s.employeeName)),
            ],
          );
        },
      ),
      NahbarTableColumn(
        id: 'period',
        label: 'Zeitraum',
        flex: 4,
        compare: (a, b) =>
            (a.month ?? DateTime(0)).compareTo(b.month ?? DateTime(0)),
        cell: (context, s) => EllipsisText(s.period),
      ),
      NahbarTableColumn(
        id: 'km',
        label: 'Kilometer',
        flex: 3,
        numeric: true,
        summary: _kmTotal,
        compare: (a, b) => a.km.compareTo(b.km),
        cell: (context, s) => EllipsisText(_kmText(s.km)),
      ),
      NahbarTableColumn(
        id: 'amount',
        label: 'Betrag',
        flex: 3,
        numeric: true,
        summary: _amountTotal,
        compare: (a, b) => a.amountCents.compareTo(b.amountCents),
        cell: (context, s) => EllipsisText(euro(s.amountCents)),
      ),
      NahbarTableColumn(
        id: 'status',
        label: 'Status',
        width: 100,
        compare: (a, b) => a.statusLabel.compareTo(b.statusLabel),
        filterValue: (s) => s.status,
        filterOptions: const {
          'draft': 'Entwurf',
          'submitted': 'Eingereicht',
          'approved': 'Genehmigt',
          'rejected': 'Abgelehnt',
        },
        cell: (context, s) =>
            StatusChip(s.statusLabel, _statusColor(context, s.status)),
      ),
      NahbarTableColumn(
        id: 'signature',
        label: 'Unterschrift',
        width: 132,
        compare: (a, b) => a.signatureLabel.compareTo(b.signatureLabel),
        filterValue: (s) => s.signatureState,
        filterOptions: const {
          'open': 'Unterschrift offen',
          'signed': 'Unterschrieben',
        },
        cell: (context, s) => s.signatureState == 'not_required'
            ? Text('—', style: context.smallText)
            : StatusChip(
                s.signatureLabel,
                _signatureColor(context, s.signatureState),
              ),
      ),
      NahbarTableColumn.actions(
        width: 216,
        cell: (context, s) => _StatementActions(statement: s, state: state),
      ),
    ],
    summary: (rows) => [_countText(rows), _kmTotal(rows), _amountTotal(rows)],
    empty: const EmptyState(
      icon: Icons.receipt_long_outlined,
      title: 'Keine Monatsabrechnungen.',
      message: 'Erzeuge eine Abrechnung oder setze einen Filter zurück.',
    ),
    exportLabel: 'Abrechnungen exportieren',
    export: (rows) => csvDownload('fahrtkostenabrechnungen', [
      CsvTable(
        [
          'Mitarbeiter:in',
          'Zeitraum',
          'Kilometer',
          'Betrag',
          'Status',
          'Unterschrift',
        ],
        [
          for (final s in rows)
            [
              s.employeeName,
              s.period,
              CsvNumber(s.km, 1),
              CsvNumber(s.amountCents / 100, 2),
              s.statusLabel,
              s.signatureLabel,
            ],
        ],
      ),
    ]),
  );
}

class _StatementActions extends StatelessWidget {
  const _StatementActions({required this.statement, required this.state});
  final TravelStatement statement;
  final AppState state;

  @override
  Widget build(BuildContext context) {
    final busy = state.saving(statement.id);
    return Wrap(
      spacing: AppSpacing.sm,
      runSpacing: AppSpacing.xs,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        if (statement.status == 'submitted' &&
            state.can('fahrtkostenabrechnungen.freigeben')) ...[
          AppButton.secondary(
            label: 'Ablehnen',
            onPressed: () => _reject(context),
            size: ButtonSize.small,
            tone: ButtonTone.destructive,
            busy: busy,
          ),
          AppButton.primary(
            label: 'Genehmigen',
            onPressed: () => runApiAction(
              context,
              () => state.approveStatement(statement.id),
            ),
            size: ButtonSize.small,
            busy: busy,
          ),
        ],
        if (statement.status == 'approved')
          for (final format in const ['pdf', 'csv'])
            AppButton.secondary(
              onPressed: () => runApiAction(
                context,
                () => state.download(
                  '/travel-statements/${statement.id}/export.$format',
                ),
              ),
              icon: format == 'pdf'
                  ? Icons.picture_as_pdf_outlined
                  : Icons.table_chart_outlined,
              label: format.toUpperCase(),
              size: ButtonSize.small,
            ),
        if (statement.status == 'draft' || statement.status == 'rejected')
          AppButton.primary(
            label: 'Einreichen',
            onPressed: () => runApiAction(
              context,
              () => state.submitStatement(statement.id),
            ),
            size: ButtonSize.small,
            busy: busy,
          ),
        if (statement.status == 'rejected' && statement.note.isNotEmpty)
          Text('Abgelehnt: ${statement.note}', style: context.smallText),
      ],
    );
  }

  Future<void> _reject(BuildContext context) async {
    final reason = await showDialog<String>(
      context: context,
      builder: (_) => const _RejectDialog(),
    );
    if (reason == null || !context.mounted) return;
    await runApiAction(
      context,
      () => state.rejectStatement(statement.id, reason),
    );
  }
}

class _RejectDialog extends StatefulWidget {
  const _RejectDialog();

  @override
  State<_RejectDialog> createState() => _RejectDialogState();
}

class _RejectDialogState extends State<_RejectDialog> {
  final _reason = TextEditingController();
  String? _error;

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  void _submit() {
    final text = _reason.text.trim();
    if (text.isEmpty) {
      setState(() => _error = 'Bitte einen Grund angeben.');
      return;
    }
    Navigator.pop(context, text);
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('Abrechnung ablehnen'),
      scrollable: true,
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 420),
        child: TextField(
          controller: _reason,
          maxLines: 3,
          decoration: InputDecoration(labelText: 'Grund', errorText: _error),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Abbrechen'),
        ),
        FilledButton(onPressed: _submit, child: const Text('Ablehnen')),
      ],
    );
  }
}

class _MobileTripList extends StatelessWidget {
  const _MobileTripList({required this.trips, required this.state});
  final List<Trip> trips;
  final AppState state;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        for (final t in trips)
          MobileCard(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    Expanded(
                      child: Text(
                        t.employeeName,
                        overflow: TextOverflow.ellipsis,
                        style: const TextStyle(
                          fontSize: 12.5,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                    ),
                    const SizedBox(width: 8),
                    Text(dateShort(t.date), style: context.smallText),
                  ],
                ),
                const SizedBox(height: 6),
                Text(
                  '${t.from} → ${t.to}',
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: const TextStyle(fontSize: 12),
                ),
                const SizedBox(height: 6),
                Wrap(
                  spacing: 8,
                  runSpacing: 6,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    Text(
                      '${t.km.toStringAsFixed(1).replaceAll('.', ',')} km',
                      style: const TextStyle(
                        fontSize: 12,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    Text(
                      euro(t.amountCents),
                      style: const TextStyle(
                        fontSize: 12,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                    StatusChip(
                      _sourceLabel(t),
                      t.source == 'routing'
                          ? context.colors.teal
                          : context.colors.amber,
                    ),
                    if (state.can('fahrten.korrigieren'))
                      AppButton.tertiary(
                        label: 'Korrigieren',
                        onPressed: () => _correct(context, t, state),
                        size: ButtonSize.small,
                      ),
                  ],
                ),
              ],
            ),
          ),
      ],
    );
  }
}
