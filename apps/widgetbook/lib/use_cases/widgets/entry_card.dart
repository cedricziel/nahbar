import 'package:material_ui/material_ui.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent entryCard() => component('EntryCard', [
  useCase(
    'Standard',
    (context) => EntryCard(
      children: [
        Text('Einsatz abgeschlossen', style: AppText.h3),
        Text(
          '${annaBerger.name}, 07.12.2026, 08:30 Uhr',
          style: context.smallText,
        ),
      ],
    ),
  ),
  useCase(
    'mehrere Einträge',
    (context) => stacked([
      for (final client in [annaBerger, helmutKrause])
        EntryCard(
          children: [
            Text(client.name, style: AppText.h3),
            Text(client.city, style: context.smallText),
          ],
        ),
    ]),
  ),
]);
