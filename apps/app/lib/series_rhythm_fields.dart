import 'package:flutter/material.dart';

import 'models.dart';
import 'search_select.dart';
import 'series_pattern.dart';
import 'theme.dart';
import 'widgets.dart';

/// The pattern of a series: weekly (on chosen weekdays, every N-th week),
/// daily (every N-th day, workdays, Sundays and holidays …) or monthly (the
/// n-th weekday of the month), with the option to skip holidays. Underneath it
/// previews the next five days the series runs on, counted from
/// [previewFrom]. Every N-th week from the second counts from a start week, a
/// Monday; choosing it starts in [defaultStartWeek].
class SeriesRhythmFields extends StatelessWidget {
  const SeriesRhythmFields({
    super.key,
    required this.value,
    required this.defaultStartWeek,
    required this.previewFrom,
    required this.onChanged,
  });

  final SeriesRhythm value;
  final DateTime defaultStartWeek;
  final DateTime previewFrom;
  final ValueChanged<SeriesRhythm>? onChanged;

  static bool _isMonday(DateTime day) => day.weekday == DateTime.monday;

  void _change(SeriesRhythm next) => onChanged?.call(next);

  @override
  Widget build(BuildContext context) {
    final anchor = value.anchorWeek ?? defaultStartWeek;
    final upcoming = value.preview(previewFrom);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        DropdownButtonFormField<String>(
          isExpanded: true,
          initialValue: value.pattern,
          decoration: const InputDecoration(labelText: 'Muster'),
          items: const [
            DropdownMenuItem(value: 'weekly', child: Text('Wöchentlich')),
            DropdownMenuItem(value: 'daily', child: Text('Täglich')),
            DropdownMenuItem(value: 'monthly', child: Text('Monatlich')),
          ],
          onChanged: onChanged == null
              ? null
              : (pattern) => _change(
                  value.copyWith(
                    pattern: pattern,
                    skipHolidays: pattern == 'daily' && value.includesHolidays
                        ? false
                        : value.skipHolidays,
                  ),
                ),
        ),
        const SizedBox(height: AppSpacing.md),
        if (value.isWeekly) ...[
          WeekdayChips(
            selected: value.weekdays,
            allowEmpty: false,
            onChanged: onChanged == null
                ? null
                : (days) => _change(value.copyWith(weekdays: days)),
          ),
          const SizedBox(height: AppSpacing.md),
          IntervalWeeksSelect(
            value: value.intervalWeeks,
            onChanged: onChanged == null
                ? null
                : (weeks) => _change(
                    value.copyWith(
                      intervalWeeks: weeks,
                      anchorWeek: weeks > 1 ? anchor : null,
                    ),
                  ),
          ),
          if (value.intervalWeeks > 1) ...[
            const SizedBox(height: AppSpacing.md),
            DateField(
              label: 'Startwoche',
              valuePrefix: 'Woche ab',
              value: anchor,
              selectableDayPredicate: _isMonday,
              onChanged: onChanged == null
                  ? null
                  : (picked) =>
                        _change(value.copyWith(anchorWeek: picked ?? anchor)),
            ),
          ],
          const SizedBox(height: AppSpacing.sm),
        ],
        if (value.isDaily)
          DailyPatternFields(value: value, onChanged: onChanged),
        if (value.isMonthly)
          MonthlyPatternFields(value: value, onChanged: onChanged),
        HolidaySwitch(value: value, onChanged: onChanged),
        const SizedBox(height: AppSpacing.sm),
        Text('Nächste Termine', style: Theme.of(context).textTheme.labelLarge),
        const SizedBox(height: AppSpacing.xs),
        if (upcoming.isEmpty)
          const Text('Keine Termine in den nächsten Jahren.')
        else
          for (final day in upcoming) Text(_previewLine(day)),
      ],
    );
  }

  static String _previewLine(SeriesPreviewDay entry) => entry.unplanned
      ? '${dateDe(entry.day)} ${entry.holidayName} – wird ungeplant'
      : '${weekdayAbbreviations[entry.day.weekday - 1]} ${dateDe(entry.day)}';
}

String weeksLabel(int weeks) => switch (weeks) {
  1 => 'wöchentlich',
  2 => '14-tägig',
  _ => 'jede $weeks. Woche',
};

String daysLabel(int days) => days == 1 ? 'jeden Tag' : 'jeden $days. Tag';

/// The weekdays Monday to Sunday as chips. [allowEmpty] false keeps the last
/// chosen weekday selected.
class WeekdayChips extends StatelessWidget {
  const WeekdayChips({
    super.key,
    required this.selected,
    required this.onChanged,
    this.allowEmpty = true,
  });

  final List<int> selected;
  final ValueChanged<List<int>>? onChanged;
  final bool allowEmpty;

