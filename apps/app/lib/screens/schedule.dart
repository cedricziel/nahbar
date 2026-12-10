import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../access.dart';
import '../api_client.dart';
import '../api_mapping.dart' show apiDate;
import '../app_state.dart';
import '../care_demand_model.dart';
import '../filter_bar.dart';
import '../import_model.dart';
import '../models.dart';
import '../schedule_conflicts.dart';
import '../schedule_filter.dart';
import '../series_rhythm_fields.dart';
import '../theme.dart';
import '../widgets.dart';
import 'form_dialog.dart';
import 'history.dart';
import 'import_wizard.dart';
import 'open_demand.dart';
import 'visit_besonderheiten.dart';
import 'visit_correction.dart';
import 'visit_attachments.dart';

class SchedulePage extends StatefulWidget {
  /// [query] is the URL query of the page; it carries the [ScheduleFilter].
  const SchedulePage({super.key, this.query = const {}});

  final Map<String, String> query;

  @override
  State<SchedulePage> createState() => _SchedulePageState();
}

class _SchedulePageState extends State<SchedulePage> {
  int _weekOffset = 0;
  late ScheduleFilter _filter = ScheduleFilter.fromQuery(
    widget.query,
    defaultTeam: appState.teamFilter,
  );
  int _mobileDay = DateTime.now().weekday <= 5 ? DateTime.now().weekday : 1;

  /// The day asked for with `?date=`, shown in its week and marked.
  DateTime? _focus;

  /// Marks the first unplanned visit of the week for the hint to jump to.
  final _firstUnplanned = GlobalKey();

  /// The earliest unplanned visit of the loaded week.
  Assignment? get _firstUnplannedSlot {
    Assignment? first;
    for (final a in appState.assignments) {
      if (a.unplanned && (first == null || byDayAndTime(a, first) < 0)) {
        first = a;
      }
    }
    return first;
  }

  /// Brings the first unplanned visit into view; on a narrow screen its day
  /// opens first.
  void _jumpToUnplanned() {
    final first = _firstUnplannedSlot;
    if (first == null) return;
    setState(() => _mobileDay = first.weekday);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final target = _firstUnplanned.currentContext;
      if (target != null) {
        Scrollable.ensureVisible(
          target,
          duration: const Duration(milliseconds: 250),
          alignment: 0.3,
        );
      }
    });
  }

  @override
  void initState() {
    super.initState();
    _showDate(widget.query['date'], rebuild: false);
  }

  /// Whether [day] is the one to point at: the requested date, else today's
  /// weekday.
  bool _marked(DateTime day) => _focus == null
      ? day.weekday == DateTime.now().weekday
      : DateUtils.isSameDay(day, _focus);

  void _showDate(String? text, {required bool rebuild}) {
    final date = text == null ? null : DateTime.tryParse(text);
    if (date == null) return;
    final day = DateUtils.dateOnly(date);
    final monday = DateTime(day.year, day.month, day.day - (day.weekday - 1));
    void apply() {
      _focus = day;
      _mobileDay = day.weekday;
      if (!appState.connected) {
        final weeks =
            monday.difference(AppState.currentMonday()).inHours / (24 * 7);
        _weekOffset = weeks.round();
      }
    }

    rebuild ? setState(apply) : apply();
    if (appState.connected) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) runApiAction(context, () => appState.loadSchedule(monday));
      });
    }
  }

  DateTime get _monday => appState.connected
      ? appState.scheduleWeek ?? AppState.currentMonday()
      : _offsetWeek(AppState.currentMonday(), _weekOffset);

  @override
  void didUpdateWidget(SchedulePage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.query != oldWidget.query) {
      _filter = ScheduleFilter.fromQuery(
        widget.query,
        defaultTeam: appState.teamFilter,
      );
      if (widget.query['date'] != oldWidget.query['date']) {
        _showDate(widget.query['date'], rebuild: false);
      }
    }
  }

  void _setFilter(ScheduleFilter filter) {
    appState.rememberTeamFilter(filter['team'] ?? '');
    setState(() => _filter = filter);
    final query = filter.toQuery();
    GoRouter.maybeOf(context)?.replace(
      Uri(
        path: '/schedule',
        queryParameters: query.isEmpty ? null : query,
      ).toString(),
    );
  }

  DateTime _offsetWeek(DateTime base, int weeks) =>
      DateTime(base.year, base.month, base.day + weeks * 7);

  Future<void> _goToWeek(DateTime week) async {
    if (!appState.connected) {
      setState(
        () => _weekOffset =
            (week.difference(AppState.currentMonday()).inHours / (24 * 7))
                .round(),
      );
      return;
    }
    await runApiAction(context, () => appState.loadSchedule(week));
  }

  @override
  Widget build(BuildContext context) {
    final firstUnplannedId = _firstUnplannedSlot?.id;
    final monday = _monday;
    final days = List.generate(
      7,
      (i) => DateTime(monday.year, monday.month, monday.day + i),
    );
    final staff = _visibleStaff(appState, monday);
    final slots = appState.assignments.where(_filter.matchesSlot).toList();
    final conflicts = scheduleConflicts(
      monday: monday,
      assignments: appState.assignments,
      absences: appState.absences,
      employees: staff,
    );
    final rows = staff
        .where(_filter.matchesEmployee)
        .where(
          (e) =>
              !_filter.hasSlotFilters || slots.any((a) => a.employeeId == e.id),
        )
        .toList();
    final shown = rows.map((e) => e.id).toSet();
    final activeClients = appState.clients
        .where((c) => c.status == 'active')
        .toList();
    final services = appState.serviceTypes.where((s) => s.active).toList();
    final saving = appState.saving('schedule');
    final weekNumber = isoWeekNumber(monday);

    return SingleChildScrollView(
      padding: const EdgeInsets.all(AppSpacing.xl),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Dienstplan',
            subtitle:
                'KW $weekNumber · ${dateShort(days.first)} – ${dateShort(days.last)} ${days.last.year}',
            actions: [
              IconButton.outlined(
                key: const Key('open-demand-action'),
                tooltip: 'Offener Bedarf',
                onPressed: () => context.go(OpenDemandPage.location(monday)),
                icon: const Icon(
                  Icons.assignment_late_outlined,
                  size: AppIconSize.md,
                ),
              ),
              if (appState.connected &&
                  appState.can('dienstplan.bearbeiten', scope: Scope.alle))
                OutlinedButton.icon(
                  onPressed: () =>
                      showImportWizard(context, ImportKind.assignments),
                  icon: const Icon(
                    Icons.upload_file_outlined,
                    size: AppIconSize.sm,
                  ),
                  label: const Text('Import'),
                ),
              OutlinedButton.icon(
                onPressed:
                    appState.can('dienstplan.bearbeiten') &&
                        !saving &&
                        _planningStaff(appState, monday).isNotEmpty &&
                        activeClients.isNotEmpty &&
                        (!appState.connected || services.isNotEmpty)
                    ? () => showAssignmentDialog(context, monday: monday)
                    : null,
                icon: const Icon(Icons.add, size: AppIconSize.sm),
                label: const Text('Einsatz'),
              ),
              if (appState.canCorrectVisits)
                OutlinedButton.icon(
                  onPressed: () => showManualVisitDialog(context),
                  icon: const Icon(
                    Icons.history_edu_outlined,
                    size: AppIconSize.sm,
                  ),
                  label: const Text('Einsatz nachtragen'),
                ),
              FilledButton.icon(
                onPressed: appState.can('dienstplan.bearbeiten') && !saving
                    ? () => _publish(context, monday)
                    : null,
                icon: const Icon(
                  Icons.check_circle_outline,
                  size: AppIconSize.md,
                ),
                label: const Text('Woche veröffentlichen'),
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.lg),
          _OpenDemandCard(monday: monday),
          _PublishBanner(),
          _SubstituteBanner(monday: monday),
          _UnplannedHint(onTap: _jumpToUnplanned),
          _FilterBar(filter: _filter, staff: staff, onChanged: _setFilter),
          if (saving) const SoftProgress.loading(),
          if (conflicts.isNotEmpty)
            _ConflictBanner(conflicts: conflicts, monday: monday),
          const SizedBox(height: 14),
          SectionCard(
            title: 'Wochenansicht',
            subtitle:
                '${rows.length} Mitarbeitende · ${slots.where((a) => shown.contains(a.employeeId)).length} Einsätze',
            action: Row(
              children: [
                if (MediaQuery.sizeOf(context).width > 600) ...[
                  _Legend(color: NahbarColors.teal, label: 'Betreuung'),
                  const SizedBox(width: AppSpacing.md),
                  _Legend(color: NahbarColors.amber, label: 'Hauswirtschaft'),
                  const SizedBox(width: AppSpacing.md),
                  _Legend(color: NahbarColors.rose, label: 'Abwesend'),
                  const SizedBox(width: AppSpacing.md),
                  _Legend(color: NahbarColors.amber, label: 'Entwurf'),
                  const SizedBox(width: AppSpacing.md),
                  _Legend(color: NahbarColors.blue, label: 'Geändert'),
                  const SizedBox(width: AppSpacing.sm),
                ],
                WeekStepper(
                  week: monday,
                  enabled: !saving,
                  onChanged: _goToWeek,
                ),
              ],
            ),
            child: LayoutBuilder(
              builder: (context, constraints) {
                if (constraints.maxWidth < 900) {
                  return _MobileSchedule(
                    days: days,
                    staff: rows,
                    slots: slots,
                    selectedDay: _mobileDay,
                    onDay: (day) => setState(() => _mobileDay = day),
                    firstUnplanned: firstUnplannedId,
                    anchor: _firstUnplanned,
                  );
                }
                return ResponsiveTable(
                  minWidth: 1150,
                  child: Column(
                    children: [
                      Row(
                        children: [
                          const SizedBox(
                            width: 166,
                            child: Text('MITARBEITENDE', style: AppText.label),
                          ),
                          for (final d in days)
                            Expanded(
                              child: Container(
                                padding: const EdgeInsets.symmetric(
                                  vertical: AppSpacing.sm,
                                ),
                                decoration: BoxDecoration(
                                  color: _marked(d)
                                      ? NahbarColors.tealSoft
                                      : NahbarColors.paper,
                                  borderRadius: AppRadius.sm,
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
                                        fontSize: 10,
                                        fontWeight: FontWeight.w700,
                                        color: _marked(d)
                                            ? NahbarColors.teal
                                            : NahbarColors.muted,
                                      ),
                                    ),
                                    Text(
                                      '${d.day}',
                                      style: TextStyle(
                                        fontSize: 13,
                                        fontWeight: FontWeight.w700,
                                        color: _marked(d)
                                            ? NahbarColors.teal
                                            : NahbarColors.ink,
                                      ),
                                    ),
                                  ],
                                ),
                              ),
                            ),
                        ],
                      ),
                      const SizedBox(height: 6),
                      for (final e in rows)
                        Container(
                          height: 114,
                          decoration: const BoxDecoration(
                            border: Border(
                              bottom: BorderSide(color: NahbarColors.border),
                            ),
                          ),
                          child: Row(
                            children: [
                              SizedBox(
                                width: 166,
                                child: Row(
                                  children: [
                                    Avatar(
                                      initials: initials(
                                        e.firstName,
                                        e.lastName,
                                      ),
                                      size: 30,
                                    ),
                                    const SizedBox(width: AppSpacing.sm),
                                    Expanded(
                                      child: Column(
                                        mainAxisAlignment:
                                            MainAxisAlignment.center,
                                        crossAxisAlignment:
                                            CrossAxisAlignment.start,
                                        children: [
                                          Text(
                                            e.name,
                                            style: const TextStyle(
                                              fontSize: 12,
                                              fontWeight: FontWeight.w600,
                                            ),
                                          ),
                                          Text(
                                            '${e.weeklyHours.toStringAsFixed(0)} h · ${e.team}',
                                            style: const TextStyle(
                                              fontSize: 10,
                                              color: NahbarColors.muted,
                                            ),
                                          ),
                                        ],
                                      ),
                                    ),
                                  ],
                                ),
                              ),
                              for (final d in days)
                                Expanded(
                                  child: _DayCell(
                                    employee: e,
                                    date: d,
                                    firstUnplanned: firstUnplannedId,
                                    anchor: _firstUnplanned,
                                    assignments: slots
                                        .where(
                                          (a) =>
                                              a.employeeId == e.id &&
                                              a.weekday == d.weekday,
                                        )
                                        .toList(),
                                  ),
                                ),
                            ],
                          ),
                        ),
                    ],
                  ),
                );
              },
            ),
          ),
        ],
      ),
    );
  }

  Future<void> _publish(BuildContext context, DateTime monday) async {
    final messenger = ScaffoldMessenger.of(context);
    var count = 0;
    final ok = await runApiAction(context, () async {
      final result = await appState.publishWeek(monday);
      count = result.published + result.republished;
    });
    if (!ok) return;
    showNotice(
      context,
      count == 0
          ? 'Es gibt nichts zu veröffentlichen.'
          : '${einsaetze(count)} veröffentlicht.',
      kind: NoticeKind.success,
      messenger: messenger,
    );
  }
}

