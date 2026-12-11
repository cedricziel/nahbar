import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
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
  }) : typed = false,
       lastDateMessage = null;

  /// A date typed as eight digits (`12011936`) or with dots (`12.1.1936`),
  /// with the calendar one tap away. The text is checked when the field loses
  /// focus or on Enter, and then shown as `TT.MM.JJJJ`. [lastDateMessage]
  /// words the refusal of a day after [lastDate].
  const DateField.typed({
    super.key,
    required this.label,
    required this.value,
    required this.onChanged,
    this.firstDate,
    this.lastDate,
    this.initialDate,
    this.icon = Icons.calendar_today_outlined,
    this.errorText,
    this.lastDateMessage,
  }) : typed = true,
       clearable = false,
       emptyText = null,
       valuePrefix = null,
       selectableDayPredicate = null;

  final bool typed;
  final String? lastDateMessage;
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
  Widget build(BuildContext context) => typed
      ? _TypedDateField(field: this)
      : _PickerField<DateTime>(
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

const dateTypedHint = 'Bitte ein gültiges Datum eingeben, z. B. 12011936';

final _digits = RegExp(r'^(\d{2})(\d{2})(\d{4})$');
final _dotted = RegExp(r'^(\d{1,2})\.(\d{1,2})\.(\d{4})$');

/// The day [text] names, from eight digits (`TTMMJJJJ`) or `T.M.JJJJ` to
/// `TT.MM.JJJJ`, or null when it is neither or the day does not exist. Years
/// of two digits are not guessed.
DateTime? parseTypedDate(String text) {
  final match =
      _digits.firstMatch(text.trim()) ?? _dotted.firstMatch(text.trim());
  if (match == null) return null;
  final day = int.parse(match.group(1)!);
  final month = int.parse(match.group(2)!);
  final year = int.parse(match.group(3)!);
  final date = DateTime(year, month, day);
  return date.year == year && date.month == month && date.day == day
      ? date
      : null;
}

/// The text field of [DateField.typed]: the typing is passed on as it becomes
/// a valid day, a refusal shows when the field loses focus or on Enter.
class _TypedDateField extends StatefulWidget {
  const _TypedDateField({required this.field});

  final DateField field;

  @override
  State<_TypedDateField> createState() => _TypedDateFieldState();
}

class _TypedDateFieldState extends State<_TypedDateField> {
  late final controller = TextEditingController(
    text: _text(widget.field.value),
  );
  final focus = FocusNode();
  String? problem;

  @override
  void initState() {
    super.initState();
    focus.addListener(() {
      if (!focus.hasFocus) _commit();
    });
  }

  @override
  void dispose() {
    focus.dispose();
    controller.dispose();
    super.dispose();
  }

  @override
  void didUpdateWidget(_TypedDateField old) {
    super.didUpdateWidget(old);
    final value = widget.field.value;
    final typed = _check(controller.text).date;
    // Typing that names no day (null) matches an empty value; keep it for fixing.
    if (value != typed && !(value == null && typed == null)) {
      controller.text = _text(value);
      problem = null;
    }
  }

  static String _text(DateTime? day) => day == null ? '' : dateDe(day);

  ({DateTime? date, String? problem}) _check(String text) {
    if (text.trim().isEmpty) return (date: null, problem: null);
    final day = parseTypedDate(text);
    final first = DateUtils.dateOnly(widget.field.firstDate ?? DateTime(2000));
    final last = widget.field.lastDate;
    if (day == null || day.isBefore(first)) {
      return (date: null, problem: dateTypedHint);
    }
    if (last != null && day.isAfter(DateUtils.dateOnly(last))) {
      return (
        date: null,
        problem: widget.field.lastDateMessage ?? dateTypedHint,
      );
    }
    return (date: day, problem: null);
  }

  void _typed(String text) {
    final checked = _check(text);
    if (problem != null) setState(() => problem = null);
    if (checked.date != widget.field.value)
      widget.field.onChanged?.call(checked.date);
  }

  void _commit() {
    final checked = _check(controller.text);
    if (checked.date != null) controller.text = _text(checked.date);
    if (mounted) setState(() => problem = checked.problem);
  }

  Future<void> _openCalendar() async {
    final picked = await widget.field._pick(context);
    if (!mounted || picked == null) return;
    controller.text = _text(picked);
    setState(() => problem = null);
    widget.field.onChanged?.call(picked);
  }

  @override
  Widget build(BuildContext context) {
    final field = widget.field;
    return TextField(
      controller: controller,
      focusNode: focus,
      enabled: field.onChanged != null,
      keyboardType: TextInputType.datetime,
      inputFormatters: [
        FilteringTextInputFormatter.allow(RegExp(r'[0-9.]')),
        LengthLimitingTextInputFormatter(10),
      ],
      onChanged: _typed,
      onSubmitted: (_) => _commit(),
      decoration: InputDecoration(
        labelText: field.label,
        hintText: 'TT.MM.JJJJ',
        errorText: problem ?? field.errorText,
        suffixIcon: IconButton(
          tooltip: 'Kalender öffnen',
          onPressed: field.onChanged == null ? null : _openCalendar,
          icon: Icon(field.icon),
        ),
      ),
    );
  }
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
              style: context.smallText.copyWith(color: context.colors.rose),
            ),
          ),
        ),
      ],
    );
  }
}
