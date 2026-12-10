import 'package:nahbar/date_time_fields.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent dateField() => component('DateField', [
  useCase(
    'Standard',
    (_) => Interactive<DateTime?>(
      initial: stichtag,
      builder: (_, value, set) => capped(
        DateField(
          label: 'Beginn',
          value: value,
          onChanged: set,
          firstDate: DateTime(2026),
          lastDate: DateTime(2027, 12, 31),
        ),
      ),
    ),
  ),
  useCase(
    'leer',
    (_) => Interactive<DateTime?>(
      initial: null,
      builder: (_, value, set) =>
          capped(DateField(label: 'Beginn', value: value, onChanged: set)),
    ),
  ),
  useCase(
    'löschbar',
    (_) => Interactive<DateTime?>(
      initial: stichtag,
      builder: (_, value, set) => capped(
        DateField(
          label: 'Ende',
          value: value,
          onChanged: set,
          clearable: true,
          emptyText: 'Unbefristet',
        ),
      ),
    ),
  ),
  useCase(
    'mit Fehler',
    (_) => Interactive<DateTime?>(
      initial: null,
      builder: (_, value, set) => capped(
        DateField(
          label: 'Beginn',
          value: value,
          onChanged: set,
          errorText: value == null ? 'Pflichtfeld' : null,
        ),
      ),
    ),
  ),
  useCase(
    'getippt',
    (_) => Interactive<DateTime?>(
      initial: annaBerger.birthDate,
      builder: (_, value, set) => capped(
        DateField.typed(
          label: 'Geburtsdatum',
          value: value,
          onChanged: set,
          firstDate: DateTime(1900),
          lastDate: stichtag,
        ),
      ),
    ),
  ),
]);
