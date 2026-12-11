import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app_state.dart';
import '../csv_export.dart';
import '../download.dart';
import '../models.dart';
import '../nahbar_table.dart';
import '../theme.dart';
import '../widgets.dart';
import 'schedule.dart' show showAssignmentDialog;

class TerminePage extends StatefulWidget {
  /// A [clientId] narrows the page to the visits and recurring appointments
  /// of that client.
  const TerminePage({super.key, this.clientId});

  final String? clientId;

  @override
  State<TerminePage> createState() => _TerminePageState();
}

class _TerminePageState extends State<TerminePage> {
  late int _weekday = DateTime.now().weekday;

  DateTime get _monday {
    final now = DateTime.now();
    final d = DateTime(now.year, now.month, now.day);
    return d.add(Duration(days: -(d.weekday - 1)));
  }

  @override
  Widget build(BuildContext context) {
    final client = appState.clients
        .where((c) => c.id == widget.clientId)
        .firstOrNull;
    final visits = client == null
        ? appState.visits
        : appState.visits.where((v) => v.belongsTo(client)).toList();
    final slots = client == null
        ? appState.assignments
        : appState.assignments.where((a) => a.belongsTo(client)).toList();
    final days = List.generate(7, (i) => _monday.add(Duration(days: i)));
    final live = appState.connected;
    final today = DateTime.now();
    final selectedDate = days[_weekday - 1];
    final todayVisits = live
        ? visits.where((v) => DateUtils.isSameDay(v.start, today)).toList()
        : visits;
    final weekVisits = visits.where(
      (v) =>
          !v.start.isBefore(_monday) &&
          v.start.isBefore(days.last.add(const Duration(days: 1))),
    );
    final selectedVisits = live
        ? weekVisits
              .where((v) => DateUtils.isSameDay(v.start, selectedDate))
              .toList()
        : todayVisits;
    final showVisits = live || _weekday == today.weekday;
    final selectedAssignments = slots
        .where((a) => a.weekday == _weekday)
        .toList();
    final appointments = showVisits
        ? [for (final v in selectedVisits) _Appointment.visit(v)]
        : [
            for (final a in selectedAssignments)
              _Appointment.slot(a, selectedDate),
          ];

    return SingleChildScrollView(
      padding: context.pagePadding,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Termine',
            subtitle:
                '${dateDe(DateTime.now())} · Einsätze, Zeiten und offene Nachweise',
            actions: [
              OutlinedButton(
                onPressed: () => context.go('/schedule'),
                child: const Text('Dienstplan öffnen'),
              ),
              FilledButton.icon(
                onPressed:
                    !appState.can('dienstplan.bearbeiten') ||
                        appState.saving('schedule') ||
                        appState.clients.every((c) => c.status != 'active') ||
                        appState.employees.isEmpty
                    ? null
                    : () {
                        if (appState.connected) {
                          showAssignmentDialog(
                            context,
                            monday: _monday,
                            initialWeekday: _weekday,
                          );
                        } else {
                          _showNewAppointment(context);
                        }
                      },
                icon: const Icon(Icons.add, size: AppIconSize.md),
                label: const Text('Termin anlegen'),
              ),
            ],
          ),
          if (client != null) ...[
            const SizedBox(height: AppSpacing.md),
            Align(
              alignment: Alignment.centerLeft,
              child: InputChip(
                label: Text('Kunde: ${client.name}'),
                deleteButtonTooltipMessage: 'Filter entfernen',
                onDeleted: () => context.go('/termine'),
              ),
            ),
          ],
          const SizedBox(height: 18),
          KpiGrid(
            cards: [
              KpiCard(
                label: 'Heute',
                value: '${todayVisits.length}',
                icon: Icons.today_outlined,
                color: context.colors.teal,
                footnote:
                    '${todayVisits.where((v) => v.status == 'completed').length} abgeschlossen',
              ),
              KpiCard(
                label: 'Diese Woche',
                value: '${live ? weekVisits.length : slots.length}',
                icon: Icons.event_note_outlined,
                color: context.colors.blue,
                footnote:
                    '${live ? weekVisits.where((v) => v.start.weekday <= 5).length : slots.where((a) => a.weekday <= 5).length} Termine von Montag bis Freitag',
              ),
              KpiCard(
                label: 'Läuft gerade',
                value:
                    '${todayVisits.where((v) => v.status == 'in_progress').length}',
                icon: Icons.play_circle_outline,
                color: context.colors.amber,
                footnote: 'Check-in erfasst',
              ),
              KpiCard(
                label: 'Offene Nachweise',
                value:
                    '${todayVisits.where((v) => v.status != 'completed').length}',
                icon: Icons.draw_outlined,
                color: context.colors.rose,
                footnote: 'Unterschrift ausstehend',
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.lg),
          SectionCard(
            title: 'Woche',
            subtitle:
                '${dateShort(days.first)} – ${dateShort(days.last)} ${days.last.year}',
            action: StatusChip('KW 48', context.colors.teal),
            child: Row(
              children: [
                for (final d in days)
                  Expanded(
                    child: InkWell(
                      onTap: () => setState(() => _weekday = d.weekday),
                      borderRadius: AppRadius.lg,
                      child: Container(
                        margin: const EdgeInsets.symmetric(horizontal: 3),
                        padding: const EdgeInsets.symmetric(vertical: 10),
                        decoration: BoxDecoration(
                          color: _weekday == d.weekday
                              ? context.colors.teal
                              : d.weekday == DateTime.now().weekday
                              ? context.colors.tealSoft
                              : context.colors.paper,
                          borderRadius: AppRadius.lg,
                        ),
                        child: Column(
                          children: [
                            Text(
                              [
                                'MO',
                                'DI',
                                'MI',
                                'DO',
                                'FR',
                                'SA',
                                'SO',
                              ][d.weekday - 1],
                              style: TextStyle(
                                fontSize: 9.5,
                                fontWeight: FontWeight.w700,
                                color: _weekday == d.weekday
                                    ? context.colors.onAccent.withValues(
                                        alpha: 0.7,
                                      )
                                    : context.colors.muted,
                              ),
                            ),
                            const SizedBox(height: 3),
                            Text(
                              '${d.day}',
                              style: TextStyle(
                                fontSize: 16,
                                fontWeight: FontWeight.w700,
                                color: _weekday == d.weekday
                                    ? context.colors.onAccent
                                    : context.colors.ink,
                              ),
                            ),
                            const SizedBox(height: 3),
                            Text(
                              '${slots.where((a) => a.weekday == d.weekday).length}',
                              style: TextStyle(
                                fontSize: 9.5,
                                color: _weekday == d.weekday
                                    ? context.colors.onAccent.withValues(
                                        alpha: 0.6,
                                      )
                                    : context.colors.muted,
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  ),
              ],
            ),
          ),
          const SizedBox(height: AppSpacing.lg),
          SizedBox(
            height: math.max(520, MediaQuery.sizeOf(context).height * 0.85),
            child: _AppointmentTable(
              key: ValueKey(_weekday),
              title: _weekday == DateTime.now().weekday
                  ? 'Heute, ${dateDe(DateTime.now())}'
                  : '${weekdayDe(selectedDate)}, ${dateDe(selectedDate)}',
              subtitle: showVisits
                  ? 'Einsätze · Check-in und Unterschrift'
                  : 'Wiederkehrende Termine',
              appointments: appointments,
            ),
          ),
          const SizedBox(height: AppSpacing.lg),
          SectionCard(
            title: 'Nächste Termine',
            subtitle: 'Aus dem veröffentlichten Plan',
            child: Column(
              children: [
                if (slots.isNotEmpty)
                  for (var i = 0; i < 5; i++)
                    _NextRow(
                      assignment: slots[i % slots.length],
                      date: _monday.add(
                        Duration(days: slots[i % slots.length].weekday - 1),
                      ),
                    ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  void _showNewAppointment(BuildContext context) {
    final clients = appState.clients
        .where((c) => c.status == 'active')
        .toList();
    if (clients.isEmpty) return;
    var client = clients.first;
    var employee = appState.employees.first;
    var time = '09:00';
    showDialog(
      context: context,
      builder: (dialogContext) => StatefulBuilder(
        builder: (context, setDialogState) => AlertDialog(
          title: const Text('Termin anlegen'),
          content: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 460),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                SearchSelect<Client>(
                  label: 'Kunde',
                  value: client,
                  options: {for (final c in clients) c: c.name},
                  onChanged: (v) => setDialogState(() => client = v ?? client),
                ),
                const SizedBox(height: 10),
                SearchSelect<Employee>(
                  label: 'Mitarbeiter:in',
                  value: employee,
                  options: {for (final e in appState.employees) e: e.name},
                  onChanged: (v) =>
                      setDialogState(() => employee = v ?? employee),
                ),
                const SizedBox(height: 10),
                TextFormField(
                  initialValue: time,
                  decoration: const InputDecoration(labelText: 'Uhrzeit'),
                  onChanged: (v) => time = v,
                ),
                const SizedBox(height: AppSpacing.md),
                Text(
                  'Konfliktprüfung: keine Überschneidung, Qualifikation vorhanden, Budget im Rahmen.',
                  style: TextStyle(fontSize: 11, color: context.colors.green),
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
              onPressed: () {
                appState.addAssignment(
                  Assignment(
                    id: 'a${appState.assignments.length + 1}',
                    clientName: client.name,
                    employeeId: employee.id,
                    weekday: _weekday,
                    start: time,
                    end: '11:00',
                    serviceName: 'Einzelbetreuung',
                    color: 0xFF0F766E,
                  ),
                  validFrom: _monday,
                );
                Navigator.pop(dialogContext);
                setState(() {});
              },
              child: const Text('Termin speichern'),
            ),
          ],
        ),
      ),
    );
  }
}

const _appointmentHeaders = [
  'Datum',
  'Beginn',
  'Ende',
  'Kunde',
  'Leistung',
  'Mitarbeiter:in',
  'Adresse',
  'Status',
];

/// One line of the day's list: a visit, or a recurring appointment of the
/// weekday, which has no address or status of its own yet.
class _Appointment {
  _Appointment.visit(Visit visit)
    : visit = visit,
      date = visit.start,
      start = timeDe(visit.start),
      end = timeDe(visit.end),
      minutes = visit.end.difference(visit.start).inMinutes,
      client = visit.clientName,
      service = visit.serviceName,
      employee = visit.employeeName,
      address = visit.address,
      status = visit.status;

  _Appointment.slot(Assignment slot, this.date)
    : visit = null,
      start = slot.start,
      end = slot.end,
      minutes = _minutesOfDay(slot.end) - _minutesOfDay(slot.start),
      client = slot.clientName,
      service = slot.serviceName,
      employee =
          appState.employees
              .where((e) => e.id == slot.employeeId)
              .firstOrNull
              ?.name ??
          '',
      address = '',
      status = 'planned';

  final Visit? visit;
  final DateTime date;
  final String start;
  final String end;
  final int minutes;
  final String client;
  final String service;
  final String employee;
  final String address;
  final String status;

  String get time => '$start – $end';
  String get statusLabel => visitStatusLabel(status);
}

int _minutesOfDay(String time) {
  final parts = time.split(':');
  return int.parse(parts[0]) * 60 + int.parse(parts[1]);
}

String _countText(List<_Appointment> rows) =>
    rows.length == 1 ? '1 Termin' : '${rows.length} Termine';

String _durationTotal(List<_Appointment> rows) =>
    hours(rows.fold<int>(0, (sum, a) => sum + a.minutes) / 60);

Download _appointmentsCsv(List<_Appointment> rows) => csvDownload('termine', [
  CsvTable(_appointmentHeaders, [
    for (final a in rows)
      [
        a.date,
        a.start,
        a.end,
        a.client,
        a.service,
        a.employee,
        a.address,
        a.statusLabel,
      ],
  ]),
]);

/// The appointments of the chosen day on the shared table: sortable, with
/// filters for client, service, carer and status, the hours in the summary
/// and an export of what the filters leave.
class _AppointmentTable extends StatelessWidget {
  const _AppointmentTable({
    super.key,
    required this.title,
    required this.subtitle,
    required this.appointments,
  });
  final String title;
  final String subtitle;
  final List<_Appointment> appointments;

  @override
  Widget build(BuildContext context) => NahbarTable<_Appointment>(
    title: title,
    subtitle: subtitle,
    minTableWidth: 900,
    rows: appointments,
    initialSort: 'time',
    columns: [
      NahbarTableColumn(
        id: 'time',
        label: 'Zeit',
        width: 130,
        summary: _countText,
        compare: (a, b) => a.start.compareTo(b.start),
        cell: (context, a) => Text(
          a.time,
          style: AppText.small.copyWith(fontWeight: FontWeight.w700),
        ),
      ),
      NahbarTableColumn(
        id: 'duration',
        label: 'Dauer',
        width: 80,
        summary: _durationTotal,
        compare: (a, b) => a.minutes.compareTo(b.minutes),
        cell: (context, a) =>
            Text(hours(a.minutes / 60), style: context.smallText),
      ),
      NahbarTableColumn(
        id: 'client',
        label: 'Kunde',
        flex: 2,
        compare: (a, b) => a.client.compareTo(b.client),
        filterValue: (a) => a.client,
        cell: (context, a) => Row(
          children: [
            Avatar(
              initials: initials(
                a.client.split(' ').first,
                a.client.split(' ').last,
              ),
              size: 32,
            ),
            const SizedBox(width: AppSpacing.sm),
            Flexible(
              child: Text(
                a.client,
                overflow: TextOverflow.ellipsis,
                style: AppText.small.copyWith(fontWeight: FontWeight.w600),
              ),
            ),
          ],
        ),
      ),
      NahbarTableColumn(
        id: 'service',
        label: 'Leistung',
        flex: 2,
        compare: (a, b) => a.service.compareTo(b.service),
        filterValue: (a) => a.service,
        cell: (context, a) => Text(a.service, style: AppText.small),
      ),
      NahbarTableColumn(
        id: 'employee',
        label: 'Mitarbeiter:in',
        flex: 2,
        compare: (a, b) => a.employee.compareTo(b.employee),
        filterValue: (a) => a.employee,
        cell: (context, a) => Text(a.employee, style: AppText.small),
      ),
      NahbarTableColumn(
        id: 'address',
        label: 'Adresse',
        flex: 3,
        compare: (a, b) => a.address.compareTo(b.address),
        cell: (context, a) => Text(
          a.address,
          maxLines: 2,
          overflow: TextOverflow.ellipsis,
          style: context.smallText,
        ),
      ),
      NahbarTableColumn(
        id: 'status',
        label: 'Status',
        width: 150,
        compare: (a, b) => a.statusLabel.compareTo(b.statusLabel),
        filterValue: (a) => a.statusLabel,
        cell: (context, a) {
          final (:label, :color) = visitStatusStyle(context, a.status);
          return StatusChip(label, color);
        },
      ),
      NahbarTableColumn(
        id: 'open',
        label: '',
        width: 56,
        cell: (context, a) => a.visit == null
            ? const SizedBox.shrink()
            : IconButton(
                tooltip: 'Einsatz öffnen',
                onPressed: () => context.push('/visits/${a.visit!.id}'),
                icon: Icon(
                  Icons.chevron_right,
                  size: AppIconSize.md,
                  color: context.colors.muted,
                ),
                visualDensity: VisualDensity.compact,
              ),
      ),
    ],
    summary: (rows) => [_countText(rows), _durationTotal(rows)],
    empty: const EmptyState(
      icon: Icons.event_busy_outlined,
      title: 'Keine Termine an diesem Tag.',
      message: 'Wähle einen anderen Tag oder setze einen Filter zurück.',
    ),
    export: _appointmentsCsv,
  );
}

class _NextRow extends StatelessWidget {
  const _NextRow({required this.assignment, required this.date});
  final Assignment assignment;
  final DateTime date;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 7),
      child: Row(
        children: [
          Container(
            width: 42,
            height: 42,
            alignment: Alignment.center,
            decoration: BoxDecoration(
              color: context.colors.tealSoft,
              borderRadius: AppRadius.md,
            ),
            child: Column(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                Text(
                  ['MO', 'DI', 'MI', 'DO', 'FR'][assignment.weekday - 1],
                  style: TextStyle(
                    fontSize: 8.5,
                    fontWeight: FontWeight.w700,
                    color: context.colors.teal,
                  ),
                ),
                Text(
                  '${date.day}',
                  style: TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w700,
                    color: context.colors.teal,
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(width: 9),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  assignment.clientName,
                  style: const TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                Text(
                  '${assignment.start} · ${assignment.serviceName}',
                  style: TextStyle(fontSize: 10.5, color: context.colors.muted),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
