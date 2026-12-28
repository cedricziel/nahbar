import 'package:material_ui/material_ui.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

Widget _person() => Text('${annaBerger.name}, ${annaBerger.city}');

WidgetbookComponent mobileCard() => component('MobileCard', [
  useCase('Standard', (_) => MobileCard(child: _person())),
  useCase(
    'antippbar',
    (context) =>
        MobileCard(onTap: tapped(context, 'Karte geöffnet'), child: _person()),
  ),
]);
