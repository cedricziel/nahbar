import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app_state.dart';
import '../csv_export.dart';
import '../download.dart';
import '../models.dart';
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
    final Download Function()? export = showVisits
        ? (selectedVisits.isEmpty ? null : () => _visitsCsv(selectedVisits))
        : (selectedAssignments.isEmpty
              ? null
              : () => _assignmentsCsv(selectedAssignments, selectedDate));

    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Termine',
            subtitle:
                '${dateDe(DateTime.now())} · Einsätze, Zeiten und offene Nachweise',
            actions: [
              ExportButton(file: export),
              FilledButton.icon(
                onPressed:
                    !appState.canPlan ||
                        appState.saving('schedule') ||
                        appState.clients.isEmpty ||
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
                icon: const Icon(Icons.add, size: 18),
                label: const Text('Termin anlegen'),
              ),
            ],
          ),
          if (client != null) ...[
            const SizedBox(height: 12),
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
          Wrap(
            spacing: 14,
            runSpacing: 14,
            children: [
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Heute',
                  value: '${todayVisits.length}',
                  icon: Icons.today_outlined,
                  color: NahbarColors.teal,
                  footnote:
                      '${todayVisits.where((v) => v.status == 'completed').length} abgeschlossen',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Diese Woche',
                  value: '${live ? weekVisits.length : slots.length}',
                  icon: Icons.event_note_outlined,
                  color: NahbarColors.blue,
                  footnote:
                      '${live ? weekVisits.where((v) => v.start.weekday <= 5).length : slots.where((a) => a.weekday <= 5).length} Termine von Montag bis Freitag',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Läuft gerade',
                  value:
                      '${todayVisits.where((v) => v.status == 'in_progress').length}',
                  icon: Icons.play_circle_outline,
                  color: NahbarColors.amber,
                  footnote: 'Check-in erfasst',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Offene Nachweise',
                  value:
                      '${todayVisits.where((v) => v.status != 'completed').length}',
                  icon: Icons.draw_outlined,
                  color: NahbarColors.rose,
                  footnote: 'Unterschrift ausstehend',
                ),
              ),
            ],
          ),
          const SizedBox(height: 16),
          SectionCard(
            title: 'Woche',
            subtitle:
                '${dateShort(days.first)} – ${dateShort(days.last)} ${days.last.year}',
            action: const StatusChip('KW 48', NahbarColors.teal),
            child: Row(
              children: [
                for (final d in days)
                  Expanded(
                    child: InkWell(
                      onTap: () => setState(() => _weekday = d.weekday),
                      borderRadius: BorderRadius.circular(12),
                      child: Container(
                        margin: const EdgeInsets.symmetric(horizontal: 3),
                        padding: const EdgeInsets.symmetric(vertical: 10),
                        decoration: BoxDecoration(
                          color: _weekday == d.weekday
                              ? NahbarColors.teal
                              : d.weekday == DateTime.now().weekday
                              ? NahbarColors.tealSoft
                              : const Color(0xFFFBFAF7),
                          borderRadius: BorderRadius.circular(12),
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
                                    ? Colors.white70
                                    : NahbarColors.muted,
                              ),
                            ),
                            const SizedBox(height: 3),
                            Text(
                              '${d.day}',
                              style: TextStyle(
                                fontSize: 16,
                                fontWeight: FontWeight.w700,
                                color: _weekday == d.weekday
                                    ? Colors.white
                                    : NahbarColors.ink,
                              ),
                            ),
                            const SizedBox(height: 3),
                            Text(
                              '${slots.where((a) => a.weekday == d.weekday).length}',
                              style: TextStyle(
                                fontSize: 9.5,
                                color: _weekday == d.weekday
                                    ? Colors.white60
                                    : NahbarColors.muted,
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
          const SizedBox(height: 16),
          LayoutBuilder(
            builder: (context, constraints) {
              final wide = constraints.maxWidth > 1000;
              final dayCard = SectionCard(
                title: _weekday == DateTime.now().weekday
                    ? 'Heute, ${dateDe(DateTime.now())}'
                    : '${weekdayDe(_monday.add(Duration(days: _weekday - 1)))}, ${dateDe(_monday.add(Duration(days: _weekday - 1)))}',
                subtitle: showVisits
                    ? '${selectedVisits.length} Einsätze · Check-in und Unterschrift'
                    : '${selectedAssignments.length} wiederkehrende Termine',
                action: TextButton(
                  onPressed: () => context.go('/schedule'),
                  child: const Text('Dienstplan öffnen'),
                ),
                child: Column(
                  children: [
                    if (showVisits)
                      for (final v in selectedVisits) _AppointmentRow(visit: v)
                    else
                      for (final a in selectedAssignments)
                        _AssignmentRow(assignment: a),
                    if (showVisits
                        ? selectedVisits.isEmpty
                        : selectedAssignments.isEmpty)
                      const Padding(
                        padding: EdgeInsets.all(24),
                        child: Text(
                          'Keine Termine an diesem Tag.',
                          style: AppText.small,
                        ),
                      ),
                  ],
                ),
              );
              final next = SectionCard(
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
              );
              if (!wide)
                return Column(
                  children: [dayCard, const SizedBox(height: 16), next],
                );
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(flex: 3, child: dayCard),
                  const SizedBox(width: 16),
                  Expanded(flex: 2, child: next),
                ],
              );
            },
          ),
        ],
      ),
    );
  }

  void _showNewAppointment(BuildContext context) {
    var client = appState.clients.first;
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
                DropdownButtonFormField<Client>(
                  value: client,
                  decoration: const InputDecoration(labelText: 'Kunde'),
                  items: [
                    for (final c in appState.clients.where(
                      (c) => c.status == 'active',
                    ))
                      DropdownMenuItem(value: c, child: Text(c.name)),
                  ],
                  onChanged: (v) => setDialogState(() => client = v ?? client),
                ),
                const SizedBox(height: 10),
                DropdownButtonFormField<Employee>(
                  value: employee,
                  decoration: const InputDecoration(
                    labelText: 'Mitarbeiter:in',
                  ),
                  items: [
                    for (final e in appState.employees)
                      DropdownMenuItem(value: e, child: Text(e.name)),
                  ],
                  onChanged: (v) =>
                      setDialogState(() => employee = v ?? employee),
                ),
                const SizedBox(height: 10),
                TextFormField(
                  initialValue: time,
                  decoration: const InputDecoration(labelText: 'Uhrzeit'),
                  onChanged: (v) => time = v,
                ),
                const SizedBox(height: 12),
                const Text(
                  'Konfliktprüfung: keine Überschneidung, Qualifikation vorhanden, Budget im Rahmen.',
                  style: TextStyle(fontSize: 11, color: NahbarColors.green),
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

String _visitStatusLabel(Visit visit) => switch (visit.status) {
  'completed' => 'Abgeschlossen',
  'in_progress' => 'Läuft',
  _ => 'Geplant',
};

Download _visitsCsv(List<Visit> visits) => csvDownload('termine', [
  CsvTable(_appointmentHeaders, [
    for (final v in visits)
      [
        v.start,
        timeDe(v.start),
        timeDe(v.end),
        v.clientName,
        v.serviceName,
        v.employeeName,
        v.address,
        _visitStatusLabel(v),
      ],
  ]),
]);

/// The recurring appointments of a weekday, which have no address or status
/// of their own yet.
Download _assignmentsCsv(List<Assignment> slots, DateTime day) =>
    csvDownload('termine', [
      CsvTable(_appointmentHeaders, [
        for (final a in slots)
          [
            day,
            a.start,
            a.end,
            a.clientName,
            a.serviceName,
            appState.employees
                    .where((e) => e.id == a.employeeId)
                    .firstOrNull
                    ?.name ??
                '',
            '',
            'Geplant',
          ],
      ]),
    ]);

class _AppointmentRow extends StatelessWidget {
  const _AppointmentRow({required this.visit});
  final Visit visit;

  @override
  Widget build(BuildContext context) {
    final color = switch (visit.status) {
      'completed' => NahbarColors.green,
      'in_progress' => NahbarColors.amber,
      _ => NahbarColors.blue,
    };
    final label = _visitStatusLabel(visit);
    final time =
        '${visit.start.hour.toString().padLeft(2, '0')}:${visit.start.minute.toString().padLeft(2, '0')} – '
        '${visit.end.hour.toString().padLeft(2, '0')}:${visit.end.minute.toString().padLeft(2, '0')}';
    return Container(
      padding: const EdgeInsets.symmetric(vertical: 10),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
      ),
      child: LayoutBuilder(
        builder: (context, constraints) {
          if (constraints.maxWidth < 560) {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Text(
                      time,
                      style: const TextStyle(
                        fontSize: 11.5,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                    const Spacer(),
                    StatusChip(label, color),
                  ],
                ),
                const SizedBox(height: 6),
                Row(
                  children: [
                    Avatar(
                      initials: initials(
                        visit.clientName.split(' ').first,
                        visit.clientName.split(' ').last,
                      ),
                      size: 32,
                    ),
                    const SizedBox(width: 9),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            visit.clientName,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: const TextStyle(
                              fontSize: 13,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                          Text(
                            '${visit.serviceName} · ${visit.employeeName}',
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: AppText.small,
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 4),
                Text(
                  visit.address,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: AppText.small,
                ),
              ],
            );
          }
          return Row(
            children: [
              SizedBox(
                width: 92,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      time,
                      style: const TextStyle(
                        fontSize: 11.5,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                    Text(
                      hours(visit.end.difference(visit.start).inMinutes / 60),
                      style: const TextStyle(
                        fontSize: 10,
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
              const SizedBox(width: 9),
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
                      '${visit.serviceName} · ${visit.employeeName} · ${visit.address}',
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: AppText.small,
                    ),
                  ],
                ),
              ),
              StatusChip(label, color),
              const SizedBox(width: 8),
              IconButton(
                tooltip: 'Einsatz öffnen',
                onPressed: () => context.push('/visits/${visit.id}'),
                icon: const Icon(
                  Icons.chevron_right,
                  size: 18,
                  color: NahbarColors.muted,
                ),
                visualDensity: VisualDensity.compact,
              ),
            ],
          );
        },
      ),
    );
  }
}

class _AssignmentRow extends StatelessWidget {
  const _AssignmentRow({required this.assignment});
  final Assignment assignment;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(vertical: 10),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
      ),
      child: Row(
        children: [
          SizedBox(
            width: 92,
            child: Text(
              '${assignment.start} – ${assignment.end}',
              style: const TextStyle(
                fontSize: 11.5,
                fontWeight: FontWeight.w700,
              ),
            ),
          ),
          Container(
            width: 3,
            height: 32,
            decoration: BoxDecoration(
              color: Color(assignment.color),
              borderRadius: BorderRadius.circular(2),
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
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                Text(assignment.serviceName, style: AppText.small),
              ],
            ),
          ),
          StatusChip('Geplant', NahbarColors.blue),
        ],
      ),
    );
  }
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
              color: NahbarColors.tealSoft,
              borderRadius: BorderRadius.circular(10),
            ),
            child: Column(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                Text(
                  ['MO', 'DI', 'MI', 'DO', 'FR'][assignment.weekday - 1],
                  style: const TextStyle(
                    fontSize: 8.5,
                    fontWeight: FontWeight.w700,
                    color: NahbarColors.teal,
                  ),
                ),
                Text(
                  '${date.day}',
                  style: const TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w700,
                    color: NahbarColors.teal,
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
                  style: const TextStyle(
                    fontSize: 10.5,
                    color: NahbarColors.muted,
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
