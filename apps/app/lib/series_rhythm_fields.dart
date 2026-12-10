import 'package:flutter/material.dart';

import 'date_time_fields.dart';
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

  static String weeksLabel(int weeks) => switch (weeks) {
    1 => 'wöchentlich',
    2 => '14-tägig',
    _ => 'jede $weeks. Woche',
  };

  static String daysLabel(int days) =>
      days == 1 ? 'jeden Tag' : 'jeden $days. Tag';

  static const _dailyKinds = {
    dailyEveryN: 'In festem Abstand',
    dailyWorkdays: 'Jeden Werktag',
    dailySundaysHolidays: 'Sonn- und Feiertage',
    dailyWeekendHolidays: 'Wochenende und Feiertage',
  };

  static const _ordinals = {
    1: 'ersten',
    2: 'zweiten',
    3: 'dritten',
    4: 'vierten',
    -1: 'letzten',
  };

  void _change(SeriesRhythm next) => onChanged?.call(next);

  @override
  Widget build(BuildContext context) {
    final anchor = value.anchorWeek ?? defaultStartWeek;
    final upcoming = value.nextDays(previewFrom);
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
        if (value.isWeekly) ..._weekly(anchor),
        if (value.isDaily) ..._daily(),
        if (value.isMonthly) ..._monthly(),
        if (!value.includesHolidays)
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: const Text('Nicht an Feiertagen'),
            value: value.skipHolidays,
            onChanged: onChanged == null
                ? null
                : (skip) => _change(value.copyWith(skipHolidays: skip)),
          ),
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

  static String _previewLine(DateTime day) =>
      '${weekdayAbbreviations[day.weekday - 1]} ${dateDe(day)}';

  List<Widget> _weekly(DateTime anchor) => [
    Wrap(
      spacing: AppSpacing.sm,
      children: [
        for (var day = 1; day <= 7; day++)
          StatusChip.filter(
            weekdayAbbreviations[day - 1],
            NahbarColors.blue,
            selected: value.weekdays.contains(day),
            onSelected: (on) {
              if (onChanged == null) return;
              final days = {...value.weekdays};
              on ? days.add(day) : days.remove(day);
              if (days.isEmpty) return;
              _change(value.copyWith(weekdays: days.toList()..sort()));
            },
          ),
      ],
    ),
    const SizedBox(height: AppSpacing.md),
    SearchSelect<int>(
      label: 'Rhythmus',
      value: value.intervalWeeks,
      options: {for (var w = 1; w <= 12; w++) w: weeksLabel(w)},
      onChanged: onChanged == null
          ? null
          : (weeks) => _change(
              value.copyWith(
                intervalWeeks: weeks ?? 1,
                anchorWeek: (weeks ?? 1) > 1 ? anchor : null,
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
            : (picked) => _change(value.copyWith(anchorWeek: picked ?? anchor)),
      ),
    ],
    const SizedBox(height: AppSpacing.sm),
  ];

  List<Widget> _daily() => [
    DropdownButtonFormField<String>(
      isExpanded: true,
      initialValue: value.dailyKind,
      decoration: const InputDecoration(labelText: 'Tage'),
      items: [
        for (final kind in _dailyKinds.entries)
          DropdownMenuItem(value: kind.key, child: Text(kind.value)),
      ],
      onChanged: onChanged == null
          ? null
          : (kind) => _change(
              value.copyWith(
                dailyKind: kind,
                skipHolidays:
                    kind == dailySundaysHolidays || kind == dailyWeekendHolidays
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
            : (days) => _change(value.copyWith(intervalDays: days ?? 1)),
      ),
    ],
    const SizedBox(height: AppSpacing.sm),
  ];

  List<Widget> _monthly() => [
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
          : (ordinal) => _change(value.copyWith(monthOrdinal: ordinal)),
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
          : (day) => _change(value.copyWith(monthWeekday: day)),
    ),
    const SizedBox(height: AppSpacing.sm),
  ];
}
