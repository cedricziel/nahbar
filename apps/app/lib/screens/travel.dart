import 'package:flutter/material.dart';

import '../api_mapping.dart';
import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import 'trip_correction.dart';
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

  void _step(int months) =>
      setState(() => _month = DateTime(_month.year, _month.month + months));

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

    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Fahrtkosten',
            subtitle:
                '${monthDe(_month)} · Kilometerpauschale $_rate · nur interne Erstattung',
            actions: [
              IconButton.outlined(
                tooltip: 'Vorheriger Monat',
                onPressed: () => _step(-1),
                icon: const Icon(Icons.chevron_left),
              ),
              IconButton.outlined(
                tooltip: 'Nächster Monat',
                onPressed: () => _step(1),
                icon: const Icon(Icons.chevron_right),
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
          Wrap(
            spacing: 14,
            runSpacing: 14,
            children: [
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Gefahrene Kilometer',
                  value:
                      '${totalKm.toStringAsFixed(1).replaceAll('.', ',')} km',
                  icon: Icons.route_outlined,
                  color: NahbarColors.teal,
                  footnote: '${trips.length} Fahrten im Monat',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Erstattungsbetrag',
                  value: euro(totalCents),
                  icon: Icons.euro_outlined,
                  color: NahbarColors.green,
                  footnote: '$_rate je Kilometer',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Offene Freigaben',
                  value: '$openStatements',
                  icon: Icons.pending_actions_outlined,
                  color: NahbarColors.amber,
                  footnote: 'Monatsabrechnungen',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Ø je Fahrt',
                  value: trips.isEmpty
                      ? '—'
                      : '${(totalKm / trips.length).toStringAsFixed(1).replaceAll('.', ',')} km',
                  icon: Icons.straighten_outlined,
                  color: NahbarColors.violet,
                ),
              ),
            ],
          ),
          const SizedBox(height: 14),
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
            decoration: BoxDecoration(
              color: NahbarColors.tealSoft,
              borderRadius: BorderRadius.circular(12),
              border: Border.all(
                color: NahbarColors.teal.withValues(alpha: 0.2),
              ),
            ),
            child: const Row(
              children: [
                Icon(Icons.lock_outline, size: 18, color: NahbarColors.teal),
                SizedBox(width: 10),
                Expanded(
                  child: Text(
                    'Geotagging nur bei Check-in und Check-out. Rohkoordinaten werden 90 Tage nach Freigabe gelöscht; Fahrtkosten erscheinen nicht auf Kundenrechnungen.',
                    style: TextStyle(
                      fontSize: 12,
                      color: Color(0xFF0B4F49),
                      height: 1.4,
                    ),
                  ),
                ),
                StatusChip('DSGVO', NahbarColors.teal),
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
                const StatusChip('Routing', NahbarColors.teal),
                const SizedBox(width: 6),
                const StatusChip('Schätzung', NahbarColors.amber),
                const SizedBox(width: 6),
                const StatusChip('Unvollständig', NahbarColors.rose),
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
                    color: NahbarColors.paper,
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: Row(
                    children: [
                      const Cell(
                        Text('MITARBEITER', style: AppText.label),
                        flex: 2,
                      ),
                      const Cell(Text('DATUM', style: AppText.label)),
                      const Cell(Text('VON', style: AppText.label), flex: 2),
                      const Cell(Text('NACH', style: AppText.label), flex: 2),
                      const Cell(Text('KM', style: AppText.label)),
                      const Cell(Text('BETRAG', style: AppText.label)),
                      const Cell(Text('QUELLE', style: AppText.label)),
                      const Cell(Text('STATUS', style: AppText.label)),
                      if (_state.can('fahrten.korrigieren'))
                        const SizedBox(width: _correctWidth),
                    ],
                  ),
                ),
                for (final t in trips) _TripRow(trip: t, state: _state),
                if (trips.isEmpty)
                  const Padding(
                    padding: EdgeInsets.all(20),
                    child: Text(
                      'Keine Fahrten in diesem Monat.',
                      style: AppText.small,
                    ),
                  ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          SectionCard(
            title: 'Monatsabrechnungen',
            subtitle: 'Freigabe durch Teamleitung oder PDL',
            child: Column(
              children: [
                for (final s in _state.statements)
                  _StatementRow(statement: s, state: _state),
                if (_state.statements.isEmpty)
                  const Text(
                    'Noch keine Monatsabrechnungen.',
                    style: AppText.small,
                  ),
              ],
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
                DropdownButtonFormField<DateTime>(
                  isExpanded: true,
                  initialValue: month,
                  decoration: const InputDecoration(labelText: 'Monat'),
                  items: [
                    for (final m in months)
                      DropdownMenuItem(
                        value: m,
                        child: Text(
                          monthDe(m),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                  ],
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
        ? NahbarColors.teal
        : trip.status == 'incomplete'
        ? NahbarColors.rose
        : NahbarColors.amber;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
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
                  ? NahbarColors.green
                  : NahbarColors.rose,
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

class _StatementRow extends StatelessWidget {
  const _StatementRow({required this.statement, required this.state});
  final TravelStatement statement;
  final AppState state;

  @override
  Widget build(BuildContext context) {
    final color = switch (statement.status) {
      'approved' => NahbarColors.green,
      'submitted' => NahbarColors.amber,
      'rejected' => NahbarColors.rose,
      _ => NahbarColors.blue,
    };
    final busy = state.saving(statement.id);
    final names = statement.employeeName.split(' ');
    return Container(
      padding: const EdgeInsets.symmetric(vertical: 12),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Avatar(initials: initials(names.first, names.last), color: color),
              const SizedBox(width: 10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      statement.employeeName,
                      style: const TextStyle(
                        fontSize: 13,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    Text(
                      '${statement.period} · ${statement.km.toStringAsFixed(1).replaceAll('.', ',')} km',
                      style: AppText.small,
                    ),
                  ],
                ),
              ),
              Text(
                euro(statement.amountCents),
                style: const TextStyle(
                  fontSize: 14,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ],
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 8,
            runSpacing: 6,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              StatusChip(statement.statusLabel, color),
              if (statement.status == 'submitted' &&
                  state.can('fahrtkostenabrechnungen.freigeben')) ...[
                OutlinedButton(
                  onPressed: busy ? null : () => _reject(context),
                  child: const Text('Ablehnen'),
                ),
                FilledButton(
                  onPressed: busy
                      ? null
                      : () => runApiAction(
                          context,
                          () => state.approveStatement(statement.id),
                        ),
                  child: const Text('Genehmigen'),
                ),
              ],
              if (statement.status == 'approved')
                for (final format in const ['pdf', 'csv'])
                  OutlinedButton.icon(
                    onPressed: () => runApiAction(
                      context,
                      () => state.download(
                        '/travel-statements/${statement.id}/export.$format',
                      ),
                    ),
                    icon: Icon(
                      format == 'pdf'
                          ? Icons.picture_as_pdf_outlined
                          : Icons.table_chart_outlined,
                      size: 16,
                    ),
                    label: Text(format.toUpperCase()),
                  ),
              if (statement.status == 'draft' || statement.status == 'rejected')
                FilledButton(
                  onPressed: busy
                      ? null
                      : () => runApiAction(
                          context,
                          () => state.submitStatement(statement.id),
                        ),
                  child: const Text('Einreichen'),
                ),
            ],
          ),
          if (statement.status == 'rejected' && statement.note.isNotEmpty) ...[
            const SizedBox(height: 6),
            Text('Abgelehnt: ${statement.note}', style: AppText.small),
          ],
        ],
      ),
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
                    Text(dateShort(t.date), style: AppText.small),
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
                          ? NahbarColors.teal
                          : NahbarColors.amber,
                    ),
                    if (state.can('fahrten.korrigieren'))
                      TextButton(
                        onPressed: () => _correct(context, t, state),
                        child: const Text('Korrigieren'),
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