  @override
  Widget build(BuildContext context) => Wrap(
    spacing: AppSpacing.sm,
    children: [
      for (var day = 1; day <= 7; day++)
        StatusChip.filter(
          weekdayAbbreviations[day - 1],
          context.colors.blue,
          selected: selected.contains(day),
          onSelected: (on) {
            if (onChanged == null) return;
            final days = {...selected};
            on ? days.add(day) : days.remove(day);
            if (days.isEmpty && !allowEmpty) return;
            onChanged!(days.toList()..sort());
          },
        ),
    ],
  );
}

/// "wöchentlich", "14-tägig" … every 12th week.
class IntervalWeeksSelect extends StatelessWidget {
  const IntervalWeeksSelect({
    super.key,
    required this.value,
    required this.onChanged,
  });

  final int value;
  final ValueChanged<int>? onChanged;

  @override
  Widget build(BuildContext context) => SearchSelect<int>(
    label: 'Rhythmus',
    value: value,
    options: {for (var w = 1; w <= 12; w++) w: weeksLabel(w)},
    onChanged: onChanged == null ? null : (weeks) => onChanged!(weeks ?? 1),
  );
}

/// The daily variants: every N-th day, workdays, Sundays and holidays …
class DailyPatternFields extends StatelessWidget {
  const DailyPatternFields({
    super.key,
    required this.value,
    required this.onChanged,
  });

  final SeriesRhythm value;
  final ValueChanged<SeriesRhythm>? onChanged;

  static const _kinds = {
    dailyEveryN: 'In festem Abstand',
    dailyWorkdays: 'Jeden Werktag',
    dailySundaysHolidays: 'Sonn- und Feiertage',
    dailyWeekendHolidays: 'Wochenende und Feiertage',
  };

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      DropdownButtonFormField<String>(
        isExpanded: true,
        initialValue: value.dailyKind,
        decoration: const InputDecoration(labelText: 'Tage'),
        items: [
          for (final kind in _kinds.entries)
            DropdownMenuItem(value: kind.key, child: Text(kind.value)),
        ],
        onChanged: onChanged == null
            ? null
            : (kind) => onChanged!(
                value.copyWith(
                  dailyKind: kind,
                  skipHolidays:
                      kind == dailySundaysHolidays ||
                          kind == dailyWeekendHolidays
                      ? false
                      : value.skipHolidays,
                ),
              ),
      ),
      if (value.dailyKind == dailyEveryN) ...[
        const SizedBox(height: AppSpacing.md),
        SearchSelect<int>(
          label: 'Abstand',
          value: value.intervalDays,
          options: {for (var d = 1; d <= 31; d++) d: daysLabel(d)},
          onChanged: onChanged == null
              ? null
              : (days) => onChanged!(value.copyWith(intervalDays: days ?? 1)),
        ),
      ],
      const SizedBox(height: AppSpacing.sm),
    ],
  );
}

/// The n-th weekday of the month.
class MonthlyPatternFields extends StatelessWidget {
  const MonthlyPatternFields({
    super.key,
    required this.value,
    required this.onChanged,
  });

  final SeriesRhythm value;
  final ValueChanged<SeriesRhythm>? onChanged;

  static const _ordinals = {
    1: 'ersten',
    2: 'zweiten',
    3: 'dritten',
    4: 'vierten',
    -1: 'letzten',
  };

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      DropdownButtonFormField<int>(
        isExpanded: true,
        initialValue: value.monthOrdinal,
        decoration: const InputDecoration(labelText: 'Position im Monat'),
        items: [
          for (final ordinal in _ordinals.entries)
            DropdownMenuItem(
              value: ordinal.key,
              child: Text('Am ${ordinal.value}'),
            ),
        ],
        onChanged: onChanged == null
            ? null
            : (ordinal) => onChanged!(value.copyWith(monthOrdinal: ordinal)),
      ),
      const SizedBox(height: AppSpacing.md),
      DropdownButtonFormField<int>(
        isExpanded: true,
        initialValue: value.monthWeekday,
        decoration: const InputDecoration(labelText: 'Wochentag'),
        items: [
          for (var day = 1; day <= 7; day++)
            DropdownMenuItem(value: day, child: Text(weekdayNames[day - 1])),
        ],
        onChanged: onChanged == null
            ? null
            : (day) => onChanged!(value.copyWith(monthWeekday: day)),
      ),
      const SizedBox(height: AppSpacing.sm),
    ],
  );
}

/// "Nicht an Feiertagen", hidden where the pattern counts holidays in.
class HolidaySwitch extends StatelessWidget {
  const HolidaySwitch({
    super.key,
    required this.value,
    required this.onChanged,
  });

  final SeriesRhythm value;
  final ValueChanged<SeriesRhythm>? onChanged;

  @override
  Widget build(BuildContext context) => value.includesHolidays
      ? const SizedBox.shrink()
      : SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('Nicht an Feiertagen'),
          value: value.skipHolidays,
          onChanged: onChanged == null
              ? null
              : (skip) => onChanged!(value.copyWith(skipHolidays: skip)),
        );
}
