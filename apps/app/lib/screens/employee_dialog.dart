import 'package:flutter/material.dart';

import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import 'form_dialog.dart';

/// Create ([existing] null) or edit an employee: employment type, weekly
/// hours, qualifications, vacation entitlement and a planned exit. When the
/// save set or moved the exit date, a notice reports what that did to the
/// planning.
Future<bool> showEmployeeDialog(
  BuildContext context, {
  Employee? existing,
}) async {
  ExitPlanning? planning;
  final saved = await showDialog<bool>(
    context: context,
    builder: (_) =>
        EmployeeDialog(existing: existing, onExitPlanning: (p) => planning = p),
  );
  if (planning?.message case final message? when context.mounted) {
    await showDialog<void>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Austritt gespeichert'),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 460),
          child: Text(
            planning!.visitsNeedingSubstitute > 0
                ? '$message\nIm Dienstplan sind sie als „Vertretung nötig“ markiert.'
                : message,
          ),
        ),
        actions: [
          FilledButton(
            onPressed: () => Navigator.pop(context),
            child: const Text('Schließen'),
          ),
        ],
      ),
    );
  }
  return saved ?? false;
}

class EmployeeDialog extends StatefulWidget {
  const EmployeeDialog({super.key, this.existing, this.onExitPlanning});
  final Employee? existing;

  /// Receives what a saved exit date did to the planning.
  final ValueChanged<ExitPlanning?>? onExitPlanning;

  @override
  State<EmployeeDialog> createState() => _EmployeeDialogState();
}

class _EmployeeDialogState extends State<EmployeeDialog>
    with SaveFlow<EmployeeDialog> {
  late final first = TextEditingController(text: widget.existing?.firstName);
  late final last = TextEditingController(text: widget.existing?.lastName);
  late final email = TextEditingController(text: widget.existing?.email);
  late final team = TextEditingController(text: widget.existing?.team);
  late final location = TextEditingController(text: widget.existing?.location);
  late final hours = TextEditingController(
    text: decimalText(widget.existing?.weeklyHours ?? 20),
  );
  late final vacation = TextEditingController(
    text: decimalText(widget.existing?.vacationDays ?? 30),
  );
  late final carryover = TextEditingController(
    text: decimalText(widget.existing?.vacationCarryover ?? 0),
  );
  late final qualifications = TextEditingController(
    text: widget.existing?.qualifications.join(', '),
  );
  late String type = widget.existing?.employmentType ?? 'part_time';
  late bool active = widget.existing?.active ?? true;
  late DateTime? exitDate = widget.existing?.exitDate;

  bool get editing => widget.existing != null;

  @override
  void dispose() {
    for (final controller in [
      first,
      last,
      email,
      team,
      location,
      hours,
      vacation,
      carryover,
      qualifications,
    ]) {
      controller.dispose();
    }
    super.dispose();
  }

  Map<String, String> validate() {
    final weekly = parseDecimal(hours.text);
    final days = parseDecimal(vacation.text);
    final carried = parseDecimal(carryover.text);
    return {
      if (first.text.trim().isEmpty) 'firstName': 'Pflichtfeld',
      if (last.text.trim().isEmpty) 'lastName': 'Pflichtfeld',
      if (weekly == null) 'weeklyHours': 'Gib eine Zahl an.',
      if (days == null) 'vacationDays': 'Gib eine Zahl an.',
      if (carried == null) 'vacationCarryover': 'Gib eine Zahl an.',
    };
  }

  Future<void> save() => submit(validate(), () async {
    final weekly = parseDecimal(hours.text)!;
    final names = [
      for (final name in qualifications.text.split(','))
        if (name.trim().isNotEmpty) name.trim(),
    ];
    final existing = widget.existing;
    final employee = Employee(
      id: existing?.id ?? 'e${DateTime.now().microsecondsSinceEpoch}',
      firstName: first.text.trim(),
      lastName: last.text.trim(),
      email: email.text.trim(),
      team: team.text.trim(),
      location: location.text.trim(),
      employmentType: type,
      weeklyHours: weekly,
      targetHours: type == 'honorary' ? 0 : (weekly * 4.33 * 10).round() / 10,
      plannedHours: existing?.plannedHours ?? 0,
      actualHours: existing?.actualHours ?? 0,
      vacationDays: parseDecimal(vacation.text)!,
      vacationCarryover: parseDecimal(carryover.text)!,
      vacationUsed: existing?.vacationUsed ?? 0,
      qualifications: names,
      qualificationValidUntil: {
        for (final entry
            in (existing?.qualificationValidUntil ?? const <String, String>{})
                .entries)
          if (names.contains(entry.key)) entry.key: entry.value,
      },
      active: active,
      exitDate: exitDate,
    );

    widget.onExitPlanning?.call(await appState.saveEmployee(employee));
  });

  @override
  Widget build(BuildContext context) {
    const decimal = TextInputType.numberWithOptions(decimal: true);
    return FormDialog(
      title: editing ? 'Mitarbeitende bearbeiten' : 'Neue Kraft anlegen',
      saveLabel: editing ? 'Speichern' : 'Anlegen',
      saving: saving,
      onSave: save,
      error: error,
      children: [
        textField(first, 'Vorname', errorText: fieldError('firstName')),
        textField(last, 'Nachname', errorText: fieldError('lastName')),
        textField(
          email,
          'E-Mail',
          errorText: fieldError('email'),
          keyboard: TextInputType.emailAddress,
        ),
        dropdownField<String>(
          label: 'Beschäftigungsart',
          value: type,
          options: const {
            'full_time': 'Vollzeit',
            'part_time': 'Teilzeit',
            'minijob': 'Minijob',
            'honorary': 'Ehrenamt',
          },
          errorText: fieldError('employmentType'),
          onChanged: (v) => setState(() => type = v ?? type),
        ),
        textField(
          hours,
          'Wochenstunden',
          errorText: fieldError('weeklyHours'),
          keyboard: decimal,
        ),
        textField(team, 'Team', errorText: fieldError('team')),
        textField(location, 'Standort', errorText: fieldError('location')),
        textField(
          vacation,
          'Urlaubsanspruch in Tagen',
          errorText: fieldError('vacationDays'),
          keyboard: decimal,
        ),
        textField(
          carryover,
          'Resturlaub aus dem Vorjahr in Tagen',
          errorText: fieldError('vacationCarryover'),
          keyboard: decimal,
        ),
        textField(
          qualifications,
          'Qualifikationen (durch Komma getrennt)',
          errorText: fieldError('qualifications'),
        ),
        _ExitDateField(
          value: exitDate,
          errorText: fieldError('exitDate'),
          onChanged: (value) => setState(() => exitDate = value),
        ),
        SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('Aktiv'),
          subtitle: const Text(
            'Inaktive Personen erscheinen nicht in der Planung.',
          ),
          value: active,
          onChanged: (value) => setState(() => active = value),
        ),
      ],
    );
  }
}

