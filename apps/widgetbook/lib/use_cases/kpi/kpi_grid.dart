import 'package:flutter/material.dart';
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

List<KpiCard> _four() => [
  _card('Aktive Kunden', '15', Icons.people_outline, NahbarColors.teal),
  _card('Mitarbeitende', '9', Icons.badge_outlined, NahbarColors.blue),
  _card(
    'Stunden im Monat',
    '151,5 h',
    Icons.timer_outlined,
    NahbarColors.teal,
    footnote: '160,0 h geplant',
  ),
  _card(
    'Auslastung im Monat',
    '86 %',
    Icons.insights_outlined,
    NahbarColors.violet,
    footnote: 'Zielkorridor 70–100 %',
  ),
];

List<KpiCard> _seven() => [
  ..._four(),
  _card(
    'Offene Rechnungen',
    '12.480,00 €',
    Icons.receipt_long_outlined,
    NahbarColors.amber,
    footnote: '6 Rechnungen offen',
  ),
  _card(
    'Offene Urlaubsanträge',
    '2',
    Icons.beach_access_outlined,
    NahbarColors.blue,
  ),
  _card(
    'Budgetwarnungen',
    '3',
    Icons.account_balance_wallet_outlined,
    NahbarColors.rose,
    footnote: 'Kunden ab 80 % Verbrauch',
  ),
];

WidgetbookComponent kpiGrid() => component('KpiGrid', [
  useCase('vier Karten', (_) => KpiGrid(cards: _four())),
  useCase('sieben Karten', (_) => KpiGrid(cards: _seven())),
  useCase('schmal', (_) => capped(KpiGrid(cards: _seven()), maxWidth: 320)),
]);
