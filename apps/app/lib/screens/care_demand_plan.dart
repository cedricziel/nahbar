import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../api_client.dart';
import '../api_mapping.dart' show apiDate;
import '../app_state.dart';
import '../filter_bar.dart';
import '../models.dart';
import '../open_demand_model.dart';
import '../theme.dart';
import '../widgets.dart';
import 'open_demand.dart';

/// Plans the open care demand of one client into series: the office picks
/// weekdays, start and first day, then one of the ranked carers. Nothing is
/// chosen for it. Reached from the open demand at [path]`/:clientId`.
class CareDemandPlanPage extends StatefulWidget {
  const CareDemandPlanPage({
    super.key,
    required this.clientId,
    this.slotId,
    this.initialWeek,
    this.state,
  });

  static const path = '/schedule/open-demand/:clientId';

  final String clientId;

  /// The Einsatz to plan; the first open one of the client while null.
  final String? slotId;

  /// A day of the week whose demand is planned; defaults to the current week.
  final DateTime? initialWeek;

  /// Defaults to the app-wide state; tests pass their own.
  final AppState? state;

  /// The route of the page for [clientId] in the week of [monday].
  static String location(String clientId, DateTime monday, {String? slotId}) =>
      Uri(
        path: '${OpenDemandPage.path}/$clientId',
        queryParameters: {'week': apiDate(monday), 'slot': ?slotId},
      ).toString();

  @override
  State<CareDemandPlanPage> createState() => _CareDemandPlanPageState();
}

class _CareDemandPlanPageState extends State<CareDemandPlanPage> {
  late final DateTime _week = WeekStepper.mondayOf(
    widget.initialWeek ?? DateTime.now(),
  );
  late DateTime _validFrom = _initialValidFrom();
  DateTime? _anchor;
  Client? _client;
  OpenDemand? _open;
  Object? _error;
  bool _loading = true;

  final _weekdays = <int>{};
  TimeOfDay? _start;
  TimeOfDay? _end;
  ServiceType? _service;
  String? _employee;
  String? _second;
  String? _limitHint;

  SubstituteSuggestions? _candidates;
  SubstituteSuggestions? _secondCandidates;
  bool _searching = false;
  int _generation = 0;
  int _secondGeneration = 0;

  List<String> _conflicts = const [];
  bool _saving = false;

  AppState get _state => widget.state ?? appState;

