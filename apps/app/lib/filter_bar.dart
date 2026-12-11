import 'package:flutter/material.dart';

import 'models.dart';
import 'search_select.dart';
import 'theme.dart';
import 'two_weeks_model.dart';

/// Steps through calendar months with previous and next buttons around the
/// month's name. [month] and the value passed to [onChanged] are the first day
/// of a month. [min] and [max] (any day of the first and last month allowed)
/// grey out the step beyond them; [showToday] adds a "Heute" button for the
/// current month, [showLabel] false drops the name where the page already
/// shows it, and [enabled] false greys the buttons out while a load runs. The
/// buttons are keyed `<keyPrefix>-prev`, `<keyPrefix>-next` and
/// `<keyPrefix>-today`.
class MonthStepper extends StatelessWidget {
  const MonthStepper({
    super.key,
    required this.month,
    required this.onChanged,
    this.keyPrefix = 'month',
    this.min,
    this.max,
    this.enabled = true,
    this.showLabel = true,
    this.showToday = false,
  });

  final String keyPrefix;
  final DateTime month;
  final ValueChanged<DateTime> onChanged;
  final DateTime? min;
  final DateTime? max;
  final bool enabled;
  final bool showLabel;
  final bool showToday;

  static int _index(DateTime d) => d.year * 12 + d.month;

  bool _allows(DateTime m) =>
      (min == null || _index(m) >= _index(min!)) &&
      (max == null || _index(m) <= _index(max!));

  void _step(int months) =>
      onChanged(DateTime(month.year, month.month + months));

  @override
  Widget build(BuildContext context) {
    final previous = DateTime(month.year, month.month - 1);
    final next = DateTime(month.year, month.month + 1);
    final now = DateTime.now();
    final current = DateTime(now.year, now.month);
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        IconButton(
          key: Key('$keyPrefix-prev'),
          tooltip: 'Vorheriger Monat',
          onPressed: enabled && _allows(previous) ? () => _step(-1) : null,
          icon: const Icon(Icons.chevron_left, size: AppIconSize.lg),
        ),
        if (showLabel)
          Flexible(
            child: Text(
              monthDe(month),
              style: AppText.body.copyWith(fontWeight: FontWeight.w700),
              overflow: TextOverflow.ellipsis,
            ),
          ),
        IconButton(
          key: Key('$keyPrefix-next'),
          tooltip: 'Nächster Monat',
          onPressed: enabled && _allows(next) ? () => _step(1) : null,
          icon: const Icon(Icons.chevron_right, size: AppIconSize.lg),
        ),
        if (showToday)
          TextButton(
            key: Key('$keyPrefix-today'),
            onPressed: enabled && _allows(current)
                ? () => onChanged(current)
                : null,
            child: const Text('Heute'),
          ),
      ],
    );
  }
}

/// Previous, "Heute" and next buttons with an optional [label] behind them;
/// the base of the week, week-pair and day steppers. The buttons are keyed
/// `<keyPrefix>-prev`, `<keyPrefix>-today` and `<keyPrefix>-next`; a null
/// callback greys the buttons out while a load runs.
class _StepperBar extends StatelessWidget {
  const _StepperBar({
    required this.keyPrefix,
    required this.previousTooltip,
    required this.nextTooltip,
    required this.onPrevious,
    required this.onToday,
    required this.onNext,
    this.label,
  });

  final String keyPrefix;
  final String previousTooltip;
  final String nextTooltip;
  final VoidCallback? onPrevious;
  final VoidCallback? onToday;
  final VoidCallback? onNext;
  final String? label;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        IconButton(
          key: Key('$keyPrefix-prev'),
          tooltip: previousTooltip,
          onPressed: onPrevious,
          icon: const Icon(Icons.chevron_left, size: AppIconSize.lg),
        ),
        TextButton(
          key: Key('$keyPrefix-today'),
          onPressed: onToday,
          child: const Text('Heute'),
        ),
        IconButton(
          key: Key('$keyPrefix-next'),
          tooltip: nextTooltip,
          onPressed: onNext,
          icon: const Icon(Icons.chevron_right, size: AppIconSize.lg),
        ),
        if (label case final text?)
          Flexible(
            child: Padding(
              padding: const EdgeInsets.only(left: AppSpacing.sm),
              child: Text(
                text,
                style: context.labelText,
                overflow: TextOverflow.ellipsis,
              ),
            ),
          ),
      ],
    );
  }
}

