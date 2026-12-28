import 'package:flutter/material.dart';
import 'package:nahbar/record_tabs.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

RecordTab _tab(String label) => RecordTab(
  id: label.toLowerCase(),
  label: label,
  child: Center(child: Text(label)),
);

WidgetbookComponent recordTabs() => component('RecordTabs', [
  useCase(
    'Zwei Reiter',
    (context) => RecordTabs(
      tabs: [_tab('Übersicht'), _tab('Verlauf')],
      onSelected: (id) => tapped(context, id)(),
    ),
  ),
  useCase(
    'scrollbar',
    (context) => RecordTabs(
      scrollable: true,
      selected: 'kontakte',
      tabs: [
        for (final label in [
          'Übersicht',
          'Stammdaten',
          'Kontakte',
          'Budgets',
          'Dokumente',
          'Verlauf',
        ])
          _tab(label),
      ],
      onSelected: (id) => tapped(context, id)(),
    ),
  ),
]);
