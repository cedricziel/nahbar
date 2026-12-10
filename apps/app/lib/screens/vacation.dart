import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../access.dart';
import '../api_mapping.dart';
import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import '../year_planner.dart';

/// The two views of the vacation page.
enum VacationView {
  month('Monat'),
  year('Jahr');

  const VacationView(this.label);
  final String label;

  /// The `view` query parameter; the month calendar is the default.
  static VacationView parse(String? value) => value == 'jahr' ? year : month;

  String get key => this == year ? 'jahr' : 'monat';
}

class VacationPage extends StatefulWidget {
  /// [month] is the month the absence calendar opens at (default: the current
  /// one). [view] and [year] choose the year planner; without a year the
  /// current one counts, where [today] defaults to the real day.
  const VacationPage({
    super.key,
    this.month,
    this.view = VacationView.month,
    this.year,
    this.today,
  });

  final DateTime? month;
  final VacationView view;
  final int? year;
  final DateTime? today;

  @override
  State<VacationPage> createState() => _VacationPageState();
}

class _VacationPageState extends State<VacationPage> {
  /// Keeps the calendar's month, selection and filter when the layout switches
  /// between the stacked and the side-by-side arrangement.
  final _calendarKey = GlobalKey();

  late VacationView _view = widget.view;
  late int _year = widget.year ?? _today.year;
  String? _team = appState.teamFilter.isEmpty ? null : appState.teamFilter;

  DateTime get _today => DateUtils.dateOnly(widget.today ?? DateTime.now());

  @override
  void initState() {
    super.initState();
    appState.loadHolidays(_year);
  }

  @override
  void didUpdateWidget(VacationPage old) {
    super.didUpdateWidget(old);
    if (old.view != widget.view || old.year != widget.year) {
      _view = widget.view;
      _year = widget.year ?? _today.year;
      appState.loadHolidays(_year);
    }
  }

  /// Shows [view] and [year] and mirrors them in the path, so a link or a
  /// reload lands on the same view.
  void _show(VacationView view, int year) {
    setState(() {
      _view = view;
      _year = year;
    });
    appState.loadHolidays(year);
    GoRouter.maybeOf(context)?.go(
      view == VacationView.year
          ? '/vacation?view=${view.key}&year=$year'
          : '/vacation',
    );
  }

  Widget _viewSwitch() => SegmentedButton<VacationView>(
    key: const Key('vacation-view'),
    showSelectedIcon: false,
    segments: [
      for (final v in VacationView.values)
        ButtonSegment(value: v, label: Text(v.label)),
    ],
    selected: {_view},
    onSelectionChanged: (v) => _show(v.single, _year),
  );

