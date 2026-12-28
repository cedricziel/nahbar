import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../form_dialog.dart';
import '../models.dart';
import '../theme.dart';
import '../visit_review_model.dart';
import '../widgets.dart';
import '../work_day_model.dart';

/// [time] on the day of [day].
DateTime _on(DateTime day, TimeOfDay time) =>
    DateTime(day.year, day.month, day.day, time.hour, time.minute);

/// Lets the carer enter the start of today she forgot to tap.
Future<void> showBackfillStartDialog(BuildContext context) =>
    showSavedDialog(context, const _BackfillDialog(), 'Start nachgetragen.');

/// Lets the team lead or the office correct [day] with a reason; true once it
/// saved.
Future<bool> showWorkDayCorrectionDialog(
  BuildContext context,
  ReviewWorkDay day, {
  AppState? state,
}) => showSavedDialog(
  context,
  _CorrectionDialog(day, state ?? appState),
  'Arbeitszeit korrigiert.',
);

class _BackfillDialog extends StatefulWidget {
  const _BackfillDialog();

  @override
  State<_BackfillDialog> createState() => _BackfillDialogState();
}

class _BackfillDialogState extends State<_BackfillDialog>
    with SaveFlow<_BackfillDialog> {
  TimeOfDay? _time;
  String? _place;

  @override
  Widget build(BuildContext context) {
    final now = DateTime.now();
    final time = _time;
    final start = time == null ? null : _on(now, time);
    final future = start != null && start.isAfter(now);
    return FormDialog(
      title: 'Start nachtragen',
      saveLabel: 'Speichern',
      saving: saving,
      canSave: start != null && !future && _place != null,
      onSave: () =>
          submit({}, () => appState.startWorkDay(_place!, startedAt: start)),
      error: error,
      children: [
        Text(
          'Wann hat deine Arbeitszeit heute begonnen? Der Start wird als '
          '„nachgetragen“ gekennzeichnet.',
          style: context.smallText,
        ),
        TimeField(
          label: 'Beginn',
          value: _time,
          valueSuffix: 'Uhr',
          errorText: future
              ? 'Der Start darf nicht in der Zukunft liegen.'
              : null,
          onChanged: saving ? null : (t) => setState(() => _time = t),
        ),
        dropdownField<String>(
          key: const Key('start-place'),
          label: 'Startort',
          value: _place,
          options: startPlaceLabels,
          onChanged: saving ? null : (p) => setState(() => _place = p),
        ),
      ],
    );
  }
}

class _CorrectionDialog extends StatefulWidget {
  const _CorrectionDialog(this.day, this.state);
  final ReviewWorkDay day;
  final AppState state;

  @override
  State<_CorrectionDialog> createState() => _CorrectionDialogState();
}

class _CorrectionDialogState extends State<_CorrectionDialog>
    with SaveFlow<_CorrectionDialog> {
  final _reason = TextEditingController();

  // Null keeps the recorded value, with its seconds.
  DateTime? _start;
  DateTime? _end;
  String? _place;

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final day = widget.day;
    final start = _start ?? day.start;
    final end = _end ?? day.end;
    final now = DateTime.now();
    final startProblem = start.isAfter(now)
        ? 'Der Start darf nicht in der Zukunft liegen.'
        : null;
    final endProblem = switch (end) {
      null => null,
      _ when !end.isAfter(start) => 'Das Ende muss nach dem Start liegen.',
      _ when end.isAfter(now) => 'Das Ende darf nicht in der Zukunft liegen.',
      _ => null,
    };
    return FormDialog(
      title: 'Arbeitszeit korrigieren',
      saveLabel: 'Speichern',
      saving: saving,
      canSave:
          _reason.text.trim().isNotEmpty &&
          (_start != null || _end != null || _place != null) &&
          startProblem == null &&
          endProblem == null,
      onSave: () => submit(
        {},
        () => widget.state.correctWorkDay(
          day.id,
          startedAt: _start,
          endedAt: _end,
          startOrt: _place,
          reason: _reason.text.trim(),
        ),
      ),
      error: error,
      children: [
        Text(
          '${day.employeeName} · ${dateDe(day.start)}',
          style: context.smallText,
        ),
        TimeField(
          label: 'Start',
          value: TimeOfDay.fromDateTime(start),
          valueSuffix: 'Uhr',
          errorText: startProblem ?? fieldError('startedAt'),
          onChanged: saving
              ? null
              : (t) => setState(() => _start = _on(day.start, t!)),
        ),
        TimeField(
          label: 'Ende',
          value: end == null ? null : TimeOfDay.fromDateTime(end),
          emptyText: 'Noch offen',
          valueSuffix: 'Uhr',
          errorText: endProblem ?? fieldError('endedAt'),
          onChanged: saving
              ? null
              : (t) => setState(() => _end = _on(day.end ?? day.start, t!)),
        ),
        dropdownField<String>(
          key: const Key('start-place'),
          label: 'Startort',
          value: _place ?? day.startOrt,
          options: startPlaceLabels,
          errorText: fieldError('startOrt'),
          onChanged: saving ? null : (p) => setState(() => _place = p),
        ),
        TextField(
          key: const Key('work-day-reason'),
          controller: _reason,
          enabled: !saving,
          maxLines: 2,
          onChanged: (_) => setState(() {}),
          decoration: InputDecoration(
            labelText: 'Grund',
            helperText: 'Pflichtfeld, steht im Änderungsverlauf',
            errorText: fieldError('reason'),
          ),
        ),
      ],
    );
  }
}
