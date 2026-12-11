import 'package:nahbar/legend.dart';
import 'package:nahbar/theme.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent legend() => component('Legend', [
  useCase(
    'Punkte',
    (context) => capped(
      Legend(
        entries: [
          LegendEntry.dot(context.colors.teal, 'Betreuung'),
          LegendEntry.dot(context.colors.amber, 'Hauswirtschaft'),
          LegendEntry.dot(context.colors.rose, 'Abwesend'),
          LegendEntry.dot(context.colors.blue, 'Geändert'),
        ],
      ),
    ),
  ),
  useCase(
    'Balken',
    (context) => capped(
      Legend(
        entries: [
          LegendEntry.bar(context.colors.blue, 'Urlaub'),
          LegendEntry.outline(context.colors.amber, 'Antrag offen'),
          LegendEntry.bar(context.colors.rose, 'Krank'),
          LegendEntry.swatch(context.colors.amberSoft, 'Feiertag'),
        ],
      ),
    ),
  ),
  useCase(
    'Planerzellen',
    (context) => capped(
      Legend(
        entries: [
          LegendEntry.badge('U', context.colors.blue, 'Urlaub'),
          LegendEntry.badge('K', context.colors.rose, 'Krank'),
          LegendEntry.badge(
            'U',
            context.colors.amber,
            'Beantragt',
            outlined: true,
          ),
          LegendEntry.swatch(context.colors.amberSoft, 'Feiertag', large: true),
        ],
      ),
    ),
  ),
  useCase('leer', (context) => capped(const Legend(entries: []))),
]);
