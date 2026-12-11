import 'package:nahbar/filter_bar.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent monthStepper() => component('MonthStepper', [
  useCase(
    'Standard',
    (_) => Interactive<DateTime>(
      initial: DateTime(stichtag.year, stichtag.month),
      builder: (_, month, set) => MonthStepper(month: month, onChanged: set),
    ),
  ),
  useCase(
    'mit Heute',
    (_) => Interactive<DateTime>(
      initial: DateTime(stichtag.year, stichtag.month - 3),
      builder: (_, month, set) =>
          MonthStepper(month: month, onChanged: set, showToday: true),
    ),
  ),
  useCase(
    'ohne Monatsname',
    (_) => Interactive<DateTime>(
      initial: DateTime(stichtag.year, stichtag.month),
      builder: (_, month, set) =>
          MonthStepper(month: month, onChanged: set, showLabel: false),
    ),
  ),
  useCase(
    'mit Grenzen',
    (_) => Interactive<DateTime>(
      initial: DateTime(stichtag.year, stichtag.month),
      builder: (_, month, set) => MonthStepper(
        month: month,
        onChanged: set,
        min: DateTime(stichtag.year, stichtag.month - 1),
        max: DateTime(stichtag.year, stichtag.month + 1),
      ),
    ),
  ),
  useCase(
    'gesperrt',
    (context) => MonthStepper(
      month: DateTime(stichtag.year, stichtag.month),
      onChanged: (_) => tapped(context)(),
      enabled: false,
    ),
  ),
]);
