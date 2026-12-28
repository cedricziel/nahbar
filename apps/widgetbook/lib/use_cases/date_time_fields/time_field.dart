import 'package:material_ui/material_ui.dart';
import 'package:nahbar/date_time_fields.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent timeField() => component('TimeField', [
  useCase(
    'Standard',
    (_) => Interactive<TimeOfDay?>(
      initial: const TimeOfDay(hour: 8, minute: 30),
      builder: (_, value, set) =>
          capped(TimeField(label: 'Beginn', value: value, onChanged: set)),
    ),
  ),
  useCase(
    'leer',
    (_) => Interactive<TimeOfDay?>(
      initial: null,
      builder: (_, value, set) =>
          capped(TimeField(label: 'Beginn', value: value, onChanged: set)),
    ),
  ),
  useCase(
    'löschbar',
    (_) => Interactive<TimeOfDay?>(
      initial: const TimeOfDay(hour: 10, minute: 0),
      builder: (_, value, set) => capped(
        TimeField(
          label: 'Ende',
          value: value,
          onChanged: set,
          clearable: true,
          emptyText: 'Offen',
        ),
      ),
    ),
  ),
]);
