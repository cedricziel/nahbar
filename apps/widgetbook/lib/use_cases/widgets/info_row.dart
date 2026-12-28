import 'package:material_ui/material_ui.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent infoRow() => component('InfoRow', [
  useCase(
    'Standard',
    (_) => InfoRow(
      label: 'Wohnort',
      value: '${annaBerger.zip} ${annaBerger.city}',
    ),
  ),
  useCase(
    'gestapelt',
    (_) => InfoRow(
      label: 'Kostenträger',
      value: '${annaBerger.payer} · Abtretungserklärung liegt vor',
      icon: Icons.account_balance_outlined,
      stacked: true,
    ),
  ),
  useCase(
    'mit Symbol',
    (_) => InfoRow(
      label: 'Telefon',
      value: annaBerger.phone,
      icon: Icons.phone_outlined,
    ),
  ),
  useCase(
    'mit Aktion',
    (context) => InfoRow(
      label: 'Kostenträger',
      value: annaBerger.payer,
      trailing: IconButton(
        tooltip: 'Bearbeiten',
        onPressed: tapped(context, 'Bearbeiten'),
        icon: const Icon(Icons.edit_outlined),
      ),
    ),
  ),
]);