/// The employees the week view shows from [from] on: active and still
/// employed, whatever team they work in, as the session reads every team.
List<Employee> _visibleStaff(AppState app, DateTime from) => app.employees
    .where((e) => e.employedFrom(from) && (!app.connected || e.active))
    .toList();

/// The employees who can be planned from [from] on: the visible ones that
/// the session may change, which for a team lead are those of the own team.
List<Employee> _planningStaff(AppState app, DateTime from) => _visibleStaff(
  app,
  from,
).where((e) => app.canChangeFor('dienstplan.bearbeiten', e.id)).toList();

const _weekdayShort = ['Mo', 'Di', 'Mi', 'Do', 'Fr', 'Sa', 'So'];

const _timeHint = 'Gib eine Start- und Endzeit im Format HH:MM ein.';

/// True for "HH:MM" times where [end] lies after [start].
bool _validTimes(String start, String end) {
  final time = RegExp(r'^([01][0-9]|2[0-3]):[0-5][0-9]$');
  return time.hasMatch(start) && time.hasMatch(end) && start.compareTo(end) < 0;
}

void showAssignmentDialog(
  BuildContext context, {
  required DateTime monday,
  int initialWeekday = 1,
  AppState? state,
}) {
  final app = state ?? appState;
  final staff = _planningStaff(app, monday);
  final clients = app.clients.where((c) => c.status == 'active').toList();
  final services = app.serviceTypes.where((s) => s.active).toList();
  if (staff.isEmpty || clients.isEmpty || (app.connected && services.isEmpty)) {
    return;
  }
  final pageContext = context;
  final messenger = ScaffoldMessenger.of(context);
  final live = app.connected;
  var saving = false;
  var employee = staff.first;
  var client = clients.first;
  var service = services.firstOrNull;
  CareSlot? careSlot;
  Employee? second;
  var start = '09:00';
  var end = '10:30';
  var validFrom = DateTime(
    monday.year,
    monday.month,
    monday.day + initialWeekday - 1,
  );
  var rhythm = SeriesRhythm(
    1,
    null,
    weekdays: [initialWeekday],
    monthWeekday: initialWeekday,
  );

  showDialog(
    context: context,
    builder: (dialogContext) => StatefulBuilder(
      builder: (context, setDialogState) => AlertDialog(
        title: const Text('Einsatz planen'),
        scrollable: true,
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 460),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              SearchSelect<Employee>(
                label: 'Mitarbeiter:in',
                value: employee,
                options: {for (final e in staff) e: e.name},
                onChanged: saving
                    ? null
                    : (v) => setDialogState(() {
                        employee = v ?? employee;
                        if (second?.id == employee.id) second = null;
                      }),
              ),
              const SizedBox(height: 10),
              SearchSelect<Employee>(
                key: const Key('second-employee'),
                label: client.careDemand?.needsTwo == true
                    ? '2. Kraft'
                    : '2. Kraft (optional)',
                value: second,
                options: {
                  for (final e in staff)
                    if (e.id != employee.id) e: e.name,
                },
                clearLabel: client.careDemand?.needsTwo == true
                    ? null
                    : 'Keine zweite Kraft',
                helperText: client.careDemand?.needsTwo == true
                    ? '${client.name} braucht 2 Kräfte.'
                    : null,
                onChanged: saving
                    ? null
                    : (v) => setDialogState(() => second = v),
              ),
              const SizedBox(height: 10),
              SearchSelect<Client>(
                label: 'Kunde',
                value: client,
                options: {for (final c in clients) c: c.name},
                onChanged: saving
                    ? null
                    : (v) => setDialogState(() {
                        client = v ?? client;
                        careSlot = null;
                      }),
              ),
              const SizedBox(height: 10),
              if (client.slots.length > 1) ...[
                dropdownField<CareSlot?>(
                  label: 'Einsatz',
                  value: careSlot,
                  options: {
                    null: 'Automatisch nach Uhrzeit',
                    for (final slot in client.slots)
                      slot: [slot.displayLabel, ?slot.timeLabel].join(' · '),
                  },
                  onChanged: (value) => setDialogState(() => careSlot = value),
                ),
                const SizedBox(height: 10),
              ],
              if (live) ...[
                SearchSelect<ServiceType>(
                  label: 'Leistung',
                  value: service,
                  options: {for (final item in services) item: item.name},
                  onChanged: saving
                      ? null
                      : (item) => setDialogState(() => service = item),
                ),
                const SizedBox(height: 10),
              ],
              Row(
                children: [
                  Expanded(
                    child: TextFormField(
                      initialValue: start,
                      decoration: const InputDecoration(labelText: 'Von'),
                      onChanged: (v) => start = v,
                    ),
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: TextFormField(
                      initialValue: end,
                      decoration: const InputDecoration(labelText: 'Bis'),
                      onChanged: (v) => end = v,
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 10),
              DateField(
                label: 'Gültig ab',
                valuePrefix: 'Ab',
                value: validFrom,
                onChanged: saving
                    ? null
                    : (picked) =>
                          setDialogState(() => validFrom = picked ?? validFrom),
              ),
              const SizedBox(height: 10),
              SeriesRhythmFields(
                value: rhythm,
                defaultStartWeek: _mondayOf(validFrom),
                previewFrom: validFrom,
                onChanged: saving
                    ? null
                    : (v) => setDialogState(() => rhythm = v),
              ),
              const SizedBox(height: AppSpacing.md),
              if (!live)
                Container(
                  padding: const EdgeInsets.all(10),
                  decoration: BoxDecoration(
                    color: NahbarColors.greenSoft,
                    borderRadius: AppRadius.md,
                  ),
                  child: const Row(
                    children: [
                      Icon(
                        Icons.check_circle_outline,
                        size: AppIconSize.sm,
                        color: NahbarColors.green,
                      ),
                      SizedBox(width: AppSpacing.sm),
                      Expanded(
                        child: Text(
                          'Keine Überschneidung, Qualifikation vorhanden, Budget im Rahmen.',
                          style: TextStyle(
                            fontSize: 11.5,
                            color: NahbarColors.green,
                          ),
                        ),
                      ),
                    ],
                  ),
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
                    if (!_validTimes(start, end)) {
                      showNotice(context, _timeHint, kind: NoticeKind.error);
                      return;
                    }
                    if (client.careDemand?.needsTwo == true && second == null) {
                      showNotice(
                        context,
                        '${client.name} braucht 2 Kräfte. Wähle die 2. Kraft.',
                        kind: NoticeKind.error,
                      );
                      return;
                    }
                    setDialogState(() => saving = true);
                    var warnings = <String>[];
                    final saved = await runApiAction(
                      context,
                      () async => warnings = await app.addAssignment(
                        Assignment(
                          id: 'a${app.assignments.length + 1}',
                          clientId: client.id,
                          clientName: client.name,
                          careSlotId: careSlot?.id,
                          employeeId: employee.id,
                          weekday: rhythm.weekdayFor(validFrom),
                          start: start,
                          end: end,
                          serviceTypeId: service?.id,
                          serviceName: live ? service!.name : 'Einzelbetreuung',
                          color: 0xFF0F766E,
                          intervalWeeks: rhythm.isWeekly
                              ? rhythm.intervalWeeks
                              : 1,
                          anchorWeek:
                              rhythm.isWeekly &&
                                  rhythm.intervalWeeks > 1 &&
                                  rhythm.anchorWeek != null
                              ? apiDate(rhythm.anchorWeek!)
                              : '',
                          pattern: rhythm.pattern,
                          weekdays: rhythm.isWeekly
                              ? rhythm.weekdays
                              : const [],
                          dailyKind: rhythm.dailyKind,
                          intervalDays: rhythm.intervalDays,
                          monthOrdinal: rhythm.monthOrdinal,
                          skipHolidays: rhythm.skipHolidays,
                        ),
                        validFrom: validFrom,
                        secondEmployeeId: second?.id,
                      ),
                    );
                    if (!dialogContext.mounted) return;
                    if (saved) {
                      Navigator.pop(dialogContext);
                      if (warnings.isNotEmpty) {
                        showNotice(
                          context,
                          'Einsatz gespeichert.',
                          kind: NoticeKind.success,
                          warnings: warnings,
                          messenger: messenger,
                        );
                      }
                      if (live && pageContext.mounted) {
                        await runApiAction(pageContext, app.loadNewVisits);
                      }
                    } else {
                      setDialogState(() => saving = false);
                    }
                  },
            child: Text(saving ? 'Wird gespeichert …' : 'Einsatz speichern'),
          ),
        ],
      ),
    ),
  );
}

