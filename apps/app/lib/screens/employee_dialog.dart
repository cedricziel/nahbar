import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../buttons.dart';
import '../models.dart';
import '../series_rhythm_fields.dart';
import '../theme.dart';
import '../widgets.dart';
import '../form_dialog.dart';

/// Create ([existing] null) or edit an employee: honorary and minijob flags
/// (the employment type follows from them and the weekly hours), weekly hours
/// in hours or percent of full time, qualifications, vacation entitlement and
/// a planned exit, the weekdays she cannot be planned on, a planning note and
/// optional maximum weekly hours. When the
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
          AppButton.primary(
            label: 'Schließen',
            onPressed: () => Navigator.pop(context),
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
    text: widget.existing?.qualifications
        .where((name) => name != basicQualification)
        .join(', '),
  );
  late bool basic =
      widget.existing?.qualifications.contains(basicQualification) ?? false;
  late bool honorary = widget.existing?.employmentType == 'honorary';
  late bool minijob = widget.existing?.employmentType == 'minijob';
  bool inPercent = false;
  late bool active = widget.existing?.active ?? true;
  late DateTime? exitDate = widget.existing?.exitDate;
  late DateTime? contractEnd = widget.existing?.contractEnd;
  late List<int> unavailableWeekdays = [
    ...?widget.existing?.unavailableWeekdays,
  ];
  late final planningNote = TextEditingController(
    text: widget.existing?.planningNote,
  );
  late final maxHours = TextEditingController(
    text: switch (widget.existing?.maxWeeklyHours) {
      final value? => decimalText(value),
      null => '',
    },
  );

  bool get editing => widget.existing != null;

  double get fullTime => appState.tenantProfile.fullTimeWeeklyHours;

  /// The weekly hours the field holds, whichever unit it is in.
  double? get weeklyHours {
    final entered = parseDecimal(hours.text);
    if (entered == null || !inPercent) return entered;
    return hoursFromPercent(entered, fullTime);
  }

  void switchUnit(bool percent) {
    final weekly = weeklyHours;
    setState(() {
      inPercent = percent;
      if (weekly != null) {
        hours.text = percent
            ? plainNumber(percentOfFullTime(weekly, fullTime))
            : plainNumber(weekly);
      }
    });
  }

  /// „50 % = 20 h“ or „20 h = 50 %“: the value in the other unit.
  String? get conversion {
    final entered = parseDecimal(hours.text);
    final weekly = weeklyHours;
    if (entered == null || weekly == null) return null;
    return inPercent
        ? '${plainNumber(entered)} % = ${plainNumber(weekly)} h'
        : '${plainNumber(entered)} h = '
              '${plainNumber(percentOfFullTime(entered, fullTime))} %';
  }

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
      planningNote,
      maxHours,
    ]) {
      controller.dispose();
    }
    super.dispose();
  }

  Map<String, String> validate() {
    final weekly = weeklyHours;
    final days = parseDecimal(vacation.text);
    final carried = parseDecimal(carryover.text);
    final maximum = parseDecimal(maxHours.text);
    return {
      if (honorary && minijob)
        'employment':
            'Eine Kraft ist entweder ehrenamtlich oder im Minijob tätig',
      if (first.text.trim().isEmpty) 'firstName': 'Pflichtfeld',
      if (last.text.trim().isEmpty) 'lastName': 'Pflichtfeld',
      if (weekly == null) 'weeklyHours': 'Gib eine Zahl an.',
      if (days == null) 'vacationDays': 'Gib eine Zahl an.',
      if (carried == null) 'vacationCarryover': 'Gib eine Zahl an.',
      if (maxHours.text.trim().isNotEmpty)
        if (maximum == null || maximum <= 0)
          'maxWeeklyHours': 'Gib eine Zahl über 0 an.'
        else if (weekly != null && maximum < weekly)
          'maxWeeklyHours': maxBelowWeeklyHoursMessage,
    };
  }

  Future<void> save() => submit(validate(), () async {
    final weekly = weeklyHours!;
    final type = employmentTypeFor(
      honorary: honorary,
      minijob: minijob,
      weeklyHours: weekly,
      fullTimeHours: fullTime,
    );
    final names = [
      if (basic) basicQualification,
      for (final name in qualifications.text.split(','))
        if (name.trim().isNotEmpty && name.trim() != basicQualification)
          name.trim(),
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
      contractEnd: contractEnd,
      unavailableWeekdays: unavailableWeekdays,
      planningNote: planningNote.text.trim(),
      maxWeeklyHours: parseDecimal(maxHours.text),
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
        CheckboxListTile(
          contentPadding: EdgeInsets.zero,
          controlAffinity: ListTileControlAffinity.leading,
          title: const Text('Ehrenamt'),
          value: honorary,
          onChanged: (value) => setState(() => honorary = value ?? false),
        ),
        CheckboxListTile(
          contentPadding: EdgeInsets.zero,
          controlAffinity: ListTileControlAffinity.leading,
          title: const Text('Minijob'),
          value: minijob,
          onChanged: (value) => setState(() => minijob = value ?? false),
        ),
        if (fieldError('employment') case final problem?)
          Text(
            problem,
            style: context.smallText.copyWith(color: context.colors.rose),
          ),
        SegmentedButton<bool>(
          showSelectedIcon: false,
          segments: const [
            ButtonSegment(value: false, label: Text('Stunden')),
            ButtonSegment(value: true, label: Text('Prozent')),
          ],
          selected: {inPercent},
          onSelectionChanged: (selection) => switchUnit(selection.single),
        ),
        TextField(
          controller: hours,
          keyboardType: decimal,
          onChanged: (_) => setState(() {}),
          decoration: InputDecoration(
            labelText: inPercent
                ? 'Anteil der Vollzeit in Prozent'
                : 'Wochenstunden',
            helperText: conversion,
            errorText: fieldError('weeklyHours'),
          ),
        ),
        Text('Nicht verfügbar an', style: context.smallText),
        WeekdayChips(
          selected: unavailableWeekdays,
          onChanged: (days) => setState(() => unavailableWeekdays = days),
        ),
        TextField(
          controller: planningNote,
          maxLength: planningNoteMaxLength,
          decoration: InputDecoration(
            labelText: 'Planungshinweis',
            helperText: 'Zum Beispiel „ganzer Tag“',
            errorText: fieldError('planningNote'),
          ),
        ),
        textField(
          maxHours,
          'Höchststunden pro Woche (optional)',
          errorText: fieldError('maxWeeklyHours'),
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
        CheckboxListTile(
          contentPadding: EdgeInsets.zero,
          controlAffinity: ListTileControlAffinity.leading,
          title: const Text('Basisqualifikation (§ 53b oder vergleichbar)'),
          value: basic,
          onChanged: (value) => setState(() => basic = value ?? false),
        ),
        textField(
          qualifications,
          'Weitere Qualifikationen (durch Komma getrennt)',
          errorText: fieldError('qualifications'),
        ),
        DateField(
          clearable: true,
          value: exitDate,
          label: 'Austrittsdatum',
          valuePrefix: 'Austritt am',
          icon: Icons.event_busy_outlined,
          errorText: fieldError('exitDate'),
          onChanged: (value) => setState(() => exitDate = value),
        ),
        DateField(
          clearable: true,
          value: contractEnd,
          label: 'Befristet bis',
          valuePrefix: 'Befristet bis',
          icon: Icons.event_repeat_outlined,
          errorText: fieldError('contractEnd'),
          onChanged: (value) => setState(() => contractEnd = value),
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
