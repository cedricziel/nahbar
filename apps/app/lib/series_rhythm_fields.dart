import 'package:flutter/material.dart';

import 'date_time_fields.dart';
import 'models.dart';
import 'theme.dart';

/// The rhythm of a series: weekly or every second week. A 14-day series also
/// asks for its start week, a Monday. Choosing 14-day starts it in
/// [defaultStartWeek].
class SeriesRhythmFields extends StatelessWidget {
  const SeriesRhythmFields({
    super.key,
    required this.value,
    required this.defaultStartWeek,
    required this.onChanged,
  });

  final SeriesRhythm value;
  final DateTime defaultStartWeek;
  final ValueChanged<SeriesRhythm>? onChanged;

  static bool _isMonday(DateTime day) => day.weekday == DateTime.monday;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      DropdownButtonFormField<int>(
        isExpanded: true,
        initialValue: value.intervalWeeks,
        decoration: const InputDecoration(labelText: 'Rhythmus'),
        items: const [
          DropdownMenuItem(value: 1, child: Text('wöchentlich')),
          DropdownMenuItem(value: 2, child: Text('14-tägig')),
        ],
        onChanged: onChanged == null
            ? null
            : (weeks) => onChanged!(
                weeks == 2
                    ? SeriesRhythm(2, value.anchorWeek ?? defaultStartWeek)
                    : const SeriesRhythm.weekly(),
              ),
      ),
      if (value.fortnightly) ...[
        const SizedBox(height: AppSpacing.md),
        DateField(
          label: 'Startwoche',
          valuePrefix: 'Woche ab',
          value: value.anchorWeek ?? defaultStartWeek,
          selectableDayPredicate: _isMonday,
          onChanged: onChanged == null
              ? null
              : (picked) =>
                    onChanged!(SeriesRhythm(2, picked ?? value.anchorWeek)),
        ),
      ],
    ],
  );
}
