import 'package:material_ui/material_ui.dart';
import 'package:go_router/go_router.dart';

import '../access.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../csv_export.dart';
import '../employee_wages.dart';
import '../download.dart';
import '../filter_bar.dart';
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
  /// The [_teamLabel] of the chosen team, empty for all teams.
  var _team = '';
  bool _reminderDue = false;

  @override
  Widget build(BuildContext context) =>
      ListenableBuilder(listenable: appState, builder: _buildTable);

  static String _teamLabel(String team) =>
      team.isEmpty ? 'Ohne Team' : 'Team $team';

  Widget _buildTable(BuildContext context, Widget? child) {
    final employees = appState.employees;
    final teams = employees.map((e) => _teamLabel(e.team)).toSet();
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
        FilterSearchSelect(
          label: 'Team',
          value: _team,
          options: {for (final team in teams) team: team},
          clearLabel: 'Alle Teams',
          onChanged: (team) => setState(() => _team = team),
        ),
        StatusChip.filter(
          'Wiedervorlage fällig',
          context.colors.amber,
          selected: _reminderDue,
          onSelected: (value) => setState(() => _reminderDue = value),
        ),
      ],
      pageFilter: (employee) =>
          (_team.isEmpty || _teamLabel(employee.team) == _team) &&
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
                AppButton.secondary(
                  label: 'Archiv',
                  onPressed: () =>
                      showArchiveDialog(context, PersonKind.employee),
                  icon: Icons.inventory_2_outlined,
                ),
              if (appState.connected &&
                  appState.can('mitarbeitende.bearbeiten') &&
                  appState.can('zugaenge.verwalten'))
                AppButton.secondary(
                  label: 'Import',
                  onPressed: () =>
                      showImportWizard(context, ImportKind.employees),
                  icon: Icons.upload_file_outlined,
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
              AppButton.primary(
                label: 'Neue Kraft',
                onPressed: appState.can('mitarbeitende.bearbeiten')
                    ? () => showEmployeeDialog(context)
                    : null,
                icon: Icons.person_add_alt_1_outlined,
              ),
            ],
          ),
          const SizedBox(height: 18),
          _employeeStats(context, employees),
          const SizedBox(height: AppSpacing.lg),
        ],
      ),
    );
  }
}

Widget _employeeStats(BuildContext context, List<Employee> employees) {
  final stats = [
    ('full_time', 'Vollzeit', Icons.work_outline, context.colors.teal),
    ('part_time', 'Teilzeit', Icons.schedule, context.colors.blue),
    ('minijob', 'Minijob', Icons.work_outline, context.colors.amber),
  ];
  return KpiGrid(
    cards: [
      for (final (type, label, icon, color) in stats)
        KpiCard(
          label: label,
          value: '${employees.where((e) => e.employmentType == type).length}',
          icon: icon,
          color: color,
        ),
      KpiCard(
        label: 'Urlaubsanträge',
        value: '${appState.pendingAbsences}',
        icon: Icons.beach_access_outlined,
        color: context.colors.rose,
      ),
    ],
  );
}

final _employeeColumns = [
  NahbarTableColumn<Employee>(
    id: 'name',
    label: 'Name',
    flex: 3,
    emphasis: true,
    summary: (rows) => '${rows.length} Personen',
    cell: (context, e) => Row(
      children: [
        Avatar(initials: initials(e.firstName, e.lastName)),
        const SizedBox(width: AppSpacing.sm),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              EllipsisText(e.name),
              if (e.contractEndsSoon(DateTime.now()))
                Padding(
                  padding: const EdgeInsets.only(top: AppSpacing.xs),
                  child: StatusChip(
                    'Befristung endet ${dateDe(e.contractEnd!)}',
                    context.colors.amber,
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
    cell: (context, e) => EllipsisText(e.team),
    compare: (a, b) => a.team.compareTo(b.team),
  ),
  NahbarTableColumn<Employee>(
    id: 'employment',
    label: 'Beschäftigung',
    shortLabel: 'Beschäft.',
    flex: 2,
    cell: (context, e) => EllipsisText(e.employmentLabel),
    compare: (a, b) => a.employmentLabel.compareTo(b.employmentLabel),
    filterValue: (e) => e.employmentLabel,
  ),
  NahbarTableColumn<Employee>(
    id: 'weekly',
    label: 'Wochenstunden',
    shortLabel: 'Std./Woche',
    flex: 2,
    numeric: true,
    cell: (context, e) =>
        EllipsisText(e.weeklyHours > 0 ? hours(e.weeklyHours) : '–'),
    compare: (a, b) => a.weeklyHours.compareTo(b.weeklyHours),
  ),
  NahbarTableColumn<Employee>(
    id: 'contractEnd',
    label: 'Befristet bis',
    flex: 2,
    cell: (context, e) =>
        EllipsisText(e.contractEnd == null ? '–' : dateDe(e.contractEnd!)),
    compare: (a, b) => (a.contractEnd ?? DateTime(9999)).compareTo(
      b.contractEnd ?? DateTime(9999),
    ),
  ),
  NahbarTableColumn<Employee>(
    id: 'utilization',
    label: 'Auslastung',
    flex: 2,
    cell: (context, e) => _employeeUtilization(context, e),
    compare: (a, b) => a.utilization.compareTo(b.utilization),
  ),
  NahbarTableColumn<Employee>(
    id: 'vacation',
    label: 'Urlaub',
    flex: 2,
    numeric: true,
    cell: (context, e) =>
        EllipsisText('${e.vacationRemaining.toStringAsFixed(0)} Tage übrig'),
    compare: (a, b) => a.vacationRemaining.compareTo(b.vacationRemaining),
  ),
  NahbarTableColumn<Employee>(
    id: 'qualifications',
    label: 'Qualifikationen',
    flex: 3,
    cell: (context, e) {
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
                context.colors.amber,
                key: Key('expiring-${e.id}-$q'),
              )
            else
              StatusChip(q, context.colors.violet),
          for (final reminder in e.documentReminders)
            StatusChip(
              reminder.label,
              context.colors.amber,
              key: Key('reminder-${e.id}-${reminder.kind}'),
            ),
          for (final kind in e.missingProofs)
            StatusChip(
              missingProofLabel(kind),
              context.colors.amber,
              key: Key('missing-proof-${e.id}-$kind'),
            ),
        ],
      );
    },
    compare: (a, b) =>
        a.qualifications.join(', ').compareTo(b.qualifications.join(', ')),
  ),
  NahbarTableColumn<Employee>.actions(width: 48, cell: _employeeActions),
];

Widget _employeeUtilization(BuildContext context, Employee employee) {
  final utilization = employee.utilization;
  final color = utilization < 70
      ? context.colors.amber
      : utilization > 100
      ? context.colors.rose
      : context.colors.teal;
  return Padding(
    padding: const EdgeInsets.only(right: AppSpacing.sm),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(percent(utilization), style: AppText.h3.copyWith(color: color)),
        Text('von ${hours(employee.targetHours)}', style: context.smallText),
        const SizedBox(height: AppSpacing.xs),
        SoftProgress(value: utilization, color: color, height: 7),
      ],
    ),
  );
}