class _MobileSchedule extends StatelessWidget {
  const _MobileSchedule({
    required this.days,
    required this.staff,
    required this.slots,
    required this.selectedDay,
    required this.onDay,
    required this.firstUnplanned,
    required this.anchor,
  });

  final List<DateTime> days;
  final List<Employee> staff;
  final List<Assignment> slots;
  final int selectedDay;
  final ValueChanged<int> onDay;

  /// The unplanned visit the hint at the top of the week jumps to, and the key
  /// that marks it.
  final String? firstUnplanned;
  final GlobalKey anchor;

  @override
  Widget build(BuildContext context) {
    final short = ['Mo', 'Di', 'Mi', 'Do', 'Fr', 'Sa', 'So'];
    final rows = <Widget>[];
    for (final employee in staff) {
      final items = slots
          .where((a) => a.employeeId == employee.id && a.weekday == selectedDay)
          .toList();
      if (items.isEmpty) continue;
      rows.add(
        Container(
          margin: const EdgeInsets.only(bottom: 10),
          padding: const EdgeInsets.all(AppSpacing.md),
          decoration: BoxDecoration(
            color: NahbarColors.paper,
            borderRadius: AppRadius.lg,
            border: Border.all(color: NahbarColors.border),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  Avatar(
                    initials: initials(employee.firstName, employee.lastName),
                    size: 30,
                  ),
                  const SizedBox(width: AppSpacing.sm),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          employee.name,
                          style: const TextStyle(
                            fontSize: 13,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                        Text(
                          '${employee.team} · ${employee.weeklyHours.toStringAsFixed(0)} h',
                          style: AppText.small,
                        ),
                        Text(
                          '${items.length} Termine',
                          style: const TextStyle(
                            fontSize: 10,
                            fontWeight: FontWeight.w600,
                            color: NahbarColors.teal,
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
              const SizedBox(height: AppSpacing.sm),
              for (final a in items)
                InkWell(
                  key: a.id == firstUnplanned
                      ? anchor
                      : ValueKey('slot-${a.id}'),
                  onTap: () => showSlotActions(context, a, days.first),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(
                      vertical: AppSpacing.xs,
                    ),
                    child: Row(
                      children: [
                        SizedBox(
                          width: 92,
                          child: Text(
                            '${a.start}–${a.end}',
                            style: const TextStyle(
                              fontSize: 11,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ),
                        Container(
                          width: 3,
                          height: 28,
                          decoration: BoxDecoration(
                            color: Color(a.color),
                            borderRadius: BorderRadius.circular(2),
                          ),
                        ),
                        const SizedBox(width: AppSpacing.sm),
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                a.clientName,
                                style: const TextStyle(
                                  fontSize: 12,
                                  fontWeight: FontWeight.w600,
                                ),
                              ),
                              Text(
                                a.serviceName,
                                style: const TextStyle(
                                  fontSize: 10,
                                  color: NahbarColors.muted,
                                ),
                              ),
                              StatusChip.rhythm(a.rhythm.shortText),
                              if (a.unplanned) const StatusChip.unplanned(),
                              if (a.partnerMissing)
                                const StatusChip.partnerMissing()
                              else if (a.doubleStaffed)
                                StatusChip.doubleStaffed(a.partnerFirstName),
                              if (a.originalEmployeeId != null)
                                Text(
                                  'Vertretung für ${_employeeName(a.originalEmployeeId)}',
                                  style: const TextStyle(
                                    fontSize: 10,
                                    fontWeight: FontWeight.w600,
                                    color: NahbarColors.blue,
                                  ),
                                ),
                            ],
                          ),
                        ),
                        _StateDot(a.publishState),
                      ],
                    ),
                  ),
                ),
            ],
          ),
        ),
      );
    }
    final current = days.indexWhere((d) => d.weekday == selectedDay);
    return SwipeSwitcher(
      onPrevious: current > 0 ? () => onDay(days[current - 1].weekday) : null,
      onNext: current >= 0 && current < days.length - 1
          ? () => onDay(days[current + 1].weekday)
          : null,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              for (final d in days)
                Expanded(
                  child: Padding(
                    padding: const EdgeInsets.symmetric(horizontal: 2),
                    child: InkWell(
                      onTap: () => onDay(d.weekday),
                      borderRadius: BorderRadius.circular(9),
                      child: Container(
                        padding: const EdgeInsets.symmetric(vertical: 7),
                        decoration: BoxDecoration(
                          color: selectedDay == d.weekday
                              ? NahbarColors.teal
                              : NahbarColors.paper,
                          borderRadius: BorderRadius.circular(9),
                          border: Border.all(
                            color: selectedDay == d.weekday
                                ? NahbarColors.teal
                                : NahbarColors.border,
                          ),
                        ),
                        child: Column(
                          children: [
                            Text(
                              short[d.weekday - 1],
                              style: TextStyle(
                                fontSize: 9,
                                fontWeight: FontWeight.w700,
                                color: selectedDay == d.weekday
                                    ? Colors.white70
                                    : NahbarColors.muted,
                              ),
                            ),
                            Text(
                              '${d.day}',
                              style: TextStyle(
                                fontSize: 13,
                                fontWeight: FontWeight.w700,
                                color: selectedDay == d.weekday
                                    ? Colors.white
                                    : NahbarColors.ink,
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  ),
                ),
            ],
          ),
          const SizedBox(height: AppSpacing.md),
          if (rows.isEmpty)
            const Padding(
              padding: EdgeInsets.all(20),
              child: Text(
                'Keine Einsätze an diesem Tag.',
                style: AppText.small,
              ),
            )
          else
            ...rows,
        ],
      ),
    );
  }
}

class _DayCell extends StatelessWidget {
  const _DayCell({
    required this.employee,
    required this.date,
    required this.assignments,
    required this.firstUnplanned,
    required this.anchor,
  });
  final Employee employee;
  final DateTime date;
  final List<Assignment> assignments;

