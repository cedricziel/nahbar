import 'package:material_ui/material_ui.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

Widget _visit() => const Padding(
  padding: EdgeInsets.all(AppSpacing.md),
  child: Text('08:30–10:00 Anna Berger'),
);

WidgetbookComponent dashedBox() => component('DashedBox', [
  useCase(
    'gestrichelt',
    (context) =>
        capped(DashedBox(color: context.colors.amber, child: _visit())),
  ),
  useCase(
    'verbindlich',
    (context) => capped(
      DashedBox(color: context.colors.amber, dashed: false, child: _visit()),
    ),
  ),
]);