/// Picks or clears the last working day (Austrittsdatum).
class _ExitDateField extends StatelessWidget {
  const _ExitDateField({
    required this.value,
    required this.onChanged,
    this.errorText,
  });

  final DateTime? value;
  final ValueChanged<DateTime?> onChanged;
  final String? errorText;

  @override
  Widget build(BuildContext context) {
    final today = DateTime.now();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            Expanded(
              child: OutlinedButton.icon(
                onPressed: () async {
                  final selected = await showDatePicker(
                    context: context,
                    initialDate: value ?? today,
                    firstDate: DateTime(2000),
                    lastDate: DateTime(today.year + 10, 12, 31),
                    helpText: 'Austrittsdatum',
                  );
                  if (selected != null) onChanged(selected);
                },
                icon: const Icon(Icons.event_busy_outlined, size: 16),
                label: Text(
                  value == null
                      ? 'Austrittsdatum festlegen'
                      : 'Austritt am ${dateDe(value!)}',
                  overflow: TextOverflow.ellipsis,
                ),
              ),
            ),
            if (value != null)
              IconButton(
                tooltip: 'Austrittsdatum entfernen',
                onPressed: () => onChanged(null),
                icon: const Icon(Icons.clear),
              ),
          ],
        ),
        if (errorText case final text?)
          Padding(
            padding: const EdgeInsets.only(top: 4, left: 12),
            child: Text(
              text,
              style: const TextStyle(color: NahbarColors.rose, fontSize: 12),
            ),
          ),
      ],
    );
  }
}