  /// Opens an absence of the planner with the actions the page offers for it:
  /// decide an open request, withdraw or cancel it. A sick note shows neither
  /// reason nor note.
  Future<void> _openAbsence(Absence a) {
    final decide =
        a.status == 'requested' &&
        appState.canChangeFor('abwesenheiten.freigeben', a.employeeId);
    final cancel = a.canCancel(DateUtils.dateOnly(DateTime.now()));
    return showDialog<void>(
      context: context,
      builder: (dialog) {
        void run(Future<void> Function() action) {
          Navigator.pop(dialog);
          runApiAction(context, action);
        }

        return AlertDialog(
          key: const Key('planner-absence'),
          title: Text(a.employeeName),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            spacing: AppSpacing.sm,
            children: [
              Wrap(
                spacing: AppSpacing.sm,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [Text(a.typeLabel), _absenceStatusChip(a)],
              ),
              Text('${dateDe(a.start)} – ${dateDe(a.end)}'),
              Text('${a.days.toStringAsFixed(0)} Tage', style: AppText.small),
            ],
          ),
          actions: [
            if (decide) ...[
              OutlinedButton(
                key: const Key('planner-reject'),
                onPressed: () => run(() => appState.rejectAbsence(a.id)),
                style: OutlinedButton.styleFrom(
                  foregroundColor: NahbarColors.rose,
                ),
                child: const Text('Ablehnen'),
              ),
              FilledButton(
                key: const Key('planner-approve'),
                onPressed: () => run(() => appState.approveAbsence(a.id)),
                child: const Text('Genehmigen'),
              ),
            ],
            if (cancel)
              TextButton(
                key: ValueKey('cancel-${a.id}'),
                onPressed: () => run(() => appState.cancelAbsence(a.id)),
                style: TextButton.styleFrom(foregroundColor: NahbarColors.rose),
                child: Text(
                  a.status == 'requested' ? 'Zurückziehen' : 'Stornieren',
                ),
              ),
            TextButton(
              onPressed: () => Navigator.pop(dialog),
              child: const Text('Schließen'),
            ),
          ],
        );
      },
    );
  }

  /// Whoever reads the absences of others sees every employee of the team
  /// filter; a carer sees only the own row, as in the month calendar.
  bool get _readsOthers =>
      appState.can('abwesenheiten.lesen', scope: Scope.team);

  List<Employee> _plannerEmployees() {
    final own = appState.currentUser?.employeeId;
    return [
      for (final e in appState.employees)
        if ((_readsOthers || e.id == own) && (_team == null || e.team == _team))
          e,
    ];
  }

  List<Widget> _teamFilter() {
    final teams = {for (final e in appState.employees) e.team}.toList()..sort();
    if (!_readsOthers || teams.length < 2) return const [];
    return [
      SearchSelect<String>(
        label: 'Team',
        key: const Key('planner-team'),
        value: _team,
        options: {for (final team in teams) team: team},
        clearLabel: 'Alle Teams',
        onChanged: (value) {
          appState.rememberTeamFilter(value ?? '');
          setState(() => _team = value);
        },
      ),
      const SizedBox(height: AppSpacing.md),
    ];
  }

  Widget _yearView() => SingleChildScrollView(
    padding: const EdgeInsets.all(AppSpacing.xl),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PageHeader(
          title: 'Urlaub & Abwesenheit',
          subtitle: 'Abwesenheiten aller Mitarbeitenden im Jahr',
          actions: [_viewSwitch()],
        ),
        const SizedBox(height: 18),
        SectionCard(
          title: 'Jahresplaner',
          subtitle: '$_year',
          action: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              IconButton(
                key: const Key('year-prev'),
                tooltip: 'Vorheriges Jahr',
                onPressed: () => _show(_view, _year - 1),
                icon: const Icon(Icons.chevron_left, size: AppIconSize.md),
              ),
              TextButton(
                key: const Key('year-today'),
                onPressed: () => _show(_view, _today.year),
                child: const Text('Dieses Jahr'),
              ),
              IconButton(
                key: const Key('year-next'),
                tooltip: 'Nächstes Jahr',
                onPressed: () => _show(_view, _year + 1),
                icon: const Icon(Icons.chevron_right, size: AppIconSize.md),
              ),
            ],
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              ..._teamFilter(),
              YearPlanner(
                year: _year,
                employees: _plannerEmployees(),
                absences: appState.absences,
                holiday: appState.holidayName,
                today: _today,
                onOpen: _openAbsence,
              ),
            ],
          ),
        ),
      ],
    ),
  );

  @override
  Widget build(BuildContext context) {
    if (_view == VacationView.year) return _yearView();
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
              _viewSwitch(),
              OutlinedButton.icon(
                onPressed: () => Scrollable.ensureVisible(
                  _calendarKey.currentContext!,
                  duration: const Duration(milliseconds: 300),
                ),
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
              final calendar = _CalendarCard(
                key: _calendarKey,
                initialMonth: widget.month,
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
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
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
              if (absence.status == 'requested' &&
                  appState.canChangeFor(
                    'abwesenheiten.freigeben',
                    absence.employeeId,
                  )) ...[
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
          _ConflictPanel(key: ValueKey(absence.id), absence: absence),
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

/// Shows planners which visits of the absent employee need a substitute.
/// Open requests load it at once so the impact is visible before approving;
/// approved absences load it on demand.
class _ConflictPanel extends StatefulWidget {
  const _ConflictPanel({super.key, required this.absence});
  final Absence absence;

  @override
  State<_ConflictPanel> createState() => _ConflictPanelState();
}

class _ConflictPanelState extends State<_ConflictPanel> {
  static const _shown = 5;
  Future<List<AffectedVisit>>? _visits;

  @override
  void initState() {
    super.initState();
    if (widget.absence.status == 'requested' && _relevant) _load();
  }

  /// Only planners see the panel, and only until the absence is over.
  bool get _relevant =>
      appState.canChangeFor(
        'abwesenheiten.freigeben',
        widget.absence.employeeId,
      ) &&
      widget.absence.canCancel(DateUtils.dateOnly(DateTime.now()));

  void _load() {
    _visits = appState.affectedVisits(widget.absence);
  }

  /// Opens the schedule on the week of the first affected visit.
  Future<void> _openSchedule(DateTime firstVisit) async {
    final monday = DateUtils.dateOnly(
      firstVisit.subtract(Duration(days: firstVisit.weekday - 1)),
    );
    final loaded = await runApiAction(
      context,
      () => appState.loadSchedule(monday),
    );
    if (loaded && mounted) context.go('/schedule');
  }

  @override
  Widget build(BuildContext context) {
    final absence = widget.absence;
    if (!_relevant) return const SizedBox.shrink();
    final visits = _visits;
    if (visits == null) {
      return Align(
        alignment: Alignment.centerLeft,
        child: TextButton(
          key: ValueKey('check-${absence.id}'),
          onPressed: () => setState(_load),
          child: const Text('Betroffene Einsätze prüfen'),
        ),
      );
    }
    return Container(
      key: ValueKey('conflicts-${absence.id}'),
      margin: const EdgeInsets.only(top: 8),
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        color: NahbarColors.sand,
        borderRadius: BorderRadius.circular(10),
      ),
      child: FutureBuilder<List<AffectedVisit>>(
        future: visits,
        builder: (context, snapshot) {
          // A retry keeps the previous error until it completes.
          if (snapshot.connectionState != ConnectionState.done) {
            return const Text(
              'Einsätze werden geprüft …',
              style: AppText.small,
            );
          }
          if (snapshot.hasError) {
            return Row(
              children: [
                const Expanded(
                  child: Text(
                    'Betroffene Einsätze konnten nicht geladen werden.',
                    style: AppText.small,
                  ),
                ),
                TextButton(
                  key: ValueKey('retry-${absence.id}'),
                  onPressed: () => setState(_load),
                  child: const Text('Erneut versuchen'),
                ),
              ],
            );
          }
          final items = snapshot.data!;
          if (items.isEmpty) {
            return const Text('Keine Einsätze betroffen', style: AppText.small);
          }
          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                items.length == 1
                    ? '1 Einsatz betroffen'
                    : '${items.length} Einsätze betroffen',
                style: const TextStyle(
                  fontSize: 12.5,
                  fontWeight: FontWeight.w700,
                  color: NahbarColors.amber,
                ),
              ),
              for (final v in items.take(_shown))
                Padding(
                  padding: const EdgeInsets.only(top: 3),
                  child: Text(
                    '${dateShort(v.start)} ${timeDe(v.start)}–${timeDe(v.end)} · ${v.clientName} · ${v.serviceName}',
                    style: AppText.small,
                  ),
                ),
              if (items.length > _shown)
                Padding(
                  padding: const EdgeInsets.only(top: 3),
                  child: Text(
                    '+ ${items.length - _shown} weitere',
                    style: AppText.small,
                  ),
                ),
              const SizedBox(height: 6),
              Text(
                absence.status == 'requested'
                    ? 'Vor der Genehmigung Vertretungen im Dienstplan zuweisen.'
                    : 'Vertretungen im Dienstplan zuweisen.',
                style: AppText.small,
              ),
              const SizedBox(height: 6),
              OutlinedButton(
                key: ValueKey('substitute-${absence.id}'),
                onPressed: () => _openSchedule(items.first.start),
                child: const Text('Vertretung zuweisen'),
              ),
            ],
          );
        },
      ),
    );
  }
}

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

