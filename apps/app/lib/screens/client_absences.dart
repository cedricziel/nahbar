import 'package:flutter/material.dart';

import '../app_state.dart';
import '../client_absence_model.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import 'form_dialog.dart';

/// Why [start] to [end] cannot be captured as an absence, or null when it can.
/// The API checks the same rules, plus overlaps with other absences.
String? absenceProblem(DateTime start, DateTime end, {DateTime? now}) {
  if (end.isBefore(start)) return 'Das Ende darf nicht vor dem Beginn liegen.';
  if (end.isBefore(DateUtils.dateOnly(now ?? DateTime.now()))) {
    return 'Das Ende darf nicht in der Vergangenheit liegen.';
  }
  return null;
}

/// What the office is told after an absence was captured.
String absenceOutcome(ClientAbsenceResult result) {
  final suspended = result.suspended;
  final undecided = result.undecided.length;
  return [
    switch (suspended) {
      0 => 'Abwesenheit erfasst, keine Einsätze betroffen.',
      1 => 'Abwesenheit erfasst, 1 Einsatz ausgesetzt.',
      _ => 'Abwesenheit erfasst, $suspended Einsätze ausgesetzt.',
    },
    if (undecided == 1) '1 Einsatz von heute ist noch zu entscheiden.',
    if (undecided > 1)
      '$undecided Einsätze von heute sind noch zu entscheiden.',
  ].join(' ');
}

/// The planned absences of a client, e.g. a hospital stay, and the button to
/// capture one. Visits in an absence are suspended from tomorrow on.
class ClientAbsencesCard extends StatefulWidget {
  const ClientAbsencesCard({super.key, required this.client});
  final Client client;

  @override
  State<ClientAbsencesCard> createState() => _ClientAbsencesCardState();
}

class _ClientAbsencesCardState extends State<ClientAbsencesCard> {
  var _failed = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    final ok = await runApiAction(
      context,
      () => appState.loadClientAbsences(widget.client.id),
    );
    if (mounted && !ok) setState(() => _failed = true);
  }

  Future<void> _capture() async {
    final messenger = ScaffoldMessenger.of(context);
    ClientAbsenceResult? result;
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) => _AbsenceDialog(
        widget.client,
        onCaptured: (captured) => result = captured,
      ),
    );
    if (saved != true || result == null) return;
    messenger.showSnackBar(SnackBar(content: Text(absenceOutcome(result!))));
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: appState,
      builder: (context, _) {
        final absences = appState.clientAbsencesOf(widget.client.id);
        return SectionCard(
          title: 'Abwesenheiten',
          subtitle: 'Einsätze in dieser Zeit werden ausgesetzt',
          action: TextButton.icon(
            onPressed: _capture,
            icon: const Icon(Icons.add, size: 16),
            label: const Text('Erfassen'),
          ),
          child: absences.isEmpty
              ? Text(
                  _failed
                      ? 'Die Abwesenheiten konnten nicht geladen werden.'
                      : 'Keine Abwesenheiten erfasst.',
                  style: AppText.small,
                )
              : Column(
                  children: [
                    for (final absence in absences)
                      InfoRow(
                        label: absence.reasonLabel,
                        value:
                            '${dateDe(absence.start)} – ${dateDe(absence.end)}',
                        icon: Icons.flight_takeoff_outlined,
                      ),
                  ],
                ),
        );
      },
    );
  }
}

class _AbsenceDialog extends StatefulWidget {
  const _AbsenceDialog(this.client, {required this.onCaptured});
  final Client client;
  final ValueChanged<ClientAbsenceResult> onCaptured;

  @override
  State<_AbsenceDialog> createState() => _AbsenceDialogState();
}

class _AbsenceDialogState extends State<_AbsenceDialog>
    with SaveFlow<_AbsenceDialog> {
  var _start = DateUtils.dateOnly(DateTime.now());
  late var _end = _start;
  var _reason = 'krankenhaus';

  Future<DateTime?> _pick(DateTime initial, String help) => showDatePicker(
    context: context,
    initialDate: initial,
    firstDate: DateTime(2000),
    lastDate: DateTime.now().add(const Duration(days: 365 * 2)),
    helpText: help,
  );

  Widget _day(String label, DateTime value, ValueChanged<DateTime> set) =>
      OutlinedButton.icon(
        onPressed: saving
            ? null
            : () async {
                final picked = await _pick(value, label);
                if (picked != null) setState(() => set(picked));
              },
        icon: const Icon(Icons.calendar_today_outlined, size: 16),
        label: Text('$label ${dateDe(value)}', overflow: TextOverflow.ellipsis),
      );

  @override
  Widget build(BuildContext context) {
    final problem = absenceProblem(_start, _end);
    return FormDialog(
      title: 'Abwesenheit erfassen',
      saveLabel: 'Erfassen',
      saving: saving,
      canSave: problem == null,
      onSave: () => submit(
        {},
        () async => widget.onCaptured(
          await appState.addClientAbsence(
            widget.client,
            start: _start,
            end: _end,
            reason: _reason,
          ),
        ),
      ),
      error: error,
      children: [
        Text(widget.client.name, style: AppText.small),
        Row(
          children: [
            Expanded(child: _day('Von', _start, (d) => _start = d)),
            const SizedBox(width: 8),
            Expanded(child: _day('Bis', _end, (d) => _end = d)),
          ],
        ),
        if (problem != null)
          Text(
            problem,
            style: AppText.small.copyWith(color: NahbarColors.rose),
          ),
        dropdownField<String>(
          label: 'Grund',
          value: _reason,
          options: absenceReasons,
          onChanged: (reason) => setState(() => _reason = reason ?? _reason),
        ),
      ],
    );
  }
}
