import 'package:flutter/material.dart';

import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

class VacationPage extends StatelessWidget {
  const VacationPage({super.key});

  @override
  Widget build(BuildContext context) {
    final pending = appState.absences
        .where((a) => a.status == 'requested')
        .toList();
    final approved = appState.absences
        .where((a) => a.status == 'approved')
        .toList();
    final today = DateUtils.dateOnly(DateTime.now());
    final upcoming = approved.where((a) => !a.end.isBefore(today)).toList()
      ..sort((a, b) => a.start.compareTo(b.start));

    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Urlaub & Abwesenheit',
            subtitle:
                '${pending.length} offene Anträge · ${approved.length} genehmigte Abwesenheiten',
            actions: [
              OutlinedButton.icon(
                onPressed: () {},
                icon: const Icon(Icons.event_note_outlined, size: 16),
                label: const Text('Kalender'),
              ),
              FilledButton.icon(
                onPressed: () => showAbsenceDialog(context),
                icon: const Icon(Icons.add, size: 18),
                label: const Text('Abwesenheit erfassen'),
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
                  label: 'Offene Anträge',
                  value: '${pending.length}',
                  icon: Icons.pending_actions_outlined,
                  color: NahbarColors.amber,
                  footnote: 'Warten auf Freigabe',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Genehmigt',
                  value: '${approved.length}',
                  icon: Icons.check_circle_outline,
                  color: NahbarColors.green,
                  footnote: 'Im laufenden Monat',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Krankmeldungen',
                  value:
                      '${appState.absences.where((a) => a.type == 'sick').length}',
                  icon: Icons.sick_outlined,
                  color: NahbarColors.rose,
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Ø Resturlaub',
                  value:
                      '${(appState.employees.fold<double>(0, (s, e) => s + e.vacationRemaining) / (appState.employees.isEmpty ? 1 : appState.employees.length)).toStringAsFixed(0)} Tage',
                  icon: Icons.beach_access_outlined,
                  color: NahbarColors.teal,
                ),
              ),
            ],
          ),
          const SizedBox(height: 16),
          LayoutBuilder(
            builder: (context, constraints) {
              final wide = constraints.maxWidth > 1000;
              final requests = SectionCard(
                title: 'Offene Anträge',
                table: true,
                tableMinWidth: 800,
                mobileChild: _MobileAbsenceList(absences: pending),
                subtitle: 'Nach Eingang sortiert',
                action: const StatusChip('Zu prüfen', NahbarColors.amber),
                child: Column(
                  children: [
                    for (final a in pending) _RequestRow(absence: a),
                    if (pending.isEmpty)
                      const Padding(
                        padding: EdgeInsets.all(20),
                        child: Text(
                          'Keine offenen Anträge.',
                          style: AppText.small,
                        ),
                      ),
                  ],
                ),
              );
              final calendar = SectionCard(
                title: 'Abwesenheitskalender',
                subtitle: monthDe(DateTime.now()),
                action: Row(
                  children: [
                    IconButton(
                      onPressed: () {},
                      icon: const Icon(Icons.chevron_left, size: 18),
                    ),
                    IconButton(
                      onPressed: () {},
                      icon: const Icon(Icons.chevron_right, size: 18),
                    ),
                  ],
                ),
                child: _MonthCalendar(absences: appState.absences),
              );
              if (!wide)
                return Column(
                  children: [requests, const SizedBox(height: 16), calendar],
                );
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(flex: 3, child: requests),
                  const SizedBox(width: 16),
                  Expanded(flex: 2, child: calendar),
                ],
              );
            },
          ),
          const SizedBox(height: 16),
          SectionCard(
            title: 'Laufende & kommende Abwesenheiten',
            table: true,
            tableMinWidth: 800,
            mobileChild: _MobileAbsenceList(absences: upcoming),
            subtitle: 'Genehmigt – Storno stellt den Urlaubssaldo wieder her',
            child: Column(
              children: [
                for (final a in upcoming) _RequestRow(absence: a),
                if (upcoming.isEmpty)
                  const Padding(
                    padding: EdgeInsets.all(20),
                    child: Text(
                      'Keine genehmigten Abwesenheiten.',
                      style: AppText.small,
                    ),
                  ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          SectionCard(
            title: 'Urlaubssalden',
            table: true,
            tableMinWidth: 720,
            mobileChild: _MobileBalanceList(employees: appState.employees),
            subtitle: 'Anspruch, Übertrag und Verbrauch',
            child: Column(
              children: [
                for (final e in appState.employees) _BalanceRow(employee: e),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _RequestRow extends StatelessWidget {
  const _RequestRow({required this.absence});
  final Absence absence;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(vertical: 12),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
      ),
      child: Row(
        children: [
          Avatar(
            initials: initials(
              absence.employeeName.split(' ').first,
              absence.employeeName.split(' ').last,
            ),
            color: absence.type == 'sick'
                ? NahbarColors.rose
                : NahbarColors.amber,
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  absence.employeeName,
                  style: const TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                Text(
                  '${absence.typeLabel} · ${dateDe(absence.start)} – ${dateDe(absence.end)} · ${absence.days.toStringAsFixed(0)} Tage',
                  style: AppText.small,
                ),
              ],
            ),
          ),
          if (absence.status == 'requested' && appState.canPlan) ...[
            OutlinedButton(
              onPressed: appState.saving(absence.id)
                  ? null
                  : () => runApiAction(
                      context,
                      () => appState.rejectAbsence(absence.id),
                    ),
              style: OutlinedButton.styleFrom(
                foregroundColor: NahbarColors.rose,
                padding: const EdgeInsets.symmetric(
                  horizontal: 12,
                  vertical: 9,
                ),
              ),
              child: const Text('Ablehnen'),
            ),
            const SizedBox(width: 6),
            FilledButton(
              onPressed: appState.saving(absence.id)
                  ? null
                  : () => runApiAction(
                      context,
                      () => appState.approveAbsence(absence.id),
                    ),
              style: FilledButton.styleFrom(
                padding: const EdgeInsets.symmetric(
                  horizontal: 12,
                  vertical: 9,
                ),
              ),
              child: const Text('Genehmigen'),
            ),
          ] else ...[
            _absenceStatusChip(absence),
            _CancelButton(absence: absence),
          ],
        ],
      ),
    );
  }
}

Color _absenceStatusColor(Absence a) => switch (a.status) {
  'approved' => NahbarColors.green,
  'requested' => NahbarColors.amber,
  'cancelled' => NahbarColors.muted,
  _ => NahbarColors.rose,
};

Widget _absenceStatusChip(Absence a) =>
    StatusChip(a.statusLabel, _absenceStatusColor(a));

/// Withdraws a request or cancels (Storno) an absence that is not over yet.
class _CancelButton extends StatelessWidget {
  const _CancelButton({required this.absence});
  final Absence absence;

  @override
  Widget build(BuildContext context) {
    if (!absence.canCancel(DateUtils.dateOnly(DateTime.now()))) {
      return const SizedBox.shrink();
    }
    final withdraw = absence.status == 'requested';
    return TextButton(
      key: ValueKey('cancel-${absence.id}'),
      onPressed: appState.saving(absence.id)
          ? null
          : () =>
                runApiAction(context, () => appState.cancelAbsence(absence.id)),
      style: TextButton.styleFrom(foregroundColor: NahbarColors.rose),
      child: Text(withdraw ? 'Zurückziehen' : 'Stornieren'),
    );
  }
}

class _MonthCalendar extends StatelessWidget {
  const _MonthCalendar({required this.absences});
  final List<Absence> absences;

  @override
  Widget build(BuildContext context) {
    final now = DateTime.now();
    final first = DateTime(now.year, now.month, 1);
    final daysInMonth = DateTime(now.year, now.month + 1, 0).day;
    final leading = first.weekday - 1;
    final cells = <Widget>[
      for (var i = 0; i < leading; i++) const SizedBox.shrink(),
      for (var day = 1; day <= daysInMonth; day++) _dayCell(day, now, first),
    ];
    return Column(
      children: [
        Row(
          children: [
            for (final d in ['MO', 'DI', 'MI', 'DO', 'FR', 'SA', 'SO'])
              Expanded(
                child: Center(
                  child: Text(
                    d,
                    style: const TextStyle(
                      fontSize: 9,
                      fontWeight: FontWeight.w700,
                      color: NahbarColors.muted,
                    ),
                  ),
                ),
              ),
          ],
        ),
        const SizedBox(height: 6),
        GridView.count(
          crossAxisCount: 7,
          shrinkWrap: true,
          physics: const NeverScrollableScrollPhysics(),
          mainAxisSpacing: 3,
          crossAxisSpacing: 3,
          childAspectRatio: 1.35,
          children: cells,
        ),
      ],
    );
  }

  Widget _dayCell(int day, DateTime now, DateTime first) {
    final date = DateTime(now.year, now.month, day);
    final dayAbsences = absences
        .where(
          (a) =>
              (a.status == 'requested' || a.status == 'approved') &&
              !date.isBefore(a.start) &&
              !date.isAfter(a.end),
        )
        .toList();
    final isToday = day == now.day;
    final color = dayAbsences.any((a) => a.type == 'sick')
        ? NahbarColors.rose
        : dayAbsences.isNotEmpty
        ? NahbarColors.amber
        : null;
    return Container(
      decoration: BoxDecoration(
        color: isToday
            ? NahbarColors.tealSoft
            : (color?.withValues(alpha: 0.08) ?? Colors.transparent),
        borderRadius: BorderRadius.circular(7),
        border: isToday
            ? Border.all(color: NahbarColors.teal, width: 1.2)
            : null,
      ),
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Text(
            '$day',
            style: TextStyle(
              fontSize: 10.5,
              fontWeight: isToday ? FontWeight.w800 : FontWeight.w500,
              color: isToday ? NahbarColors.teal : NahbarColors.ink,
            ),
          ),
          if (color != null) ...[
            const SizedBox(height: 2),
            Container(
              width: 12,
              height: 3,
              decoration: BoxDecoration(
                color: color,
                borderRadius: BorderRadius.circular(2),
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _BalanceRow extends StatelessWidget {
  const _BalanceRow({required this.employee});
  final Employee employee;

  @override
  Widget build(BuildContext context) {
    final usedPercent = employee.vacationDays == 0
        ? 0.0
        : employee.vacationUsed / employee.vacationDays * 100;
    return Container(
      padding: const EdgeInsets.symmetric(vertical: 9),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
      ),
      child: Row(
        children: [
          Avatar(
            initials: initials(employee.firstName, employee.lastName),
            size: 30,
          ),
          const SizedBox(width: 9),
          Expanded(
            flex: 2,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  employee.name,
                  style: const TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                Text(
                  employee.team,
                  style: const TextStyle(
                    fontSize: 10.5,
                    color: NahbarColors.muted,
                  ),
                ),
              ],
            ),
          ),
          Expanded(
            flex: 3,
            child: Row(
              children: [
                SizedBox(
                  width: 120,
                  child: SoftProgress(
                    value: usedPercent,
                    height: 6,
                    color: NahbarColors.teal,
                  ),
                ),
                const SizedBox(width: 8),
                Text(
                  '${employee.vacationUsed.toStringAsFixed(0)} von ${employee.vacationDays.toStringAsFixed(0)} Tagen',
                  style: const TextStyle(
                    fontSize: 11,
                    color: NahbarColors.muted,
                  ),
                ),
              ],
            ),
          ),
          _RemainingDays(employee: employee),
        ],
      ),
    );
  }
}

const _remainingStyle = TextStyle(
  fontSize: 12,
  fontWeight: FontWeight.w700,
  color: NahbarColors.teal,
);
const _pendingStyle = TextStyle(fontSize: 10.5, color: NahbarColors.amber);

String _pendingLabel(Employee e) =>
    '${e.vacationPending.toStringAsFixed(0)} Tage beantragt';

/// Remaining vacation plus the days that open requests already reserve.
class _RemainingDays extends StatelessWidget {
  const _RemainingDays({required this.employee});
  final Employee employee;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.end,
      children: [
        Text(
          '${employee.vacationRemaining.toStringAsFixed(0)} Tage übrig',
          style: _remainingStyle,
        ),
        if (employee.vacationPending > 0)
          Text(_pendingLabel(employee), style: _pendingStyle),
      ],
    );
  }
}

class _MobileAbsenceList extends StatelessWidget {
  const _MobileAbsenceList({required this.absences});
  final List<Absence> absences;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        for (final a in absences)
          MobileCard(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    Avatar(
                      initials: initials(
                        a.employeeName.split(' ').first,
                        a.employeeName.split(' ').last,
                      ),
                      color: a.type == 'sick'
                          ? NahbarColors.rose
                          : NahbarColors.amber,
                    ),
                    const SizedBox(width: 9),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            a.employeeName,
                            style: const TextStyle(
                              fontSize: 13,
                              fontWeight: FontWeight.w700,
                            ),
                          ),
                          Text(
                            '${a.typeLabel} · ${a.days.toStringAsFixed(0)} Tage',
                            style: AppText.small,
                          ),
                        ],
                      ),
                    ),
                    _absenceStatusChip(a),
                  ],
                ),
                const SizedBox(height: 6),
                Text(
                  '${dateDe(a.start)} – ${dateDe(a.end)}',
                  style: AppText.small,
                ),
                if (a.status == 'requested' && appState.canPlan) ...[
                  const SizedBox(height: 8),
                  Wrap(
                    spacing: 8,
                    children: [
                      OutlinedButton(
                        onPressed: () => runApiAction(
                          context,
                          () => appState.rejectAbsence(a.id),
                        ),
                        style: OutlinedButton.styleFrom(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 12,
                            vertical: 8,
                          ),
                        ),
                        child: const Text('Ablehnen'),
                      ),
                      FilledButton(
                        onPressed: () => runApiAction(
                          context,
                          () => appState.approveAbsence(a.id),
                        ),
                        style: FilledButton.styleFrom(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 12,
                            vertical: 8,
                          ),
                        ),
                        child: const Text('Genehmigen'),
                      ),
                    ],
                  ),
                ] else
                  Align(
                    alignment: Alignment.centerRight,
                    child: _CancelButton(absence: a),
                  ),
              ],
            ),
          ),
      ],
    );
  }
}