  /// The unplanned visit the hint at the top of the week jumps to, and the key
  /// that marks it.
  final String? firstUnplanned;
  final GlobalKey anchor;

  @override
  Widget build(BuildContext context) {
    final weekday = date.weekday;
    final absent = appState.absences.any(
      (absence) =>
          absence.isOf(employee) &&
          absence.status == 'approved' &&
          !date.isBefore(absence.start) &&
          !date.isAfter(absence.end),
    );
    return DragTarget<Assignment>(
      onWillAcceptWithDetails: (details) =>
          details.data.partnerEmployeeId != employee.id &&
          appState.canChangeFor('dienstplan.bearbeiten', employee.id) &&
          (details.data.employeeId != employee.id ||
              details.data.weekday != weekday),
      onAcceptWithDetails: (details) =>
          dropSlot(context, appState, details.data, employee, date),
      builder: (context, candidates, _) => Container(
        margin: const EdgeInsets.all(3),
        padding: const EdgeInsets.all(3),
        decoration: BoxDecoration(
          color: absent ? NahbarColors.roseSoft.withValues(alpha: 0.5) : null,
          borderRadius: AppRadius.sm,
          border: candidates.isEmpty
              ? null
              : Border.all(color: NahbarColors.teal, width: 2),
        ),
        child: Column(
          children: [
            if (absent)
              Container(
                width: double.infinity,
                padding: const EdgeInsets.symmetric(vertical: AppSpacing.xs),
                decoration: BoxDecoration(
                  color: NahbarColors.rose,
                  borderRadius: BorderRadius.circular(5),
                ),
                child: const Text(
                  'ABWESEND',
                  textAlign: TextAlign.center,
                  style: TextStyle(
                    fontSize: 8,
                    color: Colors.white,
                    fontWeight: FontWeight.w800,
                  ),
                ),
              ),
            for (final a in assignments.take(2))
              _Draggable(
                slot: a,
                child: InkWell(
                  key: a.id == firstUnplanned
                      ? anchor
                      : ValueKey('slot-${a.id}'),
                  onTap: () => showSlotActions(context, a, _mondayOf(date)),
                  child: DashedBox(
                    dashed: a.unplanned,
                    color: NahbarColors.amber,
                    child: Container(
                      width: double.infinity,
                      margin: const EdgeInsets.only(bottom: 3),
                      padding: const EdgeInsets.symmetric(
                        horizontal: 5,
                        vertical: AppSpacing.xs,
                      ),
                      decoration: BoxDecoration(
                        color: a.unplanned
                            ? NahbarColors.amberSoft
                            : Color(a.color).withValues(alpha: 0.1),
                        borderRadius: BorderRadius.circular(6),
                        border: a.unplanned
                            ? null
                            : Border(
                                left: BorderSide(
                                  color: Color(a.color),
                                  width: 3,
                                ),
                              ),
                      ),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Row(
                            children: [
                              Expanded(
                                child: Text(
                                  '${a.start} ${a.clientName.split(' ').last}',
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                  style: TextStyle(
                                    fontSize: 9.5,
                                    fontWeight: FontWeight.w700,
                                    color: Color(a.color),
                                  ),
                                ),
                              ),
                              _StateDot(a.publishState),
                            ],
                          ),
                          Text(
                            [
                              if (a.unplanned) StatusChip.unplannedLabel,
                              if (a.originalEmployeeId != null) 'Vertretung',
                              a.serviceName,
                              a.rhythm.shortText,
                              if (a.partnerMissing)
                                StatusChip.partnerMissingLabel
                              else if (a.doubleStaffed)
                                '2 Kräfte · ${a.partnerFirstName}',
                            ].join(' · '),
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: const TextStyle(
                              fontSize: 8.5,
                              color: NahbarColors.muted,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                ),
              ),
            if (assignments.length > 2)
              Text(
                '+${assignments.length - 2}',
                style: const TextStyle(fontSize: 9, color: NahbarColors.muted),
              ),
          ],
        ),
      ),
    );
  }
}

/// Makes a planner's slot draggable onto another day or employee row.
class _Draggable extends StatelessWidget {
  const _Draggable({required this.slot, required this.child});
  final Assignment slot;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    if (!appState.canChangeFor('dienstplan.bearbeiten', slot.employeeId)) {
      return child;
    }
    final feedback = Material(
      color: Colors.transparent,
      child: Container(
        width: 130,
        padding: const EdgeInsets.all(6),
        decoration: BoxDecoration(
          color: Colors.white,
          borderRadius: BorderRadius.circular(6),
          border: Border.all(color: Color(slot.color)),
          boxShadow: const [BoxShadow(blurRadius: 8, color: Colors.black26)],
        ),
        child: Text(
          '${slot.start} ${slot.clientName}',
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
          style: const TextStyle(fontSize: 11, fontWeight: FontWeight.w600),
        ),
      ),
    );
    final dimmed = Opacity(opacity: 0.35, child: child);
    // On touch screens a plain drag must keep scrolling the plan.
    return switch (Theme.of(context).platform) {
      TargetPlatform.android || TargetPlatform.iOS => LongPressDraggable(
        data: slot,
        feedback: feedback,
        childWhenDragging: dimmed,
        child: child,
      ),
      _ => Draggable(
        data: slot,
        feedback: feedback,
        childWhenDragging: dimmed,
        child: child,
      ),
    };
  }
}

/// Moves the visit behind [slot] to the day and employee it was dropped on and
/// keeps its time; the time itself changes in the edit dialog.
@visibleForTesting
Future<void> dropSlot(
  BuildContext context,
  AppState app,
  Assignment slot,
  Employee employee,
  DateTime date,
) async {
  final messenger = ScaffoldMessenger.of(context);
  if (app.connected && slot.visitId == null) {
    showNotice(
      context,
      'Für diesen Einsatz gibt es in dieser Woche noch keinen Termin. '
      'Ändere die Serie über „Bearbeiten/Verschieben“.',
    );
    return;
  }
  try {
    final warnings = await app.moveAssignment(
      slot,
      date: date,
      start: slot.start,
      end: slot.end,
      employeeId: employee.id,
    );
    showNotice(
      context,
      'Termin verschoben.',
      kind: NoticeKind.success,
      warnings: warnings,
      messenger: messenger,
    );
  } on ApiError catch (error) {
    showNotice(
      context,
      error.message,
      kind: NoticeKind.error,
      messenger: messenger,
    );
  } catch (_) {
    showNotice(
      context,
      'Der Termin konnte nicht verschoben werden.',
      kind: NoticeKind.error,
      messenger: messenger,
    );
  }
}

class _Legend extends StatelessWidget {
  const _Legend({required this.color, required this.label});
  final Color color;
  final String label;

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        Container(
          width: 7,
          height: 7,
          decoration: BoxDecoration(color: color, shape: BoxShape.circle),
        ),
        const SizedBox(width: 5),
        Text(
          label,
          style: const TextStyle(fontSize: 10.5, color: NahbarColors.muted),
        ),
      ],
    );
  }
}

/// The amber hint above the week that sums up absences colliding with
/// planned visits, with a way into the details.
class _ConflictBanner extends StatelessWidget {
  const _ConflictBanner({required this.conflicts, required this.monday});
  final List<ScheduleConflict> conflicts;
  final DateTime monday;

  @override
  Widget build(BuildContext context) {
    final count = conflicts.length;
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.lg,
        vertical: AppSpacing.md,
      ),
      decoration: BoxDecoration(
        color: NahbarColors.amberSoft,
        borderRadius: AppRadius.lg,
        border: Border.all(color: NahbarColors.amber.withValues(alpha: 0.25)),
      ),
      child: LayoutBuilder(
        builder: (context, constraints) {
          final message = Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const Icon(
                Icons.warning_amber_rounded,
                size: 19,
                color: NahbarColors.amber,
              ),
              const SizedBox(width: 10),
              Expanded(
                child: Text(
                  '${count == 1 ? '1 Konflikt' : '$count Konflikte'} in dieser Woche: '
                  '${conflicts.map((c) => c.title).join(', ')}. Vertretungen prüfen.',
                  style: const TextStyle(
                    fontSize: 12.5,
                    color: Color(0xFF6B3A08),
                    fontWeight: FontWeight.w500,
                  ),
                ),
              ),
            ],
          );
          final action = TextButton(
            onPressed: () => _showConflicts(context, conflicts, monday),
            child: const Text('Konflikte ansehen'),
          );
          if (constraints.maxWidth < 620) {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                message,
                Align(alignment: Alignment.centerLeft, child: action),
              ],
            );
          }
          return Row(
            children: [
              Expanded(child: message),
              action,
            ],
          );
        },
      ),
    );
  }
}

