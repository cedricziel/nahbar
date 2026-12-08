import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';

import 'models.dart';
import 'theme.dart';

/// A controlled date field. [initialDate] sets where the picker opens when
/// [value] is empty. The default range is 2000 through the end of the year ten
/// years from now. Set [clearable] to let the user submit null.
class DateField extends StatelessWidget {
  const DateField({
    super.key,
    required this.label,
    required this.value,
    required this.onChanged,
    this.firstDate,
    this.lastDate,
    this.initialDate,
    this.clearable = false,
    this.emptyText,
    this.valuePrefix,
    this.icon = Icons.calendar_today_outlined,
    this.errorText,
    this.selectableDayPredicate,
  });

  final String label;
  final DateTime? value;
  final ValueChanged<DateTime?>? onChanged;

  /// Limits the days the calendar offers, e.g. to Mondays. [value] and
  /// [initialDate] must satisfy it.
  final SelectableDayPredicate? selectableDayPredicate;
  final DateTime? firstDate;
  final DateTime? lastDate;
  final DateTime? initialDate;
  final bool clearable;
  final String? emptyText;
  final String? valuePrefix;
  final IconData icon;
  final String? errorText;

  Future<DateTime?> _pick(BuildContext context) {
    final today = DateTime.now();
    final first = DateUtils.dateOnly(firstDate ?? DateTime(2000));
    final last = DateUtils.dateOnly(
      lastDate ?? DateTime(today.year + 10, 12, 31),
    );
    final initial = DateUtils.dateOnly(value ?? initialDate ?? today);
    return showDatePicker(
      context: context,
      initialDate: initial.isBefore(first)
          ? first
          : initial.isAfter(last)
          ? last
          : initial,
      firstDate: first,
      lastDate: last,
      helpText: label,
      selectableDayPredicate: selectableDayPredicate,
      builder: _germanPicker,
    );
  }

  @override
  Widget build(BuildContext context) => _PickerField<DateTime>(
    label: label,
    value: value,
    onChanged: onChanged,
    pick: _pick,
    clearable: clearable,
    emptyText: emptyText ?? '$label festlegen',
    valueText: value == null ? null : dateDe(value!),
    valuePrefix: valuePrefix,
    icon: icon,
    errorText: errorText,
  );
}

/// A controlled 24-hour time field. [initialTime] sets where the picker opens
/// when [value] is empty. Set [clearable] to let the user submit null.
class TimeField extends StatelessWidget {
  const TimeField({
    super.key,
    required this.label,
    required this.value,
    required this.onChanged,
    this.initialTime,
    this.clearable = false,
    this.emptyText,
    this.valuePrefix,
    this.valueSuffix,
    this.errorText,
  });

  final String label;
  final TimeOfDay? value;
  final ValueChanged<TimeOfDay?>? onChanged;
  final TimeOfDay? initialTime;
  final bool clearable;
  final String? emptyText;
  final String? valuePrefix;
  final String? valueSuffix;
  final String? errorText;

  @override
  Widget build(BuildContext context) {
    final time = value;
    return _PickerField<TimeOfDay>(
      label: label,
      value: time,
      onChanged: onChanged,
      pick: (context) => showTimePicker(
        context: context,
        initialTime: time ?? initialTime ?? TimeOfDay.now(),
        helpText: label,
        builder: _timePicker,
      ),
      clearable: clearable,
      emptyText: emptyText ?? '$label wählen',
      valueText: time == null
          ? null
          : timeDe(DateTime(0, 1, 1, time.hour, time.minute)),
      valuePrefix: valuePrefix,
      valueSuffix: valueSuffix,
      icon: Icons.schedule_outlined,
      errorText: errorText,
    );
  }
}

Widget _germanPicker(BuildContext context, Widget? child) =>
    Localizations.override(
      context: context,
      locale: const Locale('de', 'DE'),
      delegates: GlobalMaterialLocalizations.delegates,
      child: child,
    );

Widget _timePicker(BuildContext context, Widget? child) {
  // The keyboard dialog has a fixed height. Keep the German actions on one row.
  final actionStyle = TextButton.styleFrom(
    minimumSize: const Size(48, 40),
    padding: const EdgeInsets.symmetric(horizontal: 6),
  );
  return _germanPicker(
    context,
    TimePickerTheme(
      data: TimePickerTheme.of(context).copyWith(
        padding: const EdgeInsets.all(AppSpacing.lg),
        cancelButtonStyle: actionStyle,
        confirmButtonStyle: actionStyle,
      ),
      child: MediaQuery(
        data: MediaQuery.of(context).copyWith(alwaysUse24HourFormat: true),
        child: child!,
      ),
    ),
  );
}

class _PickerField<T> extends StatelessWidget {
  const _PickerField({
    required this.label,
    required this.value,
    required this.onChanged,
    required this.pick,
    required this.clearable,
    required this.emptyText,
    required this.valueText,
    required this.valuePrefix,
    this.valueSuffix,
    required this.icon,
    required this.errorText,
  });

  final String label;
  final T? value;
  final ValueChanged<T?>? onChanged;
  final Future<T?> Function(BuildContext) pick;
  final bool clearable;
  final String emptyText;
  final String? valueText;
  final String? valuePrefix;
  final String? valueSuffix;
  final IconData icon;
  final String? errorText;

  @override
  Widget build(BuildContext context) {
    final change = onChanged;
    final text = valueText == null
        ? emptyText
        : [?valuePrefix, valueText, ?valueSuffix].join(' ');
    final button = Semantics(
      label: label,
      child: OutlinedButton.icon(
        onPressed: change == null
            ? null
            : () async {
                final selected = await pick(context);
                if (context.mounted && selected != null) change(selected);
              },
        icon: Icon(icon, size: AppIconSize.sm),
        label: Text(text, textAlign: TextAlign.center),
      ),
    );
    final field = clearable && value != null
        ? Row(
            children: [
              Expanded(child: button),
              IconButton(
                tooltip: '$label entfernen',
                onPressed: change == null ? null : () => change(null),
                icon: const Icon(Icons.clear),
              ),
            ],
          )
        : button;
    final message = errorText;
    if (message == null) return field;
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        field,
        Padding(
          padding: const EdgeInsets.only(
            top: AppSpacing.xs,
            left: AppSpacing.md,
          ),
          child: Semantics(
            liveRegion: true,
            child: Text(
              message,
              style: AppText.small.copyWith(color: NahbarColors.rose),
            ),
          ),
        ),
      ],
    );
  }
}
