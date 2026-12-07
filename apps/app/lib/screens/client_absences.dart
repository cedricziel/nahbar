import 'package:flutter/material.dart';

import '../app_state.dart';
import '../client_absence_model.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import 'form_dialog.dart';

/// The longest an absence may last, in months. The API refuses more.
const maxAbsenceMonths = 6;

/// Why [start] to [end] cannot be saved as an absence, or null when it can.
/// The API checks the same rules, plus overlaps with other absences. A
/// [change] of an existing absence may end before today: the client came back
/// earlier.
String? absenceProblem(
  DateTime start,
  DateTime end, {
  DateTime? now,
  bool change = false,
}) {
  if (end.isBefore(start)) return 'Das Ende darf nicht vor dem Beginn liegen.';
  if (!change && end.isBefore(DateUtils.dateOnly(now ?? DateTime.now()))) {
    return 'Das Ende darf nicht in der Vergangenheit liegen.';
  }
  if (end.isAfter(
    DateTime(start.year, start.month + maxAbsenceMonths, start.day),
  )) {
    return 'Eine Abwesenheit darf höchstens $maxAbsenceMonths Monate dauern.';
  }
  return null;
}

String _visitsPhrase(int count, String what) =>
    count == 1 ? '1 Einsatz $what' : '$count Einsätze $what';

String _undecidedPhrase(int count) => count == 1
    ? '1 Einsatz von heute ist noch zu entscheiden.'
    : '$count Einsätze von heute sind noch zu entscheiden.';

/// What the office is told after an absence was captured.
String absenceOutcome(ClientAbsenceResult result) {
  final suspended = result.suspended;
  final undecided = result.undecided.length;
  return [
    suspended == 0
        ? 'Abwesenheit erfasst, keine Einsätze betroffen.'
        : 'Abwesenheit erfasst, ${_visitsPhrase(suspended, 'ausgesetzt')}.',
    if (undecided > 0) _undecidedPhrase(undecided),
  ].join(' ');
}

/// What the office is told after an absence was changed or [lifted].
String absenceChangeOutcome(
  ClientAbsenceResult result, {
  required bool lifted,
}) {
  final undecided = result.undecided.length;
  return [
    lifted ? 'Abwesenheit aufgehoben.' : 'Abwesenheit geändert.',
    if (result.suspended > 0)
      '${_visitsPhrase(result.suspended, 'ausgesetzt')}.',
    if (result.reinstated > 0)
      '${_visitsPhrase(result.reinstated, 'wieder geplant')}.',
    if (undecided > 0) _undecidedPhrase(undecided),
  ].join(' ');
}

enum _AbsenceAction { change, lift }

/// The planned absences of a client, e.g. a hospital stay, and the buttons to
/// capture, change and lift one. Visits in an absence are suspended from
/// tomorrow on; visits an absence no longer covers are planned again.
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

  /// Opens the dialog for [absence], or for a new one, and tells the result.
  Future<void> _edit([ClientAbsence? absence]) async {
    final noticeContext = context;
    final messenger = ScaffoldMessenger.of(noticeContext);
    ClientAbsenceResult? result;
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) => _AbsenceDialog(
        widget.client,
        absence: absence,
        onSaved: (done) => result = done,
      ),
    );
    if (saved != true || result == null) return;
    showNotice(
      noticeContext,
      absence == null
          ? absenceOutcome(result!)
          : absenceChangeOutcome(result!, lifted: false),
      kind: NoticeKind.success,
      messenger: messenger,
    );
  }

  Future<void> _lift(ClientAbsence absence) async {
    final noticeContext = context;
    final messenger = ScaffoldMessenger.of(noticeContext);
    final confirmed = await confirmAction(
      context,
      title: 'Abwesenheit aufheben?',
      message:
          '${absence.reasonLabel}, ${dateDe(absence.start)} – ${dateDe(absence.end)}. '
          'Die ausgesetzten Einsätze werden wieder geplant, soweit sie noch '
          'bevorstehen. Die Betreuungskräfte erfahren davon.',
      confirmLabel: 'Aufheben',
    );
    if (!confirmed || !mounted) return;
    ClientAbsenceResult? result;
    final ok = await runApiAction(
      context,
      () async =>
          result = await appState.removeClientAbsence(widget.client, absence),
    );
    if (ok && result != null) {
      showNotice(
        noticeContext,
        absenceChangeOutcome(result!, lifted: true),
        kind: NoticeKind.success,
        messenger: messenger,
      );
    }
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
            onPressed: _edit,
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
                      _AbsenceRow(
                        absence,
                        onChange: () => _edit(absence),
                        onLift: () => _lift(absence),
                      ),
                  ],
                ),
        );
      },
    );
  }
}

class _AbsenceRow extends StatelessWidget {
  const _AbsenceRow(
    this.absence, {
    required this.onChange,
    required this.onLift,
  });
  final ClientAbsence absence;
  final VoidCallback onChange;
  final VoidCallback onLift;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 4, bottom: 4),
    child: Row(
      children: [
        const Icon(
          Icons.flight_takeoff_outlined,
          size: 16,
          color: NahbarColors.muted,
        ),
        const SizedBox(width: 8),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(absence.reasonLabel, style: AppText.small),
              Text(
                '${dateDe(absence.start)} – ${dateDe(absence.end)}',
                style: AppText.body.copyWith(fontWeight: FontWeight.w600),
              ),
            ],
          ),
        ),
        PopupMenuButton<_AbsenceAction>(
          tooltip: 'Abwesenheit bearbeiten',
          onSelected: (action) => switch (action) {
            _AbsenceAction.change => onChange(),
            _AbsenceAction.lift => onLift(),
          },
          itemBuilder: (_) => const [
            PopupMenuItem(value: _AbsenceAction.change, child: Text('Ändern')),
            PopupMenuItem(value: _AbsenceAction.lift, child: Text('Aufheben')),
          ],
        ),
      ],
    ),
  );
}

class _AbsenceDialog extends StatefulWidget {
  const _AbsenceDialog(this.client, {this.absence, required this.onSaved});
  final Client client;

  /// The absence to change, or null to capture a new one.
  final ClientAbsence? absence;
  final ValueChanged<ClientAbsenceResult> onSaved;

  @override
  State<_AbsenceDialog> createState() => _AbsenceDialogState();
}

class _AbsenceDialogState extends State<_AbsenceDialog>
    with SaveFlow<_AbsenceDialog> {
  late var _start = widget.absence?.start ?? DateUtils.dateOnly(DateTime.now());
  late var _end = widget.absence?.end ?? _start;
  late var _reason = widget.absence?.reason ?? 'krankenhaus';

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
    final existing = widget.absence;
    final problem = absenceProblem(_start, _end, change: existing != null);
    return FormDialog(
      title: existing == null ? 'Abwesenheit erfassen' : 'Abwesenheit ändern',
      saveLabel: existing == null ? 'Erfassen' : 'Speichern',
      saving: saving,
      canSave: problem == null,
      onSave: () => submit(
        {},
        () async => widget.onSaved(
          existing == null
              ? await appState.addClientAbsence(
                  widget.client,
                  start: _start,
                  end: _end,
                  reason: _reason,
                )
              : await appState.updateClientAbsence(
                  widget.client,
                  existing,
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