  /// The first day offered: the Monday of the week, but never in the past.
  DateTime _initialValidFrom() {
    final monday = WeekStepper.mondayOf(widget.initialWeek ?? DateTime.now());
    final today = DateUtils.dateOnly(DateTime.now());
    return monday.isBefore(today) ? today : monday;
  }

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final rows = await _state.openDemand(_week);
      if (!mounted) return;
      setState(() {
        _open = rows
            .where(
              (r) =>
                  r.clientId == widget.clientId &&
                  (widget.slotId == null || r.slotId == widget.slotId),
            )
            .firstOrNull;
        // An Einsatz with a time starts there unless the office chooses another.
        if (_start == null) {
          final from = _open?.timeFrom?.split(':');
          if (from != null && from.length == 2) {
            _start = TimeOfDay(
              hour: int.tryParse(from[0]) ?? 0,
              minute: int.tryParse(from[1]) ?? 0,
            );
          }
        }
        _service = _state.serviceTypes
            .where((s) => s.active && s.id == _open?.demand.serviceTypeId)
            .firstOrNull;
        _client = _state.clients
            .where((c) => c.id == widget.clientId)
            .firstOrNull;
        final open = _open;
        if (open != null && _weekdays.isEmpty && !careSeriesIsSingle(open)) {
          final limit = careSeriesWeekdayLimit(open);
          _weekdays.addAll(open.demand.weekdays.take(limit < 0 ? 0 : limit));
        }
        _loading = false;
      });
      // An Einsatz with a start time can ask for its carers at once.
      if (_choice != null) await _search();
    } catch (failure) {
      if (!mounted) return;
      setState(() {
        _error = failure;
        _loading = false;
      });
    }
  }

  bool get _needsAnchor {
    final open = _open;
    return open != null && careSeriesNeedsAnchor(open);
  }

  /// A daily or monthly demand becomes one series: no weekdays to choose.
  bool get _single {
    final open = _open;
    return open != null && careSeriesIsSingle(open);
  }

  /// The client needs two carers at every visit.
  bool get _needsTwo => _open?.demand.needsTwo ?? false;

  DateTime get _anchorWeek => _anchor ?? WeekStepper.mondayOf(_validFrom);

  static String _clock(TimeOfDay time) =>
      timeDe(DateTime(0, 1, 1, time.hour, time.minute));

  /// The end of a visit: the start plus the duration, else the chosen end.
  String? get _endText {
    final start = _start;
    if (start == null) return null;
    final minutes = _open?.demand.minutes;
    if (minutes != null) return careSeriesEnd(_clock(start), minutes);
    final end = _end;
    return end == null ? null : _clock(end);
  }

  /// What the office has chosen so far, or null while something is missing.
  CareSeriesChoice? get _choice {
    final start = _start;
    final end = _endText;
    if (start == null || end == null || (!_single && _weekdays.isEmpty)) {
      return null;
    }
    return CareSeriesChoice(
      weekdays: _single ? const [] : (_weekdays.toList()..sort()),
      start: _clock(start),
      end: _open?.demand.minutes == null ? end : null,
      validFrom: _validFrom,
      anchorWeek: _needsAnchor ? _anchorWeek : null,
      employeeId: _employee,
      serviceTypeId: _service?.id,
      slotId: _open?.slotId,
    );
  }

  /// Asks for the carers again whenever weekdays, times or dates change.
  Future<void> _search() async {
    final choice = _choice;
    final client = _client;
    final generation = ++_generation;
    if (choice == null || client == null) {
      setState(() {
        _candidates = null;
        _searching = false;
        _employee = null;
        _second = null;
        _secondCandidates = null;
      });
      return;
    }
    setState(() {
      _searching = true;
      _conflicts = const [];
    });
    try {
      final answer = await _state.careCandidates(client, choice);
      if (!mounted || generation != _generation) return;
      setState(() {
        _candidates = answer;
        _searching = false;
        if (!answer.items.any((item) => item.employeeId == _employee)) {
          _employee = null;
        }
        // The regular carer of the Einsatz is chosen unless someone else is.
        _employee ??= answer.preselectedEmployeeId;
      });
      await _searchSecond();
    } catch (failure) {
      if (!mounted || generation != _generation) return;
      setState(() {
        _candidates = const SubstituteSuggestions(
          items: [],
          hint: 'Die Betreuungskräfte konnten nicht geladen werden.',
        );
        _searching = false;
        _employee = null;
        _second = null;
        _secondCandidates = null;
      });
    }
  }

  /// Asks for the carers of the second seat, without the first carer.
  Future<void> _searchSecond() async {
    final choice = _choice;
    final client = _client;
    final first = _employee;
    final generation = ++_secondGeneration;
    if (!_needsTwo || choice == null || client == null || first == null) {
      if (mounted) {
        setState(() {
          _second = null;
          _secondCandidates = null;
        });
      }
      return;
    }
    try {
      final answer = await _state.careCandidates(
        client,
        choice.excluding(first),
      );
      if (!mounted || generation != _secondGeneration) return;
      setState(() {
        _secondCandidates = answer;
        if (!answer.items.any((item) => item.employeeId == _second)) {
          _second = null;
        }
      });
    } catch (failure) {
      if (!mounted || generation != _secondGeneration) return;
      setState(() {
        _secondCandidates = const SubstituteSuggestions(
          items: [],
          hint: 'Die Betreuungskräfte konnten nicht geladen werden.',
        );
        _second = null;
      });
    }
  }

  void _change(VoidCallback change) {
    setState(change);
    _search();
  }

  void _toggle(int weekday, bool selected) {
    final open = _open;
    if (open == null) return;
    final limit = careSeriesWeekdayLimit(open);
    if (!selected) {
      _change(() {
        _weekdays.remove(weekday);
        _limitHint = null;
      });
    } else if (limit == 1) {
      _change(() {
        _weekdays
          ..clear()
          ..add(weekday);
        _limitHint = null;
      });
    } else if (_weekdays.length >= limit) {
      setState(
        () => _limitHint = open.demand.intervalWeeks != 1
            ? 'Es fehlen nur noch $limit Besuche je ${open.demand.intervalWeeks} Wochen.'
            : 'Es fehlen nur noch $limit Besuche je Woche.',
      );
    } else {
      _change(() {
        _weekdays.add(weekday);
        _limitHint = null;
      });
    }
  }

  Future<void> _submit() async {
    final choice = _choice;
    final client = _client;
    if (choice == null || client == null || _employee == null) return;
    if (_needsTwo && _second == null) return;
    final messenger = ScaffoldMessenger.of(context);
    setState(() {
      _saving = true;
      _conflicts = const [];
    });
    try {
      final warnings = await _state.planCareDemand(
        client,
        choice.withEmployee(_employee, _service?.id, second: _second),
      );
      if (!mounted) return;
      showNotice(
        context,
        _single || _weekdays.length == 1
            ? 'Eine Serie angelegt.'
            : '${_weekdays.length} Serien angelegt.',
        kind: NoticeKind.success,
        warnings: warnings,
        messenger: messenger,
      );
      final router = GoRouter.maybeOf(context);
      if (router != null) {
        _leave(router, planned: true);
      } else {
        setState(() => _saving = false);
      }
    } on ApiError catch (error) {
      if (!mounted) return;
      final listed = error.details['conflicts'];
      setState(() {
        _saving = false;
        _conflicts = listed is List && listed.isNotEmpty
            ? [for (final conflict in listed) '$conflict']
            : [error.message];
      });
    }
  }

  /// Back to the list: pops the page the list pushed, so the list can load
  /// again after planning; opened by its link, the page goes to the list.
  void _leave(GoRouter router, {required bool planned}) {
    if (router.canPop()) {
      router.pop(planned);
    } else {
      router.go(OpenDemandPage.location(_week));
    }
  }

  void _back() {
    final router = GoRouter.maybeOf(context);
    if (router != null) _leave(router, planned: false);
  }

  @override
  Widget build(BuildContext context) {
    final open = _open;
    final client = _client;
    return SingleChildScrollView(
      padding: const EdgeInsets.all(AppSpacing.xl),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Bedarf einplanen',
            subtitle: open == null
                ? 'Offener Bedarf'
                : '${open.clientName} · ${open.slotLabel.isEmpty ? '' : '${open.slotLabel}, '}'
                      '${open.timeText.isEmpty ? '' : '${open.timeText}, '}'
                      '${open.demand.label}',
            actions: [
              OutlinedButton.icon(
                key: const Key('back-to-open-demand'),
                onPressed: _back,
                icon: const Icon(Icons.arrow_back, size: AppIconSize.sm),
                label: const Text('Offener Bedarf'),
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.lg),
          if (_loading)
            const SoftProgress.loading()
          else if (_error != null)
            LoadError(
              title: 'Der offene Bedarf konnte nicht geladen werden.',
              error: _error,
              onRetry: _load,
            )
          else if (open == null || client == null)
            const EmptyState(
              icon: Icons.task_alt_outlined,
              title: 'Für diesen Kunden ist nichts mehr einzuplanen.',
              message: 'Der Bedarf ist in dieser Woche gedeckt.',
            )
          else if (!_state.can('dienstplan.bearbeiten'))
            const EmptyState(
              icon: Icons.lock_outline,
              title: 'Du darfst den Dienstplan nicht bearbeiten.',
              message: 'Den offenen Bedarf kannst du trotzdem ansehen.',
            )
          else ...[
            _coverage(open),
            const SizedBox(height: AppSpacing.lg),
            _form(open),
          ],
        ],
      ),
    );
  }

  Widget _coverage(OpenDemand open) => SectionCard(
    title: 'Bedarf je Woche',
    subtitle:
        'KW ${isoWeekNumber(_week)} · '
        'Fehlend: ${_missingText(open)}',
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(visitsCoverage(open)),
        if (minutesCoverage(open) case final minutes?) Text(minutes),
        if (!open.durationKnown)
          const Text('Dauer fehlt', style: AppText.small),
      ],
    ),
  );

  String _missingText(OpenDemand open) {
    final visits = open.missingVisits;
    final parts = [
      if (visits > 0)
        '${amountDe(visits)} ${visits == 1 ? 'Besuch' : 'Besuche'}',
      if (open.missingMinutes case final minutes? when minutes > 0)
        '${amountDe(minutes)} Min.',
    ];
    return parts.isEmpty ? '–' : parts.join(' · ');
  }

  Widget _form(OpenDemand open) {
    final limit = careSeriesWeekdayLimit(open);
    final services = _state.serviceTypes.where((s) => s.active).toList();
    final candidates = _candidates;
    final suggestions = {
      for (final item in candidates?.items ?? const <SubstituteSuggestion>[])
        item.employeeId: item,
    };
    final needsService = _state.connected && services.isNotEmpty;
    final ready =
        _choice != null &&
        _employee != null &&
        (!_needsTwo || _second != null) &&
        (_service != null || !needsService) &&
        !_saving;
    final secondCandidates = _secondCandidates;
    final secondSuggestions = {
      for (final item
          in secondCandidates?.items ?? const <SubstituteSuggestion>[])
        item.employeeId: item,
    };
    return SectionCard(
      title: 'Serien anlegen',
      subtitle: limit <= 0
          ? 'In dieser Woche fehlt kein ganzer Besuch.'
          : _single
          ? 'Der Bedarf wird als eine Serie mit seinem Rhythmus angelegt.'
          : _needsAnchor && limit == 1
          ? 'Wähle einen Wochentag und die Startwoche.'
          : limit == 1
          ? 'Es fehlt noch 1 Besuch je Woche: wähle einen Wochentag.'
          : 'Es fehlen noch $limit Besuche je Woche: wähle bis zu $limit Wochentage.',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (!_single) ...[
            Wrap(
              spacing: AppSpacing.sm,
              runSpacing: AppSpacing.sm,
              children: [
                for (var day = 1; day <= 7; day++)
                  StatusChip.filter(
                    weekdayNames[day - 1].substring(0, 2),
                    NahbarColors.teal,
                    key: Key('weekday-$day'),
                    selected: _weekdays.contains(day),
                    onSelected: (selected) => _toggle(day, selected),
                  ),
              ],
            ),
            if (open.demand.weekdays.isNotEmpty) ...[
              const SizedBox(height: AppSpacing.sm),
              const Text(
                'Die Wunschtage sind vorausgewählt; du kannst sie ändern.',
                style: AppText.small,
              ),
            ],
            if (_limitHint != null) ...[
              const SizedBox(height: AppSpacing.sm),
              Text(_limitHint!, style: AppText.small),
            ],
            const SizedBox(height: AppSpacing.lg),
          ],
          Wrap(
            spacing: AppSpacing.md,
            runSpacing: AppSpacing.md,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              SizedBox(
                width: 220,
                child: TimeField(
                  key: const Key('start-time'),
                  label: 'Beginn',
                  value: _start,
                  initialTime: const TimeOfDay(hour: 9, minute: 0),
                  onChanged: (time) => _change(() => _start = time),
                ),
              ),
              if (open.demand.minutes == null)
                SizedBox(
                  width: 220,
                  child: TimeField(
                    key: const Key('end-time'),
                    label: 'Ende',
                    value: _end,
                    onChanged: (time) => _change(() => _end = time),
                  ),
                )
              else
                Text(
                  _endText == null
                      ? 'Ende: Beginn + ${open.demand.minutes} Min.'
                      : 'Ende: $_endText Uhr '
                            '(${open.demand.minutes} Min. je Besuch)',
                  key: const Key('end-time'),
                  style: AppText.label,
                ),
              SizedBox(
                width: 220,
                child: DateField(
                  key: const Key('valid-from'),
                  label: 'Erstes Datum',
                  value: _validFrom,
                  onChanged: (date) => _change(() {
                    if (date != null) _validFrom = date;
                  }),
                ),
              ),
              if (_needsAnchor)
                SizedBox(
                  width: 220,
                  child: DateField(
                    key: const Key('anchor-week'),
                    label: 'Startwoche',
                    valuePrefix: 'Woche ab',
                    value: _anchorWeek,
                    selectableDayPredicate: (day) =>
                        day.weekday == DateTime.monday,
                    onChanged: (date) => _change(() => _anchor = date),
                  ),
                ),
            ],
          ),
          if (needsService) ...[
            const SizedBox(height: AppSpacing.lg),
            SearchSelect<ServiceType>(
              key: const Key('service'),
              label: 'Leistung',
              value: _service,
              options: {for (final item in services) item: item.name},
              helperText: _service == null
                  ? 'Wähle eine Leistung für die neuen Serien.'
                  : null,
              onChanged: (item) => setState(() => _service = item),
            ),
          ],
          const SizedBox(height: AppSpacing.lg),
          if (_choice == null)
            Text(
              _single ? 'Wähle den Beginn, dann erscheinen die Vorschläge.' : 'Wähle Wochentage und Beginn, dann erscheinen die Vorschläge.',
              style: AppText.small,
            )
          else if (_searching)
            const Text(
              'Betreuungskräfte werden gesucht …',
              style: AppText.small,
            )
          else if (candidates != null && candidates.items.isEmpty)
            Text(
              candidates.hint.isEmpty
                  ? 'Keine Betreuungskraft verfügbar'
                  : candidates.hint,
              key: const Key('no-candidates'),
              style: AppText.small,
            )
          else if (candidates != null) ...[
            if (candidates.preselectHint.isNotEmpty)
              Padding(
                padding: const EdgeInsets.only(bottom: AppSpacing.sm),
                child: Text(
                  candidates.preselectHint,
                  key: const Key('preselect-hint'),
                  style: AppText.small,
                ),
              ),
            SearchSelect<String>(
              key: const Key('employee'),
              label: _needsTwo ? '1. Kraft' : 'Betreuungskraft',
              value: _employee,
              options: {
                for (final item in candidates.items)
                  item.employeeId: item.employeeName,
              },
              optionBuilder: (id) =>
                  SuggestionDetails(suggestion: suggestions[id]!),
              onChanged: _saving
                  ? null
                  : (id) => setState(() {
                      _employee = id;
                      _conflicts = const [];
                      _searchSecond();
                    }),
            ),
            if (suggestions[_employee] case final selected?) ...[
              const SizedBox(height: AppSpacing.sm),
              SuggestionDetails(suggestion: selected),
            ],
            if (_needsTwo && _employee != null) ...[
              const SizedBox(height: AppSpacing.lg),
              if (secondCandidates == null)
                const Text(
                  'Betreuungskräfte werden gesucht …',
                  style: AppText.small,
                )
              else if (secondCandidates.items.isEmpty)
                Text(
                  secondCandidates.hint.isEmpty
                      ? 'Keine zweite Betreuungskraft verfügbar'
                      : secondCandidates.hint,
                  key: const Key('no-second-candidates'),
                  style: AppText.small,
                )
              else ...[
                SearchSelect<String>(
                  key: const Key('second-employee'),
                  label: '2. Kraft',
                  value: _second,
                  options: {
                    for (final item in secondCandidates.items)
                      item.employeeId: item.employeeName,
                  },
                  optionBuilder: (id) =>
                      SuggestionDetails(suggestion: secondSuggestions[id]!),
                  onChanged: _saving
                      ? null
                      : (id) => setState(() {
                          _second = id;
                          _conflicts = const [];
                        }),
                ),
                if (secondSuggestions[_second] case final selected?) ...[
                  const SizedBox(height: AppSpacing.sm),
                  SuggestionDetails(suggestion: selected),
                ],
              ],
            ],
          ],
          for (final conflict in _conflicts) ...[
            const SizedBox(height: AppSpacing.sm),
            WarningNotice(conflict),
          ],
          const SizedBox(height: AppSpacing.lg),
          Align(
            alignment: Alignment.centerRight,
            child: FilledButton(
              key: const Key('plan-series'),
              onPressed: ready ? _submit : null,
              child: Text(_saving ? 'Wird gespeichert …' : 'Einplanen'),
            ),
          ),
        ],
      ),
    );
  }
}