/// Steps through calendar weeks with previous and next buttons and a "Heute"
/// button; [week] and the value passed to [onChanged] are Mondays. A [label]
/// follows the buttons, [enabled] false greys them out while a load runs.
class WeekStepper extends StatelessWidget {
  const WeekStepper({
    super.key,
    required this.week,
    required this.onChanged,
    this.label,
    this.enabled = true,
  });

  final DateTime week;
  final ValueChanged<DateTime> onChanged;
  final String? label;
  final bool enabled;

  /// The Monday of the week that contains [day].
  static DateTime mondayOf(DateTime day) =>
      DateTime(day.year, day.month, day.day - (day.weekday - 1));

  DateTime _shifted(int weeks) =>
      DateTime(week.year, week.month, week.day + weeks * 7);

  @override
  Widget build(BuildContext context) => _StepperBar(
    keyPrefix: 'week',
    previousTooltip: 'Vorherige Woche',
    nextTooltip: 'Nächste Woche',
    onPrevious: enabled ? () => onChanged(_shifted(-1)) : null,
    onToday: enabled ? () => onChanged(mondayOf(DateTime.now())) : null,
    onNext: enabled ? () => onChanged(_shifted(1)) : null,
    label: label,
  );
}

/// Steps through single days with previous and next buttons and a "Heute"
/// button; [day] and the value passed to [onChanged] are dates at midnight.
/// The date itself is the label, [enabled] false greys the buttons out.
class DayStepper extends StatelessWidget {
  const DayStepper({
    super.key,
    required this.day,
    required this.onChanged,
    this.enabled = true,
  });

  final DateTime day;
  final ValueChanged<DateTime> onChanged;
  final bool enabled;

  DateTime _shifted(int days) => DateTime(day.year, day.month, day.day + days);

  @override
  Widget build(BuildContext context) => _StepperBar(
    keyPrefix: 'day',
    previousTooltip: 'Vorheriger Tag',
    nextTooltip: 'Nächster Tag',
    onPrevious: enabled ? () => onChanged(_shifted(-1)) : null,
    onToday: enabled ? () => onChanged(_today()) : null,
    onNext: enabled ? () => onChanged(_shifted(1)) : null,
    label: dateDe(day),
  );

  static DateTime _today() {
    final now = DateTime.now();
    return DateTime(now.year, now.month, now.day);
  }
}

/// A labelled drop-down whose first entry, with the empty value, means "all".
class FilterDropdown extends StatelessWidget {
  const FilterDropdown({
    super.key,
    required this.label,
    required this.value,
    required this.options,
    required this.onChanged,
  });

  final String label;
  final String value;

  /// Value to display text; the empty value is added as "Alle".
  final Map<String, String> options;
  final ValueChanged<String> onChanged;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: 168,
      child: InputDecorator(
        decoration: InputDecoration(
          labelText: label,
          isDense: true,
          contentPadding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.md,
            vertical: 6,
          ),
          border: OutlineInputBorder(
            borderRadius: AppRadius.md,
            borderSide: BorderSide(color: context.colors.border),
          ),
        ),
        child: DropdownButtonHideUnderline(
          child: DropdownButton<String>(
            isExpanded: true,
            isDense: true,
            value: options.containsKey(value) ? value : '',
            style: TextStyle(fontSize: 13, color: context.colors.ink),
            items: [
              const DropdownMenuItem(value: '', child: Text('Alle')),
              for (final entry in options.entries)
                DropdownMenuItem(
                  value: entry.key,
                  child: Text(entry.value, overflow: TextOverflow.ellipsis),
                ),
            ],
            onChanged: (v) => onChanged(v ?? ''),
          ),
        ),
      ),
    );
  }
}

class FilterSearchSelect extends StatelessWidget {
  const FilterSearchSelect({
    super.key,
    required this.label,
    required this.value,
    required this.options,
    required this.onChanged,
    this.clearLabel = 'Alle',
  });

