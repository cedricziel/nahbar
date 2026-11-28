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
                onPressed: () {},
                icon: const Icon(Icons.add, size: 18),
                label: const Text('Urlaub eintragen'),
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
          if (absence.status == 'requested') ...[
            OutlinedButton(
              onPressed: !appState.canPlan || appState.saving(absence.id)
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
              onPressed: !appState.canPlan || appState.saving(absence.id)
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
          ] else
            StatusChip(
              absence.status == 'approved' ? 'Genehmigt' : 'Abgelehnt',
              absence.status == 'approved'
                  ? NahbarColors.green
                  : NahbarColors.rose,
            ),
        ],
      ),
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
              a.status != 'rejected' &&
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
          Text(
            '${employee.vacationRemaining.toStringAsFixed(0)} Tage übrig',
            style: const TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w700,
              color: NahbarColors.teal,
            ),
          ),
        ],
      ),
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
                    StatusChip(
                      a.status == 'approved'
                          ? 'Genehmigt'
                          : a.status == 'requested'
                          ? 'Offen'
                          : 'Abgelehnt',
                      a.status == 'approved'
                          ? NahbarColors.green
                          : a.status == 'requested'
                          ? NahbarColors.amber
                          : NahbarColors.rose,
                    ),
                  ],
                ),
                const SizedBox(height: 6),
                Text(
                  '${dateDe(a.start)} – ${dateDe(a.end)}',
                  style: AppText.small,
                ),
                if (a.status == 'requested') ...[
                  const SizedBox(height: 8),
                  Wrap(
                    spacing: 8,
                    children: [
                      OutlinedButton(
                        onPressed: () => appState.rejectAbsence(a.id),
                        style: OutlinedButton.styleFrom(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 12,
                            vertical: 8,
                          ),
                        ),
                        child: const Text('Ablehnen'),
                      ),
                      FilledButton(
                        onPressed: () => appState.approveAbsence(a.id),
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
                ],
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
                      style: const TextStyle(
                        fontSize: 12,
                        fontWeight: FontWeight.w700,
                        color: NahbarColors.teal,
                      ),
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
              ],
            ),
          ),
      ],
    );
  }
}
