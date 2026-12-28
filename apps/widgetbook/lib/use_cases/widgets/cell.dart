import 'package:material_ui/material_ui.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent cell() => component('Cell', [
  useCase(
    'Standard',
    (_) => Row(
      children: [
        Cell(Text(annaBerger.name), flex: 2),
        Cell(Text(annaBerger.city)),
        const Cell(Text('26,0 h'), align: Alignment.centerRight),
      ],
    ),
  ),
]);
