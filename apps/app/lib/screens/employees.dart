import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../access.dart';
import '../app_state.dart';
import '../csv_export.dart';
import '../employee_wages.dart';
import '../download.dart';
import '../import_model.dart';
import '../models.dart';
import '../nahbar_table.dart';
import '../theme.dart';
import '../widgets.dart';
import 'change_log.dart' show ChangeLogPage;
import 'contract_decisions.dart';
import 'employee_dialog.dart';
import 'employee_personnel.dart';
import 'import_wizard.dart';
import 'personal_data.dart';
import '../employee_document_model.dart';
import 'employee_documents.dart';
import 'history.dart';
import 'vacation.dart' show showAbsenceDialog;

class EmployeesPage extends StatefulWidget {
  const EmployeesPage({super.key});

  @override
  State<EmployeesPage> createState() => _EmployeesPageState();
}

class _EmployeesPageState extends State<EmployeesPage> {
  String? _team;
  bool _reminderDue = false;

  @override
  Widget build(BuildContext context) =>
      ListenableBuilder(listenable: appState, builder: _buildTable);

  Widget _buildTable(BuildContext context, Widget? child) {
    final employees = appState.employees;
    final teams = employees.map((e) => e.team).toSet();
    final error = appState.refreshError;

    return NahbarTable<Employee>(
      columns: _employeeColumns,
      rows: employees,
      title: 'Mitarbeiterliste',
      loading: appState.loading && employees.isEmpty,
      error: employees.isEmpty && error != null
          ? LoadError(
              title: 'Mitarbeitende konnten nicht geladen werden.',
              error: error,
              onRetry: () => runApiAction(context, appState.refresh),
            )
          : null,
      empty: const EmptyState(
        icon: Icons.people_outline,
        title: 'Keine Mitarbeitenden gefunden.',
        message: 'Ändere das Team oder setze einen Filter zurück.',
      ),
      pageFilters: [
        SizedBox(
          width: 210,
          child: SearchSelect<String>(
            label: 'Team',
            value: _team,
            options: {for (final team in teams) team: 'Team $team'},
            clearLabel: 'Alle Teams',
            onChanged: (team) => setState(() => _team = team),
          ),
        ),
        StatusChip.filter(
          'Wiedervorlage fällig',
          NahbarColors.amber,
          selected: _reminderDue,
          onSelected: (value) => setState(() => _reminderDue = value),
        ),
      ],
      pageFilter: (employee) =>
          (_team == null || employee.team == _team) &&
          (!_reminderDue || employee.documentReminders.isNotEmpty),
      export: _employeesCsv,
      summary: (rows) => ['Gesamt: ${rows.length} Personen'],
      onRowTap: (context, employee) =>
          context.push('/employees/${employee.id}'),
      headerBuilder: (context, rows, export) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Mitarbeitende',
            subtitle:
                '${rows.length} Personen · Verträge, Qualifikationen und Urlaub',
            actions: [
              if (appState.connected &&
                  appState.can('mitarbeitende.bearbeiten'))
                OutlinedButton.icon(
                  onPressed: () =>
                      showArchiveDialog(context, PersonKind.employee),
                  icon: const Icon(
                    Icons.inventory_2_outlined,
                    size: AppIconSize.sm,
                  ),
                  label: const Text('Archiv'),
                ),
              if (appState.connected &&
                  appState.can('mitarbeitende.bearbeiten') &&
                  appState.can('zugaenge.verwalten'))
                OutlinedButton.icon(
                  onPressed: () =>
                      showImportWizard(context, ImportKind.employees),
                  icon: const Icon(
                    Icons.upload_file_outlined,
                    size: AppIconSize.sm,
                  ),
                  label: const Text('Import'),
                ),
              if (export != null) export,
              if (canExportPersonnelSheets)
                ExportButton.fetch(
                  label: 'Personalbögen (CSV)',
                  fetch: rows.isEmpty
                      ? null
                      : () => appState.personnelSheetsCsv([
                          for (final employee in rows) employee.id,
                        ]),
                ),
              FilledButton.icon(
                onPressed: appState.can('mitarbeitende.bearbeiten')
                    ? () => showEmployeeDialog(context)
                    : null,
                icon: const Icon(
                  Icons.person_add_alt_1_outlined,
                  size: AppIconSize.md,
                ),
                label: const Text('Neue Kraft'),
              ),
            ],
          ),
          const SizedBox(height: 18),
          _employeeStats(employees),
          const SizedBox(height: AppSpacing.lg),
        ],
      ),
    );
  }
}

