import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app_state.dart';
import '../csv_export.dart';
import '../download.dart';
import '../import_model.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import 'employee_dialog.dart';
import 'import_wizard.dart';
import 'personal_data.dart';
import 'history.dart';
import 'vacation.dart' show showAbsenceDialog;

class EmployeesPage extends StatefulWidget {
  const EmployeesPage({super.key});

  @override
  State<EmployeesPage> createState() => _EmployeesPageState();
}

class _EmployeesPageState extends State<EmployeesPage> {
  String _team = 'all';

  @override
  Widget build(BuildContext context) {
    final teams = ['all', ...appState.employees.map((e) => e.team).toSet()];
    final employees = appState.employees
        .where((e) => _team == 'all' || e.team == _team)
        .toList();

    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Mitarbeitende',
            subtitle:
                '${employees.length} Personen · Verträge, Qualifikationen und Urlaub',
            actions: [
              if (appState.connected &&
                  appState.can('mitarbeitende.bearbeiten'))
                OutlinedButton.icon(
                  onPressed: () =>
                      showArchiveDialog(context, PersonKind.employee),
                  icon: const Icon(Icons.inventory_2_outlined, size: 16),
                  label: const Text('Archiv'),
                ),
              if (appState.connected &&
                  appState.can('mitarbeitende.bearbeiten') &&
                  appState.can('zugaenge.verwalten'))
                OutlinedButton.icon(
                  onPressed: () =>
                      showImportWizard(context, ImportKind.employees),
                  icon: const Icon(Icons.upload_file_outlined, size: 16),
                  label: const Text('Import'),
                ),
              ExportButton(
                file: employees.isEmpty ? null : () => _employeesCsv(employees),
              ),
              FilledButton.icon(
                onPressed: appState.can('mitarbeitende.bearbeiten')
                    ? () => showEmployeeDialog(context)
                    : null,
                icon: const Icon(Icons.person_add_alt_1_outlined, size: 18),
                label: const Text('Neue Kraft'),
              ),
            ],
          ),
          const SizedBox(height: 18),
          Wrap(
            spacing: 12,
            runSpacing: 12,
            children: [
              _EmployeeStat(
                label: 'Vollzeit',
                value:
                    '${appState.employees.where((e) => e.employmentType == 'full_time').length}',
                color: NahbarColors.teal,
              ),
              _EmployeeStat(
                label: 'Teilzeit',
                value:
                    '${appState.employees.where((e) => e.employmentType == 'part_time').length}',
                color: NahbarColors.blue,
              ),
              _EmployeeStat(
                label: 'Minijob',
                value:
                    '${appState.employees.where((e) => e.employmentType == 'minijob').length}',
                color: NahbarColors.amber,
              ),
              _EmployeeStat(
                label: 'Urlaubsanträge',
                value: '${appState.pendingAbsences}',
                color: NahbarColors.rose,
              ),
            ],
          ),
          const SizedBox(height: 16),
          Row(
            children: [
              for (final t in teams)
                Padding(
                  padding: const EdgeInsets.only(right: 8),
                  child: ChoiceChip(
                    label: Text(t == 'all' ? 'Alle Teams' : 'Team $t'),
                    selected: _team == t,
                    onSelected: (_) => setState(() => _team = t),
                    labelStyle: TextStyle(
                      fontSize: 12,
                      fontWeight: FontWeight.w600,
                      color: _team == t ? Colors.white : NahbarColors.ink,
                    ),
                    selectedColor: NahbarColors.teal,
                    backgroundColor: Colors.white,
                    side: const BorderSide(color: NahbarColors.border),
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(10),
                    ),
                  ),
                ),
            ],
          ),
          const SizedBox(height: 16),
          LayoutBuilder(
            builder: (context, constraints) {
              final cardWidth = constraints.maxWidth < 340
                  ? constraints.maxWidth
                  : 340.0;
              return Wrap(
                spacing: 14,
                runSpacing: 14,
                children: [
                  for (final e in employees)
                    SizedBox(
                      width: cardWidth,
                      child: _EmployeeCard(employee: e),
                    ),
                ],
              );
            },
          ),
        ],
      ),
    );
  }
}

Download _employeesCsv(List<Employee> employees) =>
    csvDownload('mitarbeitende', [
      CsvTable(
        [
          'Name',
          'Team',
          'Beschäftigung',
          'Wochenstunden',
          'Soll (h)',
          'Ist (h)',
          'Auslastung (%)',
          'Urlaub übrig (Tage)',
          'Qualifikationen',
        ],
        [
          for (final e in employees)
            [
              e.name,
              e.team,
              e.employmentLabel,
              CsvNumber(e.weeklyHours, 1),
              CsvNumber(e.targetHours, 1),
              CsvNumber(e.actualHours, 1),
              CsvNumber(e.utilization, 0),
              CsvNumber(e.vacationRemaining, 1),
              e.qualifications.join(', '),
            ],
        ],
      ),
    ]);

