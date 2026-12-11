import 'package:flutter/material.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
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
      ),
    ),
  ),
  useCase(
    'mit Delta',
    (_) => capped(
      const KpiCard(
        label: 'Geleistete Stunden',
        value: '151,5 h',
        icon: Icons.schedule_outlined,
        color: NahbarColors.blue,
        delta: '+4,5 h',
      ),
    ),
  ),
  useCase(
    'mit Fußnote',
    (_) => capped(
      const KpiCard(
        label: 'Entlastungsbudget',
        value: '1.056,00 €',
        icon: Icons.savings_outlined,
        color: NahbarColors.green,
        footnote: 'Stand 07.12.2026',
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
    'als Link',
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
  useCase(
    'Varianten im Raster',
    (_) => Wrap(
      spacing: AppSpacing.lg,
      runSpacing: AppSpacing.lg,
      children: [
        for (final card in const [
          KpiCard(
            label: 'Aktive Klienten',
            value: '15',
            icon: Icons.groups_outlined,
            color: NahbarColors.teal,
            delta: '+2',
          ),
          KpiCard(
            label: 'Offene Rechnungen',
            value: '7',
            icon: Icons.receipt_long_outlined,
            color: NahbarColors.amber,
            warning: true,
          ),
        ])
          SizedBox(width: 260, child: card),
      ],
    ),
  ),
]);
