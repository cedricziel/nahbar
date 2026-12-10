import 'package:flutter/widgets.dart';
import 'package:nahbar/series_pattern.dart';
import 'package:nahbar/series_rhythm_fields.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

Widget _fields(SeriesRhythm initial) => Interactive<SeriesRhythm>(
  initial: initial,
  builder: (_, value, set) => capped(
    SeriesRhythmFields(
      value: value,
      defaultStartWeek: stichtag,
      previewFrom: stichtag,
      onChanged: set,
    ),
    maxWidth: 480,
  ),
);

WidgetbookComponent seriesRhythmFields() => component('SeriesRhythmFields', [
  useCase(
    'wöchentlich',
    (_) => _fields(const SeriesRhythm(1, null, weekdays: [1, 4])),
  ),
  useCase(
    '14-tägig',
    (_) => _fields(SeriesRhythm(2, stichtag, weekdays: const [2])),
  ),
]);