class _EmployeeStat extends StatelessWidget {
  const _EmployeeStat({
    required this.label,
    required this.value,
    required this.color,
  });
  final String label;
  final String value;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: 180,
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: NahbarColors.border),
      ),
      child: Row(
        children: [
          Container(
            width: 8,
            height: 8,
            decoration: BoxDecoration(color: color, shape: BoxShape.circle),
          ),
          const SizedBox(width: 9),
          Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                value,
                style: const TextStyle(
                  fontSize: 17,
                  fontWeight: FontWeight.w700,
                ),
              ),
              Text(
                label,
                style: const TextStyle(fontSize: 11, color: NahbarColors.muted),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _EmployeeCard extends StatelessWidget {
  const _EmployeeCard({required this.employee});
  final Employee employee;

  @override
  Widget build(BuildContext context) {
    final utilColor = employee.utilization < 70
        ? NahbarColors.amber
        : employee.utilization > 100
        ? NahbarColors.rose
        : NahbarColors.teal;
    return InkWell(
      onTap: () => context.push('/employees/${employee.id}'),
      borderRadius: BorderRadius.circular(18),
      child: Container(
        padding: const EdgeInsets.all(18),
        decoration: BoxDecoration(
          color: Colors.white,
          borderRadius: BorderRadius.circular(18),
          border: Border.all(color: NahbarColors.border),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Avatar(
                  initials: initials(employee.firstName, employee.lastName),
                  size: 44,
                ),
                const SizedBox(width: 11),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        employee.name,
                        style: const TextStyle(
                          fontSize: 15,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                      Text(
                        '${employee.team} · ${employee.employmentLabel}',
                        style: AppText.small,
                      ),
                    ],
                  ),
                ),
                PopupMenuButton<String>(
                  icon: const Icon(
                    Icons.more_horiz,
                    size: 18,
                    color: NahbarColors.muted,
                  ),
                  itemBuilder: (_) => const [
                    PopupMenuItem(value: 'edit', child: Text('Bearbeiten')),
                    PopupMenuItem(
                      value: 'plan',
                      child: Text('Dienstplan öffnen'),
                    ),
                    PopupMenuItem(
                      value: 'vacation',
                      child: Text('Urlaub eintragen'),
                    ),
                  ],
                ),
              ],
            ),
            const SizedBox(height: 18),
            Row(
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      const Text('Auslastung', style: AppText.label),
                      const SizedBox(height: 3),
                      Row(
                        crossAxisAlignment: CrossAxisAlignment.end,
                        children: [
                          Text(
                            percent(employee.utilization),
                            style: TextStyle(
                              fontSize: 20,
                              fontWeight: FontWeight.w700,
                              color: utilColor,
                            ),
                          ),
                          const SizedBox(width: 4),
                          Padding(
                            padding: const EdgeInsets.only(bottom: 3),
                            child: Text(
                              'von ${hours(employee.targetHours)}',
                              style: const TextStyle(
                                fontSize: 10.5,
                                color: NahbarColors.muted,
                              ),
                            ),
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
                Column(
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: [
                    const Text('Urlaub', style: AppText.label),
                    const SizedBox(height: 3),
                    Text(
                      '${employee.vacationRemaining.toStringAsFixed(0)} Tage übrig',
                      style: const TextStyle(
                        fontSize: 12.5,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ],
                ),
              ],
            ),
            const SizedBox(height: 8),
            SoftProgress(
              value: employee.utilization,
              color: utilColor,
              height: 7,
            ),
            const SizedBox(height: 14),
            Wrap(
              spacing: 6,
              runSpacing: 6,
              children: [
                for (final q in employee.qualifications)
                  StatusChip(q, NahbarColors.violet),
                if (employee.weeklyHours > 0)
                  StatusChip(
                    '${employee.weeklyHours.toStringAsFixed(0)} h/Woche',
                    NahbarColors.blue,
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class EmployeeDetailPage extends StatelessWidget {
  const EmployeeDetailPage({super.key, required this.employeeId});
  final String employeeId;

  @override
  Widget build(BuildContext context) {
    final e = appState.employees.where((x) => x.id == employeeId).firstOrNull;
    // Gone after an erasure; the erasure action returns to the list.
    if (e == null) return const Scaffold(backgroundColor: NahbarColors.sand);
    void personData(String action) => runPersonDataAction(
      context,
      action,
      kind: PersonKind.employee,
      id: e.id,
      backToList: () => context.go('/employees'),
    );
    final assignments = appState.assignments
        .where((a) => a.employeeId == e.id)
        .toList();
    final absences = appState.absences
        .where((a) => a.employeeName == e.name)
        .toList();
    return Scaffold(
      backgroundColor: NahbarColors.sand,
      body: Column(
        children: [
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 12),
            color: Colors.white,
            child: LayoutBuilder(
              builder: (context, constraints) {
                final wide = constraints.maxWidth >= 760;
                return SizedBox(
                  height: 70,
                  child: Row(
                    children: [
                      IconButton(
                        tooltip: 'Zurück',
                        onPressed: () => context.canPop()
                            ? context.pop()
                            : context.go('/employees'),
                        icon: const Icon(Icons.arrow_back),
                      ),
                      Avatar(initials: initials(e.firstName, e.lastName)),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: [
                            Text(
                              e.name,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: const TextStyle(
                                fontSize: 17,
                                fontWeight: FontWeight.w700,
                              ),
                            ),
                            Text(
                              '${e.team} · ${e.employmentLabel} · ${e.weeklyHours.toStringAsFixed(0)} h/Woche',
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: AppText.small,
                            ),
                          ],
                        ),
                      ),
                      if (wide) ...[
                        OutlinedButton.icon(
                          onPressed: appState.can('mitarbeitende.bearbeiten')
                              ? () => showEmployeeDialog(context, existing: e)
                              : null,
                          icon: const Icon(Icons.edit_outlined, size: 16),
                          label: const Text('Bearbeiten'),
                        ),
                        const SizedBox(width: 8),
                        FilledButton.icon(
                          onPressed: appState.can('dienstplan.bearbeiten')
                              ? () => context.go(
                                  Uri(
                                    path: '/schedule',
                                    queryParameters: {'employee': e.id},
                                  ).toString(),
                                )
                              : null,
                          icon: const Icon(Icons.add, size: 18),
                          label: const Text('Einsatz zuweisen'),
                        ),
                        if (appState.can('datenschutz.verwalten'))
                          PopupMenuButton<String>(
                            icon: const Icon(Icons.more_vert),
                            tooltip: 'Datenschutz',
                            onSelected: personData,
                            itemBuilder: (_) => personDataMenuItems,
                          ),
                      ] else
                        PopupMenuButton<String>(
                          icon: const Icon(Icons.more_vert),
                          onSelected: (value) {
                            if (value == 'edit') {
                              showEmployeeDialog(context, existing: e);
                            } else if (value != 'plan') {
                              personData(value);
                            }
                          },
                          itemBuilder: (_) => [
                            PopupMenuItem(
                              value: 'edit',
                              enabled: appState.can('mitarbeitende.bearbeiten'),
                              child: const Text('Bearbeiten'),
                            ),
                            const PopupMenuItem(
                              value: 'plan',
                              child: Text('Einsatz zuweisen'),
                            ),
                            if (appState.can('datenschutz.verwalten'))
                              ...personDataMenuItems,
                          ],
                        ),
                    ],
                  ),
                );
              },
            ),
          ),
          Expanded(
            child: HistoryTabs(
              entity: 'employee',
              entityId: e.id,
              overview: SingleChildScrollView(
                padding: const EdgeInsets.all(24),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    LayoutBuilder(
                      builder: (context, constraints) {
                        final wide = constraints.maxWidth > 1000;
                        final stats = SectionCard(
                          title: 'Monat im Überblick',
                          child: Column(
                            children: [
                              Row(
                                children: [
                                  _BigStat(
                                    label: 'Soll',
                                    value: hours(e.targetHours),
                                    color: NahbarColors.muted,
                                  ),
                                  _BigStat(
                                    label: 'Plan',
                                    value: hours(e.plannedHours),
                                    color: NahbarColors.blue,
                                  ),
                                  _BigStat(
                                    label: 'Ist',
                                    value: hours(e.actualHours),
                                    color: NahbarColors.teal,
                                  ),
                                ],
                              ),
                              const SizedBox(height: 16),
                              SoftProgress(value: e.utilization, height: 9),
                              const SizedBox(height: 8),
                              Row(
                                children: [
                                  Text(
                                    '${percent(e.utilization)} Auslastung',
                                    style: const TextStyle(
                                      fontSize: 12,
                                      fontWeight: FontWeight.w600,
                                    ),
                                  ),
                                  const Spacer(),
                                  Text('Ziel 80–95 %', style: AppText.small),
                                ],
                              ),
                              const Divider(height: 28),
                              InfoRow(
                                label: 'Resturlaub',
                                value:
                                    '${e.vacationRemaining.toStringAsFixed(0)} von ${e.vacationDays.toStringAsFixed(0)} Tagen',
                                icon: Icons.beach_access_outlined,
                              ),
                              InfoRow(
                                label: 'Qualifikationen',
                                value: e.qualifications.join(', '),
                                icon: Icons.workspace_premium_outlined,
                              ),
                            ],
                          ),
                        );
                        final absencesCard = SectionCard(
                          title: 'Abwesenheiten',
                          action: TextButton(
                            onPressed: () =>
                                showAbsenceDialog(context, employee: e),
                            child: const Text('Urlaub eintragen'),
                          ),
                          child: Column(
                            children: [
                              for (final a in absences)
                                Padding(
                                  padding: const EdgeInsets.symmetric(
                                    vertical: 7,
                                  ),
                                  child: Row(
                                    children: [
                                      Icon(
                                        a.type == 'sick'
                                            ? Icons.sick_outlined
                                            : Icons.beach_access_outlined,
                                        size: 17,
                                        color: a.type == 'sick'
                                            ? NahbarColors.rose
                                            : NahbarColors.amber,
                                      ),
                                      const SizedBox(width: 9),
                                      Expanded(
                                        child: Column(
                                          crossAxisAlignment:
                                              CrossAxisAlignment.start,
                                          children: [
                                            Text(
                                              a.typeLabel,
                                              style: const TextStyle(
                                                fontSize: 12.5,
                                                fontWeight: FontWeight.w600,
                                              ),
                                            ),
                                            Text(
                                              '${dateDe(a.start)} – ${dateDe(a.end)} · ${a.days.toStringAsFixed(0)} Tage',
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
                                ),
                              if (absences.isEmpty)
                                const Padding(
                                  padding: EdgeInsets.all(16),
                                  child: Text(
                                    'Keine Abwesenheiten.',
                                    style: AppText.small,
                                  ),
                                ),
                            ],
                          ),
                        );
                        if (!wide)
                          return Column(
                            children: [
                              stats,
                              const SizedBox(height: 16),
                              absencesCard,
                            ],
                          );
                        return Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Expanded(child: stats),
                            const SizedBox(width: 16),
                            Expanded(child: absencesCard),
                          ],
                        );
                      },
                    ),
                    const SizedBox(height: 16),
                    SectionCard(
                      title: 'Wiederkehrende Einsätze',
                      subtitle: '${assignments.length} Serien in dieser Woche',
                      child: Column(
                        children: [
                          for (final a in assignments.take(8))
                            Padding(
                              padding: const EdgeInsets.symmetric(vertical: 7),
                              child: Row(
                                children: [
                                  Container(
                                    width: 42,
                                    padding: const EdgeInsets.symmetric(
                                      vertical: 5,
                                    ),
                                    alignment: Alignment.center,
                                    decoration: BoxDecoration(
                                      color: NahbarColors.tealSoft,
                                      borderRadius: BorderRadius.circular(8),
                                    ),
                                    child: Text(
                                      [
                                        'Mo',
                                        'Di',
                                        'Mi',
                                        'Do',
                                        'Fr',
                                        'Sa',
                                        'So',
                                      ][a.weekday - 1],
                                      style: const TextStyle(
                                        fontSize: 11,
                                        fontWeight: FontWeight.w700,
                                        color: NahbarColors.teal,
                                      ),
                                    ),
                                  ),
                                  const SizedBox(width: 10),
                                  SizedBox(
                                    width: 90,
                                    child: Text(
                                      '${a.start}–${a.end}',
                                      style: const TextStyle(
                                        fontSize: 12,
                                        fontWeight: FontWeight.w600,
                                      ),
                                    ),
                                  ),
                                  Expanded(
                                    child: Text(
                                      '${a.clientName} · ${a.serviceName}',
                                      style: const TextStyle(fontSize: 12.5),
                                    ),
                                  ),
                                ],
                              ),
                            ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _BigStat extends StatelessWidget {
  const _BigStat({
    required this.label,
    required this.value,
    required this.color,
  });
  final String label;
  final String value;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Expanded(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(label, style: AppText.label),
          const SizedBox(height: 3),
          Text(
            value,
            style: TextStyle(
              fontSize: 22,
              fontWeight: FontWeight.w700,
              color: color,
            ),
          ),
        ],
      ),
    );
  }
}
