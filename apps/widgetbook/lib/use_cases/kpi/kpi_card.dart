import 'package:flutter/material.dart';
import 'package:nahbar/kpi.dart';
import 'package:nahbar/theme.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent kpiCard() => component('KpiCard', [
  useCase(
    'Standard',
    (_) => capped(
      const KpiCard(
        label: 'Aktive Klienten',
        value: '15',
        icon: Icons.groups_outlined,
        color: NahbarColors.teal,
        footnote: 'Stand 07.12.2026',
      ),
    ),
  ),
  useCase(
    'ohne Icon',
    (_) => capped(const KpiCard(label: 'Aktive Klienten', value: '15')),
  ),
  useCase(
    'kompakt',
    (_) => capped(
      const KpiCard(
        label: 'Aktive Klienten',
        value: '15',
        icon: Icons.groups_outlined,
        color: NahbarColors.teal,
        footnote: 'Stand 07.12.2026',
        layout: KpiLayout.compact,
      ),
    ),
  ),
  useCase(
    'mit Info',
    (_) => capped(
      const KpiCard(
        label: 'Auslastung',
        value: '86 %',
        icon: Icons.insights_outlined,
        color: NahbarColors.violet,
        info: 'Ist-Stunden im Verhältnis zum Monats-Soll aller Mitarbeitenden.',
      ),
    ),
  ),
  useCase(
    'Delta gut',
    (_) => capped(
      const KpiCard(
        label: 'Geleistete Stunden',
        value: '151,5 h',
        icon: Icons.schedule_outlined,
        color: NahbarColors.blue,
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
    (_) => capped(
      const KpiCard(
        label: 'Offene Rechnungen',
        value: '12.480,00 €',
        icon: Icons.receipt_long_outlined,
        color: NahbarColors.amber,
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
    (_) => capped(
      const KpiCard(
        label: 'Aktive Klienten',
        value: '15',
        icon: Icons.groups_outlined,
        color: NahbarColors.teal,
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
    (_) => capped(
      const KpiCard(
        label: 'Prognose bis Jahresende',
        value: '−312,00 €',
        icon: Icons.warning_amber_outlined,
        color: NahbarColors.rose,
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
        color: NahbarColors.amber,
        onTap: tapped(context, 'Offene Rechnungen geöffnet'),
      ),
    ),
  ),
]);