Widget _employeeActions(BuildContext context, Employee employee) =>
    PopupMenuButton<String>(
      tooltip: 'Aktionen',
      icon: Icon(
        Icons.more_horiz,
        size: AppIconSize.md,
        color: context.colors.muted,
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
    if (e == null) return Scaffold(backgroundColor: context.colors.sand);
    void personData(String action) => runPersonDataAction(
      context,
      action,
      kind: PersonKind.employee,
      id: e.id,
      name: e.name,
      backToList: () => context.go('/employees'),
    );
    final assignments = appState.assignments
        .where((a) => a.employeeId == e.id)
        .toList();
    final absences = appState.absences
        .where((a) => a.employeeName == e.name)
        .toList();
    return Scaffold(
      backgroundColor: context.colors.sand,
      body: Column(
        children: [
          PageHeader.detail(
            back: () =>
                context.canPop() ? context.pop() : context.go('/employees'),
            avatar: Avatar(initials: initials(e.firstName, e.lastName)),
            title: e.name,
            meta: [
              '${e.team} · ${e.employmentLabel} · ${weeklyHoursWithShare(e.weeklyHours, appState.tenantProfile.fullTimeWeeklyHours)}/Woche',
            ],
            actions: [
              AppButton.secondary(
                label: 'Bearbeiten',
                icon: Icons.edit_outlined,
                onPressed: appState.can('mitarbeitende.bearbeiten')
                    ? () => showEmployeeDialog(context, existing: e)
                    : null,
              ),
              AppButton.primary(
                label: 'Einsatz zuweisen',
                icon: Icons.add,
                onPressed: appState.can('dienstplan.bearbeiten')
                    ? () => context.go(
                        Uri(
                          path: '/schedule',
                          queryParameters: {'employee': e.id},
                        ).toString(),
                      )
                    : null,
              ),
              if (canExportPersonnelSheets)
                ExportButton.fetch(
                  label: 'Personalbogen exportieren',
                  fetch: () => appState.personnelSheetPdf(e.id),
                ),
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
            ],
            compactActions: [
              PopupMenuButton<String>(
                icon: const Icon(Icons.more_vert),
                onSelected: (value) {
                  if (value == 'edit') {
                    showEmployeeDialog(context, existing: e);
                  } else if (value == 'sheet') {
                    saveExport(context, () => appState.personnelSheetPdf(e.id));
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
          Expanded(
            child: HistoryTabs(
              entity: 'employee',
              entityId: e.id,
              overview: SingleChildScrollView(
                padding: context.pagePadding,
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
                              KpiGrid(
                                cards: [
                                  KpiCard(
                                    label: 'Soll',
                                    value: hours(e.targetHours),
                                    icon: Icons.flag_outlined,
                                    color: context.colors.muted,
                                  ),
                                  KpiCard(
                                    label: 'Plan',
                                    value: hours(e.plannedHours),
                                    icon: Icons.event_available_outlined,
                                    color: context.colors.blue,
                                  ),
                                  KpiCard(
                                    label: 'Ist',
                                    value: hours(e.actualHours),
                                    icon: Icons.timer_outlined,
                                    color: context.colors.teal,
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
                                  Text(
                                    'Ziel 80–95 %',
                                    style: context.smallText,
                                  ),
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
                          action: AppButton.tertiary(
                            label: 'Urlaub eintragen',
                            onPressed: () =>
                                showAbsenceDialog(context, employee: e),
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
                                            ? context.colors.rose
                                            : context.colors.amber,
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
                                              style: context.smallText,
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
                                            ? context.colors.green
                                            : a.status == 'requested'
                                            ? context.colors.amber
                                            : context.colors.rose,
                                      ),
                                    ],
                                  ),
                                ),
                              if (absences.isEmpty)
                                Padding(
                                  padding: EdgeInsets.all(AppSpacing.lg),
                                  child: Text(
                                    'Keine Abwesenheiten.',
                                    style: context.smallText,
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
                                      color: context.colors.tealSoft,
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
                                      style: TextStyle(
                                        fontSize: 11,
                                        fontWeight: FontWeight.w700,
                                        color: context.colors.teal,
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
