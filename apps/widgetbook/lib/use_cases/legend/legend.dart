import 'package:nahbar/legend.dart';
import 'package:nahbar/theme.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent legend() => component('Legend', [
  useCase(
    'Punkte',
    (_) => capped(
      const Legend(
        entries: [
          LegendEntry.dot(NahbarColors.teal, 'Betreuung'),
          LegendEntry.dot(NahbarColors.amber, 'Hauswirtschaft'),
          LegendEntry.dot(NahbarColors.rose, 'Abwesend'),
          LegendEntry.dot(NahbarColors.blue, 'Geändert'),
        ],
      ),
    ),
  ),
  useCase(
    'Balken',
    (_) => capped(
      const Legend(
        entries: [
          LegendEntry.bar(NahbarColors.blue, 'Urlaub'),
          LegendEntry.outline(NahbarColors.amber, 'Antrag offen'),
          LegendEntry.bar(NahbarColors.rose, 'Krank'),
          LegendEntry.swatch(NahbarColors.amberSoft, 'Feiertag'),
        ],
      ),
    ),
  ),
  useCase(
    'Planerzellen',
    (_) => capped(
      const Legend(
        entries: [
          LegendEntry.badge('U', NahbarColors.blue, 'Urlaub'),
          LegendEntry.badge('K', NahbarColors.rose, 'Krank'),
          LegendEntry.badge(
            'U',
            NahbarColors.amber,
            'Beantragt',
            outlined: true,
          ),
          LegendEntry.swatch(NahbarColors.amberSoft, 'Feiertag', large: true),
        ],
      ),
    ),
  ),
  useCase('leer', (_) => capped(const Legend(entries: []))),
]);
