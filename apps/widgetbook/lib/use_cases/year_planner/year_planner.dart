import 'package:nahbar/demo_data.dart';
import 'package:nahbar/year_planner.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent yearPlanner() => component('YearPlanner', [
  useCase(
    'Urlaub, Krankheit und offener Antrag',
    (context) => YearPlanner(
      year: 2026,
      employees: fixtureCarers,
      absences: fixtureAbsences,
      holiday: fixtureHoliday,
      today: stichtag,
      onOpen: (absence) => tapped(context, absence.typeLabel)(),
    ),
  ),
  useCase(
    'ohne Abwesenheiten',
    (_) => YearPlanner(
      year: 2026,
      employees: demoEmployees().take(3).toList(),
      absences: const [],
      holiday: fixtureHoliday,
      today: stichtag,
    ),
  ),
]);
