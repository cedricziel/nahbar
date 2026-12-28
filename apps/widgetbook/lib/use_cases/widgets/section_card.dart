import 'package:material_ui/material_ui.dart';
import 'package:nahbar/buttons.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent sectionCard() => component('SectionCard', [
  useCase(
    'Standard',
    (_) => SectionCard(
      title: 'Stammdaten',
      child: Text(annaBerger.notes, style: AppText.body),
    ),
  ),
  useCase(
    'mit Untertitel und Aktion',
    (context) => SectionCard(
      title: 'Nächste Einsätze',
      subtitle: 'Woche ab 07.12.2026',
      action: TextButton(
        onPressed: tapped(context, 'Alle anzeigen'),
        child: const Text('Alle anzeigen'),
      ),
      child: Text(
        '${annaBerger.name} · ${annaBerger.city}',
        style: AppText.body,
      ),
    ),
  ),
  useCase(
    'Aktion neben dem Titel',
    (context) => SizedBox(
      width: 300,
      child: SectionCard(
        title: 'Budget 2026',
        inlineAction: true,
        action: AppButton.tertiary(
          onPressed: tapped(context, 'Details'),
          label: 'Details',
          size: ButtonSize.small,
        ),
        child: Text(annaBerger.reliefLabel, style: AppText.body),
      ),
    ),
  ),
  useCase(
    'mit Tabelle',
    (_) => SectionCard(
      title: 'Klienten',
      table: true,
      tableMinWidth: 600,
      mobileChild: Column(
        children: [
          MobileCard(child: Text('${annaBerger.name}, ${annaBerger.city}')),
          const SizedBox(height: AppSpacing.sm),
          MobileCard(child: Text('${helmutKrause.name}, ${helmutKrause.city}')),
        ],
      ),
      child: Table(
        children: [
          for (final client in [annaBerger, helmutKrause])
            TableRow(children: [Text(client.name), Text(client.city)]),
        ],
      ),
    ),
  ),
]);
