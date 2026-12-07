import 'package:flutter/material.dart';

import '../app_state.dart';
import '../models.dart';
import '../visit_review_model.dart';
import '../theme.dart';
import '../widgets.dart';
import 'form_dialog.dart';

/// Why [start] to [end] cannot be saved as actual times, or null when it can.
/// The API checks the same rules, plus a limit of 24 hours.
String? visitTimesProblem(DateTime start, DateTime end, {DateTime? now}) {
  if (!end.isAfter(start)) return 'Das Ende muss nach dem Beginn liegen.';
  if (end.isAfter(now ?? DateTime.now())) {
    return 'Das Ende darf nicht in der Zukunft liegen.';
  }
  return null;
}

/// A day with a start and an end on it.
class _TimeRange {
  _TimeRange(DateTime start, DateTime end)
    : day = DateUtils.dateOnly(start),
      from = TimeOfDay.fromDateTime(start),
      to = TimeOfDay.fromDateTime(end);

  DateTime day;
  TimeOfDay from;
  TimeOfDay to;

  DateTime _at(TimeOfDay time) =>
      DateTime(day.year, day.month, day.day, time.hour, time.minute);

  DateTime get start => _at(from);
  DateTime get end => _at(to);
  String? get problem => visitTimesProblem(start, end);
}

class _TimeRangeFields extends StatelessWidget {
  const _TimeRangeFields({
    required this.range,
    required this.enabled,
    required this.onChanged,
  });

  final _TimeRange range;
  final bool enabled;
  final VoidCallback onChanged;

  Widget _time(
    BuildContext context,
    String label,
    TimeOfDay value,
    ValueChanged<TimeOfDay> set,
  ) => OutlinedButton.icon(
    onPressed: enabled
        ? () async {
            final picked = await showTimePicker(
              context: context,
              initialTime: value,
              helpText: label,
            );
            if (picked == null) return;
            set(picked);
            onChanged();
          }
        : null,
    icon: const Icon(Icons.schedule_outlined, size: 16),
    label: Text(
      '$label ${MaterialLocalizations.of(context).formatTimeOfDay(value, alwaysUse24HourFormat: true)}',
      overflow: TextOverflow.ellipsis,
    ),
  );

  @override
  Widget build(BuildContext context) {
    final problem = range.problem;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        OutlinedButton.icon(
          onPressed: enabled
              ? () async {
                  final picked = await showDatePicker(
                    context: context,
                    initialDate: range.day,
                    firstDate: DateTime(2000),
                    lastDate: DateTime.now(),
                    helpText: 'Tag des Einsatzes',
                  );
                  if (picked == null) return;
                  range.day = picked;
                  onChanged();
                }
              : null,
          icon: const Icon(Icons.calendar_today_outlined, size: 16),
          label: Text(dateDe(range.day)),
        ),
        const SizedBox(height: 8),
        Row(
          children: [
            Expanded(
              child: _time(context, 'Von', range.from, (t) => range.from = t),
            ),
            const SizedBox(width: 8),
            Expanded(
              child: _time(context, 'Bis', range.to, (t) => range.to = t),
            ),
          ],
        ),
        if (problem != null)
          Padding(
            padding: const EdgeInsets.only(top: 6),
            child: Text(
              problem,
              style: AppText.small.copyWith(color: NahbarColors.rose),
            ),
          ),
      ],
    );
  }
}

Widget _reasonField(
  TextEditingController controller,
  VoidCallback onChanged, {
  required bool enabled,
}) => TextField(
  controller: controller,
  enabled: enabled,
  maxLines: 2,
  onChanged: (_) => onChanged(),
  decoration: const InputDecoration(labelText: 'Grund'),
);

/// Shows [dialog] and confirms with [done] in a snackbar once it saved.
Future<void> _show(BuildContext context, Widget dialog, String done) async {
  final messenger = ScaffoldMessenger.of(context);
  final saved = await showDialog<bool>(
    context: context,
    builder: (_) => dialog,
  );
  if (saved ?? false)
    showNotice(context, done, kind: NoticeKind.success, messenger: messenger);
}

Future<void> showVisitTimesDialog(BuildContext context, Visit visit) => _show(
  context,
  _TimesDialog(
    label: '${visit.clientName} · ${visit.serviceName}',
    start: visit.actualStart ?? visit.start,
    end: visit.actualEnd ?? visit.end,
    save: (start, end, reason, lockedMonthReason) => appState.correctVisitTimes(
      visit,
      start: start,
      end: end,
      reason: reason,
      lockedMonthReason: lockedMonthReason,
    ),
  ),
  'Zeiten korrigiert.',
);

