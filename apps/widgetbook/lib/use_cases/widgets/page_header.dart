import 'package:material_ui/material_ui.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent pageHeader() => component('PageHeader', [
  useCase(
    'Standard',
    (context) => const PageHeader(
      title: 'Klienten',
      subtitle: '15 aktive Klienten in Düsseldorf und Essen',
    ),
  ),
  useCase(
    'mit Aktionen',
    (context) => PageHeader(
      title: 'Klienten',
      subtitle: '15 aktive Klienten in Düsseldorf und Essen',
      actions: [
        OutlinedButton(
          onPressed: tapped(context, 'Exportiert'),
          child: const Text('Exportieren'),
        ),
        FilledButton(
          onPressed: tapped(context, 'Neuer Klient'),
          child: const Text('Neuer Klient'),
        ),
      ],
    ),
  ),
  useCase(
    'langer Titel',
    (context) => const PageHeader(
      title: 'Abrechnung der Entlastungsleistungen nach § 45b SGB XI',
      subtitle: 'Alle Rechnungen eines Monats, nach Kostenträger gruppiert',
    ),
  ),
  useCase('Detailkopf', (context) => _detail(context)),
  useCase(
    'Detailkopf schmal',
    (context) => SizedBox(width: 360, child: _detail(context)),
  ),
  useCase('Kundenkopf', (context) => _record(context)),
  useCase(
    'Kundenkopf schmal',
    (context) => SizedBox(width: 360, child: _record(context)),
  ),
]);

Widget _detail(BuildContext context) => PageHeader.detail(
  back: tapped(context, 'Zurück'),
  avatar: const Avatar(initials: 'AB'),
  title: 'Anna Berger',
  meta: const ['Aachener Straße 18, 40223 Düsseldorf · 0211 334 8821'],
  chips: [StatusChip('Aktiv', context.colors.green)],
  actions: [
    OutlinedButton(
      onPressed: tapped(context, 'Bearbeiten'),
      child: const Text('Bearbeiten'),
    ),
    OutlinedButton(
      onPressed: tapped(context, 'Leistungsnachweis'),
      child: const Text('Leistungsnachweis'),
    ),
    FilledButton(
      onPressed: tapped(context, 'Einsatz planen'),
      child: const Text('Einsatz planen'),
    ),
  ],
  compactActions: [
    IconButton(
      tooltip: 'Aktionen',
      onPressed: tapped(context, 'Aktionen'),
      icon: const Icon(Icons.more_vert),
    ),
  ],
);

Widget _record(BuildContext context) => PageHeader.record(
  back: tapped(context, 'Zurück'),
  recordAvatar: (size) => Avatar(initials: 'AB', size: size, round: true),
  title: 'Anna Berger',
  titleNote: 'geb. 12.03.1941 (85 J.)',
  meta: const [
    'Aachener Straße 18, 40223 Düsseldorf · Tel. 0211 334 8821',
    'Pflegegrad 3 · AOK Rheinland/Hamburg',
  ],
  compactMeta: const ['85 Jahre · Pflegegrad 3'],
  chips: [
    StatusChip(
      'Seniorenservice: Aktiv',
      context.colors.green,
      soft: context.colors.surface,
    ),
  ],
  actions: [
    OutlinedButton(
      onPressed: tapped(context, 'Bearbeiten'),
      child: const Text('Bearbeiten'),
    ),
    OutlinedButton(
      onPressed: tapped(context, 'Leistungsnachweis'),
      child: const Text('Leistungsnachweis'),
    ),
    FilledButton(
      onPressed: tapped(context, 'Einsatz planen'),
      child: const Text('Einsatz planen'),
    ),
  ],
  compactActions: [
    IconButton(
      tooltip: 'Aktionen',
      onPressed: tapped(context, 'Aktionen'),
      icon: const Icon(Icons.more_vert),
    ),
  ],
);
