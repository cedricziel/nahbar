import 'package:material_ui/material_ui.dart';
import 'package:nahbar/kpi.dart';
import 'package:nahbar/theme.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

KpiCard _card(
  String label,
  String value,
  IconData icon,
  Color color, {
  String? footnote,
}) => KpiCard(
  label: label,
  value: value,
  icon: icon,
  color: color,
  footnote: footnote,
);

List<KpiCard> _four(BuildContext context) => [
  _card('Aktive Kunden', '15', Icons.people_outline, context.colors.teal),
  _card('Mitarbeitende', '9', Icons.badge_outlined, context.colors.blue),
  _card(
    'Stunden im Monat',
    '151,5 h',
    Icons.timer_outlined,
    context.colors.teal,
    footnote: '160,0 h geplant',
  ),
  _card(
    'Auslastung im Monat',
    '86 %',
    Icons.insights_outlined,
    context.colors.violet,
    footnote: 'Zielkorridor 70–100 %',
  ),
];

List<KpiCard> _seven(BuildContext context) => [
  ..._four(context),
  _card(
    'Offene Rechnungen',
    '12.480,00 €',
    Icons.receipt_long_outlined,
    context.colors.amber,
    footnote: '6 Rechnungen offen',
  ),
  _card(
    'Offene Urlaubsanträge',
    '2',
    Icons.beach_access_outlined,
    context.colors.blue,
  ),
  _card(
    'Budgetwarnungen',
    '3',
    Icons.account_balance_wallet_outlined,
    context.colors.rose,
    footnote: 'Kunden ab 80 % Verbrauch',
  ),
];

WidgetbookComponent kpiGrid() => component('KpiGrid', [
  useCase('vier Karten', (context) => KpiGrid(cards: _four(context))),
  useCase('sieben Karten', (context) => KpiGrid(cards: _seven(context))),
  useCase(
    'schmal',
    (context) => capped(KpiGrid(cards: _seven(context)), maxWidth: 320),
  ),
]);