DateTime _firstOfMonth(DateTime d) => DateTime(d.year, d.month);

class _CalendarCard extends StatefulWidget {
  const _CalendarCard({super.key, this.initialMonth});
  final DateTime? initialMonth;

  @override
  State<_CalendarCard> createState() => _CalendarCardState();
}

class _CalendarCardState extends State<_CalendarCard> {
  late DateTime _month = _firstOfMonth(widget.initialMonth ?? DateTime.now());
  DateTime? _selected;
  String? _team = appState.teamFilter.isEmpty ? null : appState.teamFilter;

  @override
  void initState() {
    super.initState();
    appState.loadHolidays(_month.year);
  }

  void _move(int months) {
    setState(() {
      _month = DateTime(_month.year, _month.month + months);
      _selected = null;
    });
    appState.loadHolidays(_month.year);
  }

  String? _teamOf(Absence a) => appState.employees
      .where(
        (e) => a.employeeId == null
            ? e.name == a.employeeName
            : e.id == a.employeeId,
      )
      .firstOrNull
      ?.team;

  List<Absence> _absencesOn(DateTime day) => [
    for (final a in appState.absences)
      if ((a.status == 'requested' || a.status == 'approved') &&
          !day.isBefore(a.start) &&
          !day.isAfter(a.end) &&
          (_team == null || _teamOf(a) == _team))
        a,
  ];

