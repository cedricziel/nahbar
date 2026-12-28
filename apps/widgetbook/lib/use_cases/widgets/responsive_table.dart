import 'package:material_ui/material_ui.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

Widget _clients() => Table(
  children: [
    for (final client in [annaBerger, helmutKrause])
      TableRow(
        children: [
          Text(client.name),
          Text(client.city),
          Text('Pflegegrad ${client.careLevel}'),
        ],
      ),
  ],
);

WidgetbookComponent responsiveTable() => component('ResponsiveTable', [
  useCase('Standard', (_) => ResponsiveTable(child: _clients())),
  useCase(
    'Mindestbreite 480 px',
    (_) => ResponsiveTable(minWidth: 480, child: _clients()),
  ),
]);