Widget _employeeStats(List<Employee> employees) {
  final stats = [
    ('full_time', 'Vollzeit', Icons.work_outline, NahbarColors.teal),
    ('part_time', 'Teilzeit', Icons.schedule, NahbarColors.blue),
    ('minijob', 'Minijob', Icons.work_outline, NahbarColors.amber),
  ];
  const gap = 12.0;
  return LayoutBuilder(
    builder: (_, constraints) {
      final width = math.min(180.0, (constraints.maxWidth - gap) / 2);
      return Wrap(
        spacing: gap,
        runSpacing: gap,
        children: [
          for (final (type, label, icon, color) in stats)
            SizedBox(
              width: width,
              child: KpiCard(
                label: label,
                value:
                    '${employees.where((e) => e.employmentType == type).length}',
                icon: icon,
                color: color,
              ),
            ),
          SizedBox(
            width: width,
            child: KpiCard(
              label: 'Urlaubsanträge',
              value: '${appState.pendingAbsences}',
              icon: Icons.beach_access_outlined,
              color: NahbarColors.rose,
            ),
          ),
        ],
      );
    },
  );
}

final _employeeColumns = [
  NahbarTableColumn<Employee>(
    id: 'name',
    label: 'Name',
    flex: 3,
    cell: (_, e) => Row(
      children: [
        Avatar(initials: initials(e.firstName, e.lastName)),
        const SizedBox(width: AppSpacing.sm),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(e.name, style: AppText.h3),
              if (e.contractEndsSoon(DateTime.now()))
                Padding(
                  padding: const EdgeInsets.only(top: AppSpacing.xs),
                  child: StatusChip(
                    'Befristung endet ${dateDe(e.contractEnd!)}',
                    NahbarColors.amber,
                  ),
                ),
            ],
          ),
        ),
      ],
    ),
    compare: (a, b) => a.name.toLowerCase().compareTo(b.name.toLowerCase()),
  ),
  NahbarTableColumn<Employee>(
    id: 'team',
    label: 'Team',
    flex: 2,
    cell: (_, e) => Text(e.team),
    compare: (a, b) => a.team.compareTo(b.team),
  ),
  NahbarTableColumn<Employee>(
    id: 'employment',
    label: 'Beschäftigung',
    flex: 2,
    cell: (_, e) => Text(e.employmentLabel),
    compare: (a, b) => a.employmentLabel.compareTo(b.employmentLabel),
    filterValue: (e) => e.employmentLabel,
  ),
  NahbarTableColumn<Employee>(
    id: 'weekly',
    label: 'Wochenstunden',
    flex: 2,
    cell: (_, e) => Text(e.weeklyHours > 0 ? hours(e.weeklyHours) : '–'),
    compare: (a, b) => a.weeklyHours.compareTo(b.weeklyHours),
  ),
  NahbarTableColumn<Employee>(
    id: 'contractEnd',
    label: 'Befristet bis',
    flex: 2,
    cell: (_, e) => Text(e.contractEnd == null ? '–' : dateDe(e.contractEnd!)),
    compare: (a, b) => (a.contractEnd ?? DateTime(9999)).compareTo(
      b.contractEnd ?? DateTime(9999),
    ),
  ),
  NahbarTableColumn<Employee>(
    id: 'utilization',
    label: 'Auslastung',
    flex: 2,
    cell: (_, e) => _employeeUtilization(e),
    compare: (a, b) => a.utilization.compareTo(b.utilization),
  ),
  NahbarTableColumn<Employee>(
    id: 'vacation',
    label: 'Urlaub',
    flex: 2,
    cell: (_, e) =>
        Text('${e.vacationRemaining.toStringAsFixed(0)} Tage übrig'),
    compare: (a, b) => a.vacationRemaining.compareTo(b.vacationRemaining),
  ),
  NahbarTableColumn<Employee>(
    id: 'qualifications',
    label: 'Qualifikationen',
    flex: 3,
    cell: (_, e) {
      final expiring = {
        for (final q in e.expiringQualifications(DateTime.now())) q.name: q,
      };
      return Wrap(
        spacing: 6,
        runSpacing: 6,
        children: [
          for (final q in e.qualifications)
            if (expiring[q] case final warning?)
              StatusChip(
                warning.label,
                NahbarColors.amber,
                key: Key('expiring-${e.id}-$q'),
              )
            else
              StatusChip(q, NahbarColors.violet),
          for (final reminder in e.documentReminders)
            StatusChip(
              reminder.label,
              NahbarColors.amber,
              key: Key('reminder-${e.id}-${reminder.kind}'),
            ),
          for (final kind in e.missingProofs)
            StatusChip(
              missingProofLabel(kind),
              NahbarColors.amber,
              key: Key('missing-proof-${e.id}-$kind'),
            ),
        ],
      );
    },
    compare: (a, b) =>
        a.qualifications.join(', ').compareTo(b.qualifications.join(', ')),
  ),
  NahbarTableColumn<Employee>(
    id: 'actions',
    label: '',
    width: 48,
    alignment: Alignment.centerRight,
    cell: _employeeActions,
  ),
];

