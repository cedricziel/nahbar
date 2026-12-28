import 'package:material_ui/material_ui.dart';
import 'package:nahbar/care_proof_model.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent statusChip() => component('StatusChip', [
  useCase(
    'Standard',
    (context) => StatusChip('Abgeschlossen', context.colors.green),
  ),
  useCase(
    'weiche Fläche',
    (context) => StatusChip(
      'Offen',
      context.colors.amber,
      soft: context.colors.amberSoft,
    ),
  ),
  useCase(
    'Rhythmus',
    (context) => const StatusChip.rhythm('wöchentlich Mo, Do'),
  ),
  useCase('alle 14 Tage', (context) => const StatusChip.rhythm('alle 14 Tage')),
  useCase(
    'zwei Kräfte',
    (context) => StatusChip.doubleStaffed(thomasKlein.firstName),
  ),
  useCase('zweite Kraft fehlt', (context) => const StatusChip.partnerMissing()),
  useCase('ungeplant', (context) => const StatusChip.unplanned()),
  useCase(
    'Leistungsnachweis',
    (context) => wrapped([
      for (final status in ProofStatus.values) StatusChip.proof(status),
    ]),
  ),
  useCase(
    'lang',
    (context) => capped(
      StatusChip('Befristung endet 31.12.2027', context.colors.amber),
      maxWidth: 120,
    ),
  ),
  useCase('Filter', (context) => const _FilterChips()),
]);

class _FilterChips extends StatefulWidget {
  const _FilterChips();

  @override
  State<_FilterChips> createState() => _FilterChipsState();
}

class _FilterChipsState extends State<_FilterChips> {
  String selected = 'Alle';

  @override
  Widget build(BuildContext context) => wrapped([
    for (final label in const ['Alle', 'Geplant', 'Abgeschlossen'])
      StatusChip.filter(
        label,
        context.colors.teal,
        selected: selected == label,
        onSelected: (context) => setState(() => selected = label),
      ),
  ]);
}
