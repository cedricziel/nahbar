import 'package:flutter/material.dart';
import 'package:nahbar/demo_data.dart';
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
]);

WidgetbookComponent weekStepper() => component('WeekStepper', [
  useCase(
    'Standard',
    (_) => Interactive<DateTime>(
      initial: stichtag,
      builder: (_, week, set) => WeekStepper(week: week, onChanged: set),
    ),
  ),
  useCase(
    'mit Beschriftung',
    (_) => Interactive<DateTime>(
      initial: stichtag,
      builder: (_, week, set) =>
          WeekStepper(week: week, onChanged: set, label: 'KW 50'),
    ),
  ),
  useCase(
    'gesperrt',
    (context) => WeekStepper(
      week: stichtag,
      onChanged: (_) => tapped(context)(),
      enabled: false,
    ),
  ),
]);

WidgetbookComponent dayStepper() => component('DayStepper', [
  useCase(
    'Standard',
    (_) => Interactive<DateTime>(
      initial: stichtag,
      builder: (_, day, set) => DayStepper(day: day, onChanged: set),
    ),
  ),
  useCase(
    'gesperrt',
    (context) => DayStepper(
      day: stichtag,
      onChanged: (_) => tapped(context)(),
      enabled: false,
    ),
  ),
]);

WidgetbookComponent weekPairStepper() => component('WeekPairStepper', [
  useCase(
    'Standard',
    (_) => Interactive<DateTime>(
      initial: DateTime(2026, 11, 30),
      builder: (_, weekA, set) => WeekPairStepper(weekA: weekA, onChanged: set),
    ),
  ),
  useCase(
    'gesperrt',
    (context) => WeekPairStepper(
      weekA: DateTime(2026, 11, 30),
      onChanged: (_) => tapped(context)(),
      enabled: false,
    ),
  ),
]);

WidgetbookComponent viewSwitch() => component('ViewSwitch', [
  useCase(
    'Standard',
    (_) => Interactive<bool>(
      initial: false,
      builder: (_, showAccess, set) => ViewSwitch<bool>(
        segments: const [
          ViewSegment(false, 'Änderungen'),
          ViewSegment(true, 'Zugriffe'),
        ],
        selected: showAccess,
        onChanged: set,
      ),
    ),
  ),
  useCase(
    'mit Symbolen',
    (_) => Interactive<String>(
      initial: 'list',
      builder: (_, view, set) => ViewSwitch<String>(
        segments: const [
          ViewSegment('list', 'Liste', icon: Icons.view_list_outlined),
          ViewSegment('timeline', 'Zeitstrahl', icon: Icons.timeline),
        ],
        selected: view,
        onChanged: set,
      ),
    ),
  ),
  useCase(
    'drei Ansichten',
    (_) => Interactive<String>(
      initial: 'a',
      builder: (_, view, set) => ViewSwitch<String>(
        segments: const [
          ViewSegment('a', 'Monat'),
          ViewSegment('b', 'Zwei Wochen'),
          ViewSegment('c', 'Planungstafel'),
        ],
        selected: view,
        onChanged: set,
      ),
    ),
  ),
]);

WidgetbookComponent utilizationViewSwitch() =>
    component('UtilizationViewSwitch', [
      for (final view in UtilizationView.values)
        useCase(
          view.label,
          (_) => Interactive<UtilizationView>(
            initial: view,
            builder: (_, current, set) =>
                UtilizationViewSwitch(view: current, onChanged: set),
          ),
        ),
    ]);

WidgetbookComponent filterDropdown() => component('FilterDropdown', [
  useCase(
    'Standard',
    (_) => Interactive<String>(
      initial: '',
      builder: (_, value, set) => FilterDropdown(
        label: 'Status',
        value: value,
        options: const {
          'planned': 'Geplant',
          'completed': 'Abgeschlossen',
          'cancelled': 'Abgesagt',
        },
        onChanged: set,
      ),
    ),
  ),
]);

WidgetbookComponent filterSearchSelect() => component('FilterSearchSelect', [
  useCase(
    'Standard',
    (_) => Interactive<String>(
      initial: '',
      builder: (_, value, set) => capped(
        FilterSearchSelect(
          label: 'Klient',
          value: value,
          options: {for (final c in demoClients()) c.id: c.name},
          onChanged: set,
        ),
      ),
    ),
  ),
  useCase(
    'mit Auswahl',
    (_) => Interactive<String>(
      initial: annaBerger.id,
      builder: (_, value, set) => capped(
        FilterSearchSelect(
          label: 'Klient',
          value: value,
          options: {for (final c in demoClients()) c.id: c.name},
          onChanged: set,
          clearLabel: 'Alle Klienten',
        ),
      ),
    ),
  ),
]);