Widget _employeeUtilization(Employee employee) {
  final utilization = employee.utilization;
  final color = utilization < 70
      ? NahbarColors.amber
      : utilization > 100
      ? NahbarColors.rose
      : NahbarColors.teal;
  return Padding(
    padding: const EdgeInsets.only(right: AppSpacing.sm),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(percent(utilization), style: AppText.h3.copyWith(color: color)),
        Text('von ${hours(employee.targetHours)}', style: AppText.small),
        const SizedBox(height: AppSpacing.xs),
        SoftProgress(value: utilization, color: color, height: 7),
      ],
    ),
  );
}

Widget _employeeActions(BuildContext context, Employee employee) =>
    PopupMenuButton<String>(
      tooltip: 'Aktionen',
      icon: const Icon(
        Icons.more_horiz,
        size: AppIconSize.md,
        color: NahbarColors.muted,
      ),
      itemBuilder: (_) => [
        PopupMenuItem(
          value: 'edit',
          enabled: appState.can('mitarbeitende.bearbeiten'),
          child: const Text('Bearbeiten'),
        ),
        PopupMenuItem(
          value: 'plan',
          enabled: appState.can('dienstplan.lesen'),
          child: const Text('Dienstplan öffnen'),
        ),
        PopupMenuItem(
          value: 'vacation',
          enabled: appState.can('abwesenheiten.beantragen', scope: Scope.team),
          child: const Text('Urlaub eintragen'),
        ),
      ],
      onSelected: (action) {
        switch (action) {
          case 'edit':
            showEmployeeDialog(context, existing: employee);
          case 'plan':
            context.push('/schedule');
          case 'vacation':
            showAbsenceDialog(context, employee: employee);
        }
      },
    );

/// Whether the personnel sheets may be exported: the permission and a server
/// that holds them.
bool get canExportPersonnelSheets =>
    appState.connected && appState.can('personalbogen.exportieren');

/// Where the exports of one employee's personnel sheet are on record.
String personnelSheetLogPath(String employeeId) => Uri(
  path: ChangeLogPage.accessPath,
  queryParameters: {'entity': 'personnel_sheet', 'entityId': employeeId},
).toString();

/// The link to the access log of the exports needs the log and the export.
bool get canSeePersonnelSheetLog =>
    canExportPersonnelSheets && appState.canViewChangeLog;

