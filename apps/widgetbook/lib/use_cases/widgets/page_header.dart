import 'package:flutter/material.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent pageHeader() => component('PageHeader', [
  useCase(
    'Standard',
    (_) => const PageHeader(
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
    (_) => const PageHeader(
      title: 'Abrechnung der Entlastungsleistungen nach § 45b SGB XI',
      subtitle: 'Alle Rechnungen eines Monats, nach Kostenträger gruppiert',
    ),
  ),
]);
