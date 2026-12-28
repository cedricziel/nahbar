import 'package:material_ui/material_ui.dart';
import 'package:nahbar/record_tabs.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

RecordTab _tab(String label) => RecordTab(
  id: label.toLowerCase(),
  label: label,
  child: Center(child: Text(label)),
);

/// The tabs fill the height of the record's page.
Widget _page(Widget tabs) => SizedBox(height: 240, child: tabs);

WidgetbookComponent recordTabs() => component('RecordTabs', [
  useCase(
    'Zwei Reiter',
    (context) => _page(
      RecordTabs(
        tabs: [_tab('Übersicht'), _tab('Verlauf')],
        onSelected: (id) => tapped(context, id)(),
      ),
    ),
  ),
  useCase(
    'scrollbar',
    (context) => _page(
      RecordTabs(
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
  ),
]);
