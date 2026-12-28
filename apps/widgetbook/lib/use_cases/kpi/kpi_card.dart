import 'package:material_ui/material_ui.dart';
import 'package:nahbar/kpi.dart';
import 'package:nahbar/theme.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent kpiCard() => component('KpiCard', [
  useCase(
    'Standard',
    (context) => capped(
      KpiCard(
        label: 'Aktive Klienten',
        value: '15',
        icon: Icons.groups_outlined,
        color: context.colors.teal,
        footnote: 'Stand 07.12.2026',
      ),
    ),
  ),
  useCase(
    'ohne Icon',
    (context) => capped(const KpiCard(label: 'Aktive Klienten', value: '15')),
  ),
  useCase(
    'kompakt',
    (context) => capped(
      KpiCard(
        label: 'Aktive Klienten',
        value: '15',
        icon: Icons.groups_outlined,
        color: context.colors.teal,
        footnote: 'Stand 07.12.2026',
        layout: KpiLayout.compact,
      ),
    ),
  ),
  useCase(
    'mit Info',
    (context) => capped(
      KpiCard(
        label: 'Auslastung',
        value: '86 %',
        icon: Icons.insights_outlined,
        color: context.colors.violet,
        info: 'Ist-Stunden im Verhältnis zum Monats-Soll aller Mitarbeitenden.',
      ),
    ),
  ),
  useCase(
    'Delta gut',
    (context) => capped(
      KpiCard(
        label: 'Geleistete Stunden',
        value: '151,5 h',
        icon: Icons.schedule_outlined,
        color: context.colors.blue,
        delta: KpiDelta(
          text: '+4,5 h',
          direction: KpiDirection.up,
          comparison: 'ggü. Vormonat',
        ),
      ),
    ),
  ),
  useCase(
    'Delta schlecht',
    (context) => capped(
      KpiCard(
        label: 'Offene Rechnungen',
        value: '12.480,00 €',
        icon: Icons.receipt_long_outlined,
        color: context.colors.amber,
        delta: KpiDelta(
          text: '+1.320,00 €',
          direction: KpiDirection.up,
          goodWhenUp: false,
          comparison: 'ggü. Vormonat',
        ),
      ),
    ),
  ),
  useCase(
    'Delta gleich',
    (context) => capped(
      KpiCard(
        label: 'Aktive Klienten',
        value: '15',
        icon: Icons.groups_outlined,
        color: context.colors.teal,
        delta: KpiDelta(
          text: '±0',
          direction: KpiDirection.flat,
          comparison: 'ggü. Vormonat',
        ),
      ),
    ),
  ),
  useCase(
    'Warnung',
    (context) => capped(
      KpiCard(
        label: 'Prognose bis Jahresende',
        value: '−312,00 €',
        icon: Icons.warning_amber_outlined,
        color: context.colors.rose,
        footnote: 'Das Budget reicht nicht bis Dezember.',
        warning: true,
      ),
    ),
  ),
  useCase(
    'mit Link',
    (context) => capped(
      KpiCard(
        label: 'Offene Rechnungen',
        value: '7',
        icon: Icons.receipt_long_outlined,
        color: context.colors.amber,
        onTap: tapped(context, 'Offene Rechnungen geöffnet'),
      ),
    ),
  ),
]);