class _MobileBalanceList extends StatelessWidget {
  const _MobileBalanceList({required this.employees});
  final List<Employee> employees;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        for (final e in employees)
          MobileCard(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    Avatar(
                      initials: initials(e.firstName, e.lastName),
                      size: 30,
                    ),
                    const SizedBox(width: 8),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            e.name,
                            style: const TextStyle(
                              fontSize: 12.5,
                              fontWeight: FontWeight.w700,
                            ),
                          ),
                          Text(e.team, style: AppText.small),
                        ],
                      ),
                    ),
                    Text(
                      '${e.vacationRemaining.toStringAsFixed(0)} Tage',
                      style: _remainingStyle,
                    ),
                  ],
                ),
                const SizedBox(height: 6),
                SoftProgress(
                  value: e.vacationDays == 0
                      ? 0
                      : e.vacationUsed / e.vacationDays * 100,
                  height: 5,
                ),
                if (e.vacationPending > 0) ...[
                  const SizedBox(height: 4),
                  Text(_pendingLabel(e), style: _pendingStyle),
                ],
              ],
            ),
          ),
      ],
    );
  }
}

const _absenceTypes = {
  'vacation': 'Urlaub',
  'sick': 'Krankmeldung',
  'other': 'Sonstige Abwesenheit',
};