/// The correction the day review offers the team lead; it takes back the
/// release of [visit].
Future<void> showReviewTimesDialog(
  BuildContext context,
  ReviewVisit visit, {
  AppState? state,
}) => _show(
  context,
  _TimesDialog(
    label: '${visit.clientName} · ${visit.serviceName}',
    start: visit.actualStart ?? visit.plannedStart,
    end: visit.actualEnd ?? visit.plannedEnd,
    save: (start, end, reason, lockedMonthReason) =>
        (state ?? appState).correctReviewedTimes(
          visit,
          start: start,
          end: end,
          reason: reason,
          lockedMonthReason: lockedMonthReason,
        ),
  ),
  'Zeiten korrigiert. Der Einsatz ist wieder ungeprüft.',
);

/// [missed] marks the visit as not held; otherwise the office records who
/// cancelled, the client or the service, and when.
Future<void> showVisitCancelDialog(
  BuildContext context,
  Visit visit, {
  required bool missed,
}) => _show(
  context,
  _CancelDialog(visit, missed: missed),
  missed ? 'Einsatz als nicht stattgefunden markiert.' : 'Einsatz abgesagt.',
);

Future<void> showManualVisitDialog(BuildContext context) =>
    _show(context, const _ManualVisitDialog(), 'Einsatz nachgetragen.');

class _TimesDialog extends StatefulWidget {
  const _TimesDialog({
    required this.label,
    required this.start,
    required this.end,
    required this.save,
  });

  /// What the correction is for, shown above the fields.
  final String label;
  final DateTime start;
  final DateTime end;

  /// Saves the times; [lockedMonthReason] is the justification the API asks
  /// for once the visit's month was released for billing.
  final Future<void> Function(
    DateTime start,
    DateTime end,
    String reason,
    String lockedMonthReason,
  )
  save;

  @override
  State<_TimesDialog> createState() => _TimesDialogState();
}

class _TimesDialogState extends State<_TimesDialog>
    with SaveFlow<_TimesDialog> {
  late final _range = _TimeRange(widget.start, widget.end);
  final _reason = TextEditingController();
  final _lockReason = TextEditingController();

  @override
  void dispose() {
    _reason.dispose();
    _lockReason.dispose();
    super.dispose();
  }

  /// The API refused for want of a justification: the month is released.
  bool get _needsLockReason =>
      serverError?.reason == 'locked_justification_required';

  @override
  Widget build(BuildContext context) => FormDialog(
    title: 'Zeiten korrigieren',
    saveLabel: 'Speichern',
    saving: saving,
    canSave:
        _reason.text.trim().isNotEmpty &&
        _range.problem == null &&
        (!_needsLockReason || _lockReason.text.trim().isNotEmpty),
    onSave: () => submit(
      {},
      () => widget.save(
        _range.start,
        _range.end,
        _reason.text.trim(),
        _lockReason.text.trim(),
      ),
    ),
    error: error,
    children: [
      Text(widget.label, style: AppText.small),
      _TimeRangeFields(
        range: _range,
        enabled: !saving,
        onChanged: () => setState(() {}),
      ),
      _reasonField(_reason, () => setState(() {}), enabled: !saving),
      if (_needsLockReason)
        TextField(
          key: const Key('lock-reason'),
          controller: _lockReason,
          enabled: !saving,
          maxLines: 2,
          onChanged: (_) => setState(() {}),
          decoration: const InputDecoration(
            labelText: 'Begründung für den freigegebenen Monat',
          ),
        ),
    ],
  );
}

/// Why a cancellation at [at] cannot be saved for [visit], or null when it can.
/// The API checks the same rules.
String? cancellationProblem(Visit visit, DateTime at, {DateTime? now}) {
  if (at.isAfter(now ?? DateTime.now())) {
    return 'Der Zeitpunkt der Absage darf nicht in der Zukunft liegen.';
  }
  if (at.isAfter(visit.end)) {
    return 'Die Absage muss vor dem Ende des Einsatzes eingegangen sein.';
  }
  return null;
}

class _CancelDialog extends StatefulWidget {
  const _CancelDialog(this.visit, {required this.missed});
  final Visit visit;
  final bool missed;

  @override
  State<_CancelDialog> createState() => _CancelDialogState();
}