  @override
  Widget build(BuildContext context) {
    final teams = {for (final e in appState.employees) e.team}.toList()..sort();
    return SectionCard(
      title: 'Abwesenheitskalender',
      subtitle: monthDe(_month),
      action: Row(
        children: [
          IconButton(
            key: const ValueKey('cal-prev'),
            tooltip: 'Vorheriger Monat',
            onPressed: () => _move(-1),
            icon: const Icon(Icons.chevron_left, size: 18),
          ),
          IconButton(
            key: const ValueKey('cal-next'),
            tooltip: 'Nächster Monat',
            onPressed: () => _move(1),
            icon: const Icon(Icons.chevron_right, size: 18),
          ),
        ],
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (teams.length > 1) ...[
            SearchSelect<String>(
              label: 'Team',
              key: const ValueKey('cal-team'),
              value: _team,
              options: {for (final team in teams) team: team},
              clearLabel: 'Alle Teams',
              onChanged: (value) {
                appState.rememberTeamFilter(value ?? '');
                setState(() => _team = value);
              },
            ),
            const SizedBox(height: 12),
          ],
          _MonthGrid(
            month: _month,
            selected: _selected,
            absencesOn: _absencesOn,
            onSelect: (day) => setState(() => _selected = day),
          ),
          const SizedBox(height: 10),
          const _CalendarLegend(),
          if (_selected case final day?) ...[
            const SizedBox(height: 12),
            _DayDetail(day: day, absences: _absencesOn(day)),
          ],
        ],
      ),
    );
  }
}

bool _isWeekend(DateTime d) =>
    d.weekday == DateTime.saturday || d.weekday == DateTime.sunday;

class _MonthGrid extends StatelessWidget {
  const _MonthGrid({
    required this.month,
    required this.selected,
    required this.absencesOn,
    required this.onSelect,
  });
  final DateTime month;
  final DateTime? selected;
  final List<Absence> Function(DateTime) absencesOn;
  final ValueChanged<DateTime> onSelect;

  @override
  Widget build(BuildContext context) {
    final daysInMonth = DateTime(month.year, month.month + 1, 0).day;
    final leading = month.weekday - 1;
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
          childAspectRatio: 1.1,
          children: [
            for (var i = 0; i < leading; i++) const SizedBox.shrink(),
            for (var day = 1; day <= daysInMonth; day++)
              _DayCell(
                date: DateTime(month.year, month.month, day),
                selected: selected,
                absences: absencesOn(DateTime(month.year, month.month, day)),
                onTap: onSelect,
              ),
          ],
        ),
      ],
    );
  }
}

class _DayCell extends StatelessWidget {
  const _DayCell({
    required this.date,
    required this.selected,
    required this.absences,
    required this.onTap,
  });
  final DateTime date;
  final DateTime? selected;
  final List<Absence> absences;
  final ValueChanged<DateTime> onTap;