/// Dialog to file vacation, a sick note or another absence. Planners pick the
/// employee; field users always file for themselves.
void showAbsenceDialog(BuildContext context) {
  final pageContext = context;
  final today = DateUtils.dateOnly(DateTime.now());
  final planner = appState.canPlan;
  final staff = appState.employees.where((e) => e.active).toList();
  var type = 'vacation';
  Employee? employee = staff.firstOrNull;
  var start = today;
  var end = today;
  var note = '';
  var saving = false;

  showDialog<void>(
    context: context,
    builder: (dialogContext) => StatefulBuilder(
      builder: (context, setDialogState) {
        Future<void> pick(bool isStart) async {
          final picked = await showDatePicker(
            context: context,
            initialDate: isStart ? start : end,
            firstDate: DateTime(today.year - 1),
            lastDate: DateTime(today.year + 2, 12, 31),
          );
          if (picked == null) return;
          setDialogState(() {
            if (isStart) {
              start = picked;
              if (end.isBefore(start)) end = start;
            } else {
              end = picked.isBefore(start) ? start : picked;
            }
          });
        }

        return AlertDialog(
          title: const Text('Abwesenheit erfassen'),
          scrollable: true,
          content: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 460),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                DropdownButtonFormField<String>(
                  initialValue: type,
                  isExpanded: true,
                  decoration: const InputDecoration(labelText: 'Art'),
                  items: [
                    for (final entry in _absenceTypes.entries)
                      DropdownMenuItem(
                        value: entry.key,
                        child: Text(entry.value),
                      ),
                  ],
                  onChanged: saving
                      ? null
                      : (v) => setDialogState(() => type = v ?? type),
                ),
                if (planner && staff.isNotEmpty) ...[
                  const SizedBox(height: 10),
                  DropdownButtonFormField<Employee>(
                    initialValue: employee,
                    isExpanded: true,
                    decoration: const InputDecoration(labelText: 'Mitarbeiter'),
                    items: [
                      for (final e in staff)
                        DropdownMenuItem(value: e, child: Text(e.name)),
                    ],
                    onChanged: saving
                        ? null
                        : (v) => setDialogState(() => employee = v),
                  ),
                ],
                const SizedBox(height: 10),
                Wrap(
                  spacing: 10,
                  runSpacing: 10,
                  children: [
                    OutlinedButton.icon(
                      onPressed: saving ? null : () => pick(true),
                      icon: const Icon(Icons.event, size: 16),
                      label: Text('Von ${dateDe(start)}'),
                    ),
                    OutlinedButton.icon(
                      onPressed: saving ? null : () => pick(false),
                      icon: const Icon(Icons.event, size: 16),
                      label: Text('Bis ${dateDe(end)}'),
                    ),
                  ],
                ),
                const SizedBox(height: 10),
                TextFormField(
                  decoration: const InputDecoration(labelText: 'Bemerkung'),
                  onChanged: (v) => note = v.trim(),
                ),
                const SizedBox(height: 10),
                Text(
                  type == 'sick'
                      ? 'Krankmeldungen werden sofort erfasst und verbrauchen keinen Urlaub.'
                      : 'Wochenenden und Feiertage in NRW zählen nicht als Urlaubstage.',
                  style: AppText.small,
                ),
              ],
            ),
          ),
          actions: [
            TextButton(
              onPressed: saving ? null : () => Navigator.pop(dialogContext),
              child: const Text('Abbrechen'),
            ),
            FilledButton(
              onPressed: saving
                  ? null
                  : () async {
                      setDialogState(() => saving = true);
                      final ok = await runApiAction(
                        pageContext,
                        () => appState.requestAbsence(
                          type: type,
                          start: start,
                          end: end,
                          employeeId: planner ? employee?.id : null,
                          note: note,
                        ),
                      );
                      if (!dialogContext.mounted) return;
                      if (ok) {
                        Navigator.pop(dialogContext);
                      } else {
                        setDialogState(() => saving = false);
                      }
                    },
              child: Text(type == 'sick' ? 'Krank melden' : 'Speichern'),
            ),
          ],
        );
      },
    ),
  );
}