class _CancelDialogState extends State<_CancelDialog>
    with SaveFlow<_CancelDialog> {
  final _reason = TextEditingController();

  // Who cancelled decides about billing, so the office has to say. The same
  // goes for the time of a visit that is over: nothing in the dialog may stand
  // in for what the client really did.
  String? _by;
  late DateTime? _day = _isOver ? null : DateTime.now();
  late TimeOfDay? _time = _isOver ? null : TimeOfDay.now();

  bool get _isOver => !DateTime.now().isBefore(widget.visit.end);

  DateTime? get _at {
    final day = _day;
    final time = _time;
    if (day == null || time == null) return null;
    return DateTime(day.year, day.month, day.day, time.hour, time.minute);
  }

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  Future<void> _pickDay() async {
    final picked = await showDatePicker(
      context: context,
      initialDate: _day ?? widget.visit.start,
      firstDate: DateTime(2000),
      lastDate: DateTime.now(),
      helpText: 'Tag der Absage',
    );
    if (picked != null) setState(() => _day = picked);
  }

  Future<void> _pickTime() async {
    final picked = await showTimePicker(
      context: context,
      initialTime: _time ?? TimeOfDay.fromDateTime(widget.visit.start),
      helpText: 'Uhrzeit der Absage',
    );
    if (picked != null) setState(() => _time = picked);
  }

  @override
  Widget build(BuildContext context) {
    final at = _at;
    final problem = widget.missed || at == null
        ? null
        : cancellationProblem(widget.visit, at);
    return FormDialog(
      title: widget.missed ? 'Nicht stattgefunden' : 'Einsatz absagen',
      saveLabel: 'Speichern',
      saving: saving,
      canSave:
          _reason.text.trim().isNotEmpty &&
          problem == null &&
          (widget.missed || (_by != null && at != null)),
      onSave: () => submit(
        {},
        () => appState.cancelVisit(
          widget.visit,
          status: widget.missed ? 'missed' : 'cancelled',
          reason: _reason.text.trim(),
          cancelledBy: widget.missed ? null : _by,
          cancelledAt: widget.missed ? null : at,
        ),
      ),
      error: error,
      children: [
        Text(
          '${widget.visit.clientName} · ${dateTimeDe(widget.visit.start)}',
          style: AppText.small,
        ),
        if (!widget.missed) ...[
          Text('Abgesagt von', style: AppText.label),
          SegmentedButton<String>(
            showSelectedIcon: false,
            segments: const [
              ButtonSegment(value: 'client', label: Text('Kunde')),
              ButtonSegment(value: 'service', label: Text('Dienst')),
            ],
            emptySelectionAllowed: true,
            selected: {?_by},
            onSelectionChanged: saving
                ? null
                : (selection) => setState(() => _by = selection.singleOrNull),
          ),
          Row(
            children: [
              Expanded(
                child: OutlinedButton.icon(
                  onPressed: saving ? null : _pickDay,
                  icon: const Icon(Icons.calendar_today_outlined, size: 16),
                  label: Text(
                    _day == null ? 'Tag wählen' : dateDe(_day!),
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
              ),
              const SizedBox(width: 8),
              Expanded(
                child: OutlinedButton.icon(
                  onPressed: saving ? null : _pickTime,
                  icon: const Icon(Icons.schedule_outlined, size: 16),
                  label: Text(
                    _time == null
                        ? 'Uhrzeit wählen'
                        : '${timeDe(DateTime(0, 1, 1, _time!.hour, _time!.minute))} Uhr',
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
              ),
            ],
          ),
          if (problem != null)
            Text(
              problem,
              style: AppText.small.copyWith(color: NahbarColors.rose),
            )
          else if (_by == 'client' &&
              at != null &&
              DateUtils.isSameDay(at, widget.visit.start))
            const Text(
              'Wird als Ausfall (1 Stunde) berechnet.',
              style: AppText.small,
            ),
        ],
        _reasonField(_reason, () => setState(() {}), enabled: !saving),
      ],
    );
  }
}

class _ManualVisitDialog extends StatefulWidget {
  const _ManualVisitDialog();

  @override
  State<_ManualVisitDialog> createState() => _ManualVisitDialogState();
}

class _ManualVisitDialogState extends State<_ManualVisitDialog>
    with SaveFlow<_ManualVisitDialog> {
  late final _range = () {
    final today = DateTime.now();
    return _TimeRange(
      DateTime(today.year, today.month, today.day - 1, 9),
      DateTime(today.year, today.month, today.day - 1, 10),
    );
  }();
  final _reason = TextEditingController();
  Client? _client;
  Employee? _employee;
  ServiceType? _service;

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final clients = appState.clients.where((c) => c.status == 'active');
    final staff = appState.employees.where((e) => e.active);
    final services = appState.serviceTypes.where((s) => s.active);
    return FormDialog(
      title: 'Einsatz nachtragen',
      saveLabel: 'Nachtragen',
      saving: saving,
      canSave:
          _client != null &&
          _employee != null &&
          _service != null &&
          _reason.text.trim().isNotEmpty &&
          _range.problem == null,
      onSave: () => submit(
        {},
        () => appState.addVisitAfterTheFact(
          client: _client!,
          employee: _employee!,
          service: _service!,
          start: _range.start,
          end: _range.end,
          reason: _reason.text.trim(),
        ),
      ),
      error: error,
      children: [
        SearchSelect<Client>(
          label: 'Kunde',
          value: _client,
          options: {for (final c in clients) c: c.name},
          onChanged: saving ? null : (c) => setState(() => _client = c),
        ),
        SearchSelect<Employee>(
          label: 'Mitarbeiter:in',
          value: _employee,
          options: {for (final e in staff) e: e.name},
          onChanged: saving ? null : (e) => setState(() => _employee = e),
        ),
        SearchSelect<ServiceType>(
          label: 'Leistung',
          value: _service,
          options: {for (final s in services) s: s.name},
          onChanged: saving ? null : (s) => setState(() => _service = s),
        ),
        _TimeRangeFields(
          range: _range,
          enabled: !saving,
          onChanged: () => setState(() {}),
        ),
        _reasonField(_reason, () => setState(() {}), enabled: !saving),
      ],
    );
  }
}

enum _Correction { times, cancelled, missed }

/// The app bar menu of a visit's detail page; empty unless the session may
/// correct visits and the visit's status allows it.
class VisitCorrectionMenu extends StatelessWidget {
  const VisitCorrectionMenu(this.visit, {super.key, required this.onChanged});
  final Visit visit;

  /// Called once a correction dialog closes, so the page can show the result.
  final VoidCallback onChanged;

  @override
  Widget build(BuildContext context) {
    final open = visit.status == 'planned' || visit.status == 'in_progress';
    if (!appState.canCorrectVisits || !(open || visit.status == 'completed')) {
      return const SizedBox.shrink();
    }
    return PopupMenuButton<_Correction>(
      tooltip: 'Einsatz korrigieren',
      onSelected: (choice) async {
        await switch (choice) {
          _Correction.times => showVisitTimesDialog(context, visit),
          _Correction.cancelled => showVisitCancelDialog(
            context,
            visit,
            missed: false,
          ),
          _Correction.missed => showVisitCancelDialog(
            context,
            visit,
            missed: true,
          ),
        };
        onChanged();
      },
      itemBuilder: (_) => [
        const PopupMenuItem(
          value: _Correction.times,
          child: Text('Zeiten korrigieren'),
        ),
        if (open) ...const [
          PopupMenuItem(
            value: _Correction.cancelled,
            child: Text('Einsatz absagen'),
          ),
          PopupMenuItem(
            value: _Correction.missed,
            child: Text('Nicht stattgefunden'),
          ),
        ],
      ],
    );
  }
}

/// What the office recorded about a visit, as rows for its detail card.
List<Widget> visitCorrectionRows(Visit visit) {
  final start = visit.actualStart;
  final end = visit.actualEnd;
  return [
    if (visit.status == 'cancelled' || visit.status == 'missed')
      InfoRow(
        label: visit.suspended
            ? 'Ausgesetzt'
            : visitStatusStyle(visit.status).label,
        value: visit.cancelledBy == 'client' && visit.shortNotice
            ? '${visit.statusReason} (Ausfall, 1 Stunde)'
            : visit.statusReason,
        icon: Icons.event_busy_outlined,
      ),
    if (visit.status == 'cancelled' &&
        !visit.suspended &&
        visit.cancelledAt != null)
      InfoRow(
        label: 'Absage',
        value:
            '${visit.cancelledBy == 'service' ? 'Durch den Dienst' : 'Durch den Kunden'} · ${dateTimeDe(visit.cancelledAt!)}',
        icon: Icons.call_received_outlined,
      ),
    if (start != null && end != null && visit.status == 'completed')
      InfoRow(
        label: 'Tatsächlich',
        value: '${dateDe(start)} · ${timeDe(start)} – ${timeDe(end)}',
        icon: Icons.timer_outlined,
      ),
    if (visit.correctionReason.isNotEmpty)
      InfoRow(
        label: visit.manualEntry ? 'Nachgetragen' : 'Korrigiert',
        value: visit.correctionReason,
        icon: Icons.edit_note_outlined,
      ),
  ];
}