  @override
  Widget build(BuildContext context) {
    final holiday = appState.holidayName(date);
    final weekend = _isWeekend(date);
    final isToday = DateUtils.isSameDay(date, DateTime.now());
    final isSelected = selected != null && DateUtils.isSameDay(date, selected);
    final kinds = <String>{
      for (final a in absences)
        if (a.status == 'requested') 'pending' else a.type,
    };
    final label = [
      dateDe(date),
      if (holiday != null) 'Feiertag $holiday' else if (weekend) 'Wochenende',
      if (absences.isNotEmpty) '${absences.length} Abwesende',
    ].join(', ');
    return Semantics(
      label: label,
      button: true,
      excludeSemantics: true,
      onTap: () => onTap(date),
      child: InkWell(
        key: ValueKey('cal-day-${apiDate(date)}'),
        borderRadius: BorderRadius.circular(7),
        onTap: () => onTap(date),
        child: Container(
          decoration: BoxDecoration(
            color: isSelected
                ? NahbarColors.tealSoft
                : holiday != null
                ? NahbarColors.amberSoft
                : weekend
                ? NahbarColors.border.withValues(alpha: 0.45)
                : Colors.transparent,
            borderRadius: BorderRadius.circular(7),
            border: isToday || isSelected
                ? Border.all(color: NahbarColors.teal, width: 1.2)
                : null,
          ),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Text(
                '${date.day}',
                style: TextStyle(
                  fontSize: 10.5,
                  fontWeight: isToday || holiday != null
                      ? FontWeight.w800
                      : FontWeight.w500,
                  color: holiday != null
                      ? NahbarColors.amber
                      : weekend
                      ? NahbarColors.muted
                      : NahbarColors.ink,
                ),
              ),
              if (kinds.isNotEmpty) ...[
                const SizedBox(height: 2),
                Row(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    for (final kind in ['vacation', 'pending', 'sick', 'other'])
                      if (kinds.contains(kind)) _AbsenceMark(kind),
                  ],
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

Color _kindColor(String kind) => absenceKindColor(kind);

/// Open requests are hollow so they read as "not decided yet".
class _AbsenceMark extends StatelessWidget {
  const _AbsenceMark(this.kind);
  final String kind;

  @override
  Widget build(BuildContext context) {
    final color = _kindColor(kind);
    final pending = kind == 'pending';
    // 7 px wide plus margins, shrinking so four markers fit the narrowest cell.
    return Flexible(
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 9),
        child: Container(
          key: ValueKey('cal-mark-$kind'),
          height: 5,
          margin: const EdgeInsets.symmetric(horizontal: 1),
          decoration: BoxDecoration(
            color: pending ? Colors.transparent : color,
            borderRadius: BorderRadius.circular(2),
            border: pending ? Border.all(color: color, width: 1.2) : null,
          ),
        ),
      ),
    );
  }
}

class _CalendarLegend extends StatelessWidget {
  const _CalendarLegend();

  @override
  Widget build(BuildContext context) {
    Widget entry(Widget mark, String text) => Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        mark,
        const SizedBox(width: 4),
        Text(text, style: AppText.small),
      ],
    );
    return Wrap(
      spacing: 12,
      runSpacing: 4,
      children: [
        entry(
          Container(width: 7, height: 5, color: NahbarColors.blue),
          'Urlaub',
        ),
        entry(
          Container(
            width: 7,
            height: 5,
            decoration: BoxDecoration(
              border: Border.all(color: NahbarColors.amber, width: 1.2),
            ),
          ),
          'Antrag offen',
        ),
        entry(
          Container(width: 7, height: 5, color: NahbarColors.rose),
          'Krank',
        ),
        entry(
          Container(width: 7, height: 7, color: NahbarColors.amberSoft),
          'Feiertag',
        ),
      ],
    );
  }
}

class _DayDetail extends StatelessWidget {
  const _DayDetail({required this.day, required this.absences});
  final DateTime day;
  final List<Absence> absences;

  @override
  Widget build(BuildContext context) {
    final holiday = appState.holidayName(day);
    return Container(
      key: const ValueKey('cal-detail'),
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: NahbarColors.sand,
        borderRadius: BorderRadius.circular(10),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            '${weekdayDe(day)}, ${dateDe(day)}',
            style: const TextStyle(fontSize: 12.5, fontWeight: FontWeight.w700),
          ),
          if (holiday != null)
            Text('Feiertag: $holiday', style: AppText.small)
          else if (_isWeekend(day))
            const Text('Wochenende', style: AppText.small),
          const SizedBox(height: 6),
          if (absences.isEmpty)
            const Text('Keine Abwesenheiten.', style: AppText.small),
          for (final a in absences)
            Padding(
              padding: const EdgeInsets.only(top: 4),
              child: Row(
                children: [
                  Container(
                    width: 8,
                    height: 8,
                    decoration: BoxDecoration(
                      color: a.status == 'requested'
                          ? Colors.transparent
                          : _kindColor(a.type),
                      shape: BoxShape.circle,
                      border: Border.all(
                        color: _kindColor(
                          a.status == 'requested' ? 'pending' : a.type,
                        ),
                        width: 1.2,
                      ),
                    ),
                  ),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          a.employeeName,
                          style: const TextStyle(
                            fontSize: 12.5,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                        Text(
                          '${a.typeLabel} · ${a.statusLabel}',
                          style: AppText.small,
                        ),
                      ],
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

class _BalanceRow extends StatelessWidget {
  const _BalanceRow({required this.employee});
  final Employee employee;

  @override
  Widget build(BuildContext context) {
    final usedPercent = employee.vacationEntitlement == 0
        ? 0.0
        : employee.vacationUsed / employee.vacationEntitlement * 100;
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
                  '${employee.vacationUsed.toStringAsFixed(0)} von ${employee.vacationEntitlement.toStringAsFixed(0)} Tagen',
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

/// The carried-over days that lapse at the cutoff, or lapsed at it; null
/// when none do.
String? carryoverNote(Employee e) {
  final expires = e.vacationCarryoverExpires;
  if (expires == null || e.vacationCarryoverLapsing <= 0) return null;
  final days = '${plainNumber(e.vacationCarryoverLapsing)} Tage Übertrag';
  return e.vacationCarryoverLapsed
      ? '$days verfallen am ${dateDe(expires)}'
      : 'davon $days, verfallen am ${dateDe(expires)}';
}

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
        if (carryoverNote(employee) case final note?)
          Text(note, style: AppText.small),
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
                if (a.status == 'requested' &&
                    appState.canChangeFor(
                      'abwesenheiten.freigeben',
                      a.employeeId,
                    )) ...[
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
                _ConflictPanel(key: ValueKey(a.id), absence: a),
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
                  value: e.vacationEntitlement == 0
                      ? 0
                      : e.vacationUsed / e.vacationEntitlement * 100,
                  height: 5,
                ),
                if (e.vacationPending > 0) ...[
                  const SizedBox(height: 4),
                  Text(_pendingLabel(e), style: _pendingStyle),
                ],
                if (carryoverNote(e) case final note?) ...[
                  const SizedBox(height: 4),
                  Text(note, style: AppText.small),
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
/// Opens the absence form, with [employee] preselected for planners.
void showAbsenceDialog(BuildContext context, {Employee? employee}) {
  final pageContext = context;
  final today = DateUtils.dateOnly(DateTime.now());
  final planner = appState.can('abwesenheiten.beantragen', scope: Scope.team);
  final staff = appState.employees.where((e) => e.active).toList();
  var type = 'vacation';
  employee =
      staff.where((e) => e.id == employee?.id).firstOrNull ?? staff.firstOrNull;
  var start = today;
  var end = today;
  var note = '';
  var saving = false;

  showDialog<void>(
    context: context,
    builder: (dialogContext) => StatefulBuilder(
      builder: (context, setDialogState) {
        DateField day(
          String label,
          DateTime value,
          ValueChanged<DateTime> set,
        ) => DateField(
          label: label,
          value: value,
          valuePrefix: label,
          icon: Icons.event,
          firstDate: DateTime(today.year - 1),
          lastDate: DateTime(today.year + 2, 12, 31),
          onChanged: saving
              ? null
              : (picked) {
                  if (picked != null) setDialogState(() => set(picked));
                },
        );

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
                  SearchSelect<Employee>(
                    label: 'Mitarbeiter:in',
                    value: employee,
                    options: {for (final e in staff) e: e.name},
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
                    day('Von', start, (picked) {
                      start = picked;
                      if (end.isBefore(start)) end = start;
                    }),
                    day('Bis', end, (picked) {
                      end = picked.isBefore(start) ? start : picked;
                    }),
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
