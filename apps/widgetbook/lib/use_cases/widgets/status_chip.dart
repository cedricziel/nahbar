import 'package:flutter/material.dart';
import 'package:nahbar/care_proof_model.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent statusChip() => component('StatusChip', [
  useCase(
    'Standard',
    (_) => const StatusChip('Abgeschlossen', NahbarColors.green),
  ),
  useCase(
    'weiche Fläche',
    (_) => const StatusChip(
      'Offen',
      NahbarColors.amber,
      soft: NahbarColors.amberSoft,
    ),
  ),
  useCase('Rhythmus', (_) => const StatusChip.rhythm('wöchentlich Mo, Do')),
  useCase('alle 14 Tage', (_) => const StatusChip.rhythm('alle 14 Tage')),
  useCase(
    'zwei Kräfte',
    (_) => StatusChip.doubleStaffed(thomasKlein.firstName),
  ),
  useCase('zweite Kraft fehlt', (_) => const StatusChip.partnerMissing()),
  useCase('ungeplant', (_) => const StatusChip.unplanned()),
  useCase(
    'Leistungsnachweis',
    (_) => wrapped([
      for (final status in ProofStatus.values) StatusChip.proof(status),
    ]),
  ),
  useCase(
    'lang',
    (_) => capped(
      const StatusChip('Befristung endet 31.12.2027', NahbarColors.amber),
      maxWidth: 120,
    ),
  ),
  useCase('Filter', (_) => const _FilterChips()),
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
        NahbarColors.teal,
        selected: selected == label,
        onSelected: (_) => setState(() => selected = label),
      ),
  ]);
}