void _showConflicts(
  BuildContext context,
  List<ScheduleConflict> conflicts,
  DateTime monday,
) {
  showDialog<void>(
    context: context,
    builder: (dialogContext) => AlertDialog(
      title: const Text('Konflikte diese Woche'),
      scrollable: true,
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 460),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            for (final conflict in conflicts)
              _ConflictRow(
                conflict: conflict,
                onReview: () {
                  Navigator.pop(dialogContext);
                  context.go('/vacation');
                },
                onSubstitute: (slot) {
                  Navigator.pop(dialogContext);
                  showSubstituteDialog(context, slot, monday);
                },
              ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(dialogContext),
          child: const Text('Schließen'),
        ),
      ],
    ),
  );
}

class _ConflictRow extends StatelessWidget {
  const _ConflictRow({
    required this.conflict,
    required this.onReview,
    required this.onSubstitute,
  });
  final ScheduleConflict conflict;
  final VoidCallback onReview;
  final void Function(Assignment slot) onSubstitute;

  @override
  Widget build(BuildContext context) {
    final icon = switch (conflict.absence.type) {
      'sick' => Icons.sick_outlined,
      'vacation' => Icons.beach_access_outlined,
      _ => Icons.event_busy_outlined,
    };
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(icon, size: AppIconSize.lg, color: NahbarColors.amber),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  conflict.title,
                  style: const TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                Text(conflict.detail, style: AppText.small),
                if (conflict.needsReview)
                  TextButton(
                    onPressed: onReview,
                    child: const Text('Antrag prüfen'),
                  ),
                for (final slot in conflict.slots)
                  Wrap(
                    crossAxisAlignment: WrapCrossAlignment.center,
                    spacing: AppSpacing.sm,
                    children: [
                      Text(
                        '${_weekdayShort[slot.weekday - 1]} ${slot.start} · ${slot.clientName}',
                        style: const TextStyle(fontSize: 12),
                      ),
                      TextButton(
                        onPressed:
                            appState.canChangeFor(
                              'dienstplan.bearbeiten',
                              slot.employeeId,
                            )
                            ? () => onSubstitute(slot)
                            : null,
                        child: const Text('Vertretung vorschlagen'),
                      ),
                    ],
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

String _employeeName(String? id) =>
    appState.employees.where((e) => e.id == id).firstOrNull?.name ?? 'Kollegen';

class _StateDot extends StatelessWidget {
  const _StateDot(this.state);
  final String state;

  @override
  Widget build(BuildContext context) {
    final color = switch (state) {
      'draft' => NahbarColors.amber,
      'changed' => NahbarColors.blue,
      _ => null,
    };
    if (color == null) return const SizedBox.shrink();
    return Tooltip(
      message: state == 'draft' ? 'Entwurf' : 'Geändert',
      child: Container(
        width: 7,
        height: 7,
        margin: const EdgeInsets.only(left: AppSpacing.xs),
        decoration: BoxDecoration(color: color, shape: BoxShape.circle),
      ),
    );
  }
}

/// Collapsible filter controls above the week view.
class _FilterBar extends StatelessWidget {
  const _FilterBar({
    required this.filter,
    required this.staff,
    required this.onChanged,
  });

  final ScheduleFilter filter;
  final List<Employee> staff;
  final ValueChanged<ScheduleFilter> onChanged;

  @override
  Widget build(BuildContext context) {
    final teams = {
      for (final e in staff)
        if (e.team.isNotEmpty) e.team,
    }.toList()..sort();
    // Clients with a slot in the loaded week stay selectable even when paused.
    final scheduled = {for (final a in appState.assignments) a.clientId};
    final clients = appState.clients.where(
      (c) => c.status == 'active' || scheduled.contains(c.id),
    );
    final services = {
      for (final s in appState.serviceTypes)
        if (s.active) s.name,
    }.toList()..sort();
    Widget field(String key, String label, List<(String, String)> options) {
      // A bookmarked value that no longer exists stays visible and removable.
      final current = filter[key];
      if (current != null && !options.any((o) => o.$1 == current)) {
        options = [...options, (current, 'Nicht verfügbar')];
      }
      if (key != 'status') {
        return SizedBox(
          width: 210,
          child: SearchSelect<String>(
            label: label,
            value: current,
            options: {for (final (value, text) in options) value: text},
            clearLabel: key == 'team' ? 'Alle Teams' : 'Alle',
            onChanged: (value) => onChanged(filter.set(key, value)),
          ),
        );
      }
      return SizedBox(
        width: 210,
        child: DropdownButtonFormField<String?>(
          key: ValueKey('filter-$key-${filter[key]}'),
          isExpanded: true,
          initialValue: current,
          decoration: InputDecoration(labelText: label, isDense: true),
          items: [
            const DropdownMenuItem(value: null, child: Text('Alle')),
            for (final (value, text) in options)
              DropdownMenuItem(
                value: value,
                child: Text(text, overflow: TextOverflow.ellipsis),
              ),
          ],
          onChanged: (value) => onChanged(filter.set(key, value)),
        ),
      );
    }

    return Padding(
      padding: const EdgeInsets.only(bottom: 14),
      child: Container(
        decoration: BoxDecoration(
          color: NahbarColors.paper,
          borderRadius: AppRadius.lg,
          border: Border.all(color: NahbarColors.border),
        ),
        child: ExpansionTile(
          shape: const Border(),
          collapsedShape: const Border(),
          leading: const Icon(Icons.filter_list, size: AppIconSize.md),
          title: const Text('Filter'),
          subtitle: filter.isActive
              ? Text(
                  '${filter.count} aktiv',
                  style: const TextStyle(
                    fontSize: 11,
                    fontWeight: FontWeight.w700,
                    color: NahbarColors.teal,
                  ),
                )
              : null,
          initiallyExpanded: filter.isActive,
          childrenPadding: const EdgeInsets.fromLTRB(
            AppSpacing.lg,
            0,
            AppSpacing.lg,
            AppSpacing.md,
          ),
          expandedAlignment: Alignment.centerLeft,
          children: [
            Wrap(
              spacing: AppSpacing.md,
              runSpacing: AppSpacing.md,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                field('team', 'Team', [for (final t in teams) (t, t)]),
                field('employee', 'Mitarbeiter:in', [
                  for (final e in staff) (e.id, e.name),
                ]),
                field('client', 'Kunde', [
                  for (final c in clients) (c.id, c.name),
                ]),
                field('service', 'Leistung', [
                  for (final s in services) (s, s),
                ]),
                field('status', 'Status', const [
                  ('draft', 'Entwurf'),
                  ('published', 'Veröffentlicht'),
                  ('changed', 'Geändert'),
                ]),
                if (filter.isActive)
                  TextButton(
                    onPressed: () => onChanged(const ScheduleFilter()),
                    child: const Text('Zurücksetzen'),
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

/// Lists the week's visits whose employee has left by then, each with a
/// shortcut to assign a substitute.
class _SubstituteBanner extends StatelessWidget {
  // Not const: it reads appState, so every page rebuild must rebuild it too.
  // ignore: prefer_const_constructors_in_immutables
  _SubstituteBanner({required this.monday});
  final DateTime monday;

  @override
  Widget build(BuildContext context) {
    final open = appState.assignments.where((a) => a.needsSubstitute).toList()
      ..sort(
        (a, b) => a.weekday != b.weekday
            ? a.weekday - b.weekday
            : a.start.compareTo(b.start),
      );
    if (open.isEmpty) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.only(bottom: 14),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
        decoration: BoxDecoration(
          color: NahbarColors.roseSoft,
          borderRadius: AppRadius.lg,
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                const Icon(
                  Icons.person_off_outlined,
                  size: AppIconSize.md,
                  color: NahbarColors.rose,
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: Text(
                    'Vertretung nötig: ${einsaetze(open.length)} nach einem Austritt',
                    style: const TextStyle(
                      fontSize: 12.5,
                      fontWeight: FontWeight.w600,
                      color: NahbarColors.rose,
                    ),
                  ),
                ),
              ],
            ),
            for (final slot in open)
              Wrap(
                crossAxisAlignment: WrapCrossAlignment.center,
                spacing: AppSpacing.sm,
                children: [
                  Text(
                    '${_weekdayShort[slot.weekday - 1]} ${slot.start} · ${slot.clientName} · bisher ${_employeeName(slot.employeeId)}',
                    style: const TextStyle(fontSize: 12),
                  ),
                  if (appState.canChangeFor(
                    'dienstplan.bearbeiten',
                    slot.employeeId,
                  ))
                    TextButton(
                      onPressed: () =>
                          showSubstituteDialog(context, slot, monday),
                      child: const Text('Vertretung zuweisen'),
                    ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

/// The week head's hint at unplanned visits on holidays: how many, and a tap
/// jumps to the first.
class _UnplannedHint extends StatelessWidget {
  // Not const: it reads appState, so every page rebuild must rebuild it too.
  // ignore: prefer_const_constructors_in_immutables
  _UnplannedHint({required this.onTap});
  final VoidCallback onTap;

  static String label(int n) =>
      n == 1 ? '1 ungeplanter Einsatz' : '$n ungeplante Einsätze';

  @override
  Widget build(BuildContext context) {
    final count = appState.assignments.where((a) => a.unplanned).length;
    if (count == 0) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.only(bottom: 14),
      child: Align(
        alignment: Alignment.centerLeft,
        child: Tooltip(
          message: 'Zum ersten ungeplanten Einsatz springen',
          child: InkWell(
            key: const Key('unplanned-hint'),
            borderRadius: AppRadius.xl,
            onTap: onTap,
            child: StatusChip(
              label(count),
              NahbarColors.amber,
              soft: NahbarColors.amberSoft,
            ),
          ),
        ),
      ),
    );
  }
}

/// Summarises the publish state of the loaded week.
class _PublishBanner extends StatelessWidget {
  // Not const: it reads appState, so every page rebuild must rebuild it too.
  // ignore: prefer_const_constructors_in_immutables
  _PublishBanner();

  @override
  Widget build(BuildContext context) {
    final drafts = appState.assignments
        .where((a) => a.publishState == 'draft')
        .length;
    final changed = appState.assignments
        .where((a) => a.publishState == 'changed')
        .length;
    final anyPublished = appState.assignments.any(
      (a) => a.publishState == 'published',
    );
    final String text;
    final Color color;
    final Color soft;
    final IconData icon;
    final reminder = appState.planReminder;
    final overdue = reminder.contains('überfällig');
    if (drafts > 0) {
      // The API's reminder counts the drafts in the planner's scope and names
      // the Thursday deadline; before the Wednesday there is none.
      text =
          '${reminder.isEmpty ? '${einsaetze(drafts)} noch nicht veröffentlicht' : reminder}'
          '${changed > 0 ? ' · $changed geändert' : ''}';
      color = overdue ? NahbarColors.rose : NahbarColors.amber;
      soft = overdue ? NahbarColors.roseSoft : NahbarColors.amberSoft;
      icon = Icons.edit_note;
    } else if (changed > 0) {
      text = '${einsaetze(changed)} geändert – bitte erneut veröffentlichen';
      color = NahbarColors.blue;
      soft = NahbarColors.blue.withValues(alpha: 0.1);
      icon = Icons.sync_problem_outlined;
    } else if (anyPublished) {
      text = 'Woche veröffentlicht';
      color = NahbarColors.green;
      soft = NahbarColors.greenSoft;
      icon = Icons.check_circle_outline;
    } else {
      return const SizedBox.shrink();
    }
    return Padding(
      padding: const EdgeInsets.only(bottom: 14),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
        decoration: BoxDecoration(color: soft, borderRadius: AppRadius.lg),
        child: Row(
          children: [
            Icon(icon, size: AppIconSize.md, color: color),
            const SizedBox(width: 10),
            Expanded(
              child: Text(
                text,
                style: TextStyle(
                  fontSize: 12.5,
                  fontWeight: FontWeight.w600,
                  color: color,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

DateTime _mondayOf(DateTime date) =>
    DateTime(date.year, date.month, date.day - (date.weekday - 1));

/// Offers what a planner can do with the visit behind [slot].
void showSlotActions(BuildContext context, Assignment slot, DateTime monday) {
  final canEditPlan = appState.canChangeFor(
    'dienstplan.bearbeiten',
    slot.employeeId,
  );
  final canEditHint =
      slot.visitId != null &&
      appState.canChangeFor('einsaetze.hinweisen', slot.employeeId);
  final canResolve =
      slot.unplanned &&
      slot.visitId != null &&
      appState.canChangeFor('einsaetze.umplanen', slot.employeeId);
  if (!canEditPlan && !canEditHint && !canResolve) return;
  final showBesonderheiten =
      slot.visitId != null && (canEditPlan || canEditHint);
  showDialog(
    context: context,
    builder: (dialogContext) => SimpleDialog(
      title: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            '${slot.clientName} · ${weekdayNames[slot.weekday - 1]} ${slot.start}–${slot.end}',
            style: const TextStyle(fontSize: 15),
          ),
          const SizedBox(height: AppSpacing.xs),
          StatusChip.rhythm(slot.rhythm.shortText),
          if (slot.unplanned) ...[
            const SizedBox(height: AppSpacing.xs),
            const StatusChip.unplanned(),
          ],
          if (slot.doubleStaffed) ...[
            const SizedBox(height: AppSpacing.xs),
            if (slot.partnerMissing)
              const StatusChip.partnerMissing()
            else
              StatusChip.doubleStaffed(slot.partnerFirstName),
          ],
        ],
      ),
      children: [
        if (showBesonderheiten)
          VisitBesonderheiten(
            visitId: slot.visitId!,
            officeText: slot.teamHint,
          ),
        if (canResolve) ...[
          SimpleDialogOption(
            onPressed: () {
              Navigator.pop(dialogContext);
              runApiAction(
                context,
                () => appState.resolveUnplanned(slot, 'keep'),
              );
            },
            child: const Text('Am Feiertag stattfinden lassen'),
          ),
          SimpleDialogOption(
            onPressed: () {
              Navigator.pop(dialogContext);
              showMoveDialog(context, slot, monday);
            },
            child: const Text('Verschieben'),
          ),
          SimpleDialogOption(
            onPressed: () async {
              Navigator.pop(dialogContext);
              final ok = await confirmAction(
                context,
                title: 'Einsatz absagen?',
                message:
                    '${slot.clientName} wird für den Feiertag abgesagt, ohne Ausfallgebühr.',
                confirmLabel: 'Absagen',
              );
              if (ok && context.mounted) {
                await runApiAction(
                  context,
                  () => appState.resolveUnplanned(slot, 'cancel'),
                );
              }
            },
            child: const Text('Absagen'),
          ),
          const Divider(),
        ],
        if (canEditPlan && slot.clientNeedsCall)
          ListTile(
            leading: const Icon(
              Icons.phone_outlined,
              color: NahbarColors.amber,
            ),
            title: Text(
              'Kunde bitte telefonisch informieren: ${slot.clientPhone}',
              style: AppText.small,
            ),
            subtitle: const Text('Kein App-Zugang für diesen Kunden.'),
            trailing: TextButton(
              onPressed: () => runApiAction(
                context,
                () => appState.markClientInformed(slot),
              ),
              child: const Text('Kunde informiert'),
            ),
            onTap: () => showClientCallDialog(context, slot),
          ),
        if (canEditPlan)
          SimpleDialogOption(
            onPressed: () {
              Navigator.pop(dialogContext);
              showMoveDialog(context, slot, monday);
            },
            child: const Text('Bearbeiten/Verschieben'),
          ),
        if (canEditPlan)
          SimpleDialogOption(
            onPressed: () {
              Navigator.pop(dialogContext);
              showSubstituteDialog(context, slot, monday);
            },
            child: const Text('Vertretung zuweisen'),
          ),
        if (canEditPlan && (!slot.doubleStaffed || slot.partnerMissing))
          SimpleDialogOption(
            onPressed: () {
              Navigator.pop(dialogContext);
              showSecondEmployeeDialog(context, slot, monday);
            },
            child: const Text('2. Kraft hinzufügen'),
          ),
        if (canEditHint)
          SimpleDialogOption(
            onPressed: () {
              Navigator.pop(dialogContext);
              showDialog<bool>(
                context: context,
                builder: (_) => _VisitHintDialog(slot),
              );
            },
            child: const Text('Besonderheit bearbeiten'),
          ),
        if (appState.canViewChangeLog)
          SimpleDialogOption(
            onPressed: () {
              Navigator.pop(dialogContext);
              showHistoryDialog(
                context,
                title: 'Verlauf · ${slot.clientName}',
                entity: 'assignment',
                entityId: slot.id,
              );
            },
            child: const Text('Verlauf'),
          ),
        if (slot.visitId case final visitId?)
          SimpleDialogOption(
            onPressed: () {
              Navigator.pop(dialogContext);
              showVisitAttachments(
                context,
                visitId: visitId,
                title: 'Fotos und Sprachmemos · ${slot.clientName}',
              );
            },
            child: const Text('Fotos und Sprachmemos'),
          ),
      ],
    ),
  );
}

/// Lets a planner give the series of [slot] a second carer: the open seat of
/// a double staffing, or a partner for a series one carer serves alone.
void showSecondEmployeeDialog(
  BuildContext context,
  Assignment slot,
  DateTime monday,
) {
  if (!appState.can('dienstplan.bearbeiten')) return;
  showDialog<bool>(
    context: context,
    builder: (_) => _SecondEmployeeDialog(slot: slot, monday: monday),
  );
}

class _SecondEmployeeDialog extends StatefulWidget {
  const _SecondEmployeeDialog({required this.slot, required this.monday});
  final Assignment slot;
  final DateTime monday;

  @override
  State<_SecondEmployeeDialog> createState() => _SecondEmployeeDialogState();
}

class _SecondEmployeeDialogState extends State<_SecondEmployeeDialog>
    with SaveFlow<_SecondEmployeeDialog> {
  Employee? _second;

  @override
  Widget build(BuildContext context) {
    final slot = widget.slot;
    final staff = _planningStaff(appState, widget.monday);
    return FormDialog(
      title: '2. Kraft hinzufügen',
      saveLabel: 'Hinzufügen',
      saving: saving,
      error: error,
      onSave: () => submit({
        if (_second == null) 'employeeId': 'Wähle die 2. Kraft.',
      }, () => appState.addSecondEmployee(slot, _second!)),
      children: [
        Text(
          '${slot.clientName} · ${weekdayNames[slot.weekday - 1]} '
          '${slot.start}–${slot.end}',
          style: const TextStyle(fontWeight: FontWeight.w600),
        ),
        Text('Bisher: ${_employeeName(slot.employeeId)}', style: AppText.small),
        SearchSelect<Employee>(
          key: const Key('second-employee'),
          label: '2. Kraft',
          value: _second,
          options: {
            for (final e in staff)
              if (e.id != slot.employeeId) e: e.name,
          },
          errorText: fieldError('employeeId'),
          onChanged: saving ? null : (e) => setState(() => _second = e),
        ),
      ],
    );
  }
}

class _VisitHintDialog extends StatefulWidget {
  const _VisitHintDialog(this.slot);
  final Assignment slot;

  @override
  State<_VisitHintDialog> createState() => _VisitHintDialogState();
}

class _VisitHintDialogState extends State<_VisitHintDialog>
    with SaveFlow<_VisitHintDialog> {
  late final _hint = TextEditingController(text: widget.slot.teamHint);

  @override
  void dispose() {
    _hint.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => FormDialog(
    title: 'Besonderheit bearbeiten',
    saveLabel: 'Speichern',
    saving: saving,
    error: error,
    history: (entity: 'visit', id: widget.slot.visitId!),
    onSave: () => submit({
      if (_hint.text.runes.length > hintMaxLength) 'hint': hintLengthError,
    }, () => appState.updateVisitHint(widget.slot, _hint.text.trim())),
    children: [
      TextField(
        controller: _hint,
        minLines: 2,
        maxLines: 5,
        maxLength: hintMaxLength,
        decoration: InputDecoration(
          labelText: 'Besonderheit vom Büro',
          errorText: fieldError('hint'),
        ),
      ),
    ],
  );
}

/// Moves a visit or its series to another day, time or employee.
void showMoveDialog(
  BuildContext context,
  Assignment slot,
  DateTime monday, {
  AppState? state,
}) {
  final app = state ?? appState;
  final staff = _planningStaff(app, monday);
  final live = app.connected;
  final messenger = ScaffoldMessenger.of(context);
  var employeeId = slot.employeeId;
  var weekday = slot.weekday;
  var start = slot.start;
  var end = slot.end;
  // Without a visit in the loaded week only the series can change.
  var scope = live && slot.visitId == null ? MoveScope.series : MoveScope.visit;
  // A split starts after the series began and not in the past.
  final today = DateUtils.dateOnly(DateTime.now());
  final seriesStart = DateTime.tryParse(slot.validFrom);
  var firstSplit = seriesStart == null
      ? today
      : DateTime(seriesStart.year, seriesStart.month, seriesStart.day + 1);
  if (firstSplit.isBefore(today)) firstSplit = today;
  final seriesEnd = DateTime.tryParse(slot.validTo);
  final lastSplit = seriesEnd ?? DateTime(today.year + 2, 12, 31);
  final slotDay = DateTime(
    monday.year,
    monday.month,
    monday.day + slot.weekday - 1,
  );
  var splitFrom = slotDay.isBefore(firstSplit)
      ? firstSplit
      : slotDay.isAfter(lastSplit)
      ? lastSplit
      : slotDay;
  final canSplit = !firstSplit.isAfter(lastSplit);
  final storedRhythm = slot.rhythm;
  var rhythm = storedRhythm;
  var saving = false;
  String? problem;

  showDialog(
    context: context,
    builder: (dialogContext) => StatefulBuilder(
      builder: (context, setDialogState) => AlertDialog(
        title: const Text('Termin bearbeiten'),
        scrollable: true,
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 460),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                '${slot.clientName} · ${slot.serviceName}',
                style: const TextStyle(fontWeight: FontWeight.w600),
              ),
              const SizedBox(height: AppSpacing.md),
              SearchSelect<Employee>(
                label: 'Mitarbeiter:in',
                value: staff.where((e) => e.id == employeeId).firstOrNull,
                options: {
                  for (final e in staff)
                    if (e.id != slot.partnerEmployeeId) e: e.name,
                },
                onChanged: saving
                    ? null
                    : (e) => setDialogState(
                        () => employeeId = e?.id ?? employeeId,
                      ),
              ),
              const SizedBox(height: 10),
              if (!live || scope == MoveScope.visit) ...[
                DropdownButtonFormField<int>(
                  isExpanded: true,
                  initialValue: weekday,
                  decoration: const InputDecoration(labelText: 'Wochentag'),
                  items: [
                    for (var i = 1; i <= (live ? 7 : 5); i++)
                      DropdownMenuItem(
                        value: i,
                        child: Text(
                          '${weekdayNames[i - 1]}, ${dateShort(DateTime(monday.year, monday.month, monday.day + i - 1))}',
                        ),
                      ),
                  ],
                  onChanged: saving
                      ? null
                      : (v) => setDialogState(() => weekday = v ?? weekday),
                ),
                const SizedBox(height: 10),
              ],
              Row(
                children: [
                  Expanded(
                    child: TextFormField(
                      initialValue: start,
                      decoration: const InputDecoration(labelText: 'Von'),
                      onChanged: (v) => start = v,
                    ),
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: TextFormField(
                      initialValue: end,
                      decoration: const InputDecoration(labelText: 'Bis'),
                      onChanged: (v) => end = v,
                    ),
                  ),
                ],
              ),
              if (live) ...[
                const SizedBox(height: 6),
                RadioGroup<MoveScope>(
                  groupValue: scope,
                  onChanged: (v) => setDialogState(() => scope = v ?? scope),
                  child: Column(
                    children: [
                      RadioListTile<MoveScope>(
                        value: MoveScope.visit,
                        enabled: slot.visitId != null && !saving,
                        contentPadding: EdgeInsets.zero,
                        title: const Text('Nur dieser Termin'),
                      ),
                      RadioListTile<MoveScope>(
                        value: MoveScope.series,
                        enabled: !saving,
                        contentPadding: EdgeInsets.zero,
                        title: const Text('Ganze Serie ab jetzt'),
                        subtitle: const Text(
                          'Ändert die Serie: alle geplanten Termine ab jetzt werden neu erzeugt, bereits gelaufene bleiben.',
                        ),
                      ),
                      RadioListTile<MoveScope>(
                        value: MoveScope.fromDate,
                        enabled: canSplit && !saving,
                        contentPadding: EdgeInsets.zero,
                        title: const Text('Ab Datum ändern'),
                        subtitle: const Text(
                          'Die Serie endet am Vortag, ab dem Datum gilt eine neue Serie. Einzeln geänderte Termine bleiben.',
                        ),
                      ),
                    ],
                  ),
                ),
              ],
              if (live && scope != MoveScope.visit) ...[
                const SizedBox(height: 10),
                SeriesRhythmFields(
                  value: rhythm,
                  defaultStartWeek: _mondayOf(
                    scope == MoveScope.fromDate ? splitFrom : slotDay,
                  ),
                  previewFrom: scope == MoveScope.fromDate
                      ? splitFrom
                      : (slotDay.isBefore(today) ? today : slotDay),
                  onChanged: saving
                      ? null
                      : (v) => setDialogState(() => rhythm = v),
                ),
                const SizedBox(height: 10),
              ],
              if (scope == MoveScope.fromDate)
                DateField(
                  label: 'Ändern ab',
                  value: splitFrom,
                  valuePrefix: 'Ab',
                  firstDate: firstSplit,
                  lastDate: lastSplit,
                  onChanged: saving
                      ? null
                      : (picked) {
                          if (picked != null) {
                            setDialogState(() => splitFrom = picked);
                          }
                        },
                ),
              if (problem != null) ...[
                const SizedBox(height: 10),
                Text(
                  problem!,
                  style: const TextStyle(
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                    color: NahbarColors.rose,
                  ),
                ),
              ],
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
                    if (!_validTimes(start, end)) {
                      setDialogState(() => problem = _timeHint);
                      return;
                    }
                    setDialogState(() {
                      saving = true;
                      problem = null;
                    });
                    try {
                      final seriesWeekday =
                          scope != MoveScope.visit && rhythm != storedRhythm
                          ? rhythm.weekdayFor(
                              scope == MoveScope.fromDate ? splitFrom : slotDay,
                            )
                          : weekday;
                      final warnings = await app.moveAssignment(
                        slot,
                        date: DateTime(
                          monday.year,
                          monday.month,
                          monday.day + seriesWeekday - 1,
                        ),
                        start: start,
                        end: end,
                        employeeId: employeeId,
                        scope: scope,
                        splitFrom: splitFrom,
                        rhythm:
                            scope != MoveScope.visit && rhythm != storedRhythm
                            ? rhythm
                            : null,
                      );
                      if (!dialogContext.mounted) return;
                      Navigator.pop(dialogContext);
                      showNotice(
                        context,
                        'Termin gespeichert.',
                        kind: NoticeKind.success,
                        warnings: warnings,
                        messenger: messenger,
                      );
                    } on ApiError catch (error) {
                      if (!dialogContext.mounted) return;
                      setDialogState(() {
                        saving = false;
                        problem = error.message;
                      });
                    } catch (_) {
                      if (!dialogContext.mounted) return;
                      setDialogState(() {
                        saving = false;
                        problem = 'Der Termin konnte nicht gespeichert werden.';
                      });
                    }
                  },
            child: Text(saving ? 'Wird gespeichert …' : 'Speichern'),
          ),
        ],
      ),
    ),
  );
}

/// Lets a planner hand the visit behind [slot] to a colleague.
void showSubstituteDialog(
  BuildContext context,
  Assignment slot,
  DateTime monday,
) {
  if (!appState.canChangeFor('dienstplan.bearbeiten', slot.employeeId)) return;
  showDialog(
    context: context,
    builder: (_) => _SubstituteDialog(slot: slot, monday: monday),
  );
}

/// Ranks the available substitutes for [slot], names the reasons and warnings,
/// and explains an empty list instead of offering every active employee.
class _SubstituteDialog extends StatefulWidget {
  const _SubstituteDialog({required this.slot, required this.monday});
  final Assignment slot;
  final DateTime monday;

  @override
  State<_SubstituteDialog> createState() => _SubstituteDialogState();
}

class _SubstituteDialogState extends State<_SubstituteDialog> {
  late final Future<SubstituteSuggestions> _suggestions = appState
      .substituteSuggestions(widget.slot);
  String? _selected;
  bool _saving = false;
  String? _problem;

  static const _days = ['Mo', 'Di', 'Mi', 'Do', 'Fr', 'Sa', 'So'];

  bool get _hasVisit => !appState.connected || widget.slot.visitId != null;

  Future<void> _assign() async {
    final employee = appState.employees
        .where((e) => e.id == _selected)
        .firstOrNull;
    if (employee == null) return;
    final messenger = ScaffoldMessenger.of(context);
    final navigator = Navigator.of(context);
    setState(() {
      _saving = true;
      _problem = null;
    });
    try {
      final result = await appState.substituteVisit(widget.slot, employee);
      if (!mounted) return;
      navigator.pop();
      final visit = result.visit;
      if (visit != null &&
          !visit.clientHasApp &&
          visit.clientPhone.isNotEmpty) {
        showClientCallDialog(
          navigator.context,
          widget.slot,
          phone: visit.clientPhone,
        );
        return;
      }
      showNotice(
        context,
        'Vertretung zugewiesen.',
        kind: NoticeKind.success,
        warnings: result.warnings,
        messenger: messenger,
      );
    } on ApiError catch (error) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _problem = error.message;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final slot = widget.slot;
    return AlertDialog(
      title: const Text('Vertretung zuweisen'),
      scrollable: true,
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 460),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              '${slot.clientName} · ${_days[slot.weekday - 1]} ${slot.start}–${slot.end}',
              style: const TextStyle(fontWeight: FontWeight.w600),
            ),
            const SizedBox(height: AppSpacing.xs),
            Text(
              'Bisher: ${_employeeName(slot.employeeId)}',
              style: AppText.small,
            ),
            const SizedBox(height: AppSpacing.md),
            if (!_hasVisit)
              const Text(
                'Für diesen Einsatz gibt es in dieser Woche noch keinen Termin.',
                style: AppText.small,
              )
            else
              FutureBuilder<SubstituteSuggestions>(
                future: _suggestions,
                builder: (context, snapshot) {
                  if (snapshot.connectionState != ConnectionState.done) {
                    return const Text(
                      'Vertretungen werden gesucht …',
                      style: AppText.small,
                    );
                  }
                  if (snapshot.hasError) {
                    return const Text(
                      'Vertretungen konnten nicht geladen werden.',
                      style: AppText.small,
                    );
                  }
                  final answer = snapshot.data!;
                  if (answer.noWishes) {
                    return const Text(
                      'Kunde wünscht keine Vertretung',
                      style: AppText.small,
                    );
                  }
                  if (answer.items.isEmpty) {
                    return Text(
                      answer.hint.isEmpty
                          ? 'Keine Vertretung verfügbar'
                          : answer.hint,
                      style: AppText.small,
                    );
                  }
                  final suggestions = {
                    for (final item in answer.items) item.employeeId: item,
                  };
                  final selected = suggestions[_selected];
                  return Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      SearchSelect<String>(
                        label: 'Vertretung',
                        value: _selected,
                        options: {
                          for (final item in answer.items)
                            item.employeeId: item.employeeName,
                        },
                        optionBuilder: (id) =>
                            SuggestionDetails(suggestion: suggestions[id]!),
                        onChanged: _saving
                            ? null
                            : (id) => setState(() {
                                _selected = id;
                                _problem = null;
                              }),
                      ),
                      if (selected != null) ...[
                        const SizedBox(height: AppSpacing.sm),
                        SuggestionDetails(suggestion: selected),
                      ],
                    ],
                  );
                },
              ),
            if (_problem != null) ...[
              const SizedBox(height: 10),
              Text(
                _problem!,
                style: const TextStyle(
                  fontSize: 12,
                  fontWeight: FontWeight.w600,
                  color: NahbarColors.rose,
                ),
              ),
            ],
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: _saving ? null : () => Navigator.pop(context),
          child: const Text('Abbrechen'),
        ),
        FilledButton(
          onPressed: _saving || !_hasVisit || _selected == null
              ? null
              : _assign,
          child: Text(_saving ? 'Wird gespeichert …' : 'Zuweisen'),
        ),
      ],
    );
  }
}

/// Tells the office that a client without app access still needs a call after
/// a substitute took over, and records when the call happened.
void showClientCallDialog(
  BuildContext context,
  Assignment slot, {
  String? phone,
}) {
  final number = phone == null || phone.isEmpty ? slot.clientPhone : phone;
  var saving = false;
  showDialog<void>(
    context: context,
    builder: (dialogContext) => StatefulBuilder(
      builder: (context, setDialogState) => AlertDialog(
        title: const Text('Kunde bitte telefonisch informieren'),
        content: Text(
          number.isEmpty
              ? 'Der Kunde hat keinen App-Zugang. Bitte rufen Sie ihn an.'
              : 'Kunde bitte telefonisch informieren: $number',
        ),
        actions: [
          TextButton(
            onPressed: saving ? null : () => Navigator.pop(dialogContext),
            child: const Text('Später'),
          ),
          FilledButton(
            onPressed: saving
                ? null
                : () async {
                    setDialogState(() => saving = true);
                    try {
                      await appState.markClientInformed(slot);
                      if (!dialogContext.mounted) return;
                      Navigator.pop(dialogContext);
                    } on ApiError catch (error) {
                      if (!dialogContext.mounted) return;
                      setDialogState(() => saving = false);
                      showNotice(
                        context,
                        error.message,
                        kind: NoticeKind.error,
                      );
                    }
                  },
            child: Text(saving ? 'Wird gespeichert …' : 'Kunde informiert'),
          ),
        ],
      ),
    ),
  );
}

/// How many clients the series leave open in the shown week; opens the list.
/// Stays out of the way while the figure loads or when it cannot be read.
class _OpenDemandCard extends StatefulWidget {
  const _OpenDemandCard({required this.monday});

  final DateTime monday;

  @override
  State<_OpenDemandCard> createState() => _OpenDemandCardState();
}

class _OpenDemandCardState extends State<_OpenDemandCard> {
  int? _count;
  int _generation = 0;
  int _plan = 0;

  /// Changes whenever the loaded series do, so the figure follows an edit.
  int get _planVersion => Object.hashAll([
    for (final a in appState.assignments)
      Object.hash(
        a.id,
        a.employeeId,
        a.weekday,
        a.start,
        a.end,
        a.validFrom,
        a.validTo,
        a.intervalWeeks,
      ),
    for (final c in appState.clients) c.careDemand,
  ]);

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(_OpenDemandCard oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.monday != widget.monday || _plan != _planVersion) _load();
  }

  Future<void> _load() async {
    final generation = ++_generation;
    _plan = _planVersion;
    try {
      final rows = await appState.openDemand(widget.monday);
      if (mounted && generation == _generation) {
        setState(() => _count = rows.length);
      }
    } on Exception {
      if (mounted && generation == _generation) setState(() => _count = null);
    }
  }

  @override
  Widget build(BuildContext context) {
    final count = _count;
    if (count == null) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.lg),
      child: Align(
        alignment: Alignment.centerLeft,
        child: SizedBox(
          width: 250,
          child: InkWell(
            key: const Key('open-demand-card'),
            borderRadius: AppRadius.xl,
            onTap: () => context.go(OpenDemandPage.location(widget.monday)),
            child: KpiCard(
              label: 'Offener Bedarf',
              value: count == 1 ? '1 Kunde' : '$count Kunden',
              icon: Icons.assignment_late_outlined,
              color: count == 0 ? NahbarColors.teal : NahbarColors.amber,
              footnote: 'Serien decken den Bedarf nicht',
            ),
          ),
        ),
      ),
    );
  }
}