  final String label;
  final String value;
  final Map<String, String> options;
  final ValueChanged<String> onChanged;

  /// The entry that clears the filter, e.g. „Alle Teams“.
  final String clearLabel;

  @override
  Widget build(BuildContext context) => SizedBox(
    width: 168,
    child: SearchSelect<String>(
      label: label,
      value: options.containsKey(value) ? value : null,
      options: options,
      clearLabel: clearLabel,
      onChanged: (v) => onChanged(v ?? ''),
    ),
  );
}

/// The ways to read the utilization.
enum UtilizationView {
  month('Monat'),
  twoWeeks('Zwei Wochen'),
  board('Planungstafel');

  const UtilizationView(this.label);
  final String label;
}

/// One choice of a [ViewSwitch]: the [value] it selects, its [label] and an
/// optional [icon].
class ViewSegment<T> {
  const ViewSegment(this.value, this.label, {this.icon});

  final T value;
  final String label;
  final IconData? icon;
}

/// Switches between views of one page: one segment per [segments] entry, the
/// one whose value equals [selected] highlighted, [onChanged] told the value
/// of a tapped segment. On a screen too narrow for the labels the switch
/// scales down instead of overflowing. Not for form inputs; they stay a
/// `SegmentedButton` inside their form.
class ViewSwitch<T> extends StatelessWidget {
  const ViewSwitch({
    super.key,
    required this.segments,
    required this.selected,
    required this.onChanged,
  });

  final List<ViewSegment<T>> segments;
  final T selected;
  final ValueChanged<T> onChanged;

  @override
  Widget build(BuildContext context) => FittedBox(
    fit: BoxFit.scaleDown,
    alignment: Alignment.centerLeft,
    child: SegmentedButton<T>(
      showSelectedIcon: false,
      style: SegmentedButton.styleFrom(
        minimumSize: const Size(0, AppControlHeight.viewSwitch),
      ),
      segments: [
        for (final segment in segments)
          ButtonSegment(
            value: segment.value,
            label: Text(segment.label),
            icon: segment.icon == null ? null : Icon(segment.icon),
          ),
      ],
      selected: {selected},
      onSelectionChanged: (selection) => onChanged(selection.single),
    ),
  );
}

/// Switches the utilization between the month, the two-week view and the
/// planning board.
class UtilizationViewSwitch extends StatelessWidget {
  const UtilizationViewSwitch({
    super.key,
    required this.view,
    required this.onChanged,
  });

  final UtilizationView view;
  final ValueChanged<UtilizationView> onChanged;

  @override
  Widget build(BuildContext context) => ViewSwitch<UtilizationView>(
    key: const Key('utilization-view'),
    segments: [for (final v in UtilizationView.values) ViewSegment(v, v.label)],
    selected: view,
    onChanged: onChanged,
  );
}

/// Steps through pairs of an odd and the following calendar week with previous
/// and next buttons and a "Heute" button; [weekA] and the value passed to
/// [onChanged] are the Mondays of week A. The label names both weeks.
class WeekPairStepper extends StatelessWidget {
  const WeekPairStepper({
    super.key,
    required this.weekA,
    required this.onChanged,
    this.enabled = true,
  });

  final DateTime weekA;
  final ValueChanged<DateTime> onChanged;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    final weekB = DateTime(weekA.year, weekA.month, weekA.day + 7);
    final sunday = DateTime(weekB.year, weekB.month, weekB.day + 6);
    return _StepperBar(
      keyPrefix: 'pair',
      previousTooltip: 'Vorheriges Wochenpaar',
      nextTooltip: 'Nächstes Wochenpaar',
      onPrevious: enabled ? () => onChanged(previousWeekPair(weekA)) : null,
      onToday: enabled ? () => onChanged(weekPairStart(DateTime.now())) : null,
      onNext: enabled ? () => onChanged(nextWeekPair(weekA)) : null,
      label:
          '${calendarWeekLabel(weekA)} und ${calendarWeekLabel(weekB)} · '
          '${dateShort(weekA)} – ${dateShort(sunday)} ${sunday.year}',
    );
  }
}