Download _employeesCsv(List<Employee> employees) =>
    csvDownload('mitarbeitende', [
      CsvTable(
        [
          'Name',
          'Team',
          'Beschäftigung',
          'Wochenstunden',
          'Befristet bis',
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
              e.contractEnd ?? '',
              CsvNumber(e.targetHours, 1),
              CsvNumber(e.actualHours, 1),
              CsvNumber(e.utilization, 0),
              CsvNumber(e.vacationRemaining, 1),
              e.qualifications.join(', '),
            ],
        ],
      ),
    ]);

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
            padding: const EdgeInsets.symmetric(horizontal: AppSpacing.md),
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
                              '${e.team} · ${e.employmentLabel} · ${weeklyHoursWithShare(e.weeklyHours, appState.tenantProfile.fullTimeWeeklyHours)}/Woche',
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
                          icon: const Icon(
                            Icons.edit_outlined,
                            size: AppIconSize.sm,
                          ),
                          label: const Text('Bearbeiten'),
                        ),
                        const SizedBox(width: AppSpacing.sm),
                        FilledButton.icon(
                          onPressed: appState.can('dienstplan.bearbeiten')
                              ? () => context.go(
                                  Uri(
                                    path: '/schedule',
                                    queryParameters: {'employee': e.id},
                                  ).toString(),
                                )
                              : null,
                          icon: const Icon(Icons.add, size: AppIconSize.md),
                          label: const Text('Einsatz zuweisen'),
                        ),
                        if (canExportPersonnelSheets) ...[
                          const SizedBox(width: AppSpacing.sm),
                          ExportButton.fetch(
                            label: 'Personalbogen exportieren',
                            fetch: () => appState.personnelSheetPdf(e.id),
                          ),
                        ],
                        if (appState.can('datenschutz.verwalten') ||
                            canSeePersonnelSheetLog)
                          PopupMenuButton<String>(
                            icon: const Icon(Icons.more_vert),
                            tooltip: 'Datenschutz',
                            onSelected: (value) => value == 'sheetLog'
                                ? context.push(personnelSheetLogPath(e.id))
                                : personData(value),
                            itemBuilder: (_) => [
                              if (canSeePersonnelSheetLog)
                                const PopupMenuItem(
                                  value: 'sheetLog',
                                  child: Text('Personalbogen-Exporte ansehen'),
                                ),
                              if (appState.can('datenschutz.verwalten'))
                                ...personDataMenuItems,
                            ],
                          ),
                      ] else
                        PopupMenuButton<String>(
                          icon: const Icon(Icons.more_vert),
                          onSelected: (value) {
                            if (value == 'edit') {
                              showEmployeeDialog(context, existing: e);
                            } else if (value == 'sheet') {
                              saveExport(
                                context,
                                () => appState.personnelSheetPdf(e.id),
                              );
                            } else if (value == 'sheetLog') {
                              context.push(personnelSheetLogPath(e.id));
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
                            if (canExportPersonnelSheets)
                              const PopupMenuItem(
                                value: 'sheet',
                                child: Text('Personalbogen exportieren'),
                              ),
                            if (canSeePersonnelSheetLog)
                              const PopupMenuItem(
                                value: 'sheetLog',
                                child: Text('Personalbogen-Exporte ansehen'),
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
                padding: const EdgeInsets.all(AppSpacing.xl),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    if (appState.can('mitarbeitende.lesen')) ...[
                      EmployeeContractSection(employee: e),
                      const SizedBox(height: AppSpacing.lg),
                    ],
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
                              const SizedBox(height: AppSpacing.lg),
                              SoftProgress(value: e.utilization, height: 9),
                              const SizedBox(height: AppSpacing.sm),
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
                                label: 'Befristung',
                                value: e.contractEnd == null
                                    ? 'unbefristet'
                                    : 'befristet bis ${dateDe(e.contractEnd!)}',
                                icon: Icons.event_repeat_outlined,
                              ),
                              InfoRow(
                                label: 'Resturlaub',
                                value:
                                    '${e.vacationRemaining.toStringAsFixed(0)} von ${e.vacationEntitlement.toStringAsFixed(0)} Tagen',
                                icon: Icons.beach_access_outlined,
                              ),
                              InfoRow(
                                label: 'Qualifikationen',
                                value: e.qualifications.join(', '),
                                icon: Icons.workspace_premium_outlined,
                              ),
                              if (e.documentReminders.isNotEmpty ||
                                  e.missingProofs.isNotEmpty)
                                Padding(
                                  padding: const EdgeInsets.only(
                                    top: AppSpacing.sm,
                                  ),
                                  child: DocumentWarningChips(employee: e),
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
                                  padding: EdgeInsets.all(AppSpacing.lg),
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
                              const SizedBox(height: AppSpacing.lg),
                              absencesCard,
                            ],
                          );
                        return Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Expanded(child: stats),
                            const SizedBox(width: AppSpacing.lg),
                            Expanded(child: absencesCard),
                          ],
                        );
                      },
                    ),
                    if (appState.canChangeFor('verguetung.lesen', e.id)) ...[
                      const SizedBox(height: AppSpacing.lg),
                      EmployeeWagesSection(employeeId: e.id),
                    ],
                    if (showsPersonnel(e)) ...[
                      const SizedBox(height: AppSpacing.lg),
                      EmployeePersonnelSection(employee: e),
                    ],
                    if (appState.can('personalakte.lesen')) ...[
                      const SizedBox(height: AppSpacing.lg),
                      EmployeeDocumentsSection(employee: e, state: appState),
                    ],
                    const SizedBox(height: AppSpacing.lg),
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
                                      borderRadius: AppRadius.sm,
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
